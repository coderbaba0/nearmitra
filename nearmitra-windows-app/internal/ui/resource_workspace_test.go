package ui

import (
	"context"
	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/iot"
	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/resource"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Mutable sources belong only to the test adapter. Runtime state remains in the
// real Core owner; tests use no owner setters or mirrored runtime fields.
type workspaceTestSources struct {
	peerSource  func() []*models.Peer
	phoneSource func(context.Context, string) (map[string]interface{}, error)
	scale       func() resource.ScaleResource
	extensions  resource.SnapshotQuery
}

func (s *workspaceTestSources) Capabilities() []resource.CapabilityView {
	if s.extensions == nil {
		return nil
	}
	return s.extensions.Capabilities()
}
func workspaceFixture() (*resource.Workspace, *workspaceTestSources) {
	s := &workspaceTestSources{
		peerSource: func() []*models.Peer {
			return []*models.Peer{{ID: "phone-a", Name: "Phone A", IP: "192.0.2.4", DiscoverySession: 1, IsOnline: true}, {ID: "phone-b", Name: "Phone B", IP: "192.0.2.5", DiscoverySession: 2, IsOnline: true}}
		},
		phoneSource: func(context.Context, string) (map[string]interface{}, error) { return batteryFixture(), nil },
		scale:       (&workspaceScale{config: func() iot.ScaleConfiguration { return iot.ScaleConfiguration{} }}).snapshot,
	}
	w := resource.NewWorkspace(resource.WorkspacePorts{
		Peers: func() resource.PeerSnapshot { return workspacePeerSnapshot(s.peerSource()) },
		Phone: func(ctx context.Context, route string) resource.PhoneBatteryCompletion {
			return workspacePhoneProvider(s.phoneSource)(ctx, route)
		},
		Local: func(context.Context) resource.LocalOllamaObservation {
			return resource.LocalOllamaObservation{Status: "unavailable", Reason: "Local runtime is unreachable.", ObservedAt: time.Now()}
		},
		Audio: func() resource.AudioSnapshot {
			return resource.AudioSnapshot{Version: 1, Available: true, ObservedAt: time.Now()}
		},
		Scale: func() resource.ScaleResource { return s.scale() }, Extensions: s,
	})
	return w, s
}
func batteryFixture() map[string]interface{} {
	return map[string]interface{}{"battery": map[string]interface{}{"level": float64(73), "charging": true}, "gps": map[string]interface{}{"lat": 11.11, "lng": 22.22}, "private": "DO_NOT_EXPOSE"}
}
func completeWorkspaceCheck(t *testing.T, w *resource.Workspace) capabilities.ResourceWorkspace {
	t.Helper()
	updates, err := w.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var last capabilities.ResourceWorkspace
	for view := range updates {
		last = view
	}
	return last
}

// The six private-owner workflow tests moved to resource. This production HTTP
// and stream test remains at the real adapter, with its original assertions.
func TestWorkspaceProductionHandlersStreamOnlyExplicitChecks(t *testing.T) {
	w, source := workspaceFixture()
	var calls atomic.Int32
	source.phoneSource = func(context.Context, string) (map[string]interface{}, error) {
		calls.Add(1)
		return batteryFixture(), nil
	}
	hs := &HTTPServer{}
	hs.resourceWorkspaceOnce.Do(func() { hs.workspace = w })
	for i := 0; i < 3; i++ {
		response := httptest.NewRecorder()
		hs.routes().ServeHTTP(response, httptest.NewRequest("GET", "/api/resources/workspace", nil))
		if response.Code != 200 {
			t.Fatal(response.Code)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("snapshot initiated approval")
	}
	selectRequest := httptest.NewRequest("POST", "/api/resources/select", strings.NewReader(`{"peer_id":"phone-a"}`))
	selectRequest.Header.Set("X-NearMitra-Workspace", "user-action")
	hs.routes().ServeHTTP(httptest.NewRecorder(), selectRequest)
	request := httptest.NewRequest("POST", "/api/resources/check", nil)
	request.Header.Set("X-NearMitra-Workspace", "user-action")
	response := httptest.NewRecorder()
	hs.routes().ServeHTTP(response, request)
	if response.Code != 200 || calls.Load() != 1 || !strings.Contains(response.Body.String(), `"percent":73`) || strings.Contains(response.Body.String(), "gps") || !strings.Contains(response.Body.String(), `"status":"complete"`) {
		t.Fatalf("wrong streamed production result: %s", response.Body.String())
	}
	for i := 0; i < 3; i++ {
		w.Snapshot()
	}
	if calls.Load() != 1 {
		t.Fatal("MCP snapshot function initiated another request")
	}
}
