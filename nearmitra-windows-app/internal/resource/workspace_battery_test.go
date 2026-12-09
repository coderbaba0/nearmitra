package resource

import (
	"math"
	"testing"
	"time"
)

func batteryOutcomeFixture() (PhoneBatteryResource, WorkspacePeer, time.Time) {
	at := time.Now()
	before := at.Add(-time.Minute)
	peer := WorkspacePeer{IdentityID: "claimed-a", RouteIP: "192.0.2.4", DiscoverySession: 2, Reachable: true}
	return PhoneBatteryResource{OperationID: PhoneBatterySnapshotID, Owner: "phone", Consumer: "windows", Support: "observed_supported", Readiness: "unknown", Stale: true, LastSuccess: &BatteryReading{Percent: 73, ObservedAt: before, TargetIP: peer.RouteIP}, LatestAttempt: BatteryAttempt{Status: "pending", Permission: "unknown", StartedAt: before, CompletedAt: &before, TargetIP: peer.RouteIP}}, peer, at
}

func TestWorkspaceBatteryOutcomeAcceptsZeroAndFullWithoutChangingLiveTime(t *testing.T) {
	for _, level := range []float64{0, 100} {
		previous, peer, at := batteryOutcomeFixture()
		reply := PhoneBatteryReply{BatteryPresent: true, Level: &level, Charging: true}
		change := ApplyWorkspaceBatteryOutcome(previous, &peer, peer, reply, false, at)
		got := change.Battery
		if !change.ClearInvalidated || got.LastSuccess == previous.LastSuccess || got.LastSuccess == nil || got.LastSuccess.Percent != int(level) || !got.LastSuccess.Charging || got.LastSuccess.ObservedAt != at || got.LastSuccess.TargetIP != peer.RouteIP || got.Support != "observed_supported" || got.Readiness != "available_at_observation" || got.LatestAttempt.Status != "success" || got.LatestAttempt.Permission != "shared_response" || got.LatestAttempt.Reason != "The phone returned a sensor snapshot; this is not a durable access grant." {
			t.Fatalf("success/zero semantics changed: %+v", change)
		}
		if got.LatestAttempt.CompletedAt == nil || *got.LatestAttempt.CompletedAt != at || got.LatestAttempt.StartedAt != previous.LatestAttempt.StartedAt || got.LatestAttempt.TargetIP != previous.LatestAttempt.TargetIP || previous.LatestAttempt.Status != "pending" || previous.LastSuccess.Percent != 73 || *previous.LatestAttempt.CompletedAt != previous.LatestAttempt.StartedAt || got.Stale != previous.Stale {
			t.Fatal("transition changed the previous owner state, attempt identity or live timestamp")
		}
		level = 50
		if got.LastSuccess.Percent == 50 {
			t.Fatal("result retained a mutable reply level")
		}
	}
}

func TestWorkspaceBatteryOutcomeFailuresAndPrecedenceKeepPriorSuccess(t *testing.T) {
	generic := "Phone sensor request failed; open/update the companion and retry."
	invalid := "The phone returned no valid battery percentage."
	timeout := "Phone approval/read timed out."
	disconnected := "The checked peer or route disconnected/changed before the response could be associated."
	level := func(value float64) *float64 { return &value }
	status := func(value string) *string { return &value }
	for _, test := range []struct {
		name, wantStatus, wantPermission, wantReason string
		reply                                        PhoneBatteryReply
		deadline, disconnected                       bool
	}{
		{name: "deadline before route and reply", reply: PhoneBatteryReply{Failed: true, TimedOut: true, ReportedStatus: status("denied")}, deadline: true, disconnected: true, wantStatus: "timeout", wantReason: timeout},
		{name: "route before timeout", reply: PhoneBatteryReply{Failed: true, TimedOut: true}, disconnected: true, wantStatus: "disconnected", wantReason: disconnected},
		{name: "timeout before reported denial", reply: PhoneBatteryReply{Failed: true, TimedOut: true, ReportedStatus: status("denied")}, wantStatus: "timeout", wantReason: timeout},
		{name: "reported denial", reply: PhoneBatteryReply{Failed: true, ReportedStatus: status("denied")}, wantStatus: "denied", wantPermission: "denied", wantReason: "The phone reported that its owner declined sensor sharing."},
		{name: "reported cancellation", reply: PhoneBatteryReply{Failed: true, ReportedStatus: status("cancelled")}, wantStatus: "cancelled", wantReason: "The phone reported cancellation of sensor sharing."},
		{name: "reported busy", reply: PhoneBatteryReply{Failed: true, ReportedStatus: status("busy")}, wantStatus: "busy", wantReason: "A sensor request is already pending for this phone."},
		{name: "unknown reported kind", reply: PhoneBatteryReply{Failed: true, ReportedStatus: status("unsupported")}, wantStatus: "unsupported", wantReason: generic},
		{name: "empty reported kind", reply: PhoneBatteryReply{Failed: true, ReportedStatus: status("")}, wantStatus: "", wantReason: generic},
		{name: "generic failure", reply: PhoneBatteryReply{Failed: true}, wantStatus: "failed", wantReason: generic},
		{name: "error cannot supply a reading", reply: PhoneBatteryReply{Failed: true, BatteryPresent: true, Level: level(80)}, wantStatus: "failed", wantReason: generic},
		{name: "missing battery", wantStatus: "failed", wantReason: generic},
		{name: "missing level", reply: PhoneBatteryReply{BatteryPresent: true}, wantStatus: "failed", wantReason: invalid},
		{name: "fraction", reply: PhoneBatteryReply{BatteryPresent: true, Level: level(1.5)}, wantStatus: "failed", wantReason: invalid},
		{name: "negative", reply: PhoneBatteryReply{BatteryPresent: true, Level: level(-1)}, wantStatus: "failed", wantReason: invalid},
		{name: "over full", reply: PhoneBatteryReply{BatteryPresent: true, Level: level(101)}, wantStatus: "failed", wantReason: invalid},
		{name: "NaN", reply: PhoneBatteryReply{BatteryPresent: true, Level: level(math.NaN())}, wantStatus: "failed", wantReason: invalid},
		{name: "positive infinity", reply: PhoneBatteryReply{BatteryPresent: true, Level: level(math.Inf(1))}, wantStatus: "failed", wantReason: invalid},
		{name: "negative infinity", reply: PhoneBatteryReply{BatteryPresent: true, Level: level(math.Inf(-1))}, wantStatus: "failed", wantReason: invalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			previous, peer, at := batteryOutcomeFixture()
			selected := peer
			if test.disconnected {
				selected.Reachable = false
			}
			change := ApplyWorkspaceBatteryOutcome(previous, &selected, peer, test.reply, test.deadline, at)
			permission := test.wantPermission
			if permission == "" {
				permission = "unknown"
			}
			got := change.Battery
			if change.ClearInvalidated || got.LastSuccess != previous.LastSuccess || got.LastSuccess.ObservedAt != previous.LastSuccess.ObservedAt || got.Support != previous.Support || got.Readiness != previous.Readiness || got.Stale != previous.Stale || got.LatestAttempt.Status != test.wantStatus || got.LatestAttempt.Permission != permission || got.LatestAttempt.Reason != test.wantReason || got.LatestAttempt.CompletedAt == nil || *got.LatestAttempt.CompletedAt != at || got.LatestAttempt.StartedAt != previous.LatestAttempt.StartedAt || got.LatestAttempt.TargetIP != previous.LatestAttempt.TargetIP {
				t.Fatalf("failure replaced history or changed outcome: %+v", change)
			}
			if previous.LatestAttempt.Status != "pending" || *previous.LatestAttempt.CompletedAt != previous.LatestAttempt.StartedAt {
				t.Fatal("transition mutated previous attempt")
			}
		})
	}
}

func TestBatteryReplyAssociationIsOnlyExistingRouteAndSessionCheck(t *testing.T) {
	_, peer, _ := batteryOutcomeFixture()
	for _, test := range []struct {
		name string
		edit func(*WorkspacePeer)
		want bool
	}{
		{name: "same route and session", want: true},
		{name: "unreachable selection", edit: func(p *WorkspacePeer) { p.Reachable = false }},
		{name: "different route", edit: func(p *WorkspacePeer) { p.RouteIP = "192.0.2.5" }},
		{name: "different session", edit: func(p *WorkspacePeer) { p.DiscoverySession++ }},
		{name: "claimed identity not new authorization", edit: func(p *WorkspacePeer) { p.IdentityID = "other-unverified-claim" }, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			selected := peer
			if test.edit != nil {
				test.edit(&selected)
			}
			if BatteryReplyMatchesSelection(&selected, peer) != test.want {
				t.Fatal("route/session association rule changed")
			}
		})
	}
	if BatteryReplyMatchesSelection(nil, peer) {
		t.Fatal("missing selection associated a reply")
	}
	checked := peer
	checked.Reachable = false
	if BatteryReplyMatchesSelection(&peer, checked) {
		t.Fatal("checked offline peer associated a reply")
	}
}
