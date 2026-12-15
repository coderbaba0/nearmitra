package ui

import (
	"context"
	"errors"
	"sync"
)

const localBackgroundLimit = 64

type localBackgroundKind uint8

const (
	localMediaTimerTask localBackgroundKind = iota
	localMediaNoticeTask
	localNFCReadTask
)

var (
	errLocalBackgroundStopped = errors.New("local background runtime is unavailable or stopping")
	errLocalBackgroundBusy    = errors.New("local background runtime is busy")
	errLocalNFCBusy           = errors.New("NFC reader is busy; wait for the previous request")
	errLocalBackgroundFault   = errors.New("local background cleanup failed; review is required")
)

// This is a child of the existing HTTP owner, not another listener or registry.
// Native calls retain their lease after an HTTP timeout until they really exit.
type localBackgroundRuntime struct {
	ctx            context.Context
	cancel         context.CancelFunc
	mu             sync.Mutex
	wg             sync.WaitGroup
	done           chan struct{}
	startup        sync.Once
	ready, closing bool
	active, nfc    int
	err            error
}

type localBackgroundLease struct {
	owner  *localBackgroundRuntime
	kind   localBackgroundKind
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
}

func newLocalBackgroundRuntime(parent context.Context) *localBackgroundRuntime {
	r := &localBackgroundRuntime{done: make(chan struct{})}
	if parent == nil {
		parent = context.Background()
		r.err = errLocalBackgroundStopped
	}
	r.ctx, r.cancel = context.WithCancel(parent)
	r.wg.Add(1) // Startup remains owned even if cancellation wins before binding.
	if r.err != nil {
		r.cancel()
	}
	go func() {
		<-r.ctx.Done()
		r.mu.Lock()
		r.closing = true
		r.mu.Unlock()
		r.wg.Wait()
		close(r.done)
	}()
	return r
}

// Finalizers are registered before dropping the startup sentinel. They wait off
// the shutdown caller and may retain state locks/native cleanup honestly.
func (r *localBackgroundRuntime) finishStartup(finalizers ...func()) {
	r.startup.Do(func() {
		for _, finalizer := range finalizers {
			if finalizer == nil {
				continue
			}
			r.wg.Add(1)
			go func(fn func()) {
				defer r.wg.Done()
				defer func() {
					if recover() != nil {
						r.fault()
					}
				}()
				<-r.ctx.Done()
				fn()
			}(finalizer)
		}
		r.mu.Lock()
		r.ready = true
		r.mu.Unlock()
		r.wg.Done()
	})
}

func (r *localBackgroundRuntime) acquire(kind localBackgroundKind) (*localBackgroundLease, error) {
	if r == nil {
		return nil, errLocalBackgroundStopped
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.ready || r.closing || r.err != nil || r.ctx.Err() != nil {
		return nil, errLocalBackgroundStopped
	}
	if kind == localNFCReadTask && r.nfc != 0 {
		return nil, errLocalNFCBusy
	}
	if r.active >= localBackgroundLimit {
		return nil, errLocalBackgroundBusy
	}
	l := &localBackgroundLease{owner: r, kind: kind}
	l.ctx, l.cancel = context.WithCancel(r.ctx)
	r.active++
	if kind == localNFCReadTask {
		r.nfc++
	}
	r.wg.Add(1)
	return l, nil
}

func (l *localBackgroundLease) release() {
	l.once.Do(func() {
		l.cancel()
		l.owner.mu.Lock()
		l.owner.active--
		if l.kind == localNFCReadTask {
			l.owner.nfc--
		}
		l.owner.mu.Unlock()
		l.owner.wg.Done()
	})
}

func (r *localBackgroundRuntime) fault() {
	r.mu.Lock()
	r.err = errLocalBackgroundFault
	r.mu.Unlock()
	r.cancel()
}
func (l *localBackgroundLease) fault() { l.owner.fault() }

func (r *localBackgroundRuntime) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errors.New("local background shutdown requires a context")
	}
	if r == nil {
		return nil
	}
	r.cancel()
	select {
	case <-r.done:
	default:
		select {
		case <-r.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

func (hs *HTTPServer) backgroundRuntime() *localBackgroundRuntime {
	hs.serveMu.Lock()
	defer hs.serveMu.Unlock()
	if hs.serveRun == nil {
		return nil
	}
	return hs.serveRun.background
}
