package ui

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
)

func workflowReviewWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(time.Second):
		t.Fatal("owned workflow fixture did not settle")
	}
	var zero T
	return zero
}

// The outer bound also catches a Shutdown that incorrectly waits on the
// workflow's publication mutex before it starts observing the caller deadline.
func workflowReviewShutdown(t *testing.T, h *audioWorkflowRuntime, budget time.Duration) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- h.Shutdown(ctx) }()
	select {
	case err := <-result:
		return err
	case <-time.After(budget + 250*time.Millisecond):
		t.Fatal("workflow shutdown ignored its budget or waited on state lock")
	}
	return nil
}

func workflowReviewStop(t *testing.T, h *audioWorkflowRuntime, want error) {
	t.Helper()
	if err := workflowReviewShutdown(t, h, time.Second); !errors.Is(err, want) {
		t.Fatalf("workflow cleanup=%v want=%v", err, want)
	}
}
func workflowReviewPending(t *testing.T, h *audioWorkflowRuntime) {
	t.Helper()
	if err := workflowReviewShutdown(t, h, 20*time.Millisecond); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("unfinished workflow work was reported drained", err)
	}
}
func workflowReviewCancelled(t *testing.T, ctx context.Context) {
	t.Helper()
	workflowReviewWait(t, ctx.Done())
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal("owner/session stop did not cancel readiness context", ctx.Err())
	}
}
func workflowReviewStart(t *testing.T, w *audioReadinessWorkflow) *audioWorkflowRuntime {
	t.Helper()
	h, err := w.StartContext(context.Background())
	if err != nil || h == nil {
		t.Fatal("workflow owner did not bind", err)
	}
	return h
}
func workflowReviewEvent(session string, sequence uint64) audioWorkflowEvent {
	return audioWorkflowEvent{EndpointID: "same-endpoint", SessionID: session, Sequence: sequence, EventAt: time.Now()}
}
func workflowReviewEnable(w *audioReadinessWorkflow, session string) {
	w.startSession(session)
	w.setEnabled(true)
}

func TestAudioWorkflowRuntimeReviewIdleBindAndStoppedAdmission(t *testing.T) {
	var configs, probes atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.readConfig = func() models.AIConfig { configs.Add(1); return models.AIConfig{} }
	h := workflowReviewStart(t, w)
	if w.enabledState() || configs.Load() != 0 || probes.Load() != 0 || len(decisions) != 0 {
		t.Fatal("idle binding enabled workflow or activated a provider")
	}
	workflowReviewStop(t, h, nil)
	workflowReviewEnable(w, "late")
	w.submit(workflowReviewEvent("late", 1))
	waitWorkflow(t, w)
	if configs.Load() != 0 || probes.Load() != 0 || len(decisions) != 0 {
		t.Fatal("stopped workflow acquired future work")
	}
	workflowReviewStop(t, h, nil)
}

func TestAudioWorkflowRuntimeReviewRejectedBindIsFailClosed(t *testing.T) {
	for _, kind := range []string{"nil", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			var probes atomic.Int32
			w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
				probes.Add(1)
				return ai.LocalOllamaObservation{Status: "available"}
			})
			var ctx context.Context
			if kind == "cancelled" {
				parent, cancel := context.WithCancel(context.Background())
				cancel()
				ctx = parent
			}
			if h, err := w.StartContext(ctx); h != nil || err == nil {
				t.Fatal("rejected bind adopted an owner")
			}
			workflowReviewEnable(w, "late")
			w.submit(workflowReviewEvent("late", 1))
			waitWorkflow(t, w)
			if probes.Load() != 0 || len(decisions) != 0 {
				t.Fatal("rejected explicit bind restored legacy unowned execution")
			}
		})
	}
}

func TestAudioWorkflowRuntimeReviewBusyAndOldHandleCannotReplaceOwner(t *testing.T) {
	var probes atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		return ai.LocalOllamaObservation{Status: "available", Reason: "metadata only"}
	})
	first := workflowReviewStart(t, w)
	if h, err := w.StartContext(context.Background()); h != nil || err == nil {
		t.Fatal("busy bind adopted the current owner")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if h, err := w.StartContext(ctx); h != nil || err == nil {
		t.Fatal("cancelled busy attempt adopted current owner")
	}
	workflowReviewEnable(w, "first")
	w.submit(workflowReviewEvent("first", 1))
	getDecision(t, decisions)
	waitWorkflow(t, w)
	workflowReviewStop(t, first, nil)
	second := workflowReviewStart(t, w)
	defer workflowReviewStop(t, second, nil)
	workflowReviewStop(t, first, nil)
	w.startSession("second")
	w.submit(workflowReviewEvent("second", 1))
	if decision := getDecision(t, decisions); decision.SessionID != "second" || probes.Load() != 2 {
		t.Fatal("old handle stopped or relabeled a successor")
	}
}

func TestAudioWorkflowRuntimeReviewBlockedConfigSkipsProbeAndPending(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	var configs, probes atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.readConfig = func() models.AIConfig {
		configs.Add(1)
		close(entered)
		<-release
		return models.AIConfig{OllamaModel: "selected"}
	}
	h := workflowReviewStart(t, w)
	defer func() { unblock(); workflowReviewStop(t, h, nil) }()
	workflowReviewEnable(w, "session")
	w.submit(workflowReviewEvent("session", 1))
	workflowReviewWait(t, entered)
	w.submit(workflowReviewEvent("session", 2))
	workflowReviewPending(t, h)
	if next, err := w.StartContext(context.Background()); next != nil || err == nil {
		t.Fatal("pending native config lost its owner")
	}
	unblock()
	workflowReviewStop(t, h, nil)
	if configs.Load() != 1 || probes.Load() != 0 || len(decisions) != 0 {
		t.Fatal("late config started a probe or queued event after root stop", configs.Load(), probes.Load(), len(decisions))
	}
}

func TestAudioWorkflowRuntimeReviewBlockedProbeRetainsCancellationAndDiscard(t *testing.T) {
	entered, release := make(chan context.Context, 1), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	var configs, probes atomic.Int32
	w, decisions := workflowFixture(func(ctx context.Context, _ models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		entered <- ctx
		<-release
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.readConfig = func() models.AIConfig { configs.Add(1); return models.AIConfig{} }
	h := workflowReviewStart(t, w)
	defer func() { unblock(); workflowReviewStop(t, h, nil) }()
	workflowReviewEnable(w, "session")
	before := time.Now()
	w.submit(workflowReviewEvent("session", 1))
	probeCtx := workflowReviewWait(t, entered)
	if deadline, ok := probeCtx.Deadline(); !ok || deadline.Before(before) || deadline.After(time.Now().Add(3*time.Second)) {
		t.Fatal("existing 3s readiness budget was lost")
	}
	w.submit(workflowReviewEvent("session", 2))
	workflowReviewPending(t, h)
	workflowReviewCancelled(t, probeCtx)
	unblock()
	workflowReviewStop(t, h, nil)
	if configs.Load() != 1 || probes.Load() != 1 || len(decisions) != 0 {
		t.Fatal("stale readiness result or queued work survived stop")
	}
}

func TestAudioWorkflowRuntimeReviewAdmittedEmitRemainsOwned(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		return ai.LocalOllamaObservation{Status: "available", Reason: "metadata only"}
	})
	w.emit = func(d audioWorkflowDecision) { close(entered); <-release; decisions <- d }
	h := workflowReviewStart(t, w)
	defer func() { unblock(); workflowReviewStop(t, h, nil) }()
	workflowReviewEnable(w, "original")
	w.submit(workflowReviewEvent("original", 1))
	workflowReviewWait(t, entered)
	workflowReviewPending(t, h) // Existing publication fence deliberately holds w.mu.
	unblock()
	workflowReviewStop(t, h, nil)
	if d := getDecision(t, decisions); d.SessionID != "original" || d.Sequence != 1 || d.Outcome != "metadata_checks_passed" || len(decisions) != 0 {
		t.Fatal("admitted publication was relabeled or stop fabricated an event", d)
	}
}

func TestAudioWorkflowRuntimeReviewOverflowEmitAndProbeBothRemainOwned(t *testing.T) {
	probeEntered, probeRelease := make(chan context.Context, 1), make(chan struct{})
	emitEntered, emitRelease, submitDone := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var probeOnce, emitOnce sync.Once
	releaseProbe := func() { probeOnce.Do(func() { close(probeRelease) }) }
	releaseEmit := func() { emitOnce.Do(func() { close(emitRelease) }) }
	var probes atomic.Int32
	w, decisions := workflowFixture(func(ctx context.Context, _ models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		probeEntered <- ctx
		<-probeRelease
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.emit = func(d audioWorkflowDecision) { close(emitEntered); <-emitRelease; decisions <- d }
	h := workflowReviewStart(t, w)
	defer func() {
		releaseEmit()
		releaseProbe()
		workflowReviewStop(t, h, nil)
		workflowReviewWait(t, submitDone)
	}()
	workflowReviewEnable(w, "session")
	w.submit(workflowReviewEvent("session", 1))
	probeCtx := workflowReviewWait(t, probeEntered)
	w.submit(workflowReviewEvent("session", 2))
	go func() { defer close(submitDone); w.submit(workflowReviewEvent("session", 3)) }()
	workflowReviewWait(t, emitEntered)
	workflowReviewPending(t, h)
	workflowReviewCancelled(t, probeCtx)
	releaseEmit()
	workflowReviewWait(t, submitDone)
	workflowReviewPending(t, h) // Probe is independently still inside native work.
	releaseProbe()
	workflowReviewStop(t, h, nil)
	if d := getDecision(t, decisions); d.Sequence != 3 || d.Outcome != "readiness_unknown" || probes.Load() != 1 || len(decisions) != 0 {
		t.Fatal("overflow was queued behind probe or root stop fabricated stale work", d, probes.Load())
	}
}

func TestAudioWorkflowRuntimeReviewSameSessionIDEpochDoesNotReuseOldResult(t *testing.T) {
	entered, release := make(chan context.Context, 1), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	var reads, probes atomic.Int32
	w, decisions := workflowFixture(func(ctx context.Context, cfg models.AIConfig) ai.LocalOllamaObservation {
		if probes.Add(1) == 1 {
			entered <- ctx
			<-release
		}
		return ai.LocalOllamaObservation{Status: "available", Reason: "metadata only", Model: cfg.OllamaModel}
	})
	w.readConfig = func() models.AIConfig {
		if reads.Add(1) == 1 {
			return models.AIConfig{OllamaModel: "old"}
		}
		return models.AIConfig{OllamaModel: "new"}
	}
	h := workflowReviewStart(t, w)
	defer func() { unblock(); workflowReviewStop(t, h, nil) }()
	workflowReviewEnable(w, "reused")
	old := workflowReviewEvent("reused", 1)
	w.submit(old)
	oldCtx := workflowReviewWait(t, entered)
	w.endSession("reused")
	w.startSession("reused")
	fresh := workflowReviewEvent("reused", 1)
	fresh.EventAt = old.EventAt.Add(time.Second)
	w.submit(fresh)
	workflowReviewCancelled(t, oldCtx)
	unblock()
	d := getDecision(t, decisions)
	waitWorkflow(t, w)
	workflowReviewStop(t, h, nil)
	if d.EndpointID != fresh.EndpointID || d.SessionID != fresh.SessionID || d.Sequence != 1 || !d.EventAt.Equal(fresh.EventAt) || d.Model != "new" || reads.Load() != 2 || probes.Load() != 2 || len(decisions) != 0 {
		t.Fatal("old epoch/model decision was reused for same endpoint/session ID", d)
	}
}

func TestAudioWorkflowRuntimeReviewRebindCannotAdoptOldSession(t *testing.T) {
	var probes atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		return ai.LocalOllamaObservation{Status: "available"}
	})
	old := workflowReviewStart(t, w)
	workflowReviewEnable(w, "same-session")
	w.submit(workflowReviewEvent("same-session", 1))
	getDecision(t, decisions)
	waitWorkflow(t, w)
	workflowReviewStop(t, old, nil)
	current := workflowReviewStart(t, w)
	defer workflowReviewStop(t, current, nil)
	w.submit(workflowReviewEvent("same-session", 2))
	waitWorkflow(t, w)
	w.setEnabled(false)
	w.setEnabled(true)
	w.submit(workflowReviewEvent("same-session", 3))
	waitWorkflow(t, w)
	if probes.Load() != 1 || len(decisions) != 0 {
		t.Fatal("new runtime adopted an old capture through event/toggle")
	}
	w.startSession("same-session")
	fresh := workflowReviewEvent("same-session", 1)
	w.submit(fresh)
	d := getDecision(t, decisions)
	waitWorkflow(t, w)
	if probes.Load() != 2 || !d.EventAt.Equal(fresh.EventAt) || len(decisions) != 0 {
		t.Fatal("fresh capture did not establish its own owner", d)
	}
}

func TestAudioWorkflowRuntimeReviewWorkerPanicsAreStaticTerminalFaults(t *testing.T) {
	for _, stage := range []string{"config", "probe", "emit"} {
		t.Run(stage, func(t *testing.T) {
			entered := make(chan struct{})
			w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
				if stage == "probe" {
					close(entered)
					panic("PRIVATE workflow probe")
				}
				return ai.LocalOllamaObservation{Status: "available"}
			})
			if stage == "config" {
				w.readConfig = func() models.AIConfig { close(entered); panic("PRIVATE workflow config") }
			}
			if stage == "emit" {
				w.emit = func(audioWorkflowDecision) { close(entered); panic("PRIVATE workflow emit") }
			}
			h := workflowReviewStart(t, w)
			defer workflowReviewStop(t, h, errAudioWorkflowFault)
			workflowReviewEnable(w, "session")
			w.submit(workflowReviewEvent("session", 1))
			workflowReviewWait(t, entered)
			err := workflowReviewShutdown(t, h, time.Second)
			if err != errAudioWorkflowFault || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("worker panic was lost or leaked", err)
			}
			if next, err := w.StartContext(context.Background()); next != nil || err != errAudioWorkflowFault {
				t.Fatal("faulted workflow permitted replacement", err)
			}
			if !w.mu.TryLock() {
				t.Fatal("worker panic stranded the workflow state mutex")
			}
			w.mu.Unlock()
			if len(decisions) != 0 {
				t.Fatal("panic fabricated a readiness decision")
			}
		})
	}
}

func TestAudioWorkflowRuntimeReviewOverflowPanicRetainsOtherNativeWork(t *testing.T) {
	entered, release := make(chan context.Context, 1), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	w, decisions := workflowFixture(func(ctx context.Context, _ models.AIConfig) ai.LocalOllamaObservation {
		entered <- ctx
		<-release
		return ai.LocalOllamaObservation{Status: "available"}
	})
	w.emit = func(audioWorkflowDecision) { panic("PRIVATE overflow emit") }
	h := workflowReviewStart(t, w)
	defer func() { unblock(); workflowReviewStop(t, h, errAudioWorkflowFault) }()
	workflowReviewEnable(w, "session")
	w.submit(workflowReviewEvent("session", 1))
	probeCtx := workflowReviewWait(t, entered)
	w.submit(workflowReviewEvent("session", 2))
	func() { defer func() { _ = recover() }(); w.submit(workflowReviewEvent("session", 3)) }()
	workflowReviewPending(t, h)
	workflowReviewCancelled(t, probeCtx)
	unblock()
	workflowReviewStop(t, h, errAudioWorkflowFault)
	if !w.mu.TryLock() {
		t.Fatal("overflow panic stranded publication mutex")
	}
	w.mu.Unlock()
	if len(decisions) != 0 {
		t.Fatal("overflow panic published queued/stale decision")
	}
}

func TestAudioWorkflowRuntimeReviewThousandIdleCyclesHaveNoProviderWork(t *testing.T) {
	var configs, probes atomic.Int32
	w, decisions := workflowFixture(func(context.Context, models.AIConfig) ai.LocalOllamaObservation {
		probes.Add(1)
		return ai.LocalOllamaObservation{}
	})
	w.readConfig = func() models.AIConfig { configs.Add(1); return models.AIConfig{} }
	for i := 0; i < 1000; i++ {
		h := workflowReviewStart(t, w)
		workflowReviewStop(t, h, nil)
	}
	if configs.Load() != 0 || probes.Load() != 0 || len(decisions) != 0 || w.enabledState() {
		t.Fatal("idle lifecycle created readiness work or enabled workflow")
	}
}

func TestAudioWorkflowRuntimeReviewFullCapacityCannotBlockInvalidation(t *testing.T) {
	for _, mode := range []string{"disable", "end", "wrong-old-end"} {
		t.Run(mode, func(t *testing.T) {
			entered, release := make(chan context.Context, 1), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			w, decisions := workflowFixture(func(ctx context.Context, _ models.AIConfig) ai.LocalOllamaObservation {
				entered <- ctx
				<-release
				return ai.LocalOllamaObservation{Status: "available"}
			})
			h := workflowReviewStart(t, w)
			var held []*audioWorkflowOperation
			defer func() {
				unblock()
				for _, op := range held {
					op.done()
				}
				workflowReviewStop(t, h, nil)
			}()
			workflowReviewEnable(w, "current-session")
			w.submit(workflowReviewEvent("current-session", 1))
			probeCtx := workflowReviewWait(t, entered)
			for i := 0; i < audioWorkflowOperationLimit-1; i++ {
				op, err := w.beginOperation()
				if err != nil {
					t.Fatal("could not establish capacity fixture", i, err)
				}
				held = append(held, op)
			}
			if op, err := w.beginOperation(); op != nil || err == nil {
				if op != nil {
					op.done()
				}
				t.Fatal("capacity fixture did not exhaust normal admissions")
			}
			if mode == "wrong-old-end" {
				w.mu.Lock()
				sessionCtx := w.ctx
				w.mu.Unlock()
				w.endSession("old-session")
				if sessionCtx.Err() != nil || probeCtx.Err() != nil {
					t.Fatal("old capture cleanup cancelled current session")
				}
			}
			if mode == "disable" {
				w.setEnabled(false)
			} else {
				w.endSession("current-session")
			}
			// Invalidation must work before root shutdown cancels anything.
			workflowReviewCancelled(t, probeCtx)
			unblock()
			waitWorkflow(t, w)
			if len(decisions) != 0 {
				t.Fatal("capacity pressure allowed a decision after disable/end")
			}
		})
	}
}
