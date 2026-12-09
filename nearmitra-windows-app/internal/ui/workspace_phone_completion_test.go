package ui

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func TestWorkspacePhoneCompletionProviderReturnsBeforeDecoding(t *testing.T) {
	var reads, decoded atomic.Int32
	type marker struct{}
	ctx := context.WithValue(context.Background(), marker{}, "check-context")
	provider := workspacePhoneProvider(func(got context.Context, route string) (map[string]interface{}, error) {
		reads.Add(1)
		if got != ctx || route != "192.0.2.4" {
			t.Fatal("provider changed the request context or route")
		}
		return nil, &workspacePhonePortTimeout{calls: &decoded}
	})
	completion := provider(ctx, "192.0.2.4")
	if completion == nil || reads.Load() != 1 || decoded.Load() != 0 {
		t.Fatal("network return eagerly decoded its error or did not return a completion")
	}
	previous, peer := workspaceBatteryTransitionFixture()
	change := resource.CompleteWorkspaceBattery(previous, &peer, peer, completion, ctx, time.Now())
	if reads.Load() != 1 || decoded.Load() != 1 || change.Battery.LatestAttempt.Status != "timeout" {
		t.Fatal("admitted reply did not decode once without another provider read")
	}
}

func TestWorkspacePhoneCompletionUsesCurrentContextAndSkipsInadmissibleReplies(t *testing.T) {
	for _, mode := range []string{"accepted", "deadline", "disconnected"} {
		t.Run(mode, func(t *testing.T) {
			previous, peer := workspaceBatteryTransitionFixture()
			selection := peer
			ctx := context.Background()
			if mode == "deadline" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
			}
			if mode == "disconnected" {
				selection.RouteIP = "192.0.2.99"
			}
			calls := 0
			completion := resource.PhoneBatteryCompletion(func(got context.Context) resource.PhoneBatteryReply {
				calls++
				if got != ctx {
					t.Fatal("completion received a different context")
				}
				return resource.PhoneBatteryReply{Failed: true}
			})
			resource.CompleteWorkspaceBattery(previous, &selection, peer, completion, ctx, time.Now())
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

// The codec receives the invocation context instead of retaining the context
// from the completed network read. Deadline interpretation remains lazy.
func TestWorkspacePhoneCompletionCodecUsesInvocationContext(t *testing.T) {
	var decoded atomic.Int32
	completion := workspaceBatteryCompletion(batteryReply{err: &workspacePhonePortTimeout{calls: &decoded}})
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	facts := completion(ctx)
	if !facts.Failed || !facts.TimedOut || decoded.Load() != 0 {
		t.Fatal("expired invocation context did not precede raw network-error inspection")
	}
	facts = completion(context.Background())
	if !facts.Failed || !facts.TimedOut || decoded.Load() != 1 {
		t.Fatal("codec retained an old context instead of interpreting the current invocation")
	}
}
