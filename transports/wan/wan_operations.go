package wan

import (
	"context"
	"errors"
	"sync"
	"time"

	"nearmitra-windows-app/platform/windows/config"
)

const maxWANOperations = 16

var errWANOperationsFull = errors.New("WAN operation capacity is busy; retry after existing work finishes")
var errWANOperationChanged = errors.New("WAN operation state changed; result was not accepted")

type wanOperationCancellation struct{ cause error }

func (e *wanOperationCancellation) Error() string { return e.cause.Error() }
func (e *wanOperationCancellation) Unwrap() error { return e.cause }
func operationCancelled(err error) error {
	if err == nil {
		return nil
	}
	return &wanOperationCancellation{err}
}

// Per-phase provider timeouts remain ordinary errors; actual caller/root/child
// cancellation suppresses a late local HTTP response.
func IsOperationCancellation(err error) bool {
	var stopped *wanOperationCancellation
	return errors.As(err, &stopped)
}

// IsOperationBusy lets the local UI report overload without blocking behind a
// native store merely to obtain optional cached health headers.
func IsOperationBusy(err error) bool {
	return errors.Is(err, errWANOperationsFull) || errors.Is(err, errWANBusy)
}

type wanOperation struct {
	ws                           *WanService
	root                         *Runtime
	run                          *wanRun
	ctx                          context.Context
	cancel                       context.CancelFunc
	bridges                      []func()
	client                       *FirebaseClient
	deviceID, deviceName, avatar string
	revision                     uint64
	off                          bool
	once                         sync.Once
	nowFn                        func() time.Time
	waitFn                       func(context.Context, time.Duration) error
}

func (ws *WanService) beginOperation(caller context.Context, implicitStart bool) (*wanOperation, error) {
	if caller == nil {
		return nil, errWANContext
	}
	if err := caller.Err(); err != nil {
		return nil, operationCancelled(err)
	}
	ws.lifeMu.Lock()
	h := ws.owner
	if ws.managed.Load() && (h == nil || h.closing || h.ctx.Err() != nil) {
		ws.lifeMu.Unlock()
		return nil, operationCancelled(context.Canceled)
	}
	if h != nil && !h.ready {
		ws.lifeMu.Unlock()
		return nil, errWANBusy
	}
	if ws.operations >= maxWANOperations {
		ws.lifeMu.Unlock()
		return nil, errWANOperationsFull
	}
	if implicitStart && ws.run != nil && ws.run.preferenceRejected.Load() {
		ws.lifeMu.Unlock()
		return nil, ErrPreference
	}
	r := ws.activeRun.Load()
	if r != nil && (!ws.workerRunCurrent(r) || r.stopping) {
		ws.lifeMu.Unlock()
		return nil, errWANBusy
	}
	if r == nil && ws.run != nil {
		select {
		case <-ws.run.done:
		default:
			ws.lifeMu.Unlock()
			return nil, errWANBusy
		}
	}
	op := &wanOperation{ws: ws, root: h, run: r}
	ws.operations++
	if h != nil {
		h.wg.Add(1)
	}
	if r != nil {
		r.wg.Add(1)
	} else if !implicitStart {
		op.off = true
		ws.offOperations++
	}
	ws.lifeMu.Unlock()
	built := false
	defer func() {
		if !built {
			op.close()
		}
	}()
	op.ctx, op.cancel = context.WithCancel(caller)
	if h != nil {
		op.link(h.ctx)
	}
	if r != nil {
		op.link(r.ctx)
	}
	fail := func(err error) (*wanOperation, error) {
		if e := op.baseCheck(); e != nil {
			err = e
		}
		op.close()
		return nil, err
	}
	if err := op.baseCheck(); err != nil {
		return fail(err)
	}
	if implicitStart {
		ws.mu.RLock()
		running := ws.running
		ws.mu.RUnlock()
		if !running {
			if err := ws.startOwnedRunContext(op.ctx); err != nil {
				return fail(err)
			}
		}
		ws.lifeMu.Lock()
		current := ws.activeRun.Load()
		if current != nil && ws.workerRunCurrent(current) && !current.stopping {
			if op.run == nil {
				op.run = current
				current.wg.Add(1)
			}
		} else if ws.managed.Load() {
			ws.lifeMu.Unlock()
			return fail(errWANBusy)
		} else if op.run == nil {
			op.off = true
			ws.offOperations++
		}
		ws.lifeMu.Unlock()
		if op.run != nil && op.run != r {
			op.link(op.run.ctx)
		}
	}
	if err := op.check(); err != nil {
		return fail(err)
	}
	cfg := config.Get().GetConfig()
	ws.mu.RLock()
	op.client = ws.client
	op.revision = ws.trustRevision
	ws.mu.RUnlock()
	op.deviceID, op.deviceName, op.avatar = cfg.DeviceID, cfg.DeviceName, cfg.AvatarEmoji
	if op.run != nil {
		op.client = op.run.client
		op.deviceID = op.run.deviceID
	}
	op.nowFn = time.Now
	if ports := ws.runtimePorts; ports != nil {
		if op.run == nil && ports.deviceID != nil {
			op.deviceID = ports.deviceID()
		}
		if ports.now != nil {
			op.nowFn = ports.now
		}
		op.waitFn = ports.wait
	}
	if err := op.check(); err != nil {
		return fail(err)
	}
	built = true
	return op, nil
}

// Each bridge only requests cancellation. It is stopped or joined before its
// operation releases root/child admission; no lock spans callback completion.
func (op *wanOperation) link(parent context.Context) {
	done := make(chan struct{})
	stop := context.AfterFunc(parent, func() { op.cancel(); close(done) })
	op.bridges = append(op.bridges, func() {
		if !stop() {
			<-done
		}
	})
}
func (op *wanOperation) baseCheck() error {
	if op.root != nil && op.root.ctx.Err() != nil {
		return operationCancelled(op.root.ctx.Err())
	}
	if op.run != nil && op.run.ctx.Err() != nil {
		return operationCancelled(op.run.ctx.Err())
	}
	return operationCancelled(op.ctx.Err())
}
func (op *wanOperation) check() error {
	if err := op.baseCheck(); err != nil {
		return err
	}
	if op.run != nil {
		if op.ws.activeRun.Load() != op.run {
			return errWANOperationChanged
		}
	} else if op.ws.activeRun.Load() != nil {
		return errWANOperationChanged
	}
	return nil
}
func (op *wanOperation) close() {
	op.once.Do(func() {
		if op.cancel != nil {
			op.cancel()
		}
		for _, join := range op.bridges {
			join()
		}
		op.ws.lifeMu.Lock()
		op.ws.operations--
		if op.off {
			op.ws.offOperations--
		}
		op.ws.lifeMu.Unlock()
		if op.run != nil {
			op.run.wg.Done()
		}
		if op.root != nil {
			op.root.wg.Done()
		}
	})
}
func (op *wanOperation) timeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(op.ctx, d)
}
func (op *wanOperation) now() time.Time { return op.nowFn() }
func (op *wanOperation) wait(d time.Duration) error {
	if err := op.check(); err != nil {
		return err
	}
	if op.waitFn != nil {
		if err := op.waitFn(op.ctx, d); err != nil {
			return err
		}
	} else {
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-op.ctx.Done():
			return op.ctx.Err()
		}
	}
	return op.check()
}
func (op *wanOperation) request(ctx context.Context, call func() error) error {
	if err := op.check(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := call()
	if e := op.check(); e != nil {
		return e
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	return err
}
func (op *wanOperation) get(ctx context.Context, path string, v interface{}) error {
	return op.request(ctx, func() error { return op.client.Get(ctx, path, v) })
}
func (op *wanOperation) put(ctx context.Context, path string, v interface{}) error {
	return op.request(ctx, func() error { return op.client.Put(ctx, path, v) })
}
func (op *wanOperation) patch(ctx context.Context, path string, v interface{}) error {
	return op.request(ctx, func() error { return op.client.Patch(ctx, path, v) })
}
func (op *wanOperation) delete(ctx context.Context, path string) error {
	return op.request(ctx, func() error { return op.client.Delete(ctx, path) })
}

func (op *wanOperation) commitTrusted(d *WanDevice) error {
	op.ws.mu.Lock()
	defer op.ws.mu.Unlock()
	if err := op.check(); err != nil {
		return err
	}
	if op.ws.trustRevision != op.revision {
		return errWANOperationChanged
	}
	op.ws.trustRevision++
	d.IsTrusted = true
	op.ws.trustedDevices[d.ID] = d
	delete(op.ws.publicDevices, d.ID)
	op.ws.saveTrustedDevicesLocked() // RAM-first existing policy; native save stays owned.
	return op.check()
}
