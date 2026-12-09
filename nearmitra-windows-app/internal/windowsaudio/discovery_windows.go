package windowsaudio

import (
	"context"
	"time"

	"nearmitra-windows-app/internal/resource"
)

const SystemAudioCaptureID = "windows.wasapi.system_audio.capture"

type DiscoveryStatus string

const (
	EndpointsPresent  DiscoveryStatus = "endpoints_present"
	EndpointsEmpty    DiscoveryStatus = "no_active_endpoints"
	EnumerationFailed DiscoveryStatus = "enumeration_failed"
)

type Discovery struct {
	Status     DiscoveryStatus
	ObservedAt time.Time
	Endpoints  []resource.AudioEndpoint
	Err        error
}

// Discover performs exactly one enumeration. Presence is an observation, not
// proof that capture will succeed; default-output selection is mutable metadata.
func Discover(enumerate func() ([]RenderDevice, error)) Discovery {
	devices, err := enumerate()
	result := Discovery{ObservedAt: time.Now(), Err: err}
	if err != nil {
		result.Status = EnumerationFailed
		return result
	}
	result.Status = EndpointsEmpty
	result.Endpoints = make([]resource.AudioEndpoint, 0, len(devices))
	for _, device := range devices {
		result.Endpoints = append(result.Endpoints, resource.AudioEndpoint{
			OperationID: SystemAudioCaptureID, Owner: "windows", Provider: "wasapi",
			ResourceID: device.ID, DisplayName: device.Name, DefaultOutput: device.Default,
			ObservedAt: result.ObservedAt, Presence: "present", CaptureReadiness: "unknown",
		})
	}
	if len(result.Endpoints) > 0 {
		result.Status = EndpointsPresent
	}
	return result
}

// LegacyDevices preserves the existing HTTP response shape, including an empty
// array for successful enumeration without active endpoints.
func (d Discovery) LegacyDevices() []RenderDevice {
	devices := make([]RenderDevice, 0, len(d.Endpoints))
	for _, endpoint := range d.Endpoints {
		devices = append(devices, RenderDevice{ID: endpoint.ResourceID, Name: endpoint.DisplayName, Default: endpoint.DefaultOutput})
	}
	return devices
}

func Observe(ctx context.Context) resource.AudioObservation {
	return ObserveWithEnumerator(ctx, Enumerate)
}

// ObserveWithEnumerator shares the production projection with the desktop's
// existing injection seam. Synchronous native enumeration can only observe
// cancellation before entering COM; it is not claimed to stop mid-call.
func ObserveWithEnumerator(ctx context.Context, enumerate func() ([]RenderDevice, error)) resource.AudioObservation {
	result := resource.AudioObservation{ObservedAt: time.Now(), Endpoints: []resource.AudioEndpoint{}}
	if ctx.Err() != nil {
		result.Status = "unknown"
		result.Reason = "Audio discovery was cancelled."
		return result
	}
	observation := Discover(enumerate)
	result.ObservedAt, result.Status = observation.ObservedAt, string(observation.Status)
	if observation.Err != nil {
		result.Reason = "Windows audio endpoint enumeration failed."
		return result
	}
	// Return a separate value slice, as the previous compatibility projection did.
	result.Endpoints = append(result.Endpoints, observation.Endpoints...)
	return result
}
