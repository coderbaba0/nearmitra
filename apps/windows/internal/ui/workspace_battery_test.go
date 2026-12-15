package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/providers/capabilities"
	"nearmitra-windows-app/transports/lan/transfer"
)

const (
	workspaceBatteryFailedReason       = "Phone sensor request failed; open/update the companion and retry."
	workspaceBatteryTimeoutReason      = "Phone approval/read timed out."
	workspaceBatteryDisconnectedReason = "The checked peer or route disconnected/changed before the response could be associated."
	workspaceBatteryInvalidReason      = "The phone returned no valid battery percentage."
	workspaceBatterySuccessReason      = "The phone returned a sensor snapshot; this is not a durable access grant."
)

type workspaceBatteryCountedError struct {
	timeout bool
	calls   *int
}

func (e *workspaceBatteryCountedError) Error() string   { return "PRIVATE_NETWORK_RESPONSE" }
func (e *workspaceBatteryCountedError) Timeout() bool   { *e.calls++; return e.timeout }
func (e *workspaceBatteryCountedError) Temporary() bool { return false }

func workspaceBatteryData(level any, charging any) map[string]interface{} {
	return map[string]interface{}{
		"battery": map[string]interface{}{"level": level, "charging": charging, "private": "PRIVATE_BATTERY_FIELD"},
		"gps":     map[string]interface{}{"lat": "PRIVATE_GPS_FIELD", "lng": 22.22},
		"private": "PRIVATE_TOP_LEVEL_FIELD",
	}
}

// These values exercise the actual transport codec and shared transition. The
// authoritative Workspace's private lifecycle assertions live with its owner.
func workspaceBatteryTransitionFixture() (capabilities.PhoneBatteryResource, capabilities.WorkspacePeer) {
	at := time.Now().Add(-time.Second)
	peer := capabilities.WorkspacePeer{DiscoveryID: "phone-a", IdentityID: "claimed-a", IdentityScope: "app_identity_unverified", DiscoverySession: 10, Name: "Phone A", RouteIP: "192.0.2.4", Reachable: true}
	battery := capabilities.PhoneBatteryResource{OperationID: capabilities.PhoneBatterySnapshotID, Owner: "phone", Consumer: "windows", Support: "observed_supported", Readiness: "available_at_observation", LastSuccess: &capabilities.BatteryReading{Percent: 73, Charging: true, ObservedAt: at, TargetIP: peer.RouteIP}, LatestAttempt: capabilities.BatteryAttempt{Status: "pending", Permission: "unknown", Reason: "Waiting for approval.", StartedAt: at, TargetIP: peer.RouteIP}}
	return battery, peer
}

func TestWorkspaceBatteryOriginalReplyClassification(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		data                       map[string]interface{}
		failure                    func(*int) error
		contextState               string
		selected                   func(**capabilities.WorkspacePeer)
		request                    func(*capabilities.WorkspacePeer)
		status, permission, reason string
		success                    bool
		percent                    int
		charging                   bool
		timeoutCalls               int
	}{
		{name: "zero is valid", data: workspaceBatteryData(float64(0), false), success: true},
		{name: "100 is valid", data: workspaceBatteryData(float64(100), true), success: true, percent: 100, charging: true},
		{name: "missing charging defaults false", data: map[string]interface{}{"battery": map[string]interface{}{"level": float64(12)}}, success: true, percent: 12},
		{name: "wrong charging defaults false", data: workspaceBatteryData(float64(12), "true"), success: true, percent: 12},
		{name: "fraction rejected", data: workspaceBatteryData(12.5, false), reason: workspaceBatteryInvalidReason},
		{name: "negative rejected", data: workspaceBatteryData(float64(-1), false), reason: workspaceBatteryInvalidReason},
		{name: "above 100 rejected", data: workspaceBatteryData(float64(101), false), reason: workspaceBatteryInvalidReason},
		{name: "NaN rejected", data: workspaceBatteryData(math.NaN(), false), reason: workspaceBatteryInvalidReason},
		{name: "positive infinity rejected", data: workspaceBatteryData(math.Inf(1), false), reason: workspaceBatteryInvalidReason},
		{name: "negative infinity rejected", data: workspaceBatteryData(math.Inf(-1), false), reason: workspaceBatteryInvalidReason},
		{name: "integer type rejected", data: workspaceBatteryData(12, false), reason: workspaceBatteryInvalidReason},
		{name: "string rejected", data: workspaceBatteryData("12", false), reason: workspaceBatteryInvalidReason},
		{name: "JSON number type rejected", data: workspaceBatteryData(json.Number("12"), false), reason: workspaceBatteryInvalidReason},
		{name: "nil level rejected", data: workspaceBatteryData(nil, false), reason: workspaceBatteryInvalidReason},
		{name: "missing level rejected", data: map[string]interface{}{"battery": map[string]interface{}{}}, reason: workspaceBatteryInvalidReason},
		{name: "nil response", data: nil},
		{name: "missing battery map", data: map[string]interface{}{"private": "PRIVATE_TOP_LEVEL_FIELD"}},
		{name: "nil battery map", data: map[string]interface{}{"battery": nil}},
		{name: "wrong battery object", data: map[string]interface{}{"battery": []float64{12}}},
		{name: "wrong battery map type", data: map[string]interface{}{"battery": map[string]float64{"level": 12}}},
		{name: "generic error", failure: func(*int) error { return errors.New("PRIVATE_ERROR_BODY") }},
		{name: "wrapped deadline beats telemetry", failure: func(*int) error {
			return errors.Join(&transfer.TelemetryError{Kind: "denied"}, fmt.Errorf("PRIVATE_ERROR_BODY: %w", context.DeadlineExceeded))
		}, status: "timeout", reason: workspaceBatteryTimeoutReason},
		{name: "network timeout beats telemetry", failure: func(calls *int) error {
			return errors.Join(&transfer.TelemetryError{Kind: "denied"}, fmt.Errorf("wrapped: %w", &workspaceBatteryCountedError{timeout: true, calls: calls}))
		}, status: "timeout", reason: workspaceBatteryTimeoutReason, timeoutCalls: 1},
		{name: "non-timeout network error", failure: func(calls *int) error { return &workspaceBatteryCountedError{calls: calls} }, timeoutCalls: 1},
		{name: "non-timeout network then denied", failure: func(calls *int) error {
			return errors.Join(&workspaceBatteryCountedError{calls: calls}, &transfer.TelemetryError{Kind: "denied"})
		}, status: "denied", permission: "denied", reason: "The phone reported that its owner declined sensor sharing.", timeoutCalls: 1},
		{name: "telemetry denied", failure: func(*int) error {
			return fmt.Errorf("PRIVATE_ERROR_BODY: %w", &transfer.TelemetryError{Kind: "denied"})
		}, status: "denied", permission: "denied", reason: "The phone reported that its owner declined sensor sharing."},
		{name: "telemetry cancelled", failure: func(*int) error { return &transfer.TelemetryError{Kind: "cancelled"} }, status: "cancelled", reason: "The phone reported cancellation of sensor sharing."},
		{name: "telemetry busy", failure: func(*int) error { return &transfer.TelemetryError{Kind: "busy"} }, status: "busy", reason: "A sensor request is already pending for this phone."},
		{name: "unknown telemetry kind preserved", failure: func(*int) error { return &transfer.TelemetryError{Kind: "future_status"} }, status: "future_status"},
		{name: "empty telemetry kind preserved", failure: func(*int) error { return &transfer.TelemetryError{} }, status: "empty_kind"},
		{name: "context cancelled error remains generic", contextState: "cancelled", failure: func(*int) error { return context.Canceled }},
		// The caller discards cancelled work. This helper's original policy only
		// special-cases the deadline, so cancellation alone does not reject data.
		{name: "cancelled context does not reinterpret valid reply", contextState: "cancelled", data: workspaceBatteryData(float64(12), false), success: true, percent: 12},
		{name: "deadline before disconnected and network classification", contextState: "deadline", selected: func(p **capabilities.WorkspacePeer) { *p = nil }, failure: func(calls *int) error { return &workspaceBatteryCountedError{timeout: true, calls: calls} }, status: "timeout", reason: workspaceBatteryTimeoutReason},
		{name: "deadline before valid data", contextState: "deadline", data: workspaceBatteryData(float64(12), false), status: "timeout", reason: workspaceBatteryTimeoutReason},
		{name: "no selected peer before network classification", selected: func(p **capabilities.WorkspacePeer) { *p = nil }, failure: func(calls *int) error { return &workspaceBatteryCountedError{timeout: true, calls: calls} }, status: "disconnected", reason: workspaceBatteryDisconnectedReason},
		{name: "selected unreachable before telemetry", selected: func(p **capabilities.WorkspacePeer) { (*p).Reachable = false }, failure: func(*int) error { return &transfer.TelemetryError{Kind: "denied"} }, status: "disconnected", reason: workspaceBatteryDisconnectedReason},
		{name: "requested peer unreachable", request: func(p *capabilities.WorkspacePeer) { p.Reachable = false }, data: workspaceBatteryData(float64(12), false), status: "disconnected", reason: workspaceBatteryDisconnectedReason},
		{name: "changed route before network classification", selected: func(p **capabilities.WorkspacePeer) { (*p).RouteIP = "192.0.2.44" }, failure: func(calls *int) error { return &workspaceBatteryCountedError{timeout: true, calls: calls} }, status: "disconnected", reason: workspaceBatteryDisconnectedReason},
		{name: "changed discovery session before telemetry", selected: func(p **capabilities.WorkspacePeer) { (*p).DiscoverySession++ }, failure: func(*int) error { return &transfer.TelemetryError{Kind: "denied"} }, status: "disconnected", reason: workspaceBatteryDisconnectedReason},
		{name: "identity claims are not an authorization check here", selected: func(p **capabilities.WorkspacePeer) {
			(*p).IdentityID, (*p).DiscoveryID = "other-claim", "other-cache-key"
		}, data: workspaceBatteryData(float64(12), false), success: true, percent: 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			previous, peer := workspaceBatteryTransitionFixture()
			selection := peer
			selected := &selection
			if tc.selected != nil {
				tc.selected(&selected)
			}
			if tc.request != nil {
				tc.request(&peer)
			}
			prior := previous.LastSuccess
			priorValue, started, target := *prior, previous.LatestAttempt.StartedAt, previous.LatestAttempt.TargetIP
			ctx := context.Background()
			var cancel context.CancelFunc
			switch tc.contextState {
			case "deadline":
				ctx, cancel = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
			case "cancelled":
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			calls := 0
			var failure error
			if tc.failure != nil {
				failure = tc.failure(&calls)
			}
			at := time.Now()
			change := resource.CompleteWorkspaceBattery(previous, selected, peer, workspaceBatteryCompletion(batteryReply{data: tc.data, err: failure}), ctx, at)
			battery := change.Battery
			status, permission, reason := tc.status, tc.permission, tc.reason
			if status == "" {
				status = "failed"
			}
			if status == "empty_kind" {
				status = ""
			}
			if permission == "" {
				permission = "unknown"
			}
			if reason == "" {
				reason = workspaceBatteryFailedReason
			}
			if tc.success {
				status, permission, reason = "success", "shared_response", workspaceBatterySuccessReason
			}
			attempt := battery.LatestAttempt
			if attempt.Status != status || attempt.Permission != permission || attempt.Reason != reason || !attempt.StartedAt.Equal(started) || attempt.TargetIP != target || attempt.CompletedAt == nil || *attempt.CompletedAt != at || calls != tc.timeoutCalls {
				t.Fatalf("classification/timing changed: attempt=%+v Timeout calls=%d; want status=%q permission=%q reason=%q Timeout calls=%d", attempt, calls, status, permission, reason, tc.timeoutCalls)
			}
			if tc.success {
				reading := battery.LastSuccess
				if reading == nil || reading == prior || reading.Percent != tc.percent || reading.Charging != tc.charging || !reading.ObservedAt.Equal(*attempt.CompletedAt) || reading.TargetIP != peer.RouteIP || !change.ClearInvalidated || battery.Support != "observed_supported" || battery.Readiness != "available_at_observation" {
					t.Fatalf("successful reading changed: battery=%+v reading=%+v clearInvalidated=%v", battery, reading, change.ClearInvalidated)
				}
			} else if battery.LastSuccess != prior || !reflect.DeepEqual(*prior, priorValue) || change.ClearInvalidated || battery.Support != "observed_supported" || battery.Readiness != "available_at_observation" {
				t.Fatal("failure replaced history, refreshed receipt, cleared invalidation or changed stored support/readiness")
			}
			if battery.Stale != previous.Stale || previous.LatestAttempt.Status != "pending" || previous.LastSuccess != prior || !reflect.DeepEqual(*prior, priorValue) {
				t.Fatal("transition modified its input or stored stale flag")
			}
			encoded, err := json.Marshal(battery)
			if err != nil {
				t.Fatal(err)
			}
			for _, private := range []string{"PRIVATE_", "gps", "22.22", "private"} {
				if strings.Contains(string(encoded), private) {
					t.Fatalf("raw reply data leaked: %s", encoded)
				}
			}
		})
	}
}

func TestWorkspaceBatteryFailureImmediatelyAfterSuccessPreservesReceipt(t *testing.T) {
	for _, failure := range []string{"request error", "invalid percentage", "denied", "deadline", "disconnected"} {
		t.Run(failure, func(t *testing.T) {
			previous, peer := workspaceBatteryTransitionFixture()
			selected := peer
			first := resource.CompleteWorkspaceBattery(previous, &selected, peer, workspaceBatteryCompletion(batteryReply{data: workspaceBatteryData(float64(0), false)}), context.Background(), time.Now())
			battery := first.Battery
			prior := battery.LastSuccess
			if prior == nil || prior.Percent != 0 || !first.ClearInvalidated {
				t.Fatal("initial valid zero did not establish a saved receipt")
			}
			priorValue := *prior
			battery.LatestAttempt = capabilities.BatteryAttempt{Status: "pending", StartedAt: time.Now(), TargetIP: peer.RouteIP}
			ctx := context.Background()
			reply := batteryReply{err: errors.New("PRIVATE_ERROR_BODY")}
			switch failure {
			case "invalid percentage":
				reply = batteryReply{data: workspaceBatteryData(0.5, false)}
			case "denied":
				reply.err = &transfer.TelemetryError{Kind: "denied"}
			case "deadline":
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
			case "disconnected":
				selected.RouteIP = "192.0.2.99"
			}
			change := resource.CompleteWorkspaceBattery(battery, &selected, peer, workspaceBatteryCompletion(reply), ctx, time.Now())
			if change.Battery.LastSuccess != prior || !reflect.DeepEqual(*prior, priorValue) || change.ClearInvalidated || change.Battery.LatestAttempt.Status == "success" {
				t.Fatal("failed follow-up read refreshed or replaced the previous zero reading")
			}
		})
	}
}
