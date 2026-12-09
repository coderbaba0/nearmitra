package agentconnections

import (
	"testing"
	"time"

	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/resource"
)

func TestAgentProjectionObservationTimestampDoesNotAliasInput(t *testing.T) {
	at := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	view := capabilities.ResourceWorkspace{
		ExtensionCapabilities: []resource.CapabilityView{{Capability: resource.Capability{ValueType: "number", Simulated: true}, ExtensionID: "fixture", Device: resource.DeviceIdentity{ID: "fixture-device"}, Readiness: "available", LastObservation: &resource.Observation{ValueType: "number", Value: 0, ObservedAt: at, Simulated: true}}},
		Battery:               capabilities.PhoneBatteryResource{LastSuccess: &capabilities.BatteryReading{Percent: 0, ObservedAt: at}},
		Scale:                 capabilities.ScaleResource{LastSuccess: &capabilities.ScaleReading{WeightKG: 0, ReceivedAt: at}},
	}
	projected := Project(view, Selection{Extensions: true, Readings: true})
	*projected.Extensions[0].ObservedAt = time.Time{}
	*projected.Phone.ObservedAt = time.Time{}
	*projected.Scale.ObservedAt = time.Time{}
	if !view.ExtensionCapabilities[0].LastObservation.ObservedAt.Equal(at) || !view.Battery.LastSuccess.ObservedAt.Equal(at) || !view.Scale.LastSuccess.ReceivedAt.Equal(at) {
		t.Fatal("mutating an Agent result's extension/battery/scale timestamp changed the Workspace input")
	}
}
