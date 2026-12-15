package ui

import (
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
)

func TestLiveSnapshotUsesDetectorAndSessionCleanup(t *testing.T) {
	var state audioipc.State
	for round := 0; round < 2; round++ {
		source := &fakeLoopbackCapture{}
		session := &systemAudioCaptureSession{ResourceID: "same-endpoint", StartedAt: time.Now(), Active: true, source: source, activity: audioActivityDetector{rate: 48000}, liveState: &state}
		session.liveToken = state.Start(session.ResourceID, session.StartedAt)
		if got := state.Snapshot(); got.Session.Activity != audioipc.Unknown || got.Session.LatestTransitionAt != nil {
			t.Fatal("new session inherited classification")
		}
		logs := []string{}
		log := func(line string) { logs = append(logs, line) }
		session.observeAudio(activityPCM(48000, 500, 0), log)
		if got := state.Snapshot(); got.Session.Activity != audioipc.Quiet || len(logs) != 0 {
			t.Fatal("initial valid quiet did not classify, or fabricated return event")
		}
		session.observeAudio(activityPCM(48000, 200, .1), log)
		if state.Snapshot().Session.Activity != audioipc.Active {
			t.Fatal("active detector transition not published")
		}
		session.observeAudio(activityPCM(48000, 500, 0), log)
		if state.Snapshot().Session.Activity != audioipc.Quiet {
			t.Fatal("quiet detector transition not published")
		}
		session.close()
		if got := state.Snapshot(); got.Active || got.Session != nil || len(logs) != 2 {
			t.Fatal("cleanup fabricated a transition or retained activity")
		}
	}
}

func TestBusyAndFailedNativeStartupPreserveDesktopSnapshot(t *testing.T) {
	original := openSystemAudioCapture
	t.Cleanup(func() { openSystemAudioCapture = original })
	hs := &HTTPServer{}
	token := hs.audioState.Start("existing-endpoint", time.Now())
	hs.audioState.Transition(token, audioipc.Active, time.Now())
	openSystemAudioCapture = func(string) (loopbackCapture, error) { return nil, errors.New("startup failure") }
	for _, busy := range []bool{false, true} {
		release := func() {}
		if busy {
			release = reserveSystemAudioFixture(t).Release
		}
		r := httptest.NewRequest("POST", "/api/audio/loopback", nil)
		r.Header.Set("X-NearMitra-Audio", "loopback")
		w := httptest.NewRecorder()
		hs.handleAudioLoopback(w, authorizedAudioFixtureRequest(r))
		release()
		got := hs.audioState.Snapshot()
		if !got.Active || got.Session.EndpointID != "existing-endpoint" || got.Session.Activity != audioipc.Active {
			t.Fatal("failed/busy attempt changed live state")
		}
	}
}
