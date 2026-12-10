package resource

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"time"
)

func admissionScope() AdmissionScope {
	return AdmissionScope{Principal: PrincipalRef{Namespace: "trusted-local-session", Key: [32]byte{1}}, RequestID: "local-request-1", OperationID: "windows.system-audio.capture", Action: "stream", RequestedResourceID: "endpoint-1"}
}

func allowAdmission(scope AdmissionScope) AdmissionDecision {
	return AdmissionDecision{Outcome: AdmissionAllow, Scope: scope}
}

func mustAcquireAdmission(t *testing.T, a *ExclusiveAdmission, ctx context.Context, scope AdmissionScope) *AdmissionLease {
	t.Helper()
	l, err := a.Acquire(ctx, scope, allowAdmission(scope))
	if err != nil || l == nil || l.ID() == 0 {
		t.Fatal("valid admission was refused", err)
	}
	return l
}

func TestExclusiveAdmissionRequiresExactScopedPolicy(t *testing.T) {
	for _, kind := range []string{"zero decision", "deny", "approval", "principal namespace", "principal key", "request", "operation", "action", "selection"} {
		t.Run(kind, func(t *testing.T) {
			a, scope := NewExclusiveAdmission(), admissionScope()
			decision := allowAdmission(scope)
			want := ErrAdmissionDenied
			switch kind {
			case "zero decision":
				decision.Outcome = 0
			case "deny":
				decision.Outcome = AdmissionDeny
			case "approval":
				decision.Outcome, want = AdmissionApprovalRequired, ErrAdmissionApprovalRequired
			case "principal namespace":
				decision.Scope.Principal.Namespace = "claimed-peer"
			case "principal key":
				decision.Scope.Principal.Key[0]++
			case "request":
				decision.Scope.RequestID = "another-request"
			case "operation":
				decision.Scope.OperationID = "another-operation"
			case "action":
				decision.Scope.Action = "control"
			case "selection":
				decision.Scope.RequestedResourceID = "another-endpoint"
			}
			if l, err := a.Acquire(context.Background(), scope, decision); l != nil || !errors.Is(err, want) {
				t.Fatal("unmatched or unapproved policy acquired a reservation")
			}
			l := mustAcquireAdmission(t, a, context.Background(), scope)
			l.Release()
		})
	}
	for _, field := range []string{"namespace", "key", "request", "operation", "action"} {
		t.Run("incomplete "+field, func(t *testing.T) {
			scope := admissionScope()
			switch field {
			case "namespace":
				scope.Principal.Namespace = ""
			case "key":
				scope.Principal.Key = [32]byte{}
			case "request":
				scope.RequestID = ""
			case "operation":
				scope.OperationID = ""
			case "action":
				scope.Action = ""
			}
			if l, err := NewExclusiveAdmission().Acquire(context.Background(), scope, allowAdmission(scope)); l != nil || err != ErrAdmissionDenied {
				t.Fatal("incomplete scoped policy acquired a reservation")
			}
		})
	}
}

func TestExclusiveAdmissionTwentyConcurrentAttemptsHaveOneHolder(t *testing.T) {
	a := NewExclusiveAdmission()
	start := make(chan struct{})
	type result struct {
		lease *AdmissionLease
		err   error
	}
	results := make(chan result, 20)
	var workers sync.WaitGroup
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			<-start
			scope := admissionScope()
			scope.Principal.Key[0] = byte(i + 1)
			scope.RequestedResourceID = "different-endpoint-" + string(rune('a'+i))
			l, err := a.Acquire(context.Background(), scope, allowAdmission(scope))
			results <- result{l, err}
		}(i)
	}
	close(start)
	workers.Wait()
	close(results)
	var holder *AdmissionLease
	busy := 0
	for value := range results {
		if value.lease != nil {
			if holder != nil || value.err != nil {
				t.Fatal("more than one exclusive holder was admitted")
			}
			holder = value.lease
		} else if value.err == ErrAdmissionBusy {
			busy++
		} else {
			t.Fatal("unexpected concurrent admission error", value.err)
		}
	}
	if holder == nil || busy != 19 {
		t.Fatal("host-wide capacity was not exactly one")
	}
	holder.Release()
	next := mustAcquireAdmission(t, a, context.Background(), admissionScope())
	defer next.Release()
	if next.ID() == holder.ID() {
		t.Fatal("reservation identity was reused")
	}
}

func TestAdmissionCancellationRetainsCapacityUntilCleanup(t *testing.T) {
	for _, active := range []bool{false, true} {
		t.Run(map[bool]string{false: "startup in progress", true: "native active"}[active], func(t *testing.T) {
			a, scope := NewExclusiveAdmission(), admissionScope()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			l := mustAcquireAdmission(t, a, ctx, scope)
			if active && l.Activate(scope.RequestedResourceID, time.Now()) != nil {
				t.Fatal("valid native startup was not admitted")
			}
			cancel()
			l.RequestCancel()
			l.RequestCancel()
			if other, err := a.Acquire(context.Background(), scope, allowAdmission(scope)); other != nil || err != ErrAdmissionBusy {
				t.Fatal("cancellation released a provider that may still be running")
			}
			if !active && l.Activate(scope.RequestedResourceID, time.Now()) == nil {
				t.Fatal("cancelled startup was reported active")
			}
			l.Release() // Provider cleanup is simulated as having returned here.
			next := mustAcquireAdmission(t, a, context.Background(), scope)
			next.Release()
		})
	}
}

func TestAdmissionContextAndStartupFailureDoNotLeakReservation(t *testing.T) {
	a, scope := NewExclusiveAdmission(), admissionScope()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if l, err := a.Acquire(ctx, scope, allowAdmission(scope)); l != nil || err != context.Canceled {
		t.Fatal("cancelled request acquired a new reservation")
	}
	if l, err := a.Acquire(nil, scope, allowAdmission(scope)); l != nil || err != ErrAdmissionDenied {
		t.Fatal("absent context acquired a reservation")
	}
	ctx, cancel = context.WithCancel(context.Background())
	l := mustAcquireAdmission(t, a, ctx, scope)
	cancel()
	if err := l.Activate(scope.RequestedResourceID, time.Now()); err != context.Canceled || l.active {
		t.Fatal("startup completed after cancellation was marked active")
	}
	l.Release()
	// Native startup failure never activates and releases only this reservation.
	failed := mustAcquireAdmission(t, a, context.Background(), scope)
	failed.Release()
	next := mustAcquireAdmission(t, a, context.Background(), scope)
	next.Release()
}

func TestAdmissionResolvedResourceIsBoundOnce(t *testing.T) {
	for _, kind := range []string{"explicit", "default", "wrong endpoint", "empty endpoint", "missing start"} {
		t.Run(kind, func(t *testing.T) {
			a, scope := NewExclusiveAdmission(), admissionScope()
			resolved, started := scope.RequestedResourceID, time.Now()
			if kind == "default" {
				scope.RequestedResourceID = ""
				resolved = "resolved-default-at-start"
			}
			if kind == "wrong endpoint" {
				resolved = "different-endpoint"
			}
			if kind == "empty endpoint" {
				resolved = ""
			}
			if kind == "missing start" {
				started = time.Time{}
			}
			l := mustAcquireAdmission(t, a, context.Background(), scope)
			defer l.Release()
			err := l.Activate(resolved, started)
			if kind == "explicit" || kind == "default" {
				if err != nil || !l.active || l.resolvedID != resolved || l.startedAt != started {
					t.Fatal("successful native resource was not bound")
				}
				if l.Activate("new-default", time.Now()) == nil || l.resolvedID != resolved || l.startedAt != started {
					t.Fatal("active resource was relabeled by later activation")
				}
			} else if err != ErrAdmissionDenied || l.active || l.resolvedID != "" || l.Activate(scope.RequestedResourceID, time.Now()) == nil {
				t.Fatal("invalid native resolution activated or retried the same reservation")
			}
		})
	}
}

func TestAdmissionStaleAndDuplicateCleanupCannotReleaseNewOwner(t *testing.T) {
	a, scope := NewExclusiveAdmission(), admissionScope()
	old := mustAcquireAdmission(t, a, context.Background(), scope)
	old.Release()
	current := mustAcquireAdmission(t, a, context.Background(), scope)
	defer current.Release()
	if current.Activate(scope.RequestedResourceID, time.Now()) != nil {
		t.Fatal("new session did not activate")
	}
	old.Release()
	old.RequestCancel()
	if old.Activate(scope.RequestedResourceID, time.Now()) != ErrAdmissionInactive || a.current != current || current.cancelRequested || !current.active {
		t.Fatal("stale cleanup or activation mutated the new session")
	}
	if l, err := a.Acquire(context.Background(), scope, allowAdmission(scope)); l != nil || err != ErrAdmissionBusy {
		t.Fatal("duplicate cleanup freed another holder's slot")
	}
}

func TestAdmissionNilHandlesAndIdentityExhaustionFailClosed(t *testing.T) {
	scope := admissionScope()
	var a *ExclusiveAdmission
	if l, err := a.Acquire(context.Background(), scope, allowAdmission(scope)); l != nil || err != ErrAdmissionUnavailable {
		t.Fatal("absent owner admitted a request")
	}
	for _, l := range []*AdmissionLease{nil, {}} {
		if l.ID() != 0 || l.Activate("endpoint", time.Now()) != ErrAdmissionInactive {
			t.Fatal("absent reservation became active")
		}
		l.RequestCancel()
		l.Release()
	}
	a = NewExclusiveAdmission()
	a.next = math.MaxUint64
	if l, err := a.Acquire(context.Background(), scope, allowAdmission(scope)); l != nil || err != ErrAdmissionUnavailable || a.current != nil {
		t.Fatal("exhausted identity wrapped or acquired capacity")
	}
}
