package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
)

// Wraps an existing synthetic provider; no real COM or media calls occur.
type cleanupReportingCapture struct {
	loopbackCapture
	outcome loopbackCleanupOutcome
}

func (c *cleanupReportingCapture) closeWithOutcome() loopbackCleanupOutcome {
	c.loopbackCapture.close()
	return c.outcome
}

func TestAudioCleanupHandlerReportsNativeOutcomeWithoutChangingStream(t *testing.T) {
	for _, end := range []string{"cancelled", "packet failure", "write failure"} {
		for _, stop := range []loopbackStopStatus{loopbackStopAcknowledged, loopbackStopFailed, loopbackStopUnknown} {
			t.Run(end+"/"+string(stop), func(t *testing.T) {
				isolateAudioAdmission(t)
				base := &fakeLoopbackCapture{device: renderDevice{ID: "resolved-cleanup-output", Name: "Synthetic output"}}
				outcome := loopbackCleanupOutcome{Stop: stop, LocalReferencesReleased: stop != loopbackStopUnknown}
				if stop == loopbackStopFailed {
					outcome.HRESULT = 0x80004005
				}
				if end == "packet failure" {
					base.packetErr = errors.New("generated packet completion")
				}
				source := &cleanupReportingCapture{loopbackCapture: base, outcome: outcome}
				openSystemAudioCapture = func(string) (loopbackCapture, error) { return source, nil }
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				w := httptest.NewRecorder()
				var writer http.ResponseWriter = w
				switch end {
				case "cancelled":
					writer = &cancelOnAudioFlush{ResponseRecorder: w, cancel: cancel}
				case "write failure":
					writer = failingAudioWriter{w}
				}
				hs := &HTTPServer{}
				hs.handleAudioLoopback(writer, audioAdmissionRequest(ctx, "resolved-cleanup-output"))
				log := strings.Join(hs.logs, "\n")
				code := fmt.Sprintf("hresult=0x%08x", outcome.HRESULT)
				if stop == loopbackStopUnknown {
					code = "hresult=not_observed"
				}
				if base.closed != 1 || strings.Count(log, "local_cleanup=returned") != 1 || !strings.Contains(log, "cancel_requested=true") || !strings.Contains(log, "native_stop="+string(stop)) || !strings.Contains(log, code) || !strings.Contains(log, "physical_stop=unverified") || !strings.Contains(log, "endpoint=resolved-cleanup-output") || !strings.Contains(log, "lease=1") {
					t.Fatal("cleanup outcome missing, duplicated, or overstated", log)
				}
				if w.Code != 200 || w.Header().Get("Content-Type") != "application/octet-stream" || w.Header().Get("X-Audio-Sample-Rate") != "48000" || w.Header().Get("X-Audio-Device") != "Synthetic+output" || hs.audioState.Snapshot().Active {
					t.Fatal("cleanup outcome changed the stream contract or retained a local session")
				}
				if strings.Contains(log, audioActivityQuiet) {
					t.Fatal("lifecycle cleanup fabricated measured quiet")
				}
			})
		}
	}
}

func TestAudioCleanupLegacyProviderIsUnknownAndSessionCloseIsIdempotent(t *testing.T) {
	isolateAudioAdmission(t)
	base := &fakeLoopbackCapture{device: renderDevice{ID: "legacy-resolved", Name: "Synthetic legacy"}}
	openSystemAudioCapture = func(string) (loopbackCapture, error) { return base, nil }
	session, err := startSystemAudioCapture("")
	if err != nil {
		t.Fatal(err)
	}
	session.activity.active, session.activity.classified = true, true
	session.liveState = &audioipc.State{}
	session.liveToken = session.liveState.Start(session.ResourceID, session.StartedAt)
	first, second := session.close(), session.close()
	if first.Stop != loopbackStopUnknown || first.LocalReferencesReleased || first != second || base.closed != 1 || session.Active || session.liveState.Snapshot().Active || session.activity != (audioActivityDetector{}) {
		t.Fatal("legacy close fabricated native acknowledgment or repeated cleanup")
	}
}

func TestAudioCleanupBlockedFailureRetainsAdmissionUntilReturn(t *testing.T) {
	isolateAudioAdmission(t)
	entered, allowClose, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(allowClose) }) }
	base := &admissionLoopbackCapture{device: renderDevice{ID: "same-endpoint", Name: "Synthetic held"}, closeEntered: entered, closeWait: allowClose}
	source := &cleanupReportingCapture{loopbackCapture: base, outcome: loopbackCleanupOutcome{Stop: loopbackStopFailed, HRESULT: 0x80004005, LocalReferencesReleased: true}}
	openSystemAudioCapture = func(string) (loopbackCapture, error) { return source, nil }
	hs := &HTTPServer{}
	ctx, cancel := context.WithCancel(context.Background())
	w := &cancelOnAudioFlush{ResponseRecorder: httptest.NewRecorder(), cancel: cancel}
	go func() { defer close(done); hs.handleAudioLoopback(w, audioAdmissionRequest(ctx, "same-endpoint")) }()
	t.Cleanup(func() { unblock(); cancel(); waitAudioAdmission(t, done, "blocked cleanup did not settle") })
	waitAudioAdmission(t, entered, "native cleanup was not entered")
	other := httptest.NewRecorder()
	hs.handleAudioLoopback(other, audioAdmissionRequest(context.Background(), "other-endpoint"))
	if other.Code != 409 || !hs.audioState.Snapshot().Active || base.closed.Load() != 0 {
		t.Fatal("failed/cancelled native request lost capacity before cleanup returned")
	}
	hs.mu.Lock()
	before := strings.Join(hs.logs, "\n")
	hs.mu.Unlock()
	if strings.Contains(before, "local_cleanup=returned") {
		t.Fatal("cleanup result published before native return")
	}
	unblock()
	waitAudioAdmission(t, done, "failed native cleanup did not return")
	if hs.audioState.Snapshot().Active || base.closed.Load() != 1 || !strings.Contains(strings.Join(hs.logs, "\n"), "native_stop=failed") {
		t.Fatal("local cleanup or failed acknowledgment was not observed")
	}
	// Returned local cleanup permits a new startup; failure is not silently
	// converted into a permanent new quarantine policy.
	next := &admissionLoopbackCapture{device: renderDevice{ID: "same-endpoint", Name: "Synthetic next"}}
	openSystemAudioCapture = func(string) (loopbackCapture, error) { return next, nil }
	nextResponse := httptest.NewRecorder()
	hs.handleAudioLoopback(nextResponse, audioAdmissionRequest(context.Background(), "same-endpoint"))
	if nextResponse.Code != 200 || next.closed.Load() != 1 {
		t.Fatal("completed cleanup prevented the next independently validated startup")
	}
}

func TestAudioCleanupOldSessionCannotClearNewSameEndpointState(t *testing.T) {
	for _, stop := range []loopbackStopStatus{loopbackStopFailed, loopbackStopAcknowledged, loopbackStopUnknown} {
		t.Run(string(stop), func(t *testing.T) {
			state := &audioipc.State{}
			workflow := &audioReadinessWorkflow{}
			started := time.Unix(1700000000, 0)
			oldSource := &fakeLoopbackCapture{device: renderDevice{ID: "same-endpoint"}}
			old := &systemAudioCaptureSession{ResourceID: "same-endpoint", StartedAt: started, Active: true, source: &cleanupReportingCapture{loopbackCapture: oldSource, outcome: loopbackCleanupOutcome{Stop: stop}}, liveState: state, workflow: workflow, workflowSession: "old-session"}
			old.liveToken = state.Start(old.ResourceID, old.StartedAt)
			workflow.startSession(old.workflowSession)
			old.close()
			newStarted := started.Add(time.Second)
			newToken := state.Start("same-endpoint", newStarted)
			workflow.startSession("new-session")
			state.Transition(newToken, audioipc.Active, newStarted.Add(time.Second))
			old.close()
			got := state.Snapshot()
			if oldSource.closed != 1 || !got.Active || got.Session == nil || !got.Session.StartedAt.Equal(newStarted) || got.Session.Activity != audioipc.Active || workflow.session != "new-session" {
				t.Fatal("old cleanup changed a later same-endpoint session")
			}
			state.End(newToken)
			workflow.endSession("new-session")
		})
	}
}

func TestAudioCleanupStartupFailureAndBusyDoNotPublishCleanup(t *testing.T) {
	for _, busy := range []bool{false, true} {
		t.Run(fmt.Sprint("busy=", busy), func(t *testing.T) {
			isolateAudioAdmission(t)
			hs := &HTTPServer{}
			started := time.Now().Add(-time.Minute)
			token := hs.audioState.Start("existing-output", started)
			defer hs.audioState.End(token)
			calls := 0
			openSystemAudioCapture = func(string) (loopbackCapture, error) { calls++; return nil, errors.New("generated startup failure") }
			if busy {
				lease := reserveSystemAudioFixture(t)
				defer lease.Release()
			}
			w := httptest.NewRecorder()
			hs.handleAudioLoopback(w, audioAdmissionRequest(context.Background(), "requested-output"))
			want, wantCalls := 503, 1
			if busy {
				want, wantCalls = 409, 0
			}
			got := hs.audioState.Snapshot()
			if w.Code != want || calls != wantCalls || strings.Contains(strings.Join(hs.logs, "\n"), "local_cleanup=") || !got.Active || got.Session == nil || !got.Session.StartedAt.Equal(started) || got.Session.EndpointID != "existing-output" {
				t.Fatal("unsuccessful request published cleanup or changed another live session")
			}
		})
	}
}
