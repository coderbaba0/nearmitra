package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
)

func primaryWorkflowWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(time.Second):
		t.Fatal("workflow fixture did not finish")
	}
	var zero T
	return zero
}

func primaryWorkflowStop(t *testing.T, h *audioWorkflowRuntime, want error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); !errors.Is(err, want) {
		t.Fatalf("workflow shutdown=%v want=%v", err, want)
	}
}

func TestAudioWorkflowRuntimePrimaryFinalSlotHandsOffToWorker(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		close(entered)
		<-release
		return ai.LocalOllamaObservation{Status: "available"}
	})
	h, err := w.StartContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var holders []*audioWorkflowOperation
	defer func() {
		unblock()
		for _, op := range holders {
			op.done()
		}
		primaryWorkflowStop(t, h, nil)
	}()
	w.startSession("selected-session")
	w.setEnabled(true)
	for i := 0; i < audioWorkflowOperationLimit-1; i++ {
		op, err := w.beginOperation()
		if err != nil {
			t.Fatal(err)
		}
		holders = append(holders, op)
	}
	w.submit(audioWorkflowEvent{SessionID: "selected-session", Sequence: 1, EventAt: time.Now()})
	primaryWorkflowWait(t, entered)
	w.lifeMu.Lock()
	active := w.activeOps
	w.lifeMu.Unlock()
	if active != audioWorkflowOperationLimit {
		t.Fatal("worker lost or duplicated the final admission lease", active)
	}
	if op, err := w.beginOperation(); op != nil || err != errAudioWorkflowBusy {
		if op != nil {
			op.done()
		}
		t.Fatal("workflow admission was not bounded", err)
	}
	stopCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := h.Shutdown(stopCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("blocked probe was detached from root ownership", err)
	}
	if next, err := w.StartContext(context.Background()); next != nil || err != errAudioWorkflowBusy {
		t.Fatal("pending worker admitted a replacement owner", err)
	}
	for _, op := range holders {
		op.done()
	}
	unblock()
	primaryWorkflowStop(t, h, nil)
	if len(decisions) != 0 {
		t.Fatal("cancelled root published a late readiness decision")
	}
}

func TestAudioWorkflowRuntimePrimaryBindingCannotAdoptOldSession(t *testing.T) {
	var cfgCalls, probeCalls atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		probeCalls.Add(1)
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.readConfig = func() models.AIConfig { cfgCalls.Add(1); return models.AIConfig{} }
	w.startSession("same-session") // Existing unbound facade does not grant a root ownership.
	w.setEnabled(true)
	h, err := w.StartContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	w.submit(audioWorkflowEvent{SessionID: "same-session", Sequence: 1})
	if cfgCalls.Load() != 0 || probeCalls.Load() != 0 || len(decisions) != 0 {
		t.Fatal("pure binding adopted an unowned session")
	}
	w.startSession("same-session")
	w.submit(audioWorkflowEvent{SessionID: "same-session", Sequence: 1})
	primaryWorkflowWait(t, decisions)
	waitWorkflow(t, w)
	primaryWorkflowStop(t, h, nil)
	next, err := w.StartContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer primaryWorkflowStop(t, next, nil)
	primaryWorkflowStop(t, h, nil)
	w.submit(audioWorkflowEvent{SessionID: "same-session", Sequence: 2})
	if next.ctx.Err() != nil || cfgCalls.Load() != 1 || probeCalls.Load() != 1 {
		t.Fatal("old handle or capture session affected the later root")
	}
	w.startSession("same-session")
	w.submit(audioWorkflowEvent{SessionID: "same-session", Sequence: 1})
	primaryWorkflowWait(t, decisions)
	waitWorkflow(t, w)
	if cfgCalls.Load() != 2 || probeCalls.Load() != 2 {
		t.Fatal("fresh session did not establish its own root binding")
	}
}

type workflowPrimaryPanicContext struct{ context.Context }

func (workflowPrimaryPanicContext) Done() <-chan struct{} { panic("PRIVATE workflow context fixture") }

func TestAudioWorkflowRuntimePrimaryConstructorPanicRetainsFault(t *testing.T) {
	w, _ := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		t.Fatal("constructor invoked metadata provider")
		return ai.LocalOllamaObservation{}
	})
	func() {
		defer func() { _ = recover() }()
		_, _ = w.StartContext(workflowPrimaryPanicContext{context.Background()})
	}()
	w.lifeMu.Lock()
	h, active := w.owner, w.activeOps
	w.lifeMu.Unlock()
	if h == nil || active != 0 {
		t.Fatal("partial context construction lost its exact owner")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); err != errAudioWorkflowFault || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("constructor fault was lost or disclosed", err)
	}
	if next, err := w.StartContext(context.Background()); next != nil || err != errAudioWorkflowFault {
		t.Fatal("faulted constructor admitted another root", err)
	}
}

func TestAudioWorkflowRuntimePrimaryCancellationBridgeJoinsActualCallback(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	entered, release, joined := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	bridge := audioWorkflowBridgeCancellation(parent, func() { close(entered); <-release })
	defer func() { cancel(); unblock(); primaryWorkflowWait(t, joined) }()
	cancel()
	primaryWorkflowWait(t, entered)
	go func() { bridge.join(); close(joined) }()
	select {
	case <-joined:
		t.Fatal("AfterFunc stop(false) was mistaken for completed cancellation")
	case <-time.After(15 * time.Millisecond):
	}
	unblock()
	primaryWorkflowWait(t, joined)
}

func TestAudioWorkflowRuntimePrimaryBusyDisableReportsFailureAndCancelsProbe(t *testing.T) {
	entered, release := make(chan context.Context, 1), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	w, decisions := workflowFixture(func(ctx context.Context, _ models.AIConfig) ai.LocalOllamaObservation {
		entered <- ctx
		<-release
		return ai.LocalOllamaObservation{Status: "available"}
	})
	h, err := w.StartContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var holders []*audioWorkflowOperation
	defer func() {
		unblock()
		for _, op := range holders {
			op.done()
		}
		primaryWorkflowStop(t, h, nil)
	}()
	w.startSession("selected-session")
	w.setEnabled(true)
	w.submit(audioWorkflowEvent{SessionID: "selected-session", Sequence: 1})
	probeCtx := primaryWorkflowWait(t, entered)
	for i := 0; i < audioWorkflowOperationLimit-1; i++ {
		op, err := w.beginOperation()
		if err != nil {
			t.Fatal(err)
		}
		holders = append(holders, op)
	}
	hs := &HTTPServer{}
	hs.audioWorkflowOnce.Do(func() { hs.audioWorkflow = w })
	request := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/audio/activity-workflow", strings.NewReader(`{"enabled":false}`))
		r.Header.Set("X-NearMitra-Workflow", "local-ollama")
		response := httptest.NewRecorder()
		hs.handleAudioActivityWorkflow(response, r)
		return response
	}
	response := request()
	if response.Code != 503 || !w.enabledState() || h.ctx.Err() != nil {
		t.Fatal("busy disable claimed a preference change or stopped the root", response.Code, response.Body.String())
	}
	select {
	case <-probeCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("busy disable failed to invalidate the current probe")
	}
	for _, op := range holders {
		op.done()
	}
	response = request()
	var state map[string]bool
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &state) != nil || state["enabled"] || w.enabledState() {
		t.Fatal("retry did not preserve the ordinary disabled response", response.Code, response.Body.String())
	}
	unblock()
	primaryWorkflowStop(t, h, nil)
	if len(decisions) != 0 {
		t.Fatal("cancelled busy disable produced a late decision")
	}
}

func TestAudioWorkflowRuntimePrimaryInvalidationCannotAdoptReboundOwner(t *testing.T) {
	for _, action := range []string{"disable", "end"} {
		t.Run(action, func(t *testing.T) {
			var probes atomic.Int32
			w, _ := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
				probes.Add(1)
				return ai.LocalOllamaObservation{}
			})
			old, err := w.StartContext(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			var next *audioWorkflowRuntime
			defer func() {
				primaryWorkflowStop(t, old, nil)
				if next != nil {
					primaryWorkflowStop(t, next, nil)
				}
			}()
			w.startSession("same-session")
			w.setEnabled(true)
			w.lifeMu.Lock()
			binding := *w.cancelBinding
			original := binding.cancel
			binding.cancel = func() {
				original()
				primaryWorkflowStop(t, old, nil)
				var err error
				next, err = w.StartContext(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				w.startSession("same-session")
				if !w.setEnabled(true) {
					t.Fatal("successor could not retain its enabled state")
				}
			}
			w.cancelBinding = &binding
			w.lifeMu.Unlock()
			if action == "disable" {
				if w.setEnabled(false) {
					t.Fatal("old disable adopted the rebound owner")
				}
			} else {
				w.endSession("same-session")
			}
			w.mu.Lock()
			currentOwner, session, sessionCtx := w.sessionOwner, w.session, w.ctx
			w.mu.Unlock()
			if next == nil || currentOwner != next || session != "same-session" || sessionCtx.Err() != nil || !w.enabledState() || next.ctx.Err() != nil || probes.Load() != 0 {
				t.Fatal("old invalidation changed its successor's session/preference")
			}
		})
	}
}
