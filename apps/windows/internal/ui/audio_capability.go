package ui

import (
	"context"
	"fmt"
	"time"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/platform/windows/windowsaudio"
	"nearmitra-windows-app/providers/capabilities"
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
	cleanupOutcome   loopbackCleanupOutcome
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

func (s *systemAudioCaptureSession) close() loopbackCleanupOutcome {
	if s.workflow != nil {
		s.workflow.endSession(s.workflowSession)
	}
	if s.Active {
		// Legacy injected providers remain compatible. Only a provider that
		// actually reports native cleanup can establish Stop acknowledgment.
		if source, ok := s.source.(interface{ closeWithOutcome() loopbackCleanupOutcome }); ok {
			s.cleanupOutcome = source.closeWithOutcome()
		} else {
			s.source.close()
			s.cleanupOutcome = loopbackCleanupOutcome{Stop: loopbackStopUnknown}
		}
		s.Active = false
	}
	if s.liveState != nil {
		s.liveState.End(s.liveToken)
	}
	s.activity.reset()
	if s.cleanupOutcome.Stop == "" {
		s.cleanupOutcome.Stop = loopbackStopUnknown
	}
	return s.cleanupOutcome
}

// Activity Logs consume this observation immediately. No new cleanup registry,
// IPC field or physical-stop inference is needed. The existing request owns all
// calls, on its COM thread, and releases admission only after this returns.
func (hs *HTTPServer) closeSystemAudioCapture(session *systemAudioCaptureSession, lease *resource.AdmissionLease) {
	wasActive := session.Active
	var leaseID uint64
	cancelRequested := false
	if lease != nil {
		leaseID = lease.ID()
		if wasActive {
			lease.RequestCancel()
			cancelRequested = true
		}
	}
	outcome := session.close()
	if !wasActive {
		return
	}
	references := "unknown"
	if outcome.LocalReferencesReleased {
		references = "returned"
	}
	hresult := "not_observed"
	if outcome.Stop == loopbackStopAcknowledged || outcome.Stop == loopbackStopFailed {
		hresult = fmt.Sprintf("0x%08x", outcome.HRESULT)
	}
	hs.AddLog(fmt.Sprintf("[AUDIO] Native capture inactive: endpoint=%s, started=%s; local_owner=inactive, local_cleanup=returned, cancel_requested=%t, native_stop=%s, hresult=%s, owned_release_calls=%s, physical_stop=unverified, lease=%d", session.ResourceID, session.StartedAt.Format(time.RFC3339Nano), cancelRequested, outcome.Stop, hresult, references, leaseID))
}
