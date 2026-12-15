package resource

import (
	"context"
	"reflect"
	"testing"
	"time"
)

// The UI keeps raw sensor-map/error decoding cases. These are the associated
// owner effects from that table, expressed through the allowed typed facts.
func TestWorkspaceBatteryApplicationPreservesOwnerInvariants(t *testing.T) {
	zero, full, fraction := float64(0), float64(100), 12.5
	denied, cancelled, busy, future, empty := "denied", "cancelled", "busy", "future_status", ""
	for _, tc := range []struct {
		name                       string
		facts                      PhoneBatteryReply
		status, permission, reason string
		success                    bool
		percent                    int
		charging                   bool
	}{
		{name: "zero success", facts: PhoneBatteryReply{BatteryPresent: true, Level: &zero}, status: "success", permission: "shared_response", reason: "The phone returned a sensor snapshot; this is not a durable access grant.", success: true},
		{name: "full success", facts: PhoneBatteryReply{BatteryPresent: true, Level: &full, Charging: true}, status: "success", permission: "shared_response", reason: "The phone returned a sensor snapshot; this is not a durable access grant.", success: true, percent: 100, charging: true},
		{name: "denied", facts: PhoneBatteryReply{Failed: true, ReportedStatus: &denied}, status: "denied", permission: "denied", reason: "The phone reported that its owner declined sensor sharing."},
		{name: "cancelled", facts: PhoneBatteryReply{Failed: true, ReportedStatus: &cancelled}, status: "cancelled", reason: "The phone reported cancellation of sensor sharing."},
		{name: "busy", facts: PhoneBatteryReply{Failed: true, ReportedStatus: &busy}, status: "busy", reason: "A sensor request is already pending for this phone."},
		{name: "unknown report", facts: PhoneBatteryReply{Failed: true, ReportedStatus: &future}, status: "future_status", reason: workspaceBatteryFailedReason},
		{name: "empty report", facts: PhoneBatteryReply{Failed: true, ReportedStatus: &empty}, reason: workspaceBatteryFailedReason},
		{name: "provider timeout", facts: PhoneBatteryReply{Failed: true, TimedOut: true}, status: "timeout", reason: workspaceBatteryTimeoutReason},
		{name: "generic provider failure", facts: PhoneBatteryReply{Failed: true}, status: "failed", reason: workspaceBatteryFailedReason},
		{name: "missing battery", status: "failed", reason: workspaceBatteryFailedReason},
		{name: "missing level", facts: PhoneBatteryReply{BatteryPresent: true}, status: "failed", reason: "The phone returned no valid battery percentage."},
		{name: "invalid level", facts: PhoneBatteryReply{BatteryPresent: true, Level: &fraction}, status: "failed", reason: "The phone returned no valid battery percentage."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, peer := workspaceBatteryState()
			prior, workflow, selected := w.battery.LastSuccess, w.workflow, w.selected
			priorValue, started, target := *prior, w.battery.LatestAttempt.StartedAt, w.battery.LatestAttempt.TargetIP
			w.ollama = LocalOllamaObservation{Model: "saved-model", Status: "unknown"}
			ollama := w.ollama
			before := time.Now()
			w.applyBatteryLocked(context.Background(), peer, workspaceOwnerCompletion(tc.facts))
			after := time.Now()
			permission := tc.permission
			if permission == "" {
				permission = "unknown"
			}
			attempt := w.battery.LatestAttempt
			if attempt.Status != tc.status || attempt.Permission != permission || attempt.Reason != tc.reason || !attempt.StartedAt.Equal(started) || attempt.TargetIP != target || attempt.CompletedAt == nil || attempt.CompletedAt.Before(before) || attempt.CompletedAt.After(after) {
				t.Fatalf("owner outcome/timing changed: %+v", attempt)
			}
			if tc.success {
				reading := w.battery.LastSuccess
				if reading == nil || reading == prior || reading.Percent != tc.percent || reading.Charging != tc.charging || !reading.ObservedAt.Equal(*attempt.CompletedAt) || reading.TargetIP != peer.RouteIP || w.invalidated || w.battery.Support != "observed_supported" || w.battery.Readiness != "available_at_observation" {
					t.Fatal("valid typed reply failed to replace the saved reading and clear invalidation")
				}
			} else if w.battery.LastSuccess != prior || !reflect.DeepEqual(*prior, priorValue) || !w.invalidated || w.battery.Support != "observed_supported" || w.battery.Readiness != "available_at_observation" {
				t.Fatal("failed typed reply changed prior history, support, readiness or invalidation")
			}
			if w.selected != selected || w.workflow != workflow || w.epoch != 41 || w.checkID != 9 || !w.busy || w.battery.Stale || w.ollama != ollama {
				t.Fatal("battery application changed unrelated owner state or stored stale flag")
			}
			view := w.viewLocked().Battery
			if view.Stale == tc.success || !tc.success && view.Readiness != "unknown" {
				t.Fatal("saved view did not distinguish accepted success from stale retained history")
			}
		})
	}
}
