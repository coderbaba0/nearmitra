package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/ai"
	"nearmitra-windows-app/internal/audioipc"
	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/transfer"
)

type workspaceTestPeers struct {
	mu     sync.Mutex
	values []models.Peer
}

func (p *workspaceTestPeers) get() []*models.Peer {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []*models.Peer{}
	for _, value := range p.values {
		copy := value
		out = append(out, &copy)
	}
	return out
}
func (p *workspaceTestPeers) change(index int, edit func(*models.Peer)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	edit(&p.values[index])
}
func workspaceFixture() (*resourceWorkspace, *workspaceTestPeers) {
	peers := &workspaceTestPeers{values: []models.Peer{{ID: "phone-a", Name: "Phone A", IP: "192.0.2.4", DiscoverySession: 1, IsOnline: true}, {ID: "phone-b", Name: "Phone B", IP: "192.0.2.5", DiscoverySession: 2, IsOnline: true}}}
	w := &resourceWorkspace{peers: peers.get, phone: func(context.Context, string) (map[string]interface{}, error) { return batteryFixture(), nil }, local: func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		return ai.LocalOllamaObservation{Status: "unavailable", Reason: "Local runtime is unreachable.", ObservedAt: time.Now()}
	}, config: func() models.AIConfig { return models.AIConfig{} }, audio: func() audioipc.Snapshot {
		return audioipc.Snapshot{Version: 1, Available: true, ObservedAt: time.Now()}
	}}
	return w, peers
}
func batteryFixture() map[string]interface{} {
	return map[string]interface{}{"battery": map[string]interface{}{"level": float64(73), "charging": true}, "gps": map[string]interface{}{"lat": 11.11, "lng": 22.22}, "private": "DO_NOT_EXPOSE"}
}
func completeWorkspaceCheck(t *testing.T, w *resourceWorkspace) capabilities.ResourceWorkspace {
	t.Helper()
	updates, err := w.check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var last capabilities.ResourceWorkspace
	for view := range updates {
		last = view
	}
	return last
}

func TestWorkspaceBatteryAndUnavailableOllamaRemainIndependent(t *testing.T) {
	w, _ := workspaceFixture()
	if initial := w.snapshot(); initial.SelectedPeer != nil || initial.Battery.Support != "unknown" {
		t.Fatal("invented initial observation")
	}
	if err := w.selectPeer("phone-a"); err != nil {
		t.Fatal(err)
	}
	view := completeWorkspaceCheck(t, w)
	if view.Pending || view.Battery.LastSuccess == nil || view.Battery.LastSuccess.Percent != 73 || view.Battery.Stale || view.Battery.LatestAttempt.Permission != "shared_response" || view.Ollama.Status != "unavailable" || view.Workflow.Status != "complete" {
		t.Fatalf("resource outcomes conflated: %+v", view)
	}
	encoded, _ := json.Marshal(view)
	for _, secret := range []string{"gps", "11.11", "22.22", "DO_NOT_EXPOSE"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("workspace leaked %s", secret)
		}
	}
}

func TestWorkspaceFailuresDoNotRefreshPriorSuccess(t *testing.T) {
	for _, scenario := range []string{"denied", "timeout", "generic failure", "disconnected", "stale"} {
		t.Run(scenario, func(t *testing.T) {
			w, peers := workspaceFixture()
			w.selectPeer("phone-a")
			initial := completeWorkspaceCheck(t, w)
			observed := initial.Battery.LastSuccess.ObservedAt
			if scenario == "stale" {
				w.mu.Lock()
				w.battery.LastSuccess.ObservedAt = time.Now().Add(-2 * time.Minute)
				w.mu.Unlock()
				if !w.snapshot().Battery.Stale {
					t.Fatal("old reading not stale")
				}
				return
			}
			switch scenario {
			case "denied":
				w.phone = func(context.Context, string) (map[string]interface{}, error) {
					return nil, &transfer.TelemetryError{Kind: "denied"}
				}
			case "timeout":
				w.phone = func(context.Context, string) (map[string]interface{}, error) { return nil, context.DeadlineExceeded }
			case "generic failure":
				w.phone = func(context.Context, string) (map[string]interface{}, error) {
					return nil, errors.New("untrusted raw response 11.11")
				}
			case "disconnected":
				peers.change(0, func(p *models.Peer) { p.IsOnline = false })
			}
			view := completeWorkspaceCheck(t, w)
			if !view.Battery.Stale || !view.Battery.LastSuccess.ObservedAt.Equal(observed) {
				t.Fatal("failed attempt relabeled old reading fresh")
			}
			if scenario == "denied" {
				if view.Battery.LatestAttempt.Status != "denied" || view.Battery.LatestAttempt.Permission != "denied" {
					t.Fatal("reported denial lost")
				}
			} else if view.Battery.LatestAttempt.Permission != "unknown" {
				t.Fatal("generic failure invented permission result")
			}
			if strings.Contains(view.Battery.LatestAttempt.Reason, "11.11") {
				t.Fatal("raw protocol failure leaked")
			}
		})
	}
}

func TestWorkspaceSelectionChangeDiscardsLatePhoneAndDuplicateChecks(t *testing.T) {
	w, _ := workspaceFixture()
	w.selectPeer("phone-a")
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	w.phone = func(context.Context, string) (map[string]interface{}, error) {
		calls.Add(1)
		close(started)
		<-release
		return batteryFixture(), nil
	}
	updates, err := w.check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	<-started
	if _, err := w.check(context.Background()); !errors.Is(err, errWorkspaceBusy) {
		t.Fatal("duplicate approval request accepted")
	}
	w.selectPeer("phone-b")
	close(release)
	for range updates {
	}
	view := w.snapshot()
	if calls.Load() != 1 || view.SelectedPeer.DiscoveryID != "phone-b" || view.Battery.LastSuccess != nil || view.Workflow != nil {
		t.Fatalf("late A response updated B: %+v", view)
	}
}

func TestWorkspaceRouteAndLegacyLease(t *testing.T) {
	w, peers := workspaceFixture()
	w.selectPeer("phone-a")
	completeWorkspaceCheck(t, w)
	peers.change(0, func(p *models.Peer) { p.IP = "192.0.2.99"; p.DiscoverySession++ })
	if view := w.snapshot(); !view.Battery.Stale || view.Battery.LastSuccess.TargetIP != "192.0.2.4" || view.SelectedPeer.RouteIP != "192.0.2.99" {
		t.Fatal("IP treated as durable identity")
	}
	w.phone = func(_ context.Context, ip string) (map[string]interface{}, error) {
		if ip != "192.0.2.99" {
			t.Errorf("wrong actual target %s", ip)
		}
		return batteryFixture(), nil
	}
	if completeWorkspaceCheck(t, w).Battery.Stale {
		t.Fatal("successful new route was not refreshed")
	}
	peers.change(0, func(p *models.Peer) { p.ID = "manual_192.0.2.99"; p.InternetDeviceID = ""; p.DiscoverySession++ })
	w.selectPeer("manual_192.0.2.99")
	completeWorkspaceCheck(t, w)
	peers.change(0, func(p *models.Peer) { p.DiscoverySession++ })
	if view := w.snapshot(); view.Battery.LastSuccess != nil || view.SelectedPeer.IdentityID != "" || view.SelectedPeer.IdentityScope != "discovery_session" {
		t.Fatal("legacy reading carried across discovery session")
	}
}

func TestWorkspaceDisconnectWhileAwaitingApproval(t *testing.T) {
	w, peers := workspaceFixture()
	w.selectPeer("phone-a")
	started, release := make(chan struct{}), make(chan struct{})
	w.phone = func(context.Context, string) (map[string]interface{}, error) {
		close(started)
		<-release
		return batteryFixture(), nil
	}
	updates, _ := w.check(context.Background())
	<-started
	peers.change(0, func(p *models.Peer) { p.IsOnline = false })
	close(release)
	for range updates {
	}
	view := w.snapshot()
	if view.Battery.LastSuccess != nil || view.Battery.LatestAttempt.Status != "disconnected" {
		t.Fatal("late disconnected response accepted")
	}
}

func TestWorkspaceContextEndsPendingCheck(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		name := "cancelled"
		if deadline {
			name = "deadline"
		}
		t.Run(name, func(t *testing.T) {
			w, _ := workspaceFixture()
			w.selectPeer("phone-a")
			completeWorkspaceCheck(t, w)
			started := make(chan struct{})
			w.phone = func(ctx context.Context, _ string) (map[string]interface{}, error) {
				close(started)
				<-ctx.Done()
				return nil, ctx.Err()
			}
			ctx, cancel := context.WithCancel(context.Background())
			if deadline {
				cancel()
				ctx, cancel = context.WithTimeout(context.Background(), 30*time.Millisecond)
			}
			defer cancel()
			updates, err := w.check(ctx)
			if err != nil {
				t.Fatal(err)
			}
			<-started
			if !deadline {
				cancel()
			}
			done := make(chan struct{})
			go func() {
				for range updates {
				}
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("context did not bound the check")
			}
			view := w.snapshot()
			want := "cancelled"
			if deadline {
				want = "timeout"
			}
			if view.Pending || view.Battery.LatestAttempt.Status != want || !view.Battery.Stale || view.Battery.LastSuccess == nil {
				t.Fatalf("unfinished/incorrect check after %s: %+v", name, view)
			}
		})
	}
}

func TestWorkspaceProductionHandlersStreamOnlyExplicitChecks(t *testing.T) {
	w, _ := workspaceFixture()
	var calls atomic.Int32
	w.phone = func(context.Context, string) (map[string]interface{}, error) {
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
		w.snapshot()
	}
	if calls.Load() != 1 {
		t.Fatal("MCP snapshot function initiated another request")
	}
}
