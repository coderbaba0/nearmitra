package resource

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Owner-side lazy completion admission/lifecycle tests moved from UI.
// Real net.Error.Timeout and raw sensor-map interpretation stay UI adapter tests.
func TestWorkspacePhonePortInterpretsOnlyAssociatedResults(t *testing.T) {
	for _, mode := range []string{"deadline", "disconnected", "associated"} {
		t.Run(mode, func(t *testing.T) {
			w, peer := workspaceBatteryState()
			prior := w.battery.LastSuccess
			priorValue := *prior
			ctx := context.Background()
			status, reason, wantedCalls := "timeout", workspaceBatteryTimeoutReason, int32(1)
			if mode == "deadline" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
				w.selected = nil // Deadline must take precedence over association.
				wantedCalls = 0
			}
			if mode == "disconnected" {
				w.selected.RouteIP = "192.0.2.99"
				status, reason, wantedCalls = "disconnected", workspaceBatteryDisconnectedReason, 0
			}
			var calls atomic.Int32
			before := time.Now()
			w.applyBatteryLocked(ctx, peer, func(context.Context) PhoneBatteryReply {
				calls.Add(1)
				return PhoneBatteryReply{Failed: true, TimedOut: true}
			})
			after := time.Now()
			attempt := w.battery.LatestAttempt
			if calls.Load() != wantedCalls || attempt.Status != status || attempt.Reason != reason || attempt.Permission != "unknown" || attempt.CompletedAt == nil || attempt.CompletedAt.Before(before) || attempt.CompletedAt.After(after) {
				t.Fatalf("reply interpretation order changed: completion calls=%d attempt=%+v", calls.Load(), attempt)
			}
			if w.battery.LastSuccess != prior || !reflect.DeepEqual(*prior, priorValue) || !w.invalidated || !w.viewLocked().Battery.Stale {
				t.Fatal("failed or unassociated reply refreshed saved history")
			}
		})
	}
}

func drainWorkspacePhonePort(t *testing.T, updates <-chan ResourceWorkspace) []ResourceWorkspace {
	t.Helper()
	var views []ResourceWorkspace
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for {
		select {
		case view, ok := <-updates:
			if !ok {
				return views
			}
			views = append(views, view)
		case <-timer.C:
			t.Fatal("released providers did not drain and close the original check")
		}
	}
}

func TestWorkspacePhonePortDiscardsLateResultsAfterCancelOrReselection(t *testing.T) {
	for _, mode := range []string{"cancel", "reselect same route and session"} {
		for _, late := range []string{"timeout error", "valid battery"} {
			t.Run(mode+"/"+late, func(t *testing.T) {
				w, _ := workspaceFixture()
				if err := w.SelectPeer("phone-a"); err != nil {
					t.Fatal(err)
				}
				completeWorkspaceCheck(t, w)
				prior := w.battery.LastSuccess
				priorValue, originalEpoch := *prior, w.epoch
				originalPeer := *w.selected
				entered, release := make(chan struct{}), make(chan struct{})
				var releaseOnce sync.Once
				releaseRead := func() { releaseOnce.Do(func() { close(release) }) }
				t.Cleanup(releaseRead)
				var reads, interpretations, emissions atomic.Int32
				bindWorkspacePhoneSource(w, func(_ context.Context, route string) PhoneBatteryCompletion {
					reads.Add(1)
					if route != originalPeer.RouteIP {
						t.Errorf("read used another route: %s", route)
					}
					close(entered)
					<-release // Deliberately return after caller cancellation.
					if late == "timeout error" {
						return func(context.Context) PhoneBatteryReply {
							interpretations.Add(1)
							return PhoneBatteryReply{Failed: true, TimedOut: true}
						}
					}
					return workspaceOwnerBatteryCompletion(12, false)
				})
				w.emit = func(DeviceCheckResult) { emissions.Add(1) }
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				updates, err := w.Check(ctx)
				if err != nil {
					t.Fatal(err)
				}
				select {
				case <-entered:
				case <-time.After(time.Second):
					t.Fatal("mock phone was not called")
				}
				if _, err := w.Check(ctx); !errors.Is(err, ErrWorkspaceBusy) {
					t.Fatal("duplicate pending check was not rejected")
				}
				for i := 0; i < 3; i++ {
					w.Snapshot()
				}
				if reads.Load() != 1 || interpretations.Load() != 0 {
					t.Fatal("busy/cache access initiated or interpreted an extra read")
				}
				if mode == "cancel" {
					cancel()
				} else {
					if err := w.SelectPeer("phone-b"); err != nil {
						t.Fatal(err)
					}
					if err := w.SelectPeer("phone-a"); err != nil {
						t.Fatal(err)
					}
					// The local provider may still refresh selection while the phone
					// is blocked. Observe the owner state under its existing mutex.
					w.mu.Lock()
					sameSelection := w.selected != nil && w.selected.RouteIP == originalPeer.RouteIP && w.selected.DiscoverySession == originalPeer.DiscoverySession && w.epoch == originalEpoch+2
					w.mu.Unlock()
					if !sameSelection {
						t.Fatal("fixture did not return to the same route/session in a new selection epoch")
					}
				}
				releaseRead()
				views := drainWorkspacePhonePort(t, updates)
				if len(views) < 1 || len(views) > 4 || !views[0].Pending {
					t.Fatalf("original bounded stream lifecycle changed: %d views", len(views))
				}
				view := w.Snapshot()
				if view.Pending || w.busy || reads.Load() != 1 || interpretations.Load() != 0 || view.SelectedPeer == nil || view.SelectedPeer.DiscoveryID != "phone-a" {
					t.Fatal("late result was interpreted, repeated, or left a check pending")
				}
				if mode == "cancel" {
					if view.Battery.LastSuccess == nil || view.Battery.LastSuccess.Percent != priorValue.Percent || !view.Battery.LastSuccess.ObservedAt.Equal(priorValue.ObservedAt) || w.battery.LastSuccess != prior || !view.Battery.Stale || view.Battery.LatestAttempt.Status != "cancelled" || view.Battery.LatestAttempt.Permission != "unknown" || view.Workflow == nil || view.Workflow.Status != "cancelled" || view.Workflow.CompletedAt == nil || w.epoch != originalEpoch || emissions.Load() != 1 || views[len(views)-1].Pending {
						t.Fatalf("cancelled check lost history or accepted a late result: %+v", view)
					}
				} else if view.Battery.LastSuccess != nil || view.Battery.LatestAttempt.Status != "not_requested" || view.Workflow != nil || w.invalidated || emissions.Load() != 0 {
					t.Fatalf("old epoch updated the same route/session after reselection: %+v", view)
				}
				for i := 0; i < 3; i++ {
					w.Snapshot()
				}
				if reads.Load() != 1 || interpretations.Load() != 0 {
					t.Fatal("saved observations initiated or interpreted another request")
				}
			})
		}
	}
}

func TestWorkspacePhonePortAssociatedFailureRunsOnceAndRetainsSavedSuccess(t *testing.T) {
	w, _ := workspaceFixture()
	if err := w.SelectPeer("phone-a"); err != nil {
		t.Fatal(err)
	}
	completeWorkspaceCheck(t, w)
	prior := w.battery.LastSuccess
	priorValue := *prior
	var reads, interpretations atomic.Int32
	bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion {
		reads.Add(1)
		return func(context.Context) PhoneBatteryReply {
			interpretations.Add(1)
			return PhoneBatteryReply{Failed: true, TimedOut: true}
		}
	})
	view := completeWorkspaceCheck(t, w)
	if reads.Load() != 1 || interpretations.Load() != 1 || view.Pending || view.Workflow == nil || view.Workflow.Status != "complete" || view.Battery.LatestAttempt.Status != "timeout" || view.Battery.LatestAttempt.Reason != workspaceBatteryTimeoutReason || view.Battery.LastSuccess == nil || view.Battery.LastSuccess.Percent != priorValue.Percent || !view.Battery.LastSuccess.ObservedAt.Equal(priorValue.ObservedAt) || w.battery.LastSuccess != prior || !view.Battery.Stale {
		t.Fatalf("associated failure did not run once while retaining history: %+v reads=%d interpretations=%d", view, reads.Load(), interpretations.Load())
	}
	for i := 0; i < 3; i++ {
		w.Snapshot()
	}
	if reads.Load() != 1 || interpretations.Load() != 1 {
		t.Fatal("cached state reinterpreted the completed provider result")
	}
}

func TestWorkspacePhonePortUnreachablePeerStillDrainsWithoutProviderRead(t *testing.T) {
	w, peers := workspaceFixture()
	if err := w.SelectPeer("phone-a"); err != nil {
		t.Fatal(err)
	}
	peers.change(0, func(p *WorkspacePeer) { p.Reachable = false })
	var reads atomic.Int32
	bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion {
		reads.Add(1)
		return workspaceOwnerCompletion(batteryFixture())
	})
	updates, err := w.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	views := drainWorkspacePhonePort(t, updates)
	view := w.Snapshot()
	if len(views) != 4 || views[len(views)-1].Pending || reads.Load() != 0 || view.Pending || view.Battery.LastSuccess != nil || view.Battery.LatestAttempt.Status != "disconnected" || view.Battery.LatestAttempt.Reason != workspaceBatteryDisconnectedReason || view.Workflow == nil || view.Workflow.Status != "complete" {
		t.Fatalf("unreachable-peer completion was skipped or provider was contacted: views=%d reads=%d view=%+v", len(views), reads.Load(), view)
	}
}

func TestWorkspacePhonePortEmptyAssociatedReplyRetainsGenericFailure(t *testing.T) {
	w, peer := workspaceBatteryState()
	prior := w.battery.LastSuccess
	w.applyBatteryLocked(context.Background(), peer, nil)
	if w.battery.LatestAttempt.Status != "failed" || w.battery.LatestAttempt.Reason != workspaceBatteryFailedReason || w.battery.LatestAttempt.Permission != "unknown" || w.battery.LastSuccess != prior || !w.invalidated {
		t.Fatal("empty associated reply invented data, cancellation, or a new outcome")
	}
}
