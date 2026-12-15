package ui

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
)

func startWorkflowHTTP(t *testing.T, hs *HTTPServer) (*localHTTPRun, string) {
	t.Helper()
	var address string
	run, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err == nil {
			address = l.Addr().String()
		}
		return l, err
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return run, address
}

func stopWorkflowHTTP(t *testing.T, run *localHTTPRun) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := run.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestAudioWorkflowHTTPPureBindingAndHeadlessSkip(t *testing.T) {
	for _, headless := range []bool{false, true} {
		t.Run(map[bool]string{true: "resource-only", false: "desktop"}[headless], func(t *testing.T) {
			var calls atomic.Int32
			hs := &HTTPServer{resourceMode: headless}
			if !headless {
				w, _ := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
					calls.Add(1)
					return ai.LocalOllamaObservation{}
				})
				w.readConfig = func() models.AIConfig { calls.Add(1); return models.AIConfig{} }
				w.emit = func(audioWorkflowDecision) { calls.Add(1) }
				hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
			}
			run, _ := startWorkflowHTTP(t, hs)
			defer stopWorkflowHTTP(t, run)
			if headless {
				if run.workflow != nil || hs.audioWorkflow != nil {
					t.Fatal("resource-only mode created audio workflow")
				}
			} else if run.workflow == nil || hs.audioWorkflow.enabledState() {
				t.Fatal("desktop bind omitted owner or enabled workflow")
			}
			stopWorkflowHTTP(t, run)
			if calls.Load() != 0 {
				t.Fatal("binding/shutdown activated a provider or emitted a decision")
			}
		})
	}
}

func TestAudioWorkflowHTTPPreCancelledHasNoChild(t *testing.T) {
	hs := &HTTPServer{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var binds atomic.Int32
	run, err := hs.startLocalHTTP(ctx, &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) { binds.Add(1); return nil, errors.New("must not bind") }, 0)
	if run != nil || !errors.Is(err, context.Canceled) || hs.audioWorkflow != nil || binds.Load() != 0 {
		t.Fatal("cancelled HTTP start created child or listener", err)
	}
}

func TestAudioWorkflowHTTPFailedBindDrainsChild(t *testing.T) {
	hs := &HTTPServer{}
	run, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) { return nil, errors.New("synthetic bind failure") }, 0)
	if err == nil || run == nil || run.workflow == nil {
		t.Fatal("partial startup did not retain child", err)
	}
	localHostTestWait(t, run.Done())
	stopWorkflowHTTP(t, run)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := run.workflow.Shutdown(ctx); err != nil {
		t.Fatal("failed startup child did not drain", err)
	}
}

func TestAudioWorkflowHTTPBusyAttemptCannotStopExistingChild(t *testing.T) {
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		return ai.LocalOllamaObservation{Status: "available", Reason: "synthetic metadata only"}
	})
	hs := &HTTPServer{}
	hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
	run, _ := startWorkflowHTTP(t, hs)
	defer stopWorkflowHTTP(t, run)
	var binds atomic.Int32
	other, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) { binds.Add(1); return nil, errors.New("must not bind") }, 0)
	if other != nil || err != errLocalHTTPStarted || binds.Load() != 0 {
		t.Fatal("busy HTTP attempt adopted old owner", err)
	}
	w.startSession("synthetic")
	w.setEnabled(true)
	w.submit(audioWorkflowEvent{SessionID: "synthetic", EndpointID: "endpoint", Sequence: 1, EventAt: time.Now()})
	if d := getDecision(t, decisions); d.SessionID != "synthetic" {
		t.Fatal("old child stopped or changed session", d)
	}
	w.endSession("synthetic")
}

func TestAudioWorkflowHTTPShutdownJoinsBlockedConfig(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	var probes, emits atomic.Int32
	w, _ := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.readConfig = func() models.AIConfig { close(entered); <-release; return models.AIConfig{} }
	w.emit = func(audioWorkflowDecision) { emits.Add(1) }
	hs := &HTTPServer{}
	hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
	run, address := startWorkflowHTTP(t, hs)
	defer func() { unblock(); stopWorkflowHTTP(t, run) }()
	w.startSession("synthetic")
	w.setEnabled(true)
	w.submit(audioWorkflowEvent{SessionID: "synthetic", EndpointID: "endpoint", Sequence: 1, EventAt: time.Now()})
	localHostTestWait(t, entered)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	err := run.Shutdown(ctx)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("HTTP stopped before actual workflow completion", err)
	}
	select {
	case <-run.Done():
		t.Fatal("pending child was detached")
	default:
	}
	unblock()
	stopWorkflowHTTP(t, run)
	if probes.Load() != 0 || emits.Load() != 0 {
		t.Fatal("late config launched probe/decision after root cancellation")
	}
	l, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("completed runtime retained listener", err)
	}
	l.Close()
}

func TestAudioWorkflowHTTPChildFailureDoesNotAdoptOtherOwner(t *testing.T) {
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		return ai.LocalOllamaObservation{Status: "available"}
	})
	owner, err := w.StartContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := owner.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	hs := &HTTPServer{}
	hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
	var binds atomic.Int32
	run, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) { binds.Add(1); return nil, errors.New("must not bind") }, 0)
	if err == nil || run == nil || run.workflow != nil || binds.Load() != 0 {
		t.Fatal("HTTP startup adopted or ignored another workflow owner", err)
	}
	localHostTestWait(t, run.Done())
	w.startSession("original")
	w.setEnabled(true)
	w.submit(audioWorkflowEvent{SessionID: "original", EndpointID: "endpoint", Sequence: 1, EventAt: time.Now()})
	if d := getDecision(t, decisions); d.SessionID != "original" {
		t.Fatal("failed HTTP attempt stopped another owner")
	}
	w.endSession("original")
}
