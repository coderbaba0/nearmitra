package wan

import (
	"context"
	"errors"
	"log"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"nearmitra-windows-app/platform/windows/config"
)

var (
	errWANContext = errors.New("WAN runtime context is required")
	errWANBusy    = errors.New("WAN runtime cleanup is still pending")
	errWANStopped = errors.New("WAN runtime is stopped")
	errWANFault   = errors.New("WAN runtime cleanup failed; review is required")
)

type wanRuntimePorts struct {
	client   func(string) *FirebaseClient
	ticks    func(time.Duration) (<-chan time.Time, func())
	deviceID func() string
	now      func() time.Time
	wait     func(context.Context, time.Duration) error
}

// Runtime owns the desktop service lifetime, including saved-OFF initialization.
// It does not assert cancellation of a native store or remote computation.
type Runtime struct {
	ws      *WanService
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup // Init/Start admission fenced by ws.lifeMu.
	done    chan struct{}
	closing bool // ws.lifeMu
	ready   bool // ws.lifeMu; initialization completed without root cancellation.
}

type wanRun struct {
	ws                 *WanService
	ctx                context.Context
	cancel             context.CancelFunc
	client             *FirebaseClient
	deviceID           string
	started            atomic.Bool
	preferenceRejected atomic.Bool // Confirmed startup save refusal, not cleanup status.
	stop               chan struct{}
	mode               chan struct{}
	done               chan struct{}
	wg                 sync.WaitGroup // Startup sentinel and worker/admitted facade calls.
	stopping           bool           // ws.lifeMu
	errMu              sync.Mutex
	err                error
}

func (ws *WanService) makeClient(endpoint string) *FirebaseClient {
	if ws.runtimePorts != nil && ws.runtimePorts.client != nil {
		return ws.runtimePorts.client(endpoint)
	}
	return NewFirebaseClient(endpoint)
}

func (ws *WanService) InitContext(parent context.Context) (*Runtime, error) {
	ws.lifeMu.Lock()
	if ws.owner != nil || ws.run != nil || ws.operations != 0 {
		ws.lifeMu.Unlock()
		return nil, errWANBusy
	}
	// A rejected explicit bind must not silently regain the unmanaged facade.
	ws.managed.Store(true)
	if parent == nil {
		ws.lifeMu.Unlock()
		return nil, errWANContext
	}
	if err := parent.Err(); err != nil {
		ws.lifeMu.Unlock()
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	h := &Runtime{ws: ws, ctx: ctx, cancel: cancel, done: make(chan struct{})}
	h.wg.Add(1)
	ws.owner = h
	ws.managed.Store(true)
	ws.lifeMu.Unlock()
	go h.finish()
	defer h.wg.Done()
	ws.initialize(ctx) // Retain synchronous native initialization on this stack.
	if err := ctx.Err(); err != nil {
		return h, err
	}
	ws.lifeMu.Lock()
	h.ready = true
	ws.lifeMu.Unlock()
	return h, nil
}

func (h *Runtime) finish() {
	<-h.ctx.Done()
	h.ws.lifeMu.Lock()
	h.closing = true
	r := h.ws.run
	h.ws.lifeMu.Unlock()
	if r != nil {
		r.cancel()
	}
	h.wg.Wait()
	h.ws.lifeMu.Lock()
	r = h.ws.run
	h.ws.lifeMu.Unlock()
	if r != nil {
		r.cancel()
		<-r.done
	}
	close(h.done)
}

func (h *Runtime) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errWANContext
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
	h.ws.lifeMu.Lock()
	r := h.ws.run
	h.ws.lifeMu.Unlock()
	if r != nil {
		return r.result()
	}
	return nil
}

// Reserve before off-lock native preference work. A pending prior run owns its
// slot through online writes, response Close, state/store publication and cleanup.
func (ws *WanService) reserveRun(initializing bool) (*wanRun, func(), error) {
	ws.lifeMu.Lock()
	defer ws.lifeMu.Unlock()
	parent := context.Background()
	release := func() {}
	if ws.managed.Load() && ws.owner == nil {
		return nil, nil, errWANStopped
	}
	if h := ws.owner; h != nil {
		if h.closing || h.ctx.Err() != nil {
			return nil, nil, errWANStopped
		}
		if !h.ready && !initializing {
			return nil, nil, errWANBusy
		}
		parent = h.ctx
		h.wg.Add(1)
		release = h.wg.Done
	}
	if prior := ws.run; prior != nil {
		select {
		case <-prior.done:
			if prior.result() != nil {
				release()
				return nil, nil, prior.result()
			}
		default:
			if prior.started.Load() && prior.ctx.Err() == nil {
				return nil, release, nil
			}
			release()
			return nil, nil, errWANBusy
		}
	}
	if ws.offOperations != 0 {
		release()
		return nil, nil, errWANBusy
	}
	ctx, cancel := context.WithCancel(parent)
	r := &wanRun{ws: ws, ctx: ctx, cancel: cancel, stop: make(chan struct{}), mode: make(chan struct{}, 1), done: make(chan struct{})}
	r.wg.Add(1)
	ws.run = r
	ws.activeRun.Store(r)
	go r.finish()
	return r, release, nil
}

func (ws *WanService) startOwnedRun() (err error) {
	return ws.startOwnedRunContext(context.Background())
}

func (ws *WanService) startOwnedRunContext(startup context.Context) (err error) {
	return ws.startRunContext(startup, false)
}

func (ws *WanService) startRunContext(startup context.Context, initializing bool) (err error) {
	if startup == nil {
		return errWANContext
	}
	if err := startup.Err(); err != nil {
		return err
	}
	ws.lifeMu.Lock()
	closed := ws.managed.Load() && (ws.owner == nil || ws.owner.closing || ws.owner.ctx.Err() != nil)
	unready := ws.owner != nil && !ws.owner.ready && !initializing
	ws.lifeMu.Unlock()
	if closed {
		return errWANStopped
	}
	if unready {
		return errWANBusy
	}
	// A latched native storage failure remains the authoritative error even
	// while the unsuccessful reservation is finishing; never retry the store.
	ws.mu.RLock()
	preferenceErr := ws.preferenceErr
	ws.mu.RUnlock()
	if preferenceErr != nil {
		return ErrPreference
	}
	r, release, err := ws.reserveRun(initializing)
	if err != nil {
		return err
	}
	defer release()
	if r == nil {
		ws.mu.RLock()
		defer ws.mu.RUnlock()
		if ws.preferenceErr != nil {
			return ErrPreference
		}
		return nil
	}
	defer r.wg.Done()
	defer func() {
		if !r.started.Load() {
			r.cancel()
		}
	}()
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.preferenceErr != nil {
		r.preferenceRejected.Store(true)
		if !ws.running {
			ws.config.InternetModeEnabled = false
		}
		return ErrPreference
	}
	if r.ctx.Err() != nil {
		return errWANStopped
	}
	if err := startup.Err(); err != nil {
		return err
	}
	endpoint, e := url.Parse(ws.client.baseURL)
	if e != nil || endpoint.Host == "" || (endpoint.Scheme != "https" && !(endpoint.Scheme == "http" && (endpoint.Hostname() == "localhost" || endpoint.Hostname() == "127.0.0.1"))) {
		ws.config.InternetModeEnabled = false
		log.Println("[WanService] WAN disabled: configure your own Firebase RTDB URL (see docs/FIREBASE_SETUP.md)")
		return nil
	}
	ws.config.InternetModeEnabled = true
	if err := ws.saveConfigLocked(); err != nil {
		r.preferenceRejected.Store(true)
		ws.config.InternetModeEnabled = false
		return err
	}
	if r.ctx.Err() != nil {
		return errWANStopped
	}
	if err := startup.Err(); err != nil {
		return err
	}
	r.client = ws.client
	if ws.runtimePorts != nil && ws.runtimePorts.deviceID != nil {
		r.deviceID = ws.runtimePorts.deviceID()
	} else {
		r.deviceID = config.Get().GetConfig().DeviceID
	}
	if r.ctx.Err() != nil {
		return errWANStopped
	}
	if err := startup.Err(); err != nil {
		return err
	}
	ws.running = true
	ws.stopChan = r.stop
	r.started.Store(true)
	for _, job := range []struct {
		interval time.Duration
		initial  bool
		action   func(*wanRun)
	}{
		{presenceHeartbeatInterval, true, ws.syncPresenceImmediateForRun},
		{3 * time.Second, false, ws.pollIncomingRequestsForRun},
		{6 * time.Second, false, ws.sweepPublicPresenceForRun},
		{3 * time.Second, true, ws.syncTrustedDevicesForRun},
	} {
		r.wg.Add(1)
		go r.loop(job.interval, job.initial, job.action)
	}
	return nil
}

func (r *wanRun) loop(interval time.Duration, initial bool, action func(*wanRun)) {
	defer r.wg.Done()
	defer func() {
		if recover() != nil {
			r.fail()
		}
	}()
	if r.ctx.Err() != nil {
		return
	}
	invoke := func() {
		defer func() {
			if recover() != nil {
				r.fail()
			}
		}()
		action(r)
	}
	if initial {
		invoke()
	}
	if r.ctx.Err() != nil {
		return
	}
	ticks := func(d time.Duration) (<-chan time.Time, func()) { t := time.NewTicker(d); return t.C, t.Stop }
	if p := r.ws.runtimePorts; p != nil && p.ticks != nil {
		ticks = p.ticks
	}
	ch, stop := ticks(interval)
	if stop != nil {
		defer stop()
	}
	var mode <-chan struct{}
	if interval == presenceHeartbeatInterval {
		mode = r.mode
	}
	for {
		select {
		case <-r.ctx.Done():
			return
		case _, ok := <-ch:
			if !ok {
				if r.ctx.Err() == nil {
					r.fail()
				}
				return
			}
		case <-mode:
		}
		if r.ctx.Err() != nil {
			return
		}
		invoke()
	}
}
func (r *wanRun) fail()         { r.errMu.Lock(); r.err = errWANFault; r.errMu.Unlock(); r.cancel() }
func (r *wanRun) result() error { r.errMu.Lock(); defer r.errMu.Unlock(); return r.err }

func (r *wanRun) finish() {
	defer func() {
		if recover() != nil {
			r.fail()
		}
		r.ws.activeRun.CompareAndSwap(r, nil)
		close(r.done)
	}()
	<-r.ctx.Done()
	// Budget starts before waiting for an online writer or native save. Expiry
	// prevents new cleanup HTTP; an uncooperative admitted call stays owned.
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r.ws.lifeMu.Lock()
	r.stopping = true
	close(r.stop)
	r.ws.lifeMu.Unlock()
	r.wg.Wait()
	if r.started.Load() {
		r.ws.mu.Lock()
		r.ws.running = false
		r.ws.isFirebaseConnected = false
		r.ws.isPresenceOnline = false
		r.ws.mu.Unlock()
		r.ws.cleanupPresenceForRun(cleanupCtx, r)
	}
}

// Short admission/publication checks never wait for a state lock or backend.
func (ws *WanService) workerRunCurrent(r *wanRun) bool {
	if r == nil {
		return !ws.managed.Load() && ws.activeRun.Load() == nil
	}
	return ws.activeRun.Load() == r && r.started.Load() && r.ctx.Err() == nil
}
func (ws *WanService) admitWorker() (*wanRun, func(), bool) {
	ws.lifeMu.Lock()
	defer ws.lifeMu.Unlock()
	r := ws.activeRun.Load()
	if r != nil {
		if r.stopping || !ws.workerRunCurrent(r) {
			return nil, nil, false
		}
		r.wg.Add(1)
		return r, r.wg.Done, true
	}
	if !ws.managed.Load() {
		return nil, func() {}, true
	}
	return nil, nil, false
}
func (ws *WanService) requestPresenceRefresh() {
	r := ws.activeRun.Load()
	if !ws.workerRunCurrent(r) || r == nil {
		return
	}
	select {
	case r.mode <- struct{}{}:
	default:
	}
}

func (ws *WanService) stopOwnedRun(disable bool) error {
	ws.lifeMu.Lock()
	r := ws.run
	ws.lifeMu.Unlock()
	if r != nil {
		r.cancel()
	} // Do not first wait for ws.mu held by native storage.
	if r != nil && !disable {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		select {
		case <-r.done:
			return r.result()
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	ws.mu.Lock()
	var err error
	if disable {
		ws.config.InternetModeEnabled = false
		err = ws.saveConfigLocked()
	}
	raw := r == nil && ws.running
	if raw {
		ws.running = false
		if ws.stopChan != nil {
			close(ws.stopChan)
		}
		if ws.presenceCancel != nil {
			ws.presenceCancel()
		}
		ws.isFirebaseConnected = false
		ws.isPresenceOnline = false
	}
	ws.mu.Unlock()
	if raw {
		ws.cleanupPresence()
	}
	if r != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		select {
		case <-r.done:
			if fault := r.result(); fault != nil && err == nil {
				err = fault
			}
		case <-ctx.Done():
			if err == nil {
				err = ctx.Err()
			}
		}
	}
	return err
}
