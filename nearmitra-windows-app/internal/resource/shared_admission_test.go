package resource

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"
)

func TestSharedAdmissionBoundsAndExactPolicy(t *testing.T) {
	for _, capacity := range []int{-1, 0, 33} {
		if a := NewSharedAdmission(capacity); a != nil {
			t.Fatal("unsupported capacity created an owner")
		}
	}
	for _, a := range []*SharedAdmission{nil, {}} {
		s := admissionScope()
		if l, err := a.Acquire(context.Background(), s, allowAdmission(s)); l != nil || err != ErrAdmissionUnavailable {
			t.Fatal("uninitialized shared owner did not fail closed")
		}
	}
	for _, cause := range []string{"deny", "approval", "principal", "request", "operation", "selection", "nil context"} {
		t.Run(cause, func(t *testing.T) {
			a, scope := NewSharedAdmission(2), admissionScope()
			d, ctx := allowAdmission(scope), context.Background()
			want := ErrAdmissionDenied
			switch cause {
			case "deny":
				d.Outcome = AdmissionDeny
			case "approval":
				d.Outcome, want = AdmissionApprovalRequired, ErrAdmissionApprovalRequired
			case "principal":
				d.Scope.Principal.Key[0]++
			case "request":
				d.Scope.RequestID += "-other"
			case "operation":
				d.Scope.OperationID = "other-operation"
			case "selection":
				d.Scope.RequestedResourceID = "other-resource"
			case "nil context":
				ctx = nil
			}
			if l, err := a.Acquire(ctx, scope, d); l != nil || err != want || len(a.current) != 0 {
				t.Fatal("shared admission widened the policy scope", err)
			}
		})
	}
}

func TestSharedAdmissionTwentyConcurrentAttemptsRespectCapacity(t *testing.T) {
	a := NewSharedAdmission(3)
	start := make(chan struct{})
	type answer struct {
		lease *AdmissionLease
		err   error
	}
	answers := make(chan answer, 20)
	var workers sync.WaitGroup
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			<-start
			s := admissionScope()
			s.RequestID = fmt.Sprint("shared-request-", i)
			l, err := a.Acquire(context.Background(), s, allowAdmission(s))
			answers <- answer{l, err}
		}(i)
	}
	close(start)
	workers.Wait()
	close(answers)
	held := map[uint64]*AdmissionLease{}
	busy := 0
	for answer := range answers {
		if answer.lease != nil {
			if answer.err != nil || held[answer.lease.ID()] != nil {
				t.Fatal("duplicate shared session identity")
			}
			held[answer.lease.ID()] = answer.lease
		} else if errors.Is(answer.err, ErrAdmissionBusy) {
			busy++
		} else {
			t.Fatal("unexpected concurrent result", answer.err)
		}
	}
	if len(held) != 3 || busy != 17 {
		t.Fatal("shared capacity was not atomically bounded", len(held), busy)
	}
	for _, l := range held {
		l.Release()
	}
	if len(a.current) != 0 {
		t.Fatal("shared sessions leaked after cleanup")
	}
}

func TestSharedAdmissionCancellationRetainsCapacityAndOldReleaseIsIsolated(t *testing.T) {
	a, s := NewSharedAdmission(2), admissionScope()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first, err := a.Acquire(ctx, s, allowAdmission(s))
	if err != nil {
		t.Fatal(err)
	}
	s.RequestID = "second"
	second, err := a.Acquire(context.Background(), s, allowAdmission(s))
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	first.RequestCancel()
	if l, err := a.Acquire(context.Background(), s, allowAdmission(s)); l != nil || err != ErrAdmissionBusy {
		t.Fatal("cancel freed an unfinished shared request")
	}
	if first.Activate(s.RequestedResourceID, time.Now()) == nil {
		t.Fatal("cancelled lease activated")
	}
	if err := second.Activate(s.RequestedResourceID, time.Now()); err != nil {
		t.Fatal("another member was cancelled", err)
	}
	first.Release()
	s.RequestID = "third"
	third, err := a.Acquire(context.Background(), s, allowAdmission(s))
	if err != nil {
		t.Fatal(err)
	}
	defer third.Release()
	defer second.Release()
	first.RequestCancel()
	first.Release()
	if third.cancelRequested || len(a.current) != 2 {
		t.Fatal("old cleanup affected a replacement or another member")
	}
	if err := third.Activate(s.RequestedResourceID, time.Now()); err != nil {
		t.Fatal("replacement cannot activate", err)
	}
}

func TestSharedAdmissionFailedActivationAndCancelledArrivalDoNotConsumeOtherSlots(t *testing.T) {
	a, s := NewSharedAdmission(2), admissionScope()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if l, err := a.Acquire(ctx, s, allowAdmission(s)); l != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled arrival acquired capacity")
	}
	l, err := a.Acquire(context.Background(), s, allowAdmission(s))
	if err != nil {
		t.Fatal(err)
	}
	if l.Activate("wrong-endpoint", time.Now()) != ErrAdmissionDenied || len(a.current) != 1 {
		t.Fatal("failed activation released unresolved cleanup")
	}
	l.Release()
	s.RequestedResourceID = ""
	s.RequestID = "default-selected"
	l, err = a.Acquire(context.Background(), s, allowAdmission(s))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	if err := l.Activate("actual-resolved", time.Now()); err != nil || l.resolvedID != "actual-resolved" {
		t.Fatal("default resolution was not bound once", err)
	}
}

func TestSharedAdmissionSequenceExhaustionFailsClosed(t *testing.T) {
	a, s := NewSharedAdmission(2), admissionScope()
	a.next = math.MaxUint64
	if l, err := a.Acquire(context.Background(), s, allowAdmission(s)); l != nil || err != ErrAdmissionUnavailable || len(a.current) != 0 {
		t.Fatal("shared correlation sequence wrapped")
	}
}
