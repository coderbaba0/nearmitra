package calling

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/protocols/models"
)

const (
	callRuntimeSlots  = 64
	callInviteTimeout = 45 * time.Second
)

var (
	errCallContext = errors.New("call runtime context is required")
	errCallBusy    = errors.New("call runtime cleanup is still pending")
	errCallStopped = errors.New("call runtime is stopped")
	errCallFault   = errors.New("call runtime cleanup failed; review is required")
	errCallSlots   = errors.New("call runtime is busy")
)

// Ports belong to one state and are installed before it is used. None of these
// functions run under the state or lifetime mutex.
type callRuntimePorts struct {
	now   func() time.Time
	timer func(time.Duration) (<-chan time.Time, func())
	send  func(context.Context, string, models.WireHeader) error
	dial  func(context.Context, string, string) (net.Conn, error)
}

// Runtime retains admitted calls, timers, callbacks and transport cleanup. Its
// cancellation does not end a call or claim that physical media has stopped.
type Runtime struct {
	cs           *CallState
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup // Add and closing are fenced by cs.lifeMu.
	done         chan struct{}
	closing      bool            // cs.lifeMu
	starting     bool            // cs.lifeMu
	err          error           // cs.lifeMu
	root         context.Context // Derived off-lock; immutable after starting becomes false.
	rootCancel   context.CancelFunc
	parentBridge *callCancelBridge // Published before the startup sentinel is released.
}

type callOperation struct {
	cs       *CallState
	run      *Runtime
	ctx      context.Context
	cancel   context.CancelFunc
	bridges  []*callCancelBridge
	once     sync.Once
	released bool // cs.lifeMu
}

type callCancelBridge struct {
	stop func() bool
	done chan struct{}
}

func bridgeCallCancellation(parent context.Context, cancel context.CancelFunc) *callCancelBridge {
	b := &callCancelBridge{done: make(chan struct{})}
	b.stop = context.AfterFunc(parent, func() {
		defer close(b.done)
		cancel()
	})
	return b
}

func (b *callCancelBridge) join() {
	if b != nil && !b.stop() {
		<-b.done
	}
}

type callTimer struct {
	op       *callOperation
	ref      SessionReference
	incoming bool
}

// StartContext explicitly binds the existing state; it does not start a timer,
// read settings, send a packet or change the visible call state.
func (cs *CallState) StartContext(parent context.Context) (*Runtime, error) {
	var parentErr error
	if parent != nil {
		parentErr = parent.Err() // A supplied context runs outside our locks.
	}
	ctx, cancel := context.WithCancel(context.Background())
	cs.lifeMu.Lock()
	cs.managed = true // A rejected explicit bind cannot restore legacy fallback.
	if old := cs.owner; old != nil {
		select {
		case <-old.done:
			if old.err != nil {
				cs.lifeMu.Unlock()
				cancel()
				return nil, old.err
			}
		default:
			cs.lifeMu.Unlock()
			cancel()
			return nil, errCallBusy
		}
	}
	if cs.activeOps != 0 {
		cs.lifeMu.Unlock()
		cancel()
		return nil, errCallBusy
	}
	if parent == nil {
		cs.lifeMu.Unlock()
		cancel()
		return nil, errCallContext
	}
	if parentErr != nil {
		cs.lifeMu.Unlock()
		cancel()
		return nil, parentErr
	}
	h := &Runtime{cs: cs, ctx: ctx, cancel: cancel, done: make(chan struct{}), starting: true}
	h.wg.Add(1) // Retain even blocked or panicking supplied context construction.
	cs.owner = h
	cs.lifeMu.Unlock()
	go h.finish()
	ready := false
	defer func() {
		if !ready {
			h.fault()
		}
		h.wg.Done()
	}()
	h.root, h.rootCancel = context.WithCancel(parent)
	h.parentBridge = bridgeCallCancellation(h.root, cancel)
	if h.root.Err() != nil {
		cancel()
	}
	cs.lifeMu.Lock()
	h.starting = false
	cs.lifeMu.Unlock()
	ready = true
	if err := h.ctx.Err(); err != nil {
		return h, err
	}
	return h, nil
}

func (h *Runtime) finish() {
	<-h.ctx.Done()
	h.cs.lifeMu.Lock()
	h.closing = true
	h.cs.lifeMu.Unlock()
	h.wg.Wait()
	h.parentBridge.join()
	if h.rootCancel != nil {
		h.rootCancel()
	}
	close(h.done)
}

func (h *Runtime) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errCallContext
	}
	if h == nil {
		return nil
	}
	h.cancel()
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

func (h *Runtime) result() error {
	h.cs.lifeMu.Lock()
	defer h.cs.lifeMu.Unlock()
	return h.err
}

func (h *Runtime) fault() {
	if h == nil {
		return
	}
	h.markFault()
	h.cancel()
}

func (h *Runtime) markFault() {
	if h == nil {
		return
	}
	h.cs.lifeMu.Lock()
	h.err = errCallFault
	h.cs.lifeMu.Unlock()
}

func (cs *CallState) beginCallOperation(parent context.Context) (*callOperation, error) {
	return cs.beginCallOperationReserved(parent, nil)
}

func (cs *CallState) beginCallOperationReserved(parent context.Context, reservation *callOperation) (*callOperation, error) {
	if parent == nil {
		return nil, errCallContext
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	cs.lifeMu.Lock()
	h := cs.owner
	if cs.managed && (h == nil || h.starting || h.closing || h.ctx.Err() != nil || h.root.Err() != nil || h.err != nil) {
		cs.lifeMu.Unlock()
		return nil, errCallStopped
	}
	limit := callRuntimeSlots
	// A successful call must retain its expiration even when its public
	// operation owns the final slot. The handoff overlaps by one bounded slot
	// until that already-admitted parent returns; other admissions stay capped.
	if reservation != nil && reservation.cs == cs && reservation.run == h && !reservation.released && reservation.ctx.Err() == nil {
		limit++
	}
	if cs.activeOps >= limit {
		cs.lifeMu.Unlock()
		return nil, errCallSlots
	}
	op := &callOperation{cs: cs, run: h}
	if h != nil {
		h.wg.Add(1)
	}
	cs.activeOps++
	cs.lifeMu.Unlock()
	ready := false
	defer func() {
		if !ready {
			if p := recover(); p != nil {
				h.fault()
				op.done()
				panic(p)
			}
			op.done()
		}
	}()
	if h != nil {
		rootDeadline, rootLimited := h.root.Deadline()
		callerDeadline, callerLimited := parent.Deadline()
		if rootLimited && (!callerLimited || rootDeadline.Before(callerDeadline)) {
			op.ctx, op.cancel = context.WithDeadline(parent, rootDeadline)
		} else {
			op.ctx, op.cancel = context.WithCancel(parent)
		}
	} else {
		op.ctx, op.cancel = context.WithCancel(parent)
	}
	if h != nil {
		op.bridges = append(op.bridges, bridgeCallCancellation(h.ctx, op.cancel))
		op.bridges = append(op.bridges, bridgeCallCancellation(h.root, op.cancel))
	}
	if op.ctx.Err() != nil || h != nil && (h.ctx.Err() != nil || h.root.Err() != nil) {
		op.cancel()
	}
	if !op.alive() {
		return nil, op.err()
	}
	ready = true
	return op, nil
}

// lifeMu is never held while taking cs.mu. State mutations may check this
// admission while holding cs.mu, giving every path the same lock order.
func (op *callOperation) alive() bool {
	if op.ctx.Err() != nil {
		return false
	}
	op.cs.lifeMu.Lock()
	defer op.cs.lifeMu.Unlock()
	if op.run == nil {
		return !op.cs.managed
	}
	return op.cs.owner == op.run && !op.run.starting && !op.run.closing && op.run.err == nil && op.run.ctx.Err() == nil && op.run.root.Err() == nil
}

func (op *callOperation) err() error {
	if op.run != nil {
		if err := op.run.root.Err(); err != nil {
			return err
		}
		if err := op.run.ctx.Err(); err != nil {
			return err
		}
	}
	if err := op.ctx.Err(); err != nil {
		return err
	}
	return errCallStopped
}

func (op *callOperation) done() {
	p := recover()
	if p != nil {
		op.run.fault()
	}
	op.once.Do(func() {
		if op.cancel != nil {
			op.cancel()
		}
		for _, b := range op.bridges {
			b.join()
		}
		op.cs.lifeMu.Lock()
		op.released = true
		op.cs.activeOps--
		failed := op.run != nil && op.run.err != nil
		op.cs.lifeMu.Unlock()
		if op.run != nil {
			if failed {
				op.run.cancel()
			}
			op.run.wg.Done()
		}
	})
	if p != nil {
		panic(p)
	}
}

func (op *callOperation) complete() {
	p := recover()
	if p != nil {
		op.run.fault()
	}
	op.done()
	if p != nil {
		panic(p)
	}
}

func (op *callOperation) sessionContext(session context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancel(op.ctx)
	var bridge *callCancelBridge
	if session != nil {
		bridge = bridgeCallCancellation(session, cancel)
		if session.Err() != nil {
			cancel()
		}
	}
	return ctx, func() {
		cancel()
		bridge.join()
	}
}

func (cs *CallState) callNow() time.Time {
	if cs.runtimePorts != nil && cs.runtimePorts.now != nil {
		return cs.runtimePorts.now()
	}
	return time.Now()
}

func (cs *CallState) callTimerPort(d time.Duration) (<-chan time.Time, func()) {
	if cs.runtimePorts != nil && cs.runtimePorts.timer != nil {
		return cs.runtimePorts.timer(d)
	}
	t := time.NewTimer(d)
	return t.C, func() { t.Stop() }
}

// cs.mu is held. Cancellation only signals the retained worker; native Stop
// and completion stay on that worker, outside both mutexes.
func (cs *CallState) retireCallTimerLocked() {
	if cs.timer != nil {
		cs.timer.op.cancel()
		cs.timer = nil
	}
}

func (cs *CallState) newCallSessionLocked() {
	cs.retireCallTimerLocked()
	if cs.sessionCancel != nil {
		cs.sessionCancel()
	}
	cs.sessionEpoch++
	if cs.sessionEpoch == 0 {
		cs.sessionEpoch++
	}
	cs.sessionCtx, cs.sessionCancel = context.WithCancel(context.Background())
}

func (cs *CallState) endCallSessionLocked() {
	cs.retireCallTimerLocked()
	if cs.sessionCancel != nil {
		cs.sessionCancel()
	}
}

func (cs *CallState) armCallTimer(parent *callOperation, ref SessionReference, incoming bool) {
	if !parent.alive() {
		return
	}
	op, err := cs.beginCallOperationReserved(context.Background(), parent)
	if err != nil {
		return
	}
	t := &callTimer{op: op, ref: ref, incoming: incoming}
	cs.mu.Lock()
	eligible := cs.currentReferenceLocked(ref) && (incoming && cs.Ringing || !incoming && !cs.IsIncoming && !cs.Active)
	if !eligible || !parent.alive() || !op.alive() {
		cs.mu.Unlock()
		op.done()
		return
	}
	cs.retireCallTimerLocked()
	cs.timer = t
	cs.mu.Unlock()
	go t.run()
}

func (t *callTimer) run() {
	defer t.op.done()
	var stop func()
	defer func() {
		if recover() != nil {
			t.op.run.fault()
		}
		// Fault admission before entering possibly blocking native cleanup.
		if stop != nil {
			t.stopTimer(stop)
		}
	}()
	if !t.op.alive() {
		return
	}
	var ticks <-chan time.Time
	ticks, stop = t.op.cs.callTimerPort(callInviteTimeout)
	select {
	case <-t.op.ctx.Done():
		return
	case <-ticks:
	}
	if t.op.alive() {
		t.op.cs.expireCallTimer(t)
	}
}

func (t *callTimer) stopTimer(stop func()) {
	defer func() {
		if recover() != nil {
			t.op.run.fault()
		}
	}()
	stop()
}

func (cs *CallState) expireCallTimer(t *callTimer) {
	cs.mu.Lock()
	eligible := cs.timer == t && cs.currentReferenceLocked(t.ref) &&
		(t.incoming && cs.Ringing || !t.incoming && !cs.IsIncoming && !cs.Active)
	if !eligible || !t.op.alive() {
		cs.mu.Unlock()
		return
	}
	cs.timer = nil // This worker remains admitted through its callback and send.
	cs.Ringing = false
	if t.incoming {
		cs.IsIncoming = false
	} else {
		cs.PeerID = ""
	}
	cs.PeerIP, cs.PeerName = "", ""
	if cs.sessionCancel != nil {
		cs.sessionCancel()
	}
	// Retain a tombstone context for this completion. A replacement cancels
	// an expiry send that was already admitted after the callback.
	cs.sessionCtx, cs.sessionCancel = context.WithCancel(context.Background())
	session := cs.sessionCtx
	cb := cs.OnStateChange
	cs.mu.Unlock()
	if cb != nil && t.op.alive() {
		cb()
	}
	// Callback reentry can start a new same-address call. Expiry must never
	// send an old decline/end into that replacement generation.
	cs.mu.RLock()
	same := cs.sessionEpoch == t.ref.epoch && cs.PeerIP == "" && cs.referenceStartLocked().Equal(t.ref.started)
	cs.mu.RUnlock()
	if !same || !t.op.alive() {
		return
	}
	kind := "call_ended"
	if t.incoming {
		kind = "call_declined"
	}
	sendCtx, finishSend := t.op.sessionContext(session)
	defer finishSend()
	_ = cs.sendCallWire(sendCtx, t.ref.peerIP, models.WireHeader{Type: kind})
}
