package ui

import (
	"context"
	"time"

	"nearmitra-windows-app/internal/audioipc"
	"nearmitra-windows-app/internal/capabilities"
)

const systemAudioCaptureID = "windows.wasapi.system_audio.capture"

type audioDiscoveryStatus string

const (
	audioEndpointsPresent  audioDiscoveryStatus = "endpoints_present"
	audioEndpointsEmpty    audioDiscoveryStatus = "no_active_endpoints"
	audioEnumerationFailed audioDiscoveryStatus = "enumeration_failed"
)

// systemAudioCapability describes an observed endpoint, not capture readiness.
// ResourceID is the Windows endpoint ID; DefaultOutput is mutable metadata.
type systemAudioCapability struct {
	OperationID      string
	Owner            string
	Provider         string
	ResourceID       string
	DisplayName      string
	DefaultOutput    bool
	ObservedAt       time.Time
	Presence         string
	CaptureReadiness string
}

type systemAudioDiscovery struct {
	Status     audioDiscoveryStatus
	ObservedAt time.Time
	Endpoints  []systemAudioCapability
	Err        error
}

// This provider only enumerates active render endpoints. It does not activate
// IAudioClient, start loopback capture, or open an audio stream.
var enumerateSystemAudioEndpoints = func() ([]renderDevice, error) {
	var devices []renderDevice
	err := withAudioCOM(func() error {
		var err error
		devices, err = listRenderDevices()
		return err
	})
	return devices, err
}

// discoverSystemAudio takes one observation for both internal capability data
// and the legacy HTTP response. Failure is distinct from a successful empty list.
func discoverSystemAudio(enumerate func() ([]renderDevice, error)) systemAudioDiscovery {
	devices, err := enumerate()
	result := systemAudioDiscovery{ObservedAt: time.Now(), Err: err}
	if err != nil {
		result.Status = audioEnumerationFailed
		return result
	}
	result.Status = audioEndpointsEmpty
	result.Endpoints = make([]systemAudioCapability, 0, len(devices))
	for _, device := range devices {
		result.Endpoints = append(result.Endpoints, systemAudioCapability{
			OperationID: systemAudioCaptureID, Owner: "windows", Provider: "wasapi",
			ResourceID: device.ID, DisplayName: device.Name, DefaultOutput: device.Default,
			ObservedAt: result.ObservedAt, Presence: "present", CaptureReadiness: "unknown",
		})
	}
	if len(result.Endpoints) > 0 {
		result.Status = audioEndpointsPresent
	}
	return result
}

// legacyDevices preserves /api/audio/devices' public schema, including [] for
// a successful enumeration with no endpoints. Internal metadata stays internal.
func (d systemAudioDiscovery) legacyDevices() []renderDevice {
	devices := make([]renderDevice, 0, len(d.Endpoints))
	for _, endpoint := range d.Endpoints {
		devices = append(devices, renderDevice{ID: endpoint.ResourceID, Name: endpoint.DisplayName, Default: endpoint.DefaultOutput})
	}
	return devices
}

// DiscoverWindowsAudio adapts the existing WASAPI observations for the shared
// local view. It never consults or starts a capture session. Native enumeration
// is synchronous; cancellation is checked before entering COM enumeration.
func DiscoverWindowsAudio(ctx context.Context) capabilities.AudioObservation {
	result := capabilities.AudioObservation{ObservedAt: time.Now(), Endpoints: []capabilities.AudioEndpoint{}}
	if ctx.Err() != nil {
		result.Status = "unknown"
		result.Reason = "Audio discovery was cancelled."
		return result
	}
	observation := discoverSystemAudio(enumerateSystemAudioEndpoints)
	result.ObservedAt, result.Status = observation.ObservedAt, string(observation.Status)
	if observation.Err != nil {
		result.Reason = "Windows audio endpoint enumeration failed."
		return result
	}
	for _, endpoint := range observation.Endpoints {
		result.Endpoints = append(result.Endpoints, capabilities.AudioEndpoint{
			OperationID: endpoint.OperationID, Owner: endpoint.Owner, Provider: endpoint.Provider,
			ResourceID: endpoint.ResourceID, DisplayName: endpoint.DisplayName, DefaultOutput: endpoint.DefaultOutput,
			ObservedAt: endpoint.ObservedAt, Presence: endpoint.Presence, CaptureReadiness: endpoint.CaptureReadiness,
		})
	}
	return result
}

// loopbackCapture is a successfully started native capture. Discovery never
// opens one. The endpoint is the resolved device, even for a default request.
type loopbackCapture interface {
	endpoint() renderDevice
	mixFormat() loopbackFormat
	packet() ([]byte, error)
	close()
}

var openSystemAudioCapture = func(id string) (loopbackCapture, error) {
	return openNativeLoopback(id)
}

// systemAudioCaptureSession is request-owned and independent of discovery.
// Active only means native capture started, not that audible audio is flowing.
// ResourceID is fixed for this session, even if Windows' default output changes.
type systemAudioCaptureSession struct {
	ResourceID       string
	DisplayName      string
	StartedAt        time.Time
	Active           bool
	source           loopbackCapture
	activity         audioActivityDetector
	liveState        *audioipc.State
	liveToken        uint64
	workflow         *audioReadinessWorkflow
	workflowSession  string
	activitySequence uint64
}

func startSystemAudioCapture(id string) (*systemAudioCaptureSession, error) {
	source, err := openSystemAudioCapture(id)
	if err != nil {
		return nil, err
	}
	endpoint := source.endpoint()
	return &systemAudioCaptureSession{
		ResourceID: endpoint.ID, DisplayName: endpoint.Name,
		StartedAt: time.Now(), Active: true, source: source,
		activity: audioActivityDetector{rate: source.mixFormat().rate},
	}, nil
}

func (s *systemAudioCaptureSession) close() {
	if s.workflow != nil {
		s.workflow.endSession(s.workflowSession)
	}
	if s.Active {
		s.source.close()
		s.Active = false
	}
	if s.liveState != nil {
		s.liveState.End(s.liveToken)
	}
	s.activity.reset()
}
