package resource

import (
	"math"
	"time"
)

// PhoneBatteryReply contains only the existing transport outcome and allowed
// battery fields. ReportedStatus is a legacy peer report, not a durable grant;
// its presence is separate from its value, including an empty reported status.
// Raw errors, sensor maps and location never enter this transition.
type PhoneBatteryReply struct {
	Failed         bool
	TimedOut       bool
	ReportedStatus *string
	BatteryPresent bool
	Level          *float64
	Charging       bool
}

// BatteryCheckChange is applied by the existing sole Workspace owner. Failure
// intentionally retains its previous LastSuccess pointer and live timestamps.
// Publication uses CloneWorkspace separately; this is not a snapshot boundary.
type BatteryCheckChange struct {
	Battery          PhoneBatteryResource
	ClearInvalidated bool
}

// BatteryReplyMatchesSelection preserves the existing route/session association
// check only. Claimed identity and authorization are not established here;
// epoch/cancellation/selection admission remain with the Workspace owner.
func BatteryReplyMatchesSelection(selected *WorkspacePeer, checked WorkspacePeer) bool {
	return selected != nil && selected.Reachable && checked.Reachable && selected.RouteIP == checked.RouteIP && selected.DiscoverySession == checked.DiscoverySession
}

func ApplyWorkspaceBatteryOutcome(previous PhoneBatteryResource, selected *WorkspacePeer, checked WorkspacePeer, reply PhoneBatteryReply, deadlineExceeded bool, at time.Time) BatteryCheckChange {
	change := BatteryCheckChange{Battery: previous}
	attempt := &change.Battery.LatestAttempt
	attempt.CompletedAt = &at
	attempt.Status = "failed"
	attempt.Permission = "unknown"
	attempt.Reason = "Phone sensor request failed; open/update the companion and retry."
	if deadlineExceeded {
		attempt.Status = "timeout"
		attempt.Reason = "Phone approval/read timed out."
		return change
	}
	if !BatteryReplyMatchesSelection(selected, checked) {
		attempt.Status = "disconnected"
		attempt.Reason = "The checked peer or route disconnected/changed before the response could be associated."
		return change
	}
	if reply.Failed {
		switch {
		case reply.TimedOut:
			attempt.Status = "timeout"
			attempt.Reason = "Phone approval/read timed out."
		case reply.ReportedStatus != nil:
			attempt.Status = *reply.ReportedStatus
			if *reply.ReportedStatus == "denied" {
				attempt.Permission = "denied"
				attempt.Reason = "The phone reported that its owner declined sensor sharing."
			} else if *reply.ReportedStatus == "cancelled" {
				attempt.Reason = "The phone reported cancellation of sensor sharing."
			} else if *reply.ReportedStatus == "busy" {
				attempt.Reason = "A sensor request is already pending for this phone."
			}
		}
		return change
	}
	if !reply.BatteryPresent {
		return change
	}
	if reply.Level == nil || math.IsNaN(*reply.Level) || math.IsInf(*reply.Level, 0) || *reply.Level < 0 || *reply.Level > 100 || math.Trunc(*reply.Level) != *reply.Level {
		attempt.Reason = "The phone returned no valid battery percentage."
		return change
	}
	change.Battery.LastSuccess = &BatteryReading{Percent: int(*reply.Level), Charging: reply.Charging, ObservedAt: at, TargetIP: checked.RouteIP}
	change.Battery.Support = "observed_supported"
	change.Battery.Readiness = "available_at_observation"
	change.ClearInvalidated = true
	attempt.Status = "success"
	attempt.Permission = "shared_response"
	attempt.Reason = "The phone returned a sensor snapshot; this is not a durable access grant."
	return change
}
