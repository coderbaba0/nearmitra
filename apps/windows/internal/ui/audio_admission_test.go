package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
)

// This provider supplies no media and never opens a Windows audio device.
type admissionLoopbackCapture struct {
	device       renderDevice
	closeEntered chan struct{}
	closeWait    <-chan struct{}
	closeOnce    sync.Once
	closeCalls   atomic.Int32
	closed       atomic.Int32
}

func (f *admissionLoopbackCapture) endpoint() renderDevice { return f.device }
func (f *admissionLoopbackCapture) mixFormat() loopbackFormat {
	return loopbackFormat{rate: 48000, channels: 2}
}
func (f *admissionLoopbackCapture) packet() ([]byte, error) {
	return nil, errors.New("generated audio provider completion")
}
func (f *admissionLoopbackCapture) close() {
	f.closeCalls.Add(1)
	if f.closeEntered != nil {
		f.closeOnce.Do(func() { close(f.closeEntered) })
	}
	if f.closeWait != nil {
		<-f.closeWait
	}
	f.closed.Add(1)
}

func isolateAudioAdmission(t *testing.T) {
	t.Helper()
	originalOpen, originalAdmission := openSystemAudioCapture, systemAudioAdmission
	systemAudioAdmission = resource.NewExclusiveAdmission()
	t.Cleanup(func() {
		openSystemAudioCapture, systemAudioAdmission = originalOpen, originalAdmission
	})
}

func audioAdmissionRequest(ctx context.Context, device string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/audio/loopback?device="+device, nil).WithContext(ctx)
	r.Header.Set("X-NearMitra-Audio", "loopback")
	return authorizedAudioFixtureRequest(r)
}

func waitAudioAdmission(t *testing.T, ready <-chan struct{}, reason string) {
	t.Helper()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal(reason)
	}
}

func TestAudioAdmissionTwentyConcurrentRequestsStartOnlyOneCapture(t *testing.T) {
	isolateAudioAdmission(t)
	startupEntered, allowStartup := make(chan struct{}), make(chan struct{})
	var opened atomic.Int32
	var startupOnce, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(allowStartup) }) }
	source := &admissionLoopbackCapture{device: renderDevice{ID: "resolved-default", Name: "Generated output"}}
	openSystemAudioCapture = func(requested string) (loopbackCapture, error) {
		opened.Add(1)
		startupOnce.Do(func() { close(startupEntered) })
		<-allowStartup
		if requested != "" {
			// The source identity is resolved during startup, before publication.
			return &admissionLoopbackCapture{device: renderDevice{ID: requested, Name: "Generated output"}}, nil
		}
		return source, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	allDone := make(chan struct{})
	responses := make(chan int, 20)
	start := make(chan struct{})
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func(index int) {
			defer workers.Done()
			<-start
			device := ""
			if index%2 != 0 {
				device = "different-explicit-endpoint"
			}
			w := httptest.NewRecorder()
			(&HTTPServer{}).handleAudioLoopback(w, audioAdmissionRequest(ctx, device))
			responses <- w.Code
		}(i)
	}
	go func() { workers.Wait(); close(allDone) }()
	t.Cleanup(func() {
		unblock()
		cancel()
		waitAudioAdmission(t, allDone, "generated handler workers did not settle")
	})
	close(start)
	waitAudioAdmission(t, startupEntered, "no generated native startup was admitted")
	// Startup remains blocked in provider code. All other requests must return
	// busy rather than waiting on an admission mutex or another endpoint slot.
	for i := 0; i < 19; i++ {
		select {
		case status := <-responses:
			if status != http.StatusConflict {
				t.Fatalf("concurrent contender returned %d, want busy409", status)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("provider startup held the admission lock or admitted another endpoint")
		}
	}
	if opened.Load() != 1 {
		t.Fatal("host-wide admission allowed more than one native startup")
	}
	unblock()
	select {
	case status := <-responses:
		if status != http.StatusOK {
			t.Fatalf("winning request changed its stream response: %d", status)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("winning generated stream did not complete")
	}
	waitAudioAdmission(t, allDone, "concurrent generated requests did not finish")
}

type cancelOnAudioFlush struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
	once   sync.Once
}

func (w *cancelOnAudioFlush) Flush() {
	w.ResponseRecorder.Flush()
	w.once.Do(w.cancel)
}

func TestAudioAdmissionCancellationRetainsCapacityUntilProviderCleanupReturns(t *testing.T) {
	isolateAudioAdmission(t)
	closeEntered, allowClose := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(allowClose) }) }
	source := &admissionLoopbackCapture{device: renderDevice{ID: "first-endpoint", Name: "Generated first output"}, closeEntered: closeEntered, closeWait: allowClose}
	next := &admissionLoopbackCapture{device: renderDevice{ID: "next-endpoint", Name: "Generated next output"}}
	var opened atomic.Int32
	openSystemAudioCapture = func(string) (loopbackCapture, error) {
		if opened.Add(1) == 1 {
			return source, nil
		}
		return next, nil
	}
	hs := &HTTPServer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	firstDone := make(chan struct{})
	first := &cancelOnAudioFlush{ResponseRecorder: httptest.NewRecorder(), cancel: cancel}
	go func() {
		defer close(firstDone)
		hs.handleAudioLoopback(first, audioAdmissionRequest(ctx, "first-endpoint"))
	}()
	t.Cleanup(func() {
		unblock()
		cancel()
		waitAudioAdmission(t, firstDone, "cancelled generated provider did not settle")
	})
	waitAudioAdmission(t, closeEntered, "cancelled stream did not invoke provider cleanup")
	if ctx.Err() == nil || source.closed.Load() != 0 || source.closeCalls.Load() != 1 {
		t.Fatal("fixture did not reach requested cancellation with unfinished native cleanup")
	}
	busy := httptest.NewRecorder()
	hs.handleAudioLoopback(busy, audioAdmissionRequest(context.Background(), "next-endpoint"))
	if busy.Code != http.StatusConflict || opened.Load() != 1 {
		t.Fatal("cancellation released capacity before native cleanup returned")
	}
	if state := hs.audioState.Snapshot(); !state.Active || state.Session == nil || state.Session.EndpointID != "first-endpoint" {
		t.Fatal("unfinished provider cleanup was reported as an inactive session")
	}
	unblock()
	waitAudioAdmission(t, firstDone, "provider cleanup did not release its own request")
	if source.closed.Load() != 1 || hs.audioState.Snapshot().Active {
		t.Fatal("cleanup did not settle once and clear the old observation")
	}
	w := httptest.NewRecorder()
	hs.handleAudioLoopback(w, audioAdmissionRequest(context.Background(), "next-endpoint"))
	if w.Code != http.StatusOK || opened.Load() != 2 || next.closed.Load() != 1 {
		t.Fatal("settled cleanup did not allow the next explicit endpoint")
	}
}

func TestAudioAdmissionRequiresTrustedLocalRequestContext(t *testing.T) {
	isolateAudioAdmission(t)
	var calls atomic.Int32
	openSystemAudioCapture = func(string) (loopbackCapture, error) {
		calls.Add(1)
		return nil, errors.New("untrusted request reached native startup")
	}
	for _, kind := range []string{"audio header only", "claimed peer and bearer", "trusted context without audio action"} {
		t.Run(kind, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/audio/loopback", nil)
			r.Header.Set("X-NearMitra-Audio", "loopback")
			switch kind {
			case "claimed peer and bearer":
				r.Header.Set(localSessionHeader, strings.Repeat("b", 64))
				r.Header.Set("X-Peer-ID", "claimed-phone")
			case "trusted context without audio action":
				r = authorizedAudioFixtureRequest(r)
				r.Header.Del("X-NearMitra-Audio")
			}
			w := httptest.NewRecorder()
			(&HTTPServer{}).handleAudioLoopback(w, r)
			if w.Code != http.StatusForbidden {
				t.Fatal("missing trusted context/action did not fail closed")
			}
		})
	}
	if calls.Load() != 0 {
		t.Fatal("an untrusted header or claimed identity opened a provider")
	}
}

func TestAudioAdmissionActualLocalIngressAcceptsOnlyIssuedSession(t *testing.T) {
	isolateAudioAdmission(t)
	fixture := newLocalAuthorityFixture()
	session := fixture.session(t)
	hs := fixture.server()
	source := &admissionLoopbackCapture{device: renderDevice{ID: "resolved-local-output", Name: "Generated output"}}
	var calls atomic.Int32
	openSystemAudioCapture = func(string) (loopbackCapture, error) { calls.Add(1); return source, nil }
	handler := localIngressWithAuthority(http.HandlerFunc(hs.handleAudioLoopback), ingressTestPort, fixture.a.authorized)
	for _, kind := range []string{"missing", "invented", "issued"} {
		t.Run(kind, func(t *testing.T) {
			credential := ""
			if kind == "invented" {
				credential = strings.Repeat("b", 64)
			} else if kind == "issued" {
				credential = session.Token
			}
			r := authorityRequest(http.MethodPost, "/api/audio/loopback", credential)
			r.Header.Set("X-NearMitra-Audio", "loopback")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			want := http.StatusUnauthorized
			if kind == "issued" {
				want = http.StatusOK
			}
			if w.Code != want {
				t.Fatalf("actual local ingress returned %d, want %d", w.Code, want)
			}
		})
	}
	if calls.Load() != 1 || source.closed.Load() != 1 {
		t.Fatal("actual local authority did not admit exactly the issued-session request")
	}
}

func TestAudioAdmissionRejectedStartupPreservesExistingSnapshot(t *testing.T) {
	for _, kind := range []string{"native failure", "observation already active", "wrong resolved endpoint", "cancelled before startup"} {
		t.Run(kind, func(t *testing.T) {
			isolateAudioAdmission(t)
			hs := &HTTPServer{}
			started := time.Now().Add(-time.Minute)
			token := hs.audioState.Start("existing-endpoint", started)
			hs.audioState.Transition(token, audioipc.Active, started.Add(time.Second))
			source := &admissionLoopbackCapture{device: renderDevice{ID: "requested-endpoint", Name: "Generated output"}}
			var calls atomic.Int32
			openSystemAudioCapture = func(string) (loopbackCapture, error) {
				calls.Add(1)
				if kind == "native failure" {
					return nil, errors.New("generated startup failure")
				}
				return source, nil
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if kind == "cancelled before startup" {
				cancel()
			}
			requested := "requested-endpoint"
			if kind == "wrong resolved endpoint" {
				requested = "another-explicit-endpoint"
			}
			w := httptest.NewRecorder()
			hs.handleAudioLoopback(w, audioAdmissionRequest(ctx, requested))
			got := hs.audioState.Snapshot()
			if w.Code != http.StatusServiceUnavailable || !got.Active || got.Session == nil || got.Session.EndpointID != "existing-endpoint" || !got.Session.StartedAt.Equal(started) || got.Session.Activity != audioipc.Active {
				t.Fatal("rejected startup overwrote another active observation")
			}
			wantCalls, wantClosed := int32(1), int32(1)
			if kind == "native failure" {
				wantClosed = 0
			} else if kind == "cancelled before startup" {
				wantCalls, wantClosed = 0, 0
			}
			if calls.Load() != wantCalls || source.closed.Load() != wantClosed {
				t.Fatal("rejected startup did not preserve its exact provider ownership")
			}
		})
	}
}
