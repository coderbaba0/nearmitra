package ui

import (
	"context"
	"time"

	"nearmitra-windows-app/internal/audioipc"
	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/resource"
	"nearmitra-windows-app/internal/windowsaudio"
)

const systemAudioCaptureID = windowsaudio.SystemAudioCaptureID

type audioDiscoveryStatus = windowsaudio.DiscoveryStatus

const (
	audioEndpointsPresent  audioDiscoveryStatus = windowsaudio.EndpointsPresent
	audioEndpointsEmpty    audioDiscoveryStatus = windowsaudio.EndpointsEmpty
	audioEnumerationFailed audioDiscoveryStatus = windowsaudio.EnumerationFailed
)

type systemAudioCapability = resource.AudioEndpoint

// A defined compatibility type retains the existing local legacy projection.
// All enumeration and metadata rules live in the shared Windows provider.
type systemAudioDiscovery windowsaudio.Discovery

// Keep the existing desktop test seam without a second native enumerator.
var enumerateSystemAudioEndpoints = windowsaudio.Enumerate

func discoverSystemAudio(enumerate func() ([]renderDevice, error)) systemAudioDiscovery {
	return systemAudioDiscovery(windowsaudio.Discover(enumerate))
}

func (d systemAudioDiscovery) legacyDevices() []renderDevice {
	return windowsaudio.Discovery(d).LegacyDevices()
}

// DiscoverWindowsAudio retains the desktop's legacy entry point and injection.
// Capture state remains independently owned by the existing session lifecycle.
func DiscoverWindowsAudio(ctx context.Context) capabilities.AudioObservation {
	return windowsaudio.ObserveWithEnumerator(ctx, enumerateSystemAudioEndpoints)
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
