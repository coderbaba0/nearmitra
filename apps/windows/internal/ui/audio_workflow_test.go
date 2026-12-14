package ui

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
)

func workflowFixture(probe func(context.Context, models.AIConfig) ai.LocalOllamaObservation) (*audioReadinessWorkflow, chan audioWorkflowDecision) {
	decisions := make(chan audioWorkflowDecision, 10)
	w := &audioReadinessWorkflow{probe: probe, readConfig: func() models.AIConfig { return models.AIConfig{} }, emit: func(d audioWorkflowDecision) { decisions <- d }}
	return w, decisions
}
func waitWorkflow(t *testing.T, w *audioReadinessWorkflow) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		w.mu.Lock()
		running := w.running
		w.mu.Unlock()
		if !running {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("workflow worker did not stop")
}
func getDecision(t *testing.T, ch <-chan audioWorkflowDecision) audioWorkflowDecision {
	t.Helper()
	select {
	case d := <-ch:
		return d
	case <-time.After(time.Second):
		t.Fatal("no workflow decision")
		return audioWorkflowDecision{}
	}
}

func TestAudioWorkflowDisabledAndTypedActiveTransition(t *testing.T) {
	var calls atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		calls.Add(1)
		return ai.LocalOllamaObservation{Status: "available", Reason: "Model metadata found; inference has not been tested."}
	})
	w.startSession("session")
	s := &systemAudioCaptureSession{Active: true, ResourceID: "endpoint", workflowSession: "session", workflow: w, activity: audioActivityDetector{rate: 48000}, source: &fakeLoopbackCapture{}}
	s.observeAudio(activityPCM(48000, 200, .1), func(string) {})
	if calls.Load() != 0 || len(decisions) != 0 {
		t.Fatal("disabled workflow ran")
	}
	w.setEnabled(true)
	// A replay of an already seen disabled event must not cause a probe.
	w.submit(audioWorkflowEvent{SessionID: "session", Sequence: 1})
	s.observeAudio(activityPCM(48000, 500, 0), func(string) {})
	s.observeAudio(activityPCM(48000, 200, .1), func(string) {})
	d := getDecision(t, decisions)
	waitWorkflow(t, w)
	if calls.Load() != 1 || d.Outcome != "metadata_checks_passed" || d.EndpointID != "endpoint" || d.SessionID != "session" || d.Sequence != 2 || d.EventAt.IsZero() || d.EvaluatedAt.Before(d.EventAt) {
		t.Fatalf("incorrect typed transition decision: %+v calls=%d", d, calls.Load())
	}
	s.close()
}

func TestAudioWorkflowReadinessOutcomes(t *testing.T) {
	for _, scenario := range []string{"available", "missing", "unreachable", "timeout"} {
		t.Run(scenario, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/tags" {
					t.Errorf("non-metadata request: %s %s", r.Method, r.URL)
				}
				switch scenario {
				case "available":
					w.Write([]byte(`{"models":[{"name":"test:latest"}]}`))
				case "timeout":
					<-r.Context().Done()
				default:
					w.Write([]byte(`{"models":[]}`))
				}
			}))
			defer server.Close()
			endpoint := server.URL
			if scenario == "unreachable" {
				l, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				endpoint = "http://" + l.Addr().String()
				l.Close()
			}
			w, decisions := workflowFixture(func(ctx context.Context, cfg models.AIConfig) ai.LocalOllamaObservation {
				ctx, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
				defer cancel()
				return ai.DiscoverLocalOllama(ctx, cfg)
			})
			w.readConfig = func() models.AIConfig {
				return models.AIConfig{Enabled: true, Provider: "ollama", OllamaURL: endpoint, OllamaModel: "test"}
			}
			w.startSession("session")
			w.setEnabled(true)
			w.submit(audioWorkflowEvent{EndpointID: "endpoint", SessionID: "session", Sequence: 1, EventAt: time.Now()})
			d := getDecision(t, decisions)
			waitWorkflow(t, w)
			want := "local_runtime_or_model_unavailable"
			if scenario == "available" {
				want = "metadata_checks_passed"
			}
			if scenario == "timeout" {
				want = "readiness_unknown"
			}
			if d.Outcome != want || d.Reason == "" || d.Model != "test" {
				t.Fatalf("%s: %+v", scenario, d)
			}
			w.endSession("session")
		})
	}
}

func TestAudioWorkflowDuplicatesBoundedPendingAndNoConcurrentProbes(t *testing.T) {
	started, release := make(chan struct{}, 2), make(chan struct{})
	var calls, concurrent, peak atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		calls.Add(1)
		n := concurrent.Add(1)
		if n > peak.Load() {
			peak.Store(n)
		}
		started <- struct{}{}
		<-release
		concurrent.Add(-1)
		return ai.LocalOllamaObservation{Status: "available", Reason: "metadata only"}
	})
	w.startSession("session")
	w.setEnabled(true)
	event := audioWorkflowEvent{SessionID: "session", Sequence: 1, EventAt: time.Now()}
	w.submit(event)
	<-started
	w.submit(event)
	event.Sequence = 2
	w.submit(event)
	w.submit(event)
	event.Sequence = 3
	w.submit(event)
	w.submit(event)
	capacity := getDecision(t, decisions)
	if capacity.Sequence != 3 || capacity.Outcome != "readiness_unknown" {
		t.Fatalf("queue overflow not explicit: %+v", capacity)
	}
	close(release)
	first, second := getDecision(t, decisions), getDecision(t, decisions)
	waitWorkflow(t, w)
	if first.Sequence != 1 || second.Sequence != 2 || calls.Load() != 2 || peak.Load() != 1 || len(decisions) != 0 {
		t.Fatal("duplicate/concurrent/unbounded workflow behavior")
	}
	w.endSession("session")
}

func TestAudioWorkflowDiscardsStoppedOrDisabledSessionResults(t *testing.T) {
	for _, mode := range []string{"stop and restart", "disable"} {
		t.Run(mode, func(t *testing.T) {
			started, release := make(chan struct{}), make(chan struct{})
			var calls atomic.Int32
			w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
				if calls.Add(1) == 1 {
					close(started)
					<-release
				}
				return ai.LocalOllamaObservation{Status: "unavailable", Reason: "runtime unavailable"}
			})
			w.startSession("old")
			w.setEnabled(true)
			w.submit(audioWorkflowEvent{EndpointID: "same", SessionID: "old", Sequence: 1, EventAt: time.Now()})
			<-started
			if mode == "disable" {
				w.setEnabled(false)
			} else {
				w.endSession("old")
				w.startSession("new")
				w.submit(audioWorkflowEvent{EndpointID: "same", SessionID: "new", Sequence: 1, EventAt: time.Now()})
			}
			close(release)
			waitWorkflow(t, w)
			if mode == "disable" {
				if len(decisions) != 0 {
					t.Fatal("disabled workflow published stale decision")
				}
			} else {
				d := getDecision(t, decisions)
				if d.SessionID != "new" || len(decisions) != 0 {
					t.Fatal("old result attributed to new same-endpoint session")
				}
			}
			w.endSession("new")
		})
	}
}

type slowWorkflowCapture struct {
	fakeLoopbackCapture
	step    int
	started <-chan struct{}
	pcm     []byte
}

func (s *slowWorkflowCapture) packet() ([]byte, error) {
	s.step++
	if s.step == 1 {
		return s.pcm, nil
	}
	if s.step == 2 {
		<-s.started
		return s.pcm, nil
	}
	return nil, errors.New("capture ended")
}

func TestSlowWorkflowDoesNotDelayActualAudioStream(t *testing.T) {
	original := openSystemAudioCapture
	t.Cleanup(func() { openSystemAudioCapture = original })
	started, release := make(chan struct{}), make(chan struct{})
	w, decisions := workflowFixture(func(ctx context.Context, _ models.AIConfig) ai.LocalOllamaObservation {
		close(started)
		<-release
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.setEnabled(true)
	hs := &HTTPServer{}
	hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
	source := &slowWorkflowCapture{fakeLoopbackCapture: fakeLoopbackCapture{device: renderDevice{ID: "endpoint"}}, started: started, pcm: activityPCM(48000, 200, .1)}
	openSystemAudioCapture = func(string) (loopbackCapture, error) { return source, nil }
	request := httptest.NewRequest("POST", "/api/audio/loopback", nil)
	request.Header.Set("X-NearMitra-Audio", "loopback")
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { defer close(done); hs.handleAudioLoopback(response, authorizedAudioFixtureRequest(request)) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		close(release)
		<-done
		t.Fatal("slow metadata probe blocked PCM streaming")
	}
	if response.Code != 200 || response.Body.Len() != len(source.pcm)*2 {
		t.Fatal("stream changed")
	}
	close(release)
	waitWorkflow(t, w)
	if len(decisions) != 0 {
		t.Fatal("stopped session emitted late decision")
	}
}

func TestAudioWorkflowLocalControlOffByDefault(t *testing.T) {
	hs := &HTTPServer{}
	for _, tc := range []struct {
		method, body, header string
		want                 int
		enabled              bool
	}{{"GET", "", "", 200, false}, {"POST", `{"enabled":true}`, "", 403, false}, {"POST", `{"enabled":true}`, "local-ollama", 200, true}, {"GET", "", "", 200, true}, {"POST", `{"enabled":false}`, "local-ollama", 200, false}} {
		r := httptest.NewRequest(tc.method, "/api/audio/activity-workflow", strings.NewReader(tc.body))
		r.Header.Set("X-NearMitra-Workflow", tc.header)
		w := httptest.NewRecorder()
		hs.routes().ServeHTTP(w, r)
		if w.Code != tc.want || hs.activityWorkflow().enabledState() != tc.enabled {
			t.Fatalf("control: %d %s", w.Code, w.Body.String())
		}
	}
}
