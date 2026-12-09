package ui

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

// The private owner admission/drain tests moved to package resource. These
// adapter tests retain the real raw error's observable interpretation timing.
type workspacePhonePortTimeout struct{ calls *atomic.Int32 }

func (e *workspacePhonePortTimeout) Error() string   { return "PRIVATE_PHONE_RESPONSE" }
func (e *workspacePhonePortTimeout) Timeout() bool   { e.calls.Add(1); return true }
func (e *workspacePhonePortTimeout) Temporary() bool { return false }

func TestWorkspacePhonePortInterpretsOnlyAssociatedResults(t *testing.T) {
	for _, mode := range []string{"deadline", "disconnected", "associated"} {
		t.Run(mode, func(t *testing.T) {
			previous, peer := workspaceBatteryTransitionFixture()
			selection := peer
			selected := &selection
			prior, priorValue := previous.LastSuccess, *previous.LastSuccess
			ctx := context.Background()
			status, reason, wantedCalls := "timeout", workspaceBatteryTimeoutReason, int32(1)
			if mode == "deadline" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
				selected = nil // Deadline must take precedence over association.
				wantedCalls = 0
			}
			if mode == "disconnected" {
				selected.RouteIP = "192.0.2.99"
				status, reason, wantedCalls = "disconnected", workspaceBatteryDisconnectedReason, 0
			}
			var calls atomic.Int32
			at := time.Now()
			change := resource.CompleteWorkspaceBattery(previous, selected, peer, workspaceBatteryCompletion(batteryReply{data: workspaceBatteryData(float64(12), true), err: &workspacePhonePortTimeout{calls: &calls}}), ctx, at)
			attempt := change.Battery.LatestAttempt
			if calls.Load() != wantedCalls || attempt.Status != status || attempt.Reason != reason || attempt.Permission != "unknown" || attempt.CompletedAt == nil || *attempt.CompletedAt != at {
				t.Fatalf("reply interpretation order changed: Timeout calls=%d attempt=%+v", calls.Load(), attempt)
			}
			if change.Battery.LastSuccess != prior || !reflect.DeepEqual(*prior, priorValue) || change.ClearInvalidated {
				t.Fatal("failed or unassociated reply refreshed saved history")
			}
		})
	}
}

func TestWorkspacePhonePortEmptyAssociatedReplyRetainsGenericFailure(t *testing.T) {
	previous, peer := workspaceBatteryTransitionFixture()
	prior := previous.LastSuccess
	change := resource.CompleteWorkspaceBattery(previous, &peer, peer, workspaceBatteryCompletion(batteryReply{}), context.Background(), time.Now())
	if change.Battery.LatestAttempt.Status != "failed" || change.Battery.LatestAttempt.Reason != workspaceBatteryFailedReason || change.Battery.LatestAttempt.Permission != "unknown" || change.Battery.LastSuccess != prior || change.ClearInvalidated {
		t.Fatal("empty associated reply invented data, cancellation, or a new outcome")
	}
}
