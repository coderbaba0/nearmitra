package resource

import (
	"context"
	"testing"
	"time"
)

func TestWorkspacePhoneCompletionUsesCurrentContextAndSkipsInadmissibleReplies(t *testing.T) {
	for _, mode := range []string{"accepted", "deadline", "disconnected"} {
		t.Run(mode, func(t *testing.T) {
			w, peer := workspaceBatteryState()
			ctx := context.Background()
			if mode == "deadline" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
			}
			if mode == "disconnected" {
				w.selected.RouteIP = "192.0.2.99"
			}
			calls := 0
			completion := PhoneBatteryCompletion(func(got context.Context) PhoneBatteryReply {
				calls++
				if got != ctx {
					t.Fatal("completion received a different context")
				}
				return PhoneBatteryReply{Failed: true}
			})
			w.applyBatteryLocked(ctx, peer, completion)
			want := 0
			if mode == "accepted" {
				want = 1
			}
			if calls != want {
				t.Fatalf("completion invoked %d times, want %d", calls, want)
			}
		})
	}
}

func TestWorkspacePhoneCompletionNilIsStillACompletedReply(t *testing.T) {
	w, _ := workspaceFixture()
	if err := w.SelectPeer("phone-a"); err != nil {
		t.Fatal(err)
	}
	initial := completeWorkspaceCheck(t, w)
	reads := 0
	w.phone = func(context.Context, string) PhoneBatteryCompletion {
		reads++
		return nil
	}
	updates, err := w.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	views := drainWorkspacePhonePort(t, updates)
	view := w.Snapshot()
	if reads != 1 || len(views) != 4 || view.Pending || view.Workflow == nil || view.Workflow.Status != "complete" || view.Battery.LatestAttempt.Status != "failed" || view.Battery.LatestAttempt.Reason != workspaceBatteryFailedReason || view.Battery.LatestAttempt.Permission != "unknown" || view.Battery.LastSuccess == nil || !view.Battery.LastSuccess.ObservedAt.Equal(initial.Battery.LastSuccess.ObservedAt) || !view.Battery.Stale || view.Ollama.Status != "unavailable" {
		t.Fatal("nil completion was skipped, remained pending or invented a fresh reading")
	}
}
