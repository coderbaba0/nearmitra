package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"nearmitra-windows-app/platform/windows/windowsaudio"
)

type fakeLoopbackCapture struct {
	device    renderDevice
	packetErr error
	closed    int
}

func (f *fakeLoopbackCapture) endpoint() renderDevice { return f.device }
func (f *fakeLoopbackCapture) mixFormat() loopbackFormat {
	return loopbackFormat{rate: 48000, channels: 2}
}
func (f *fakeLoopbackCapture) packet() ([]byte, error) {
	if f.packetErr != nil {
		return nil, f.packetErr
	}
	return []byte{0, 0, 0, 0, 0, 0, 0, 0}, nil
}
func (f *fakeLoopbackCapture) close() { f.closed++ }

func TestSystemAudioSessionResolvedIdentityAndStartupFailure(t *testing.T) {
	original := openSystemAudioCapture
	t.Cleanup(func() { openSystemAudioCapture = original })
	for _, requested := range []string{"explicit-endpoint", ""} {
		t.Run("request="+requested, func(t *testing.T) {
			selected := "explicit-endpoint"
			if requested == "" {
				selected = "resolved-default-at-start"
			}
			source := &fakeLoopbackCapture{device: renderDevice{ID: selected, Name: "Speakers"}}
			openSystemAudioCapture = func(id string) (loopbackCapture, error) {
				if id != requested {
					t.Fatalf("request changed: %q", id)
				}
				return source, nil
			}
			session, err := startSystemAudioCapture(requested)
			if err != nil || !session.Active || session.ResourceID != selected || session.StartedAt.IsZero() {
				t.Fatalf("invalid session: %+v %v", session, err)
			}
			// Discovery can change its default without changing the captured resource.
			discovery := discoverSystemAudio(func() ([]renderDevice, error) { return []renderDevice{{ID: "new-default", Default: true}}, nil })
			if !discovery.Endpoints[0].DefaultOutput || session.ResourceID != selected || discovery.Endpoints[0].CaptureReadiness != "unknown" {
				t.Fatal("discovery relabeled session or promoted readiness")
			}
			failure := errors.New("native startup failed")
			openSystemAudioCapture = func(string) (loopbackCapture, error) { return nil, failure }
			failed, err := startSystemAudioCapture("")
			if failed != nil || err != failure || !session.Active || session.ResourceID != selected {
				t.Fatal("failed startup changed active session")
			}
			session.close()
			session.close()
			if session.Active || source.closed != 1 {
				t.Fatal("cleanup did not clear session exactly once")
			}
		})
	}
}

type failingAudioWriter struct{ *httptest.ResponseRecorder }

func (f failingAudioWriter) Write([]byte) (int, error) { return 0, errors.New("client write failed") }

type sessionCancelOnAudioFlush struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (w sessionCancelOnAudioFlush) Flush() {
	w.ResponseRecorder.Flush()
	w.cancel()
}

func TestLoopbackHandlerSessionCleanupAndDiagnostics(t *testing.T) {
	original := openSystemAudioCapture
	t.Cleanup(func() { openSystemAudioCapture = original })
	for _, reason := range []string{"cancelled", "packet failure", "write failure"} {
		t.Run(reason, func(t *testing.T) {
			source := &fakeLoopbackCapture{device: renderDevice{ID: "resolved-device", Name: "USB Output"}}
			if reason == "packet failure" {
				source.packetErr = errors.New("endpoint disconnected")
			}
			openSystemAudioCapture = func(string) (loopbackCapture, error) { return source, nil }
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			r := httptest.NewRequest(http.MethodPost, "/api/audio/loopback", nil).WithContext(ctx)
			r.Header.Set("X-NearMitra-Audio", "loopback")
			w := httptest.NewRecorder()
			var writer http.ResponseWriter = w
			if reason == "write failure" {
				writer = failingAudioWriter{w}
			} else if reason == "cancelled" {
				// Cancel an existing started session, rather than activating a
				// resource for a request that was already cancelled on arrival.
				writer = sessionCancelOnAudioFlush{w, cancel}
			}
			hs := &HTTPServer{}
			hs.handleAudioLoopback(writer, authorizedAudioFixtureRequest(r))
			logs := strings.Join(hs.logs, "\n")
			if source.closed != 1 || !strings.Contains(logs, "active endpoint=resolved-device") || !strings.Contains(logs, "Native capture inactive: endpoint=resolved-device") {
				t.Fatalf("missing cleanup/diagnostics: closed=%d logs=%s", source.closed, logs)
			}
			if w.Code != 200 || w.Header().Get("X-Audio-Device") != "USB+Output" || w.Header().Get("X-Audio-Sample-Rate") != "48000" {
				t.Fatalf("capture response changed: %+v", w)
			}
		})
	}
}

func TestLoopbackBusyAndFailedRequestsDoNotReportActiveSession(t *testing.T) {
	original := openSystemAudioCapture
	t.Cleanup(func() { openSystemAudioCapture = original })
	for _, busy := range []bool{false, true} {
		calls := 0
		openSystemAudioCapture = func(string) (loopbackCapture, error) { calls++; return nil, errors.New("startup failed") }
		release := func() {}
		if busy {
			release = reserveSystemAudioFixture(t).Release
		}
		r := httptest.NewRequest(http.MethodPost, "/api/audio/loopback", nil)
		r.Header.Set("X-NearMitra-Audio", "loopback")
		w, hs := httptest.NewRecorder(), &HTTPServer{}
		hs.handleAudioLoopback(w, authorizedAudioFixtureRequest(r))
		release()
		wantCode, wantCalls := 503, 1
		if busy {
			wantCode, wantCalls = 409, 0
		}
		if w.Code != wantCode || calls != wantCalls || strings.Contains(strings.Join(hs.logs, "\n"), "active endpoint=") || strings.Contains(strings.Join(hs.logs, "\n"), "Native capture inactive") {
			t.Fatalf("incorrect failure lifecycle: %d calls=%d logs=%v", w.Code, calls, hs.logs)
		}
	}
}

func TestWASAPISessionOnCurrentWindowsEndpoint(t *testing.T) {
	if os.Getenv("NEARMITRA_AUDIO_SESSION_TEST") != "1" {
		t.Skip("opt-in Windows hardware observation")
	}
	discovery := discoverSystemAudio(enumerateSystemAudioEndpoints)
	if discovery.Err != nil {
		t.Fatal(discovery.Err)
	}
	t.Logf("active Windows endpoints: %+v", discovery.Endpoints)
	if len(discovery.Endpoints) == 0 {
		t.Skip("no active Windows playback endpoint available")
	}
	err := withAudioCOM(func() error {
		session, err := startSystemAudioCapture("")
		if err != nil {
			return err
		}
		defer session.close()
		if !session.Active || session.ResourceID == "" {
			t.Fatal("native startup did not resolve endpoint identity")
		}
		t.Logf("native capture started for endpoint %s; audibility unknown", session.ResourceID)
		if os.Getenv("NEARMITRA_AUDIO_DEFAULT_SWITCH_TEST") == "1" {
			verifyLiveDefaultSwitch(t, session, discovery)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Opt-in diagnostic only: temporarily changes eMultimedia (the role used by
// listRenderDevices/openNativeLoopback), then restores it before capture closes.
// IPolicyConfig layout reference:
// https://github.com/LizardByte/Sunshine/blob/master/src/platform/windows/PolicyConfig.h
func verifyLiveDefaultSwitch(t *testing.T, session *systemAudioCaptureSession, before systemAudioDiscovery) {
	t.Helper()
	other := ""
	for _, endpoint := range before.Endpoints {
		if endpoint.ResourceID != session.ResourceID {
			other = endpoint.ResourceID
			break
		}
	}
	if other == "" {
		t.Log("default switch requires a second endpoint")
		return
	}
	class := audioGUID{A: 0x870af99c, B: 0x171d, C: 0x4f9e, D: [8]byte{0xaf, 0x0d, 0xe6, 0x3d, 0xf4, 0x0c, 0x2b, 0xc9}}
	iid := audioGUID{A: 0xf8679f50, B: 0x850a, C: 0x41cf, D: [8]byte{0x9c, 0x72, 0x43, 0x0f, 0x29, 0x02, 0x90, 0xc8}}
	policy, err := windowsaudio.CreateCOM(&class, &iid, "Open test-only Windows audio policy")
	if err != nil {
		t.Fatal(err)
	}
	defer audioRelease(policy)
	setDefault := func(id string) error {
		ptr, err := syscall.UTF16PtrFromString(id)
		if err != nil {
			return err
		}
		return audioCheck(policy.Call(13, uintptr(unsafe.Pointer(ptr)), 1), "Set test multimedia default")
	}
	resolvedDefault := session.ResourceID
	defer func() {
		if err := setDefault(resolvedDefault); err != nil {
			t.Errorf("RESTORE DEFAULT FAILED: %v", err)
			return
		}
		restored := discoverSystemAudio(enumerateSystemAudioEndpoints)
		for _, endpoint := range restored.Endpoints {
			if endpoint.DefaultOutput && endpoint.ResourceID == resolvedDefault {
				t.Logf("restored default endpoint: %s", resolvedDefault)
				return
			}
		}
		t.Errorf("original default not observed after restore: %+v", restored)
	}()
	if err := setDefault(other); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		after := discoverSystemAudio(enumerateSystemAudioEndpoints)
		if after.Err != nil {
			t.Fatal(after.Err)
		}
		for _, endpoint := range after.Endpoints {
			if endpoint.DefaultOutput && endpoint.ResourceID == other {
				if !session.Active || session.ResourceID != resolvedDefault {
					t.Fatal("default change relabeled active session")
				}
				t.Logf("discovery default changed to %s; active session retained %s", other, session.ResourceID)
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("discovery did not observe new default")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
