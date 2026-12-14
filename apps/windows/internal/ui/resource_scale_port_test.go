package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/providers/capabilities"
	"nearmitra-windows-app/providers/iot"
)

// This is the sole ownership lookup changed when moving composition to the
// HTTPServer. The production-factory and HTTP behavior assertions stay fixed.
func scalePortTestOwner(hs *HTTPServer) *workspaceScale {
	return hs.resourceScale()
}

func TestResourceScalePortProductionFactoryIsSingleOwner(t *testing.T) {
	hs := &HTTPServer{}
	const callers = 32
	owners := make(chan *workspaceScale, callers)
	var calls sync.WaitGroup
	for i := 0; i < callers; i++ {
		calls.Add(1)
		go func() {
			defer calls.Done()
			owners <- scalePortTestOwner(hs)
		}()
	}
	calls.Wait()
	close(owners)
	var first *workspaceScale
	for owner := range owners {
		if owner == nil {
			t.Fatal("production composition returned no scale owner")
		}
		if first == nil {
			first = owner
		}
		if owner != first {
			t.Fatal("parallel composition created multiple scale state owners")
		}
	}
	if scalePortTestOwner(hs) != first {
		t.Fatal("later composition replaced the authoritative scale owner")
	}
}

func scalePortTestRead(hs *HTTPServer, method, action string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "http://127.0.0.1:43880/api/resources/scale/read", nil)
	request.Header.Set("X-NearMitra-Workspace", action)
	response := httptest.NewRecorder()
	hs.handleResourceScaleRead(response, request)
	return response
}

func TestResourceScalePortProductionReadAndCachedHistory(t *testing.T) {
	var requests, controls atomic.Int32
	var fail atomic.Bool
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/weight" || r.URL.RawQuery != "" || r.ContentLength > 0 {
			controls.Add(1)
			http.Error(w, "unexpected non-read request", http.StatusBadRequest)
			return
		}
		if fail.Load() {
			http.Error(w, "PRIVATE_GATEWAY_FAILURE", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"weight_kg":0,"private":"PRIVATE_GATEWAY_FIELD"}`))
	}))
	defer gateway.Close()
	hs := &HTTPServer{}
	scale := scalePortTestOwner(hs)
	scale.config = func() iot.ScaleConfiguration {
		return iot.ScaleConfiguration{Endpoint: gateway.URL + "/weight", Revision: 1}
	}
	for i := 0; i < 3; i++ {
		view := hs.resourceWorkspace().Snapshot()
		if !view.Scale.Configured || view.Scale.LastSuccess != nil || view.Scale.LatestAttempt.Status != "not_requested" || view.Scale.Pending {
			t.Fatalf("snapshot invented or started a read: %+v", view.Scale)
		}
	}
	for _, rejected := range []struct {
		method, action string
		status         int
	}{{http.MethodGet, "", http.StatusMethodNotAllowed}, {http.MethodPost, "", http.StatusForbidden}} {
		response := scalePortTestRead(hs, rejected.method, rejected.action)
		if response.Code != rejected.status {
			t.Fatalf("guard changed: got %d want %d", response.Code, rejected.status)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("factory, cached snapshot or denied action contacted the gateway")
	}
	response := scalePortTestRead(hs, http.MethodPost, "user-action")
	if response.Code != http.StatusOK {
		t.Fatalf("explicit read failed: %d %s", response.Code, response.Body.String())
	}
	var result struct {
		Scale capabilities.ScaleResource `json:"scale"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	first := result.Scale
	if requests.Load() != 1 || first.LastSuccess == nil || first.LastSuccess.WeightKG != 0 || first.LastSuccess.ReceivedAt.IsZero() || first.LatestAttempt.Status != "success" || first.Stale || first.Readiness != "available_at_observation" {
		t.Fatalf("one explicit read did not save valid zero: requests=%d scale=%+v", requests.Load(), first)
	}
	for i := 0; i < 3; i++ {
		view := hs.resourceWorkspace().Snapshot().Scale
		if view.LastSuccess == nil || view.LastSuccess.WeightKG != first.LastSuccess.WeightKG || !view.LastSuccess.ReceivedAt.Equal(first.LastSuccess.ReceivedAt) || view.Stale || view.LatestAttempt.Status != "success" {
			t.Fatalf("Workspace does not share the explicitly read scale: %+v", view)
		}
	}
	if requests.Load() != 1 || scalePortTestOwner(hs) != scale {
		t.Fatal("cached snapshots read again or changed scale ownership")
	}
	fail.Store(true)
	response = scalePortTestRead(hs, http.MethodPost, "user-action")
	if response.Code != http.StatusOK {
		t.Fatalf("gateway failure changed the handler response contract: %d %s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		view := hs.resourceWorkspace().Snapshot().Scale
		if view.LastSuccess == nil || view.LastSuccess.WeightKG != 0 || !view.LastSuccess.ReceivedAt.Equal(first.LastSuccess.ReceivedAt) || !view.Stale || view.LatestAttempt.Status != "gateway_failure" || view.Readiness != "unknown" {
			t.Fatalf("failed read erased or refreshed the saved zero reading: %+v", view)
		}
	}
	if result.Scale.LastSuccess == nil || result.Scale.LastSuccess.WeightKG != first.LastSuccess.WeightKG || !result.Scale.LastSuccess.ReceivedAt.Equal(first.LastSuccess.ReceivedAt) || !result.Scale.Stale || result.Scale.LatestAttempt.Status != "gateway_failure" || requests.Load() != 2 || controls.Load() != 0 || scalePortTestOwner(hs) != scale {
		t.Fatalf("read/history/control contract changed: requests=%d controls=%d scale=%+v", requests.Load(), controls.Load(), result.Scale)
	}
}
