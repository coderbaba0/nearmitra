package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/providers/iot"
)

func TestWorkspaceScaleGatewayContract(t *testing.T) {
	for _, tc := range []struct {
		name, body, status string
		code               int
	}{
		{"positive", `{"weight_kg":12.75,"secret":"DO_NOT_EXPOSE"}`, "success", 200},
		{"zero", `{"weight_kg":0}`, "success", 200},
		{"missing", `{}`, "invalid_data", 200},
		{"string", `{"weight_kg":"2"}`, "invalid_data", 200},
		{"negative", `{"weight_kg":-1}`, "invalid_data", 200},
		{"malformed", `not JSON`, "invalid_data", 200},
		{"gateway failure", `DO_NOT_EXPOSE`, "gateway_failure", 503},
		{"timeout", `{}`, "timeout", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != "GET" || r.ContentLength > 0 {
					t.Error("control request issued")
				}
				if tc.name == "timeout" {
					<-r.Context().Done()
					return
				}
				w.WriteHeader(tc.code)
				w.Write([]byte(tc.body))
			}))
			defer server.Close()
			s := newWorkspaceScale()
			s.timeout = 50 * time.Millisecond
			s.config = func() iot.ScaleConfiguration {
				return iot.ScaleConfiguration{Endpoint: server.URL + "?token=PRIVATE_URL", Revision: 1}
			}
			if s.snapshot().LastSuccess != nil || requests.Load() != 0 {
				t.Fatal("snapshot contacted gateway")
			}
			view, err := s.read(context.Background())
			if err != nil || view.LatestAttempt.Status != tc.status || requests.Load() != 1 {
				t.Fatalf("unexpected result %+v %v", view, err)
			}
			if tc.status == "success" && (view.LastSuccess == nil || view.Stale || view.LastSuccess.ReceivedAt.IsZero()) {
				t.Fatal("success lost")
			}
			if tc.name == "zero" && view.LastSuccess.WeightKG != 0 {
				t.Fatal("zero rejected")
			}
			encoded, _ := json.Marshal(view)
			for _, secret := range []string{"PRIVATE_URL", "DO_NOT_EXPOSE", server.URL} {
				if strings.Contains(string(encoded), secret) {
					t.Fatal("private data exposed")
				}
			}
			for i := 0; i < 3; i++ {
				s.snapshot()
			}
			if requests.Load() != 1 {
				t.Fatal("snapshot probed gateway")
			}
		})
	}
}

func TestWorkspaceScaleNotConfiguredAndCancelled(t *testing.T) {
	s := newWorkspaceScale()
	s.config = func() iot.ScaleConfiguration { return iot.ScaleConfiguration{} }
	s.readWeight = func(context.Context, iot.ScaleConfiguration) (map[string]interface{}, error) {
		t.Fatal("unconfigured gateway contacted")
		return nil, nil
	}
	view, err := s.read(context.Background())
	if err != nil || view.Configured || view.LastSuccess != nil || view.LatestAttempt.Status != "not_configured" {
		t.Fatalf("unexpected unconfigured state: %+v", view)
	}
	s.config = func() iot.ScaleConfiguration { return iot.ScaleConfiguration{Endpoint: "http://127.0.0.1:1"} }
	s.readWeight = iot.ReadScale
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	view, err = s.read(ctx)
	if err != nil || view.LatestAttempt.Status != "cancelled" || view.LastSuccess != nil {
		t.Fatalf("cancelled: %+v", view)
	}
}

func TestWorkspaceScaleFailurePreservesPriorReadingAndAge(t *testing.T) {
	var fail atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(502)
			return
		}
		w.Write([]byte(`{"weight_kg":8.5}`))
	}))
	defer server.Close()
	s := newWorkspaceScale()
	s.config = func() iot.ScaleConfiguration { return iot.ScaleConfiguration{Endpoint: server.URL} }
	first, _ := s.read(context.Background())
	fail.Store(true)
	second, _ := s.read(context.Background())
	if second.LastSuccess == nil || *second.LastSuccess != *first.LastSuccess || !second.Stale || second.LatestAttempt.Status != "gateway_failure" {
		t.Fatalf("prior success replaced: %+v", second)
	}
	s.state.LatestAttempt.Status = "success"
	s.state.LastSuccess.ReceivedAt = time.Now().Add(-2 * time.Minute)
	if !s.snapshot().Stale {
		t.Fatal("aged reading still fresh")
	}
	server.Close()
	s.read(context.Background())
	if s.snapshot().LatestAttempt.Status != "gateway_failure" {
		t.Fatal("unreachable not classified")
	}
}

func TestWorkspaceScaleBusyAndChangedConfigurationDiscardLateResult(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		w.Write([]byte(`{"weight_kg":7}`))
	}))
	defer server.Close()
	var mu sync.Mutex
	cfg := iot.ScaleConfiguration{Endpoint: server.URL, Revision: 1}
	s := newWorkspaceScale()
	s.config = func() iot.ScaleConfiguration { mu.Lock(); defer mu.Unlock(); return cfg }
	done := make(chan struct{})
	go func() { defer close(done); s.read(context.Background()) }()
	<-entered
	if _, err := s.read(context.Background()); err != errScaleBusy {
		t.Fatal("overlapping read allowed")
	}
	mu.Lock()
	cfg.Revision = 3
	mu.Unlock() // A -> B -> A, same URL, different incarnation.
	if view := s.snapshot(); view.LastSuccess != nil || !view.Pending {
		t.Fatal("incorrect changed resource")
	}
	close(release)
	<-done
	if view := s.snapshot(); view.LastSuccess != nil || view.Pending || view.LatestAttempt.Status != "not_requested" {
		t.Fatalf("late result associated: %+v", view)
	}
}

func TestResourceScaleActualHandlerAndCachedWorkspace(t *testing.T) {
	w, source := workspaceFixture()
	w.Snapshot()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != "GET" {
			t.Error("not read only")
		}
		out.Write([]byte(`{"weight_kg":0}`))
	}))
	defer server.Close()
	scale := newWorkspaceScale()
	scale.config = func() iot.ScaleConfiguration { return iot.ScaleConfiguration{Endpoint: server.URL} }
	source.scale = scale.snapshot
	hs := &HTTPServer{}
	hs.resourceWorkspaceOnce.Do(func() { hs.workspace = w })
	hs.resourceScaleOnce.Do(func() { hs.resourceScaleState = scale })
	for _, tc := range []struct {
		method, header string
		status         int
	}{{"GET", "", 405}, {"POST", "", 403}, {"POST", "user-action", 200}} {
		r := httptest.NewRequest(tc.method, "http://localhost/api/resources/scale/read", nil)
		r.Header.Set("X-NearMitra-Workspace", tc.header)
		out := httptest.NewRecorder()
		hs.handleResourceScaleRead(out, r)
		if out.Code != tc.status {
			t.Fatalf("handler: %d", out.Code)
		}
	}
	for i := 0; i < 3; i++ {
		view := w.Snapshot()
		if view.Scale.LastSuccess == nil || view.Scale.LastSuccess.WeightKG != 0 || view.Battery.OperationID == "" || view.Ollama.OperationID == "" {
			t.Fatal("additive snapshot broken")
		}
	}
	if requests.Load() != 1 {
		t.Fatal("saved view made gateway requests")
	}
}
