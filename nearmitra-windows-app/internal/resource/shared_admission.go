package resource

import (
	"context"
	"math"
	"sync"
	"time"
)

const maxSharedAdmission = 32

// SharedAdmission owns a fixed, bounded number of concurrent reservations for
// one operation in one runtime. It has no waiting queue, provider goroutines,
// timers or persistent grants. Capacity is supplied by trusted composition.
type SharedAdmission struct {
	mu       sync.Mutex
	capacity int
	next     uint64
	current  map[*AdmissionLease]struct{}
}

// NewSharedAdmission fails closed outside the supported internal bound. This
// is not a claim about physical provider capacity or inter-process coordination.
func NewSharedAdmission(capacity int) *SharedAdmission {
	if capacity < 1 || capacity > maxSharedAdmission {
		return nil
	}
	return &SharedAdmission{capacity: capacity, current: make(map[*AdmissionLease]struct{}, capacity)}
}

func (a *SharedAdmission) Acquire(ctx context.Context, scope AdmissionScope, decision AdmissionDecision) (*AdmissionLease, error) {
	if a == nil || a.capacity < 1 || a.capacity > maxSharedAdmission {
		return nil, ErrAdmissionUnavailable
	}
	if err := validateAdmission(ctx, scope, decision); err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(a.current) >= a.capacity {
		return nil, ErrAdmissionBusy
	}
	if a.next == math.MaxUint64 {
		return nil, ErrAdmissionUnavailable
	}
	a.next++
	l := &AdmissionLease{owner: a, id: a.next, scope: scope, ctx: ctx}
	a.current[l] = struct{}{}
	return l, nil
}

func (a *SharedAdmission) activate(l *AdmissionLease, resolvedID string, startedAt time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.current[l]; !ok {
		return ErrAdmissionInactive
	}
	return activateAdmission(l, resolvedID, startedAt)
}

func (a *SharedAdmission) cancel(l *AdmissionLease) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.current[l]; ok && !l.released {
		l.cancelRequested = true
	}
}

func (a *SharedAdmission) release(l *AdmissionLease) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.current[l]; ok && !l.released {
		l.released = true
		delete(a.current, l)
	}
}
