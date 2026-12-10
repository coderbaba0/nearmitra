package resource_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

// These are executable contract fixtures, not a timing service or volume API.
// All clock ticks and measurements below are synthetic; no tolerance is a
// promise about a real camera, speaker, network or provider.
type groupTimingWindowFixture struct {
	referenceClock string
	start, end     time.Duration // Ticks of the named reference monotonic clock.
}

type groupTimingObservationFixture struct {
	window groupTimingWindowFixture
	// Offset is member-clock minus reference-clock. Drift is the signed rate
	// difference in parts per million. Jitter is a nonnegative uncertainty;
	// phase is the signed capture/playback phase difference in the same window.
	// A nil measurement means unknown, including phase: it never means zero.
	offset, jitter, phase *time.Duration
	driftPPM              *float64
}

type groupTimingLimitsFixture struct {
	offset, jitter, phase time.Duration
	driftPPM              float64
}

func durationFixture(value time.Duration) *time.Duration { return &value }
func driftFixture(value float64) *float64                { return &value }

func knownGroupTimingFixture(window groupTimingWindowFixture) groupTimingObservationFixture {
	return groupTimingObservationFixture{
		window: window, offset: durationFixture(0), jitter: durationFixture(0),
		phase: durationFixture(0), driftPPM: driftFixture(0),
	}
}

func groupTimingCheckFixture(window groupTimingWindowFixture, observed groupTimingObservationFixture, limits groupTimingLimitsFixture) string {
	if window.referenceClock == "" || window.start < 0 || window.end <= window.start ||
		limits.offset < 0 || limits.jitter < 0 || limits.phase < 0 ||
		math.IsNaN(limits.driftPPM) || math.IsInf(limits.driftPPM, 0) || limits.driftPPM < 0 {
		return "invalid_timing_contract"
	}
	if observed.window != window {
		return "different_clock_or_window"
	}
	if observed.offset == nil || observed.jitter == nil || observed.phase == nil || observed.driftPPM == nil {
		return "timing_unknown"
	}
	if *observed.jitter < 0 || math.IsNaN(*observed.driftPPM) || math.IsInf(*observed.driftPPM, 0) {
		return "invalid_timing_observation"
	}
	// Compare signed durations without negating MinInt64, and retain each
	// measurement separately rather than equating latency, drift and phase.
	if *observed.offset > limits.offset || *observed.offset < -limits.offset ||
		*observed.jitter > limits.jitter || *observed.phase > limits.phase || *observed.phase < -limits.phase ||
		math.Abs(*observed.driftPPM) > limits.driftPPM {
		return "outside_timing_tolerance"
	}
	return "timing_checks_passed"
}

// Required timing is checked before any existing admission/provider start.
// Best effort is a declared degraded result, not an inferred synchronization
// guarantee. Single-member admission itself has no clock dependency.
func runTimedGroupFixture(members []*groupMemberFixture, observed map[string]groupTimingObservationFixture, window groupTimingWindowFixture, limits groupTimingLimitsFixture, requireSync bool) string {
	degraded := false
	for _, member := range members {
		measurement, present := observed[member.ref]
		if !present || groupTimingCheckFixture(window, measurement, limits) != "timing_checks_passed" {
			if requireSync {
				return "required_timing_unsatisfied"
			}
			degraded = true
		}
	}
	if result := runFixtureGroup(members, false); result != "active" {
		return result // Timing never substitutes for a member's own grant.
	}
	if degraded {
		return "degraded_timing"
	}
	return "active_timing_checked"
}

func TestGroupTimingConformanceClockWindowUnitsAndUnknowns(t *testing.T) {
	window := groupTimingWindowFixture{"synthetic-reference-monotonic-1", 100 * time.Millisecond, 1100 * time.Millisecond}
	limits := groupTimingLimitsFixture{5 * time.Millisecond, 3 * time.Millisecond, 4 * time.Millisecond, 10}
	for _, tc := range []struct {
		name, want string
		change     func(*groupTimingObservationFixture)
	}{
		{"known_zero_is_not_unknown", "timing_checks_passed", func(*groupTimingObservationFixture) {}},
		{"signed_offsets_and_ppm_at_limit", "timing_checks_passed", func(o *groupTimingObservationFixture) {
			o.offset, o.jitter, o.phase, o.driftPPM = durationFixture(-5*time.Millisecond), durationFixture(3*time.Millisecond), durationFixture(4*time.Millisecond), driftFixture(-10)
		}},
		{"unknown_offset", "timing_unknown", func(o *groupTimingObservationFixture) { o.offset = nil }},
		{"unknown_drift", "timing_unknown", func(o *groupTimingObservationFixture) { o.driftPPM = nil }},
		{"unknown_jitter", "timing_unknown", func(o *groupTimingObservationFixture) { o.jitter = nil }},
		{"unknown_phase", "timing_unknown", func(o *groupTimingObservationFixture) { o.phase = nil }},
		{"different_reference_clock", "different_clock_or_window", func(o *groupTimingObservationFixture) { o.window.referenceClock = "other-monotonic-clock" }},
		{"stale_measurement_window", "different_clock_or_window", func(o *groupTimingObservationFixture) { o.window.start -= time.Millisecond }},
		{"offset_nanoseconds", "outside_timing_tolerance", func(o *groupTimingObservationFixture) {
			o.offset = durationFixture(5*time.Millisecond + time.Nanosecond)
		}},
		{"drift_ppm", "outside_timing_tolerance", func(o *groupTimingObservationFixture) { o.driftPPM = driftFixture(10.001) }},
		{"jitter_nanoseconds", "outside_timing_tolerance", func(o *groupTimingObservationFixture) {
			o.jitter = durationFixture(3*time.Millisecond + time.Nanosecond)
		}},
		{"phase_nanoseconds", "outside_timing_tolerance", func(o *groupTimingObservationFixture) {
			o.phase = durationFixture(-4*time.Millisecond - time.Nanosecond)
		}},
		{"negative_jitter", "invalid_timing_observation", func(o *groupTimingObservationFixture) { o.jitter = durationFixture(-time.Nanosecond) }},
		{"nonfinite_drift", "invalid_timing_observation", func(o *groupTimingObservationFixture) { o.driftPPM = driftFixture(math.NaN()) }},
		{"infinite_drift", "invalid_timing_observation", func(o *groupTimingObservationFixture) { o.driftPPM = driftFixture(math.Inf(1)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observation := knownGroupTimingFixture(window)
			tc.change(&observation)
			if got := groupTimingCheckFixture(window, observation, limits); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
	for _, bad := range []groupTimingWindowFixture{{"", 0, time.Second}, {"clock", 0, 0}, {"clock", time.Second, 0}, {"clock", -time.Second, 0}} {
		if got := groupTimingCheckFixture(bad, knownGroupTimingFixture(bad), limits); got != "invalid_timing_contract" {
			t.Fatal("invalid reference clock/window was accepted", got)
		}
	}
}

func TestGroupTimingConformanceRequiredVersusBestEffort(t *testing.T) {
	for _, cause := range []string{"missing", "unknown_phase", "different_clock", "stale_window", "excess_jitter"} {
		for _, required := range []bool{true, false} {
			t.Run(cause+map[bool]string{true: "/required", false: "/best_effort"}[required], func(t *testing.T) {
				a, b := groupMember(t, 31, true), groupMember(t, 32, true)
				window := groupTimingWindowFixture{"synthetic-clock", time.Second, 2 * time.Second}
				limits := groupTimingLimitsFixture{time.Millisecond, time.Millisecond, time.Millisecond, 5}
				observation := knownGroupTimingFixture(window)
				switch cause {
				case "unknown_phase":
					observation.phase = nil
				case "different_clock":
					observation.window.referenceClock = "unrelated-clock"
				case "stale_window":
					observation.window.end -= time.Millisecond
				case "excess_jitter":
					observation.jitter = durationFixture(2 * time.Millisecond)
				}
				observations := map[string]groupTimingObservationFixture{a.ref: knownGroupTimingFixture(window), b.ref: observation}
				if cause == "missing" {
					delete(observations, b.ref)
				}
				want := "degraded_timing"
				if required {
					want = "required_timing_unsatisfied"
				}
				if got := runTimedGroupFixture([]*groupMemberFixture{a, b}, observations, window, limits, required); got != want {
					t.Fatal("timing policy was silently changed", got)
				}
				if required && a.starts+b.starts != 0 || !required && (!a.started || !b.started) {
					t.Fatal("required timing started providers or best effort hid successful members")
				}
				fixtureCapacity(t, a, !required)
				fixtureCapacity(t, b, !required)
			})
		}
	}
}

func TestGroupTimingConformancePassDoesNotGrantAuthorityOrGateSingleDevice(t *testing.T) {
	a, b := groupMember(t, 41, true), groupMember(t, 42, true)
	window := groupTimingWindowFixture{"synthetic-clock", 0, time.Second}
	limits := groupTimingLimitsFixture{time.Millisecond, time.Millisecond, time.Millisecond, 5}
	observed := map[string]groupTimingObservationFixture{a.ref: knownGroupTimingFixture(window), b.ref: knownGroupTimingFixture(window)}
	b.decision.Outcome = resource.AdmissionDeny
	if got := runTimedGroupFixture([]*groupMemberFixture{a, b}, observed, window, limits, true); got != "required_rejected" || a.starts+b.starts != 0 {
		t.Fatal("timing checks substituted a required member's authorization", got)
	}
	if got := runFixtureGroup([]*groupMemberFixture{a}, false); got != "active" || !a.started {
		t.Fatal("ordinary single-device admission acquired a synchronization dependency", got)
	}
}

func TestGroupTimingConformanceKnownMeasurementsPassOnlySyntheticChecks(t *testing.T) {
	a, b := groupMember(t, 43, true), groupMember(t, 44, true)
	window := groupTimingWindowFixture{"synthetic-reference-clock", 0, time.Second}
	limits := groupTimingLimitsFixture{time.Millisecond, time.Millisecond, time.Millisecond, 5}
	observed := map[string]groupTimingObservationFixture{a.ref: knownGroupTimingFixture(window), b.ref: knownGroupTimingFixture(window)}
	if got := runTimedGroupFixture([]*groupMemberFixture{a, b}, observed, window, limits, true); got != "active_timing_checked" || !a.started || !b.started {
		t.Fatal("known authorized synthetic observations did not pass the explicit timing checks", got)
	}
	fixtureCapacity(t, a, true)
	fixtureCapacity(t, b, true)
}

type groupVolumeFixture struct {
	member  *groupMemberFixture
	owner   *resource.ExclusiveAdmission
	value   float64 // Normalized member volume, 0 (muted) through 1 (full).
	writes  int
	revoked bool
}

func (v *groupVolumeFixture) set(value float64, decision resource.AdmissionDecision) error {
	scope := v.member.scope
	scope.OperationID, scope.Action = "fixture.audio.volume", "control"
	if v.revoked {
		decision.Outcome = resource.AdmissionDeny
	}
	lease, err := v.owner.Acquire(context.Background(), scope, decision)
	if err != nil {
		return err
	}
	defer lease.Release()
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
		return errors.New("invalid normalized volume")
	}
	v.value, v.writes = value, v.writes+1
	return nil
}

func volumeDecisionFixture(member *groupMemberFixture) resource.AdmissionDecision {
	scope := member.scope
	scope.OperationID, scope.Action = "fixture.audio.volume", "control"
	return resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scope}
}

func TestGroupControlConformanceStreamPermissionDoesNotGrantVolume(t *testing.T) {
	a, b := groupMember(t, 51, true), groupMember(t, 52, true)
	if got := runFixtureGroup([]*groupMemberFixture{a, b}, false); got != "active" {
		t.Fatal(got)
	}
	volume := groupVolumeFixture{member: a, owner: resource.NewExclusiveAdmission(), value: 0.5}
	for _, decision := range []resource.AdmissionDecision{a.decision, volumeDecisionFixture(b), {Outcome: resource.AdmissionApprovalRequired, Scope: volumeDecisionFixture(a).Scope}} {
		if err := volume.set(0.9, decision); err == nil || volume.value != 0.5 || volume.writes != 0 {
			t.Fatal("stream, sibling or undecided grant authorized member volume", err)
		}
	}
	for _, value := range []float64{-0.01, 1.01, math.NaN(), math.Inf(1)} {
		if err := volume.set(value, volumeDecisionFixture(a)); err == nil || volume.value != 0.5 || volume.writes != 0 {
			t.Fatal("invalid normalized volume reached the control provider", err)
		}
	}
	for _, value := range []float64{0, 1, 0.25} {
		if err := volume.set(value, volumeDecisionFixture(a)); err != nil || volume.value != value {
			t.Fatal("independent exact control grant was rejected", err)
		}
	}
	if !a.started || !b.started || a.stops+b.stops != 0 {
		t.Fatal("volume controls changed stream admission")
	}
}

func TestGroupControlConformanceIndependentVolumeAndMemberRevocation(t *testing.T) {
	a, b := groupMember(t, 61, true), groupMember(t, 62, true)
	if got := runFixtureGroup([]*groupMemberFixture{a, b}, false); got != "active" {
		t.Fatal(got)
	}
	av := groupVolumeFixture{member: a, owner: resource.NewExclusiveAdmission(), value: 0.5}
	bv := groupVolumeFixture{member: b, owner: resource.NewExclusiveAdmission(), value: 0.75}
	if err := av.set(0.1, volumeDecisionFixture(a)); err != nil || bv.value != 0.75 || bv.writes != 0 {
		t.Fatal("member A volume changed member B", err)
	}
	av.revoked = true
	if err := av.set(0.9, volumeDecisionFixture(a)); !errors.Is(err, resource.ErrAdmissionDenied) || av.value != 0.1 || !a.started || !b.started {
		t.Fatal("control revocation changed capture or accepted a new control", err)
	}
	if err := bv.set(0.25, volumeDecisionFixture(b)); err != nil || bv.value != 0.25 {
		t.Fatal("member A control revocation reached member B", err)
	}
	a.holdCleanup, a.decision.Outcome = true, resource.AdmissionDeny
	a.stop()
	a.stop()
	if a.stops != 1 || b.stops != 0 || !b.started || bv.value != 0.25 {
		t.Fatal("member A stream revocation changed member B or duplicated Stop")
	}
	fixtureCapacity(t, a, true)
	fixtureCapacity(t, b, true)
	a.acknowledgeCleanup()
	fixtureCapacity(t, a, false)
	fixtureCapacity(t, b, true)
}
