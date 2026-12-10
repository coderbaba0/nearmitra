package resource

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"
)

// PrincipalRef is an opaque reference supplied by the trusted local adapter.
// A claimed device ID, route, display name or arbitrary header is not one.
// The key is never a public identity or permission by itself.
type PrincipalRef struct {
	Namespace string
	Key       [32]byte
}

// AdmissionScope binds a policy result to exactly one local request,
// operation, action and selection. An empty RequestedResourceID means the
// provider's default selection; it does not identify an active resource.
type AdmissionScope struct {
	Principal           PrincipalRef
	RequestID           string
	OperationID         string
	Action              string
	RequestedResourceID string
}

type AdmissionOutcome uint8

const (
	AdmissionAllow AdmissionOutcome = iota + 1
	AdmissionDeny
	AdmissionApprovalRequired
)

// AdmissionDecision is a trusted policy result, not an approval token, grant
// store or authentication protocol. This small owner neither issues grants nor
// widens an allow decision to another request or operation.
type AdmissionDecision struct {
	Outcome AdmissionOutcome
	Scope   AdmissionScope
}

var (
	ErrAdmissionBusy             = errors.New("resource capacity is already reserved")
	ErrAdmissionDenied           = errors.New("resource admission denied")
	ErrAdmissionApprovalRequired = errors.New("resource approval required")
	ErrAdmissionInactive         = errors.New("resource reservation is no longer usable")
	ErrAdmissionUnavailable      = errors.New("resource admission is unavailable")
)

// ExclusiveAdmission owns one host-wide reservation, without a queue or
// provider callbacks. Its caller retains the existing provider/COM cleanup
// responsibility. There is no timer that can release a still-running native
// operation, and no active state is persisted or restored.
type ExclusiveAdmission struct {
	mu      sync.Mutex
	next    uint64
	current *AdmissionLease
}

func NewExclusiveAdmission() *ExclusiveAdmission { return &ExclusiveAdmission{} }

// AdmissionLease is an opaque reservation handle. All mutable fields are
// protected by its owner's lock; callers cannot release a newer lease by ID.
type AdmissionLease struct {
	owner           admissionOwner
	id              uint64
	scope           AdmissionScope
	ctx             context.Context
	active          bool
	cancelRequested bool
	released        bool
	resolvedID      string
	startedAt       time.Time
}

// Implemented only by the package's bounded owners. Provider code never runs
// under these locks, and callers cannot supply a different release authority.
type admissionOwner interface {
	activate(*AdmissionLease, string, time.Time) error
	cancel(*AdmissionLease)
	release(*AdmissionLease)
}

func validAdmissionScope(scope AdmissionScope) bool {
	return scope.Principal.Namespace != "" && scope.Principal.Key != ([32]byte{}) &&
		scope.RequestID != "" && scope.OperationID != "" && scope.Action != ""
}

// Acquire atomically reserves capacity only for the exact allowed scope. The
// trusted adapter must supply a fresh request ID and current policy result.
// Cancellation never means that native cleanup has completed.
func (a *ExclusiveAdmission) Acquire(ctx context.Context, scope AdmissionScope, decision AdmissionDecision) (*AdmissionLease, error) {
	if a == nil {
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
	if a.current != nil {
		return nil, ErrAdmissionBusy
	}
	if a.next == math.MaxUint64 {
		return nil, ErrAdmissionUnavailable
	}
	a.next++
	lease := &AdmissionLease{owner: a, id: a.next, scope: scope, ctx: ctx}
	a.current = lease
	return lease, nil
}

func validateAdmission(ctx context.Context, scope AdmissionScope, decision AdmissionDecision) error {
	if ctx == nil || !validAdmissionScope(scope) || scope != decision.Scope {
		return ErrAdmissionDenied
	}
	switch decision.Outcome {
	case AdmissionAllow:
	case AdmissionApprovalRequired:
		return ErrAdmissionApprovalRequired
	default:
		return ErrAdmissionDenied
	}
	return ctx.Err()
}

// ID is a process-local correlation value, never a bearer credential.
func (l *AdmissionLease) ID() uint64 {
	if l == nil {
		return 0
	}
	return l.id
}

// Activate is called only after native startup succeeds. Explicit selection
// must resolve to the requested resource; a default selection is bound once to
// its actual result. Failure leaves capacity reserved until the caller closes
// the provider and calls Release.
func (l *AdmissionLease) Activate(resolvedID string, startedAt time.Time) error {
	if l == nil || l.owner == nil {
		return ErrAdmissionInactive
	}
	return l.owner.activate(l, resolvedID, startedAt)
}

func (a *ExclusiveAdmission) activate(l *AdmissionLease, resolvedID string, startedAt time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.current != l {
		return ErrAdmissionInactive
	}
	return activateAdmission(l, resolvedID, startedAt)
}

// Called only while the corresponding owner holds its state mutex.
func activateAdmission(l *AdmissionLease, resolvedID string, startedAt time.Time) error {
	if l.released || l.active || l.cancelRequested {
		return ErrAdmissionInactive
	}
	if err := l.ctx.Err(); err != nil {
		l.cancelRequested = true
		return err
	}
	if resolvedID == "" || startedAt.IsZero() || l.scope.RequestedResourceID != "" && l.scope.RequestedResourceID != resolvedID {
		l.cancelRequested = true
		return ErrAdmissionDenied
	}
	l.resolvedID, l.startedAt, l.active = resolvedID, startedAt, true
	return nil
}

// RequestCancel records intent only. The reservation remains held while a
// provider, stream write or native cleanup may still be executing.
func (l *AdmissionLease) RequestCancel() {
	if l == nil || l.owner == nil {
		return
	}
	l.owner.cancel(l)
}

func (a *ExclusiveAdmission) cancel(l *AdmissionLease) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.current == l && !l.released {
		l.cancelRequested = true
	}
}

// Release must run after synchronous provider cleanup and its COM scope have
// returned. It is idempotent and cannot release another reservation, including
// a later reservation for the same endpoint.
func (l *AdmissionLease) Release() {
	if l == nil || l.owner == nil {
		return
	}
	l.owner.release(l)
}

func (a *ExclusiveAdmission) release(l *AdmissionLease) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.current == l && !l.released {
		l.released = true
		a.current = nil
	}
}
