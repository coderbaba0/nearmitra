package ui

import (
	"context"
	"errors"
	"sync"
)

const audioWorkflowOperationLimit = 64

var (
	errAudioWorkflowContext = errors.New("audio workflow requires a context")
	errAudioWorkflowBusy    = errors.New("audio workflow is starting, active or draining")
	errAudioWorkflowStopped = errors.New("audio workflow is stopped")
	errAudioWorkflowFault   = errors.New("audio workflow cleanup failed; review is required")
)

// One state-local owner retains the workflow's calls and worker. It never starts
// a capture, changes enabled state or probes configuration/model availability.
type audioWorkflowRuntime struct {
	w                 *audioReadinessWorkflow
	ctx               context.Context
	cancel            context.CancelFunc
	root              context.Context
	rootCancel        context.CancelFunc
	parentBridge      *audioWorkflowCancelBridge
	wg                sync.WaitGroup // Admission and closing are fenced by w.lifeMu.
	done              chan struct{}
	starting, closing bool  // w.lifeMu
	err               error // w.lifeMu
}

type audioWorkflowOperation struct {
	w          *audioReadinessWorkflow
	run        *audioWorkflowRuntime
	ctx        context.Context
	cancel     context.CancelFunc
	rootBridge *audioWorkflowCancelBridge
	once       sync.Once
}

// Published only after the complete session/epoch mutation under w.mu. The
// immutable target prevents a delayed invalidation from cancelling a successor.
type audioWorkflowSessionBinding struct {
	run     *audioWorkflowRuntime
	session string
	epoch   uint64
	cancel  context.CancelFunc
}

// The caller holds w.mu. Lifetime never enters the state mutex in reverse.
func (w *audioReadinessWorkflow) publishSessionCancellationLocked() {
	w.lifeMu.Lock()
	if w.session == "" || w.cancel == nil {
		w.cancelBinding = nil
	} else {
		w.cancelBinding = &audioWorkflowSessionBinding{run: w.sessionOwner, session: w.session, epoch: w.epoch, cancel: w.cancel}
	}
	w.lifeMu.Unlock()
}

// Stop/disable must invalidate a current probe even when ordinary ingress is
// saturated. This signals a captured context only; it does not admit provider
// work, mutate desired enabled state or claim that a callback has completed.
func (w *audioReadinessWorkflow) cancelCurrentSession(id string, anySession bool) (*audioWorkflowSessionBinding, *audioWorkflowRuntime) {
	w.lifeMu.Lock()
	owner := w.owner
	binding := w.cancelBinding
	var cancel context.CancelFunc
	if binding != nil && binding.run == w.owner && (anySession || binding.session == id) {
		cancel = binding.cancel
	} else {
		binding = nil
	}
	w.lifeMu.Unlock()
	if cancel != nil {
		cancel()
	}
	return binding, owner
}

type audioWorkflowCancelBridge struct {
	stop func() bool
	done chan struct{}
}

func audioWorkflowBridgeCancellation(parent context.Context, cancel context.CancelFunc) *audioWorkflowCancelBridge {
	b := &audioWorkflowCancelBridge{done: make(chan struct{})}
	b.stop = context.AfterFunc(parent, func() { defer close(b.done); cancel() })
	return b
}

func (b *audioWorkflowCancelBridge) join() {
	if b != nil && !b.stop() {
		<-b.done
	}
}

// StartContext is a pure binding. An unsuccessful explicit bind cannot silently
// restore legacy unowned execution or return someone else's active handle.
func (w *audioReadinessWorkflow) StartContext(parent context.Context) (*audioWorkflowRuntime, error) {
	var parentErr error
	if parent != nil {
		parentErr = parent.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.lifeMu.Lock()
	w.managed = true
	if old := w.owner; old != nil {
		select {
		case <-old.done:
			if old.err != nil {
				w.lifeMu.Unlock()
				cancel()
				return nil, old.err
			}
		default:
			w.lifeMu.Unlock()
			cancel()
			return nil, errAudioWorkflowBusy
		}
	}
	if w.activeOps != 0 {
		w.lifeMu.Unlock()
		cancel()
		return nil, errAudioWorkflowBusy
	}
	if parent == nil {
		w.lifeMu.Unlock()
		cancel()
		return nil, errAudioWorkflowContext
	}
	if parentErr != nil {
		w.lifeMu.Unlock()
		cancel()
		return nil, parentErr
	}
	h := &audioWorkflowRuntime{w: w, ctx: ctx, cancel: cancel, done: make(chan struct{}), starting: true}
	h.wg.Add(1) // Retain partial context construction until its actual return.
	w.owner = h
	w.lifeMu.Unlock()
	go h.finish()
	ready := false
	defer func() {
		if !ready {
			h.fault()
		}
		h.wg.Done()
	}()
	h.root, h.rootCancel = context.WithCancel(parent)
	h.parentBridge = audioWorkflowBridgeCancellation(h.root, cancel)
	if h.root.Err() != nil {
		cancel()
	}
	w.lifeMu.Lock()
	h.starting = false
	w.lifeMu.Unlock()
	ready = true
	if err := h.ctx.Err(); err != nil {
		return h, err
	}
	return h, nil
}

func (h *audioWorkflowRuntime) finish() {
	<-h.ctx.Done()
	h.w.lifeMu.Lock()
	h.closing = true
	h.w.lifeMu.Unlock()
	h.wg.Wait()
	h.parentBridge.join()
	if h.rootCancel != nil {
		h.rootCancel()
	}
	close(h.done)
}

func (h *audioWorkflowRuntime) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errAudioWorkflowContext
	}
	if h == nil {
		return nil
	}
	h.cancel() // Does not acquire the state mutex, even when emit is blocked.
	select {
	case <-h.done:
		return h.result()
	default:
	}
	select {
	case <-h.done:
		return h.result()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *audioWorkflowRuntime) result() error {
	h.w.lifeMu.Lock()
	defer h.w.lifeMu.Unlock()
	return h.err
}

func (h *audioWorkflowRuntime) fault() {
	if h == nil {
		return
	}
	h.w.lifeMu.Lock()
	h.err = errAudioWorkflowFault
	h.w.lifeMu.Unlock()
	h.cancel()
}

func (w *audioReadinessWorkflow) beginOperation(expectedOwner ...*audioWorkflowRuntime) (*audioWorkflowOperation, error) {
	w.lifeMu.Lock()
	h := w.owner
	if len(expectedOwner) != 0 && h != expectedOwner[0] {
		w.lifeMu.Unlock()
		return nil, errAudioWorkflowStopped
	}
	if w.managed && (h == nil || h.starting || h.closing || h.err != nil || h.ctx.Err() != nil || h.root.Err() != nil) {
		w.lifeMu.Unlock()
		return nil, errAudioWorkflowStopped
	}
	if w.activeOps >= audioWorkflowOperationLimit {
		w.lifeMu.Unlock()
		return nil, errAudioWorkflowBusy
	}
	op := &audioWorkflowOperation{w: w, run: h}
	w.activeOps++
	if h != nil {
		h.wg.Add(1)
	}
	w.lifeMu.Unlock()
	ready := false
	defer func() {
		if !ready {
			p := recover()
			if p != nil {
				op.fault()
			}
			op.done()
			if p != nil {
				panic(p)
			}
		}
	}()
	if h != nil {
		op.ctx, op.cancel = context.WithCancel(h.root)
		op.rootBridge = audioWorkflowBridgeCancellation(h.ctx, op.cancel)
	} else {
		op.ctx, op.cancel = context.WithCancel(context.Background())
	}
	if !op.alive() {
		return nil, errAudioWorkflowStopped
	}
	ready = true
	return op, nil
}

// State mutators may check admission while holding w.mu. The lifetime mutex is
// never held while entering state, callbacks, native configuration or waits.
func (op *audioWorkflowOperation) alive() bool {
	if op.ctx.Err() != nil {
		return false
	}
	op.w.lifeMu.Lock()
	defer op.w.lifeMu.Unlock()
	if op.run == nil {
		return !op.w.managed
	}
	return op.w.owner == op.run && !op.run.starting && !op.run.closing && op.run.err == nil && op.run.ctx.Err() == nil && op.run.root.Err() == nil
}

func (op *audioWorkflowOperation) fault() { op.run.fault() }

func (op *audioWorkflowOperation) done() {
	op.once.Do(func() {
		if op.cancel != nil {
			op.cancel()
		}
		op.rootBridge.join()
		op.w.lifeMu.Lock()
		op.w.activeOps--
		op.w.lifeMu.Unlock()
		if op.run != nil {
			op.run.wg.Done()
		}
	})
}

func (op *audioWorkflowOperation) finish() {
	p := recover()
	if p != nil {
		op.fault()
	}
	op.done()
	if p != nil {
		panic(p)
	}
}
