package ui

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
)

func TestP6LauncherRollbackCancelsRootBeforeBlockedHostJoin(t *testing.T) {
	f := newIncomingMediaFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	f.m.timerFactory = func(time.Duration) incomingMediaTimer {
		close(entered)
		<-release
		return &testIncomingTimer{tick: make(chan time.Time)}
	}
	f.attach(t)
	f.offer(t)
	localHostTestWait(t, entered)
	hs := &HTTPServer{}
	hs.incomingMediaOnce.Do(func() { hs.mediaAuthorization = f.m })
	launcher := &AppLauncher{httpServer: hs}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	launcher.SetShutdownRequest(cancel)
	done := make(chan error, 1)
	go func() { done <- launcher.RunContext(ctx) }()
	// Release even when the RED assertion fails; leave no blocked test worker.
	defer func() {
		close(release)
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("test startup cleanup did not complete")
		}
	}()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("launcher rollback joined host before notifying root siblings")
	}
	if hs.localHTTPRun() == nil || hs.localHTTPRun().background == nil {
		t.Fatal("failed startup lost partial child")
	}
	select {
	case err := <-done:
		done <- err
		t.Fatal("blocked timer reported complete", err)
	default:
	}
}

func TestP6CombinedHostCancelsWorkflowMediaAndNativeBeforeDrain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probeEntered, probeRelease := make(chan struct{}), make(chan struct{})
	w, decisions := workflowFixture(func(ctx context.Context, _ models.AIConfig) ai.LocalOllamaObservation {
		close(probeEntered)
		<-ctx.Done()
		<-probeRelease
		return ai.LocalOllamaObservation{Status: "available"}
	})
	hs := &HTTPServer{}
	hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
	m := hs.incomingMedia()
	m.policy = func() models.StreamingSecurityConfig {
		return models.StreamingSecurityConfig{AllowCamera: true, AllowAudio: true}
	}
	m.peerCurrent = func(incomingMediaBinding) bool { return true }
	var notices atomic.Int32
	m.notifyContext = func(context.Context, incomingMediaBinding, string, string) { notices.Add(1) }
	nativeEntered, nativeRelease := make(chan struct{}), make(chan struct{})
	p := nfcTestPorts(func() (map[string]interface{}, error) {
		close(nativeEntered)
		<-nativeRelease
		return map[string]interface{}{"tag_id": "MUST-DISCARD"}, nil
	})
	p.timeout = time.Hour
	var run *localHTTPRun
	var address string
	host, err := startLocalServiceHost(ctx, []localServiceStage{
		{name: "HTTP", start: func(parent context.Context) (io.Closer, error) {
			var err error
			run, err = hs.startLocalHTTP(parent, &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hs.handleIOTNFCReadWith(w, r, p) })}, func() (net.Listener, error) {
				l, e := net.Listen("tcp", "127.0.0.1:0")
				if e == nil {
					address = l.Addr().String()
				}
				return l, e
			}, 0)
			if run == nil {
				return nil, err
			}
			return localServiceCloser(func() error { return run.Shutdown(context.Background()) }), err
		}},
		{name: "synthetic-IPC", start: func(parent context.Context) (io.Closer, error) {
			return localServiceCloser(func() error {
				if parent.Err() == nil {
					t.Error("IPC drained before group cancellation")
				}
				return nil
			}), nil
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		close(probeRelease)
		close(nativeRelease)
		if err := host.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	}()
	w.startSession("combined-session")
	w.setEnabled(true)
	w.submit(audioWorkflowEvent{SessionID: "combined-session", EndpointID: "resolved-endpoint", Sequence: 1, EventAt: time.Now()})
	localHostTestWait(t, probeEntered)
	attached, err := m.action(incomingMediaAction{Action: "attach"})
	if err != nil {
		t.Fatal(err)
	}
	b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer", DiscoverySession: 1}
	if err = m.offer(b, models.WireHeader{Type: "stream_offer", SenderID: "peer", StreamType: "camera", SDP: incomingTestSDP("recvonly", "recvonly")}); err != nil {
		t.Fatal(err)
	}
	if attached.UIID == "" || m.request.State != "pending" {
		t.Fatal("media fixture not pending")
	}
	requestCtx := m.request.ctx
	response := make(chan bool, 1)
	go func() {
		late := false
		res, e := http.Post("http://"+address, "application/json", nil)
		if e == nil {
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			late = strings.Contains(string(body), "MUST-DISCARD")
		}
		response <- late
	}()
	localHostTestWait(t, nativeEntered)
	backgroundExpectPending(t, host.Shutdown)
	if requestCtx.Err() == nil || run.Context().Err() == nil || run.workflow.ctx.Err() == nil || run.background.ctx.Err() == nil {
		t.Fatal("one blocked native job prevented sibling cancellation")
	}
	m.mu.Lock()
	closed := m.request.State == "closed"
	m.mu.Unlock()
	if !closed || notices.Load() != 0 {
		t.Fatal("root cleanup did not silently revoke media")
	}
	select {
	case <-decisions:
		t.Fatal("stale workflow decision published")
	default:
	}
	select {
	case late := <-response:
		if late {
			t.Fatal("late UID published")
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled HTTP request did not return independently of native read")
	}
	if _, err = m.action(incomingMediaAction{Action: "attach"}); err == nil {
		t.Fatal("stopped owner admitted media")
	}
	if _, err = run.background.acquire(localNFCReadTask); err == nil {
		t.Fatal("stopped owner admitted native job")
	}
}

func TestP6ThousandHTTPMediaWorkflowOwnersWithoutActivation(t *testing.T) {
	var providerCalls atomic.Int32
	for i := 0; i < 1000; i++ {
		w, _ := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
			providerCalls.Add(1)
			return ai.LocalOllamaObservation{}
		})
		w.readConfig = func() models.AIConfig { providerCalls.Add(1); return models.AIConfig{} }
		hs := &HTTPServer{}
		hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
		run, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") }, 0)
		if err != nil {
			t.Fatal(i, err)
		}
		if run.workflow == nil || run.background == nil || hs.mediaAuthorization == nil {
			t.Fatal("missing actual child")
		}
		if err = run.Shutdown(context.Background()); err != nil {
			t.Fatal(i, err)
		}
		if hs.mediaAuthorization.request != nil || hs.audioState.Snapshot().Active || w.enabledState() {
			t.Fatal("idle lifecycle activated source")
		}
	}
	if providerCalls.Load() != 0 {
		t.Fatal("lifecycle triggered provider", providerCalls.Load())
	}
}

func TestP6HeadlessSnapshotDoesNotCreateDesktopBackgroundOwners(t *testing.T) {
	hs, _, _, _ := runtimeCommandFixture(t)
	for i := 0; i < 1000; i++ {
		hs.resourceWorkspace().Snapshot()
		hs.audioObservation()
		hs.replayState.Snapshot()
	}
	if hs.audioWorkflow != nil || hs.mediaAuthorization != nil || hs.backgroundRuntime() != nil || hs.resourceScaleState != nil || hs.extensionDiscovery != nil {
		t.Fatal("saved reads initialized a live provider")
	}
	w := httptest.NewRecorder()
	hs.resourceOnlyRoutes().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/iot/nfc-read", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
