package resource

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Moved from the first six owner tests in ui/resource_workspace_test.go.
// Transport error decoding and raw-field validation remain UI adapter tests.
func TestWorkspaceBatteryAndUnavailableOllamaRemainIndependent(t *testing.T) {
	w, _ := workspaceFixture()
	if initial := w.Snapshot(); initial.SelectedPeer != nil || initial.Battery.Support != "unknown" {
		t.Fatal("invented initial observation")
	}
	if err := w.SelectPeer("phone-a"); err != nil {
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
			w.SelectPeer("phone-a")
			initial := completeWorkspaceCheck(t, w)
			observed := initial.Battery.LastSuccess.ObservedAt
			if scenario == "stale" {
				w.mu.Lock()
				w.battery.LastSuccess.ObservedAt = time.Now().Add(-2 * time.Minute)
				w.mu.Unlock()
				if !w.Snapshot().Battery.Stale {
					t.Fatal("old reading not stale")
				}
				return
			}
			switch scenario {
			case "denied":
				bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion {
					return workspaceOwnerReportedFailure("denied")
				})
			case "timeout":
				bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion {
					return workspaceOwnerCompletion(PhoneBatteryReply{Failed: true, TimedOut: true})
				})
			case "generic failure":
				bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion {
					return workspaceOwnerCompletion(PhoneBatteryReply{Failed: true})
				})
			case "disconnected":
				peers.change(0, func(p *WorkspacePeer) { p.Reachable = false })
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
	w.SelectPeer("phone-a")
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion {
		calls.Add(1)
		close(started)
		<-release
		return workspaceOwnerCompletion(batteryFixture())
	})
	updates, err := w.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	<-started
	if _, err := w.Check(context.Background()); !errors.Is(err, ErrWorkspaceBusy) {
		t.Fatal("duplicate approval request accepted")
	}
	w.SelectPeer("phone-b")
	close(release)
	for range updates {
	}
	view := w.Snapshot()
	if calls.Load() != 1 || view.SelectedPeer.DiscoveryID != "phone-b" || view.Battery.LastSuccess != nil || view.Workflow != nil {
		t.Fatalf("late A response updated B: %+v", view)
	}
}

func TestWorkspaceRouteAndLegacyLease(t *testing.T) {
	w, peers := workspaceFixture()
	w.SelectPeer("phone-a")
	completeWorkspaceCheck(t, w)
	peers.change(0, func(p *WorkspacePeer) { p.RouteIP = "192.0.2.99"; p.DiscoverySession++ })
	if view := w.Snapshot(); !view.Battery.Stale || view.Battery.LastSuccess.TargetIP != "192.0.2.4" || view.SelectedPeer.RouteIP != "192.0.2.99" {
		t.Fatal("IP treated as durable identity")
	}
	bindWorkspacePhoneSource(w, func(_ context.Context, ip string) PhoneBatteryCompletion {
		if ip != "192.0.2.99" {
			t.Errorf("wrong actual target %s", ip)
		}
		return workspaceOwnerCompletion(batteryFixture())
	})
	if completeWorkspaceCheck(t, w).Battery.Stale {
		t.Fatal("successful new route was not refreshed")
	}
	peers.change(0, func(p *WorkspacePeer) {
		p.DiscoveryID = "manual_192.0.2.99"
		p.IdentityID = ""
		p.IdentityScope = "discovery_session"
		p.DiscoverySession++
	})
	w.SelectPeer("manual_192.0.2.99")
	completeWorkspaceCheck(t, w)
	peers.change(0, func(p *WorkspacePeer) { p.DiscoverySession++ })
	if view := w.Snapshot(); view.Battery.LastSuccess != nil || view.SelectedPeer.IdentityID != "" || view.SelectedPeer.IdentityScope != "discovery_session" {
		t.Fatal("legacy reading carried across discovery session")
	}
}

func TestWorkspaceDisconnectWhileAwaitingApproval(t *testing.T) {
	w, peers := workspaceFixture()
	w.SelectPeer("phone-a")
	started, release := make(chan struct{}), make(chan struct{})
	bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion {
		close(started)
		<-release
		return workspaceOwnerCompletion(batteryFixture())
	})
	updates, _ := w.Check(context.Background())
	<-started
	peers.change(0, func(p *WorkspacePeer) { p.Reachable = false })
	close(release)
	for range updates {
	}
	view := w.Snapshot()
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
			w.SelectPeer("phone-a")
			completeWorkspaceCheck(t, w)
			started := make(chan struct{})
			bindWorkspacePhoneSource(w, func(ctx context.Context, _ string) PhoneBatteryCompletion {
				close(started)
				<-ctx.Done()
				return workspaceOwnerCompletion(PhoneBatteryReply{Failed: true, TimedOut: errors.Is(ctx.Err(), context.DeadlineExceeded)})
			})
			ctx, cancel := context.WithCancel(context.Background())
			if deadline {
				cancel()
				ctx, cancel = context.WithTimeout(context.Background(), 30*time.Millisecond)
			}
			defer cancel()
			updates, err := w.Check(ctx)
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
			view := w.Snapshot()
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
