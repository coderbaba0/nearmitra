package resource_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

// Executable contract fixtures, NOT a production group service. The test driver
// explicitly performs reservation/rollback/Stop over real admission owners. A
// future group consumer must pass equivalent cases before exposing that feature.
type groupMemberFixture struct {
	ref, name, route string
	required         bool
	owner            *resource.ExclusiveAdmission
	scope            resource.AdmissionScope
	decision         resource.AdmissionDecision
	lease            *resource.AdmissionLease
	ctx              context.Context
	cancel           context.CancelFunc
	startError       bool
	holdCleanup      bool
	resolved         string
	started          bool
	stopRequested    bool
	starts, stops    int
	err              error
}

func groupMember(t *testing.T, id byte, required bool) *groupMemberFixture {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	m := &groupMemberFixture{
		ref: fmt.Sprintf("synthetic-host-%d/endpoint", id), name: "Same display name", route: "192.0.2.80",
		required: required, owner: resource.NewExclusiveAdmission(), ctx: ctx, cancel: cancel,
	}
	m.scope = resource.AdmissionScope{
		Principal: resource.PrincipalRef{Namespace: "synthetic-approved-provider", Key: [32]byte{id}},
		RequestID: fmt.Sprintf("fixture-round-1-member-%d", id), OperationID: "fixture.audio.capture",
		Action: "stream", RequestedResourceID: m.ref,
	}
	m.decision = resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: m.scope}
	t.Cleanup(func() { m.holdCleanup = false; m.stop(); m.acknowledgeCleanup(); cancel() })
	return m
}

func (m *groupMemberFixture) stop() {
	if m.lease == nil {
		return
	}
	if !m.started {
		m.lease.Release()
		return
	}
	if !m.stopRequested {
		m.stopRequested = true
		m.stops++
		m.cancel()
		m.lease.RequestCancel()
	}
	if !m.holdCleanup {
		m.acknowledgeCleanup()
	}
}

func (m *groupMemberFixture) acknowledgeCleanup() {
	if m.lease != nil && m.stopRequested {
		m.started = false
		m.lease.Release()
	}
}

func fixtureRollback(members []*groupMemberFixture) string {
	outcome := "rolled_back"
	for _, m := range members {
		m.stop()
		if m.started {
			outcome = "cleanup_pending"
		}
	}
	return outcome
}

// No provider starts until all reservations have been considered. The driver
// makes the requested all-required or best-effort policy explicit; names/routes
// never substitute an unavailable member or provide a grant.
func runFixtureGroup(members []*groupMemberFixture, bestEffort bool) string {
	seen := map[string]bool{}
	for _, m := range members {
		if m.ref == "" || seen[m.ref] || m.scope.RequestedResourceID != m.ref {
			return "invalid_selection"
		}
		seen[m.ref] = true
	}
	missingRequired, degraded := false, false
	for _, m := range members {
		m.lease, m.err = m.owner.Acquire(m.ctx, m.scope, m.decision)
		if m.err != nil {
			degraded = true
			missingRequired = missingRequired || m.required
		}
	}
	if missingRequired && !bestEffort {
		fixtureRollback(members)
		return "required_rejected"
	}
	for _, m := range members {
		if m.lease == nil {
			continue
		}
		m.starts++
		if m.startError {
			m.err = errors.New("synthetic startup failed")
			m.lease.Release() // Startup produced no handle to close.
		} else {
			m.started = true
			resolved := m.resolved
			if resolved == "" {
				resolved = m.ref
			}
			m.err = m.lease.Activate(resolved, time.Unix(1234, 0))
			if m.err != nil {
				m.stop()
			}
		}
		if m.err != nil {
			degraded = true
			missingRequired = missingRequired || m.required
			if m.required && !bestEffort {
				return fixtureRollback(members)
			}
		}
	}
	if missingRequired {
		return "required_unsatisfied"
	}
	if degraded {
		return "degraded"
	}
	return "active"
}

func fixtureCapacity(t *testing.T, m *groupMemberFixture, busy bool) {
	t.Helper()
	scope := m.scope
	scope.RequestID += "-capacity-probe"
	l, err := m.owner.Acquire(context.Background(), scope, resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scope})
	if busy {
		if l != nil || !errors.Is(err, resource.ErrAdmissionBusy) {
			t.Fatal("unfinished member lost its reserved capacity", err)
		}
		return
	}
	if err != nil || l == nil {
		t.Fatal("completed member retained capacity", err)
	}
	l.Release()
}

func TestGroupConformanceRequiredAuthorityBeforeProviderStartup(t *testing.T) {
	for _, cause := range []string{"deny", "approval_required", "other_principal", "other_operation"} {
		t.Run(cause, func(t *testing.T) {
			a, b := groupMember(t, 1, true), groupMember(t, 2, true)
			switch cause {
			case "deny":
				b.decision.Outcome = resource.AdmissionDeny
			case "approval_required":
				b.decision.Outcome = resource.AdmissionApprovalRequired
			case "other_principal":
				b.decision.Scope.Principal = a.scope.Principal
			case "other_operation":
				b.decision.Scope.OperationID = "fixture.other.operation"
			}
			if runFixtureGroup([]*groupMemberFixture{a, b}, false) != "required_rejected" || a.starts+b.starts != 0 || b.err == nil {
				t.Fatal("a required member's authority was replaced or a provider started before admission")
			}
			fixtureCapacity(t, a, false)
			fixtureCapacity(t, b, false)
		})
	}
}

func TestGroupConformanceRequiredFailureRollbackRetainsPendingCleanup(t *testing.T) {
	for _, pending := range []bool{false, true} {
		t.Run(fmt.Sprint("cleanup_pending=", pending), func(t *testing.T) {
			a, b, c := groupMember(t, 1, true), groupMember(t, 2, true), groupMember(t, 3, true)
			a.holdCleanup, b.startError = pending, true
			want := "rolled_back"
			if pending {
				want = "cleanup_pending"
			}
			if got := runFixtureGroup([]*groupMemberFixture{a, b, c}, false); got != want || a.stops != 1 || b.starts != 1 || c.starts != 0 {
				t.Fatal("required failure did not follow the explicit rollback contract", got)
			}
			fixtureCapacity(t, a, pending)
			fixtureCapacity(t, b, false)
			fixtureCapacity(t, c, false)
			a.acknowledgeCleanup()
			fixtureCapacity(t, a, false)
		})
	}
}

func TestGroupConformanceOptionalAndBestEffortResultsAreExplicit(t *testing.T) {
	for _, tc := range []struct {
		name, want           string
		required, bestEffort bool
	}{
		{"optional_failure", "degraded", false, false},
		{"best_effort_required_failure", "required_unsatisfied", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := groupMember(t, 1, true), groupMember(t, 2, tc.required)
			b.startError = true
			if got := runFixtureGroup([]*groupMemberFixture{a, b}, tc.bestEffort); got != tc.want || !a.started || b.started || b.err == nil || a.stops != 0 {
				t.Fatal("partial result hid an unsatisfied member or stopped a successful one", got)
			}
			fixtureCapacity(t, a, true)
			fixtureCapacity(t, b, false)
		})
	}
}

func TestGroupConformanceStopIsIdempotentAndRevokeIsMemberScoped(t *testing.T) {
	a, b := groupMember(t, 1, true), groupMember(t, 2, true)
	if runFixtureGroup([]*groupMemberFixture{a, b}, false) != "active" {
		t.Fatal("independent authorized members did not start")
	}
	a.holdCleanup, a.decision.Outcome = true, resource.AdmissionDeny
	a.stop() // Explicit fixture revocation requests cleanup for this member only.
	a.stop()
	if a.stops != 1 || b.stops != 0 || !b.started {
		t.Fatal("one member's revoke affected another or duplicated native Stop")
	}
	if l, err := a.owner.Acquire(context.Background(), a.scope, a.decision); l != nil || !errors.Is(err, resource.ErrAdmissionDenied) {
		t.Fatal("revoked member obtained a fresh reservation")
	}
	fixtureCapacity(t, a, true)
	fixtureCapacity(t, b, true)
	b.stop()
	b.stop()
	if b.stops != 1 {
		t.Fatal("repeated group Stop duplicated member cleanup")
	}
	a.acknowledgeCleanup()
	fixtureCapacity(t, a, false)
	fixtureCapacity(t, b, false)
}

func TestGroupConformanceNoNameRouteOrResolvedResourceSubstitution(t *testing.T) {
	a, b := groupMember(t, 1, true), groupMember(t, 2, true)
	if a.name != b.name || a.route != b.route {
		t.Fatal("fixture must use ambiguous display/route metadata")
	}
	b.decision.Scope.Principal = a.scope.Principal
	if runFixtureGroup([]*groupMemberFixture{a, b}, true) != "required_unsatisfied" || b.starts != 0 || !a.started {
		t.Fatal("same name or address substituted another member's grant")
	}
	c := groupMember(t, 3, true)
	c.resolved = a.ref
	if got := runFixtureGroup([]*groupMemberFixture{c}, false); got != "rolled_back" || !errors.Is(c.err, resource.ErrAdmissionDenied) || c.stops != 1 {
		t.Fatal("provider fallback satisfied an explicit selection", got)
	}
	fixtureCapacity(t, c, false)
}

func TestGroupConformanceDuplicateSelectionAndSharedActualOwner(t *testing.T) {
	for _, cause := range []string{"duplicate_ref", "empty_ref", "same_actual_host_capacity"} {
		t.Run(cause, func(t *testing.T) {
			a, b := groupMember(t, 1, true), groupMember(t, 2, true)
			want := "invalid_selection"
			switch cause {
			case "duplicate_ref":
				b.ref, b.scope.RequestedResourceID = a.ref, a.ref
			case "empty_ref":
				b.ref, b.scope.RequestedResourceID = "", ""
			case "same_actual_host_capacity":
				b.owner, want = a.owner, "required_rejected"
			}
			if got := runFixtureGroup([]*groupMemberFixture{a, b}, false); got != want || a.starts+b.starts != 0 {
				t.Fatal("invalid group started a provider or endpoint aliases bypassed host capacity", got)
			}
			fixtureCapacity(t, a, false)
		})
	}
}

func TestGroupConformanceOldRoundCannotReleaseNewMemberSessions(t *testing.T) {
	a, b := groupMember(t, 1, true), groupMember(t, 2, true)
	if runFixtureGroup([]*groupMemberFixture{a, b}, false) != "active" {
		t.Fatal("first round failed")
	}
	oldA, oldB := a.lease, b.lease
	fixtureRollback([]*groupMemberFixture{a, b})
	x, y := groupMember(t, 1, true), groupMember(t, 2, true)
	x.owner, y.owner = a.owner, b.owner
	x.scope.RequestID, y.scope.RequestID = "round-2-a", "round-2-b"
	x.decision.Scope, y.decision.Scope = x.scope, y.scope
	if runFixtureGroup([]*groupMemberFixture{x, y}, false) != "active" || x.lease.ID() == oldA.ID() || y.lease.ID() == oldB.ID() {
		t.Fatal("second round did not get independent session identities")
	}
	oldA.RequestCancel()
	oldB.RequestCancel()
	oldA.Release()
	oldB.Release()
	fixtureCapacity(t, x, true)
	fixtureCapacity(t, y, true)
	if x.stops+y.stops != 0 {
		t.Fatal("old cleanup reached new providers")
	}
}
