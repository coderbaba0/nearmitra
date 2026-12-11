package ui

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

const wmTrayStop = 0x8000 + 9

var trayGeneration atomic.Uint64
var errTrayPost = errors.New("tray stop message could not be posted; native cleanup is not established")
var errTrayNative = errors.New("tray native initialization or cleanup failed")

// One native thread owns its window/icon/class. Posting is a single retained
// worker, so a caller deadline cannot duplicate a stop or falsely free handles
// still used by that worker. No Win32 calls execute under this state mutex.
type trayRun struct {
	mu          sync.Mutex
	cookie      uintptr
	hwnd        uintptr
	requested   bool
	closing     bool
	postStarted bool
	postDone    chan struct{}
	done        chan struct{}
	ready       chan struct{}
	readyOnce   sync.Once
	finishOnce  sync.Once
	post        func(uintptr, uintptr) bool
	watch       func() bool
	postErr     error
	finishErr   error
}

func newTrayRun(ctx context.Context, post func(uintptr, uintptr) bool) *trayRun {
	r := &trayRun{cookie: uintptr(trayGeneration.Add(1)), post: post, postDone: make(chan struct{}), done: make(chan struct{}), ready: make(chan struct{})}
	r.watch = context.AfterFunc(ctx, r.requestStop)
	return r
}

func (r *trayRun) postLocked() {
	if !r.requested || r.closing || r.hwnd == 0 || r.postStarted {
		return
	}
	r.postStarted = true
	hwnd := r.hwnd
	go func() {
		ok := r.post != nil && r.post(hwnd, r.cookie)
		r.mu.Lock()
		if !ok {
			r.postErr = errTrayPost
		}
		r.mu.Unlock()
		close(r.postDone)
	}()
}

func (r *trayRun) requestStop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requested = true
	r.postLocked()
}

func (r *trayRun) publishWindow(hwnd uintptr) bool {
	r.mu.Lock()
	if r.closing || r.hwnd != 0 || hwnd == 0 {
		r.mu.Unlock()
		return false
	}
	r.hwnd = hwnd
	r.postLocked() // retains cancellation that preceded HWND publication
	r.mu.Unlock()
	r.readyOnce.Do(func() { close(r.ready) })
	return true
}

// Call on the owning native thread before destroying its HWND. Do not reuse a
// handle while an admitted post might still reference it.
func (r *trayRun) detachWindow() {
	r.mu.Lock()
	r.closing = true
	r.hwnd = 0
	posting := r.postStarted
	r.mu.Unlock()
	if posting {
		<-r.postDone
	}
}

func (r *trayRun) finish(err error) {
	r.finishOnce.Do(func() {
		r.detachWindow()
		r.watch()
		r.mu.Lock()
		r.finishErr = errors.Join(err, r.postErr)
		r.mu.Unlock()
		r.readyOnce.Do(func() { close(r.ready) })
		close(r.done)
	})
}

func (r *trayRun) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errTrayNative
	}
	r.requestStop()
	select {
	case <-r.done:
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.finishErr
	case <-ctx.Done():
		r.mu.Lock()
		defer r.mu.Unlock()
		return errors.Join(ctx.Err(), r.postErr)
	}
}
