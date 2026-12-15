// Package localserver owns the lifetime of one local HTTP listener. It contains
// infrastructure rules only; composition supplies routes, consent and children.
package localserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

var ErrStarted = errors.New("local HTTP owner has already been started")
var ErrStopped = errors.New("local HTTP service stopped unexpectedly")

// Config is fixed before publication. Prepare retains partial children in the
// caller's binding; Drain releases those same children after actual HTTP drain.
// Neither callback may replace the owner or start an unrelated resource.
type Config struct {
	Server  *http.Server
	Listen  func() (net.Listener, error)
	Port    int
	Retry   time.Duration
	Reject  func(http.ResponseWriter, string, int)
	Prepare func(context.Context) error
	Drain   func(context.Context) error
}

type Run struct {
	ctx                           context.Context
	cancel                        context.CancelFunc
	cfg                           Config
	startDone, serveDone, stopped chan struct{}
	startOnce, stopOnce           sync.Once
	serveErr                      error // published by closing serveDone
	stopErr                       error // published by closing stopped
}

// New allocates an inert run. The composition must publish it behind its single
// admission fence, then call Start exactly once. An unused busy candidate can be
// cancelled with RequestStop without spawning a worker or changing its server.
func New(parent context.Context, cfg Config) (*Run, error) {
	if parent == nil || cfg.Server == nil || cfg.Server.Handler == nil || cfg.Listen == nil || cfg.Reject == nil {
		return nil, errors.New("invalid local HTTP composition")
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	r := &Run{cfg: cfg, startDone: make(chan struct{}), serveDone: make(chan struct{}), stopped: make(chan struct{})}
	r.ctx, r.cancel = context.WithCancel(parent)
	return r, nil
}

func (r *Run) Context() context.Context   { return r.ctx }
func (r *Run) ServeDone() <-chan struct{} { return r.serveDone }
func (r *Run) Done() <-chan struct{}      { return r.stopped }

// ServeError is published only with ServeDone. A live service has no observed
// terminal error; this does not assert future readiness.
func (r *Run) ServeError() error {
	select {
	case <-r.serveDone:
		return r.serveErr
	default:
		return nil
	}
}

func (r *Run) RequestStop() { r.cancel() }

func (r *Run) Start() error {
	result := ErrStarted
	r.startOnce.Do(func() { result = r.start() })
	return result
}

func (r *Run) start() error {
	started := false
	// Install the barrier before any composition callback, including a callback
	// that panics. A failed startup still owns and drains its partial children.
	defer func() {
		if !started {
			close(r.serveDone)
			r.beginStop()
		}
		close(r.startDone)
	}()
	handler := r.cfg.Server.Handler
	r.cfg.Server.Handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if r.ctx.Err() != nil {
			r.cfg.Reject(w, "Local runtime is stopping", http.StatusServiceUnavailable)
			return
		}
		handler.ServeHTTP(w, req)
	})
	r.cfg.Server.BaseContext = func(net.Listener) context.Context { return r.ctx }
	context.AfterFunc(r.ctx, r.beginStop)
	if err := r.ctx.Err(); err != nil {
		return err
	}
	if r.cfg.Prepare != nil {
		if err := r.cfg.Prepare(r.ctx); err != nil {
			return err
		}
	}
	var listener net.Listener
	var err error
	for attempt := 0; attempt < 10; attempt++ {
		if err = r.ctx.Err(); err != nil {
			return err
		}
		listener, err = r.cfg.Listen()
		if err == nil {
			break
		}
		if attempt == 9 {
			return fmt.Errorf("failed to bind local port %d: %w", r.cfg.Port, err)
		}
		timer := time.NewTimer(r.cfg.Retry)
		select {
		case <-r.ctx.Done():
			timer.Stop()
			return r.ctx.Err()
		case <-timer.C:
		}
	}
	if err = r.ctx.Err(); err != nil {
		_ = listener.Close()
		return err
	}
	started = true
	go func() {
		err := r.cfg.Server.Serve(listener)
		if !errors.Is(err, http.ErrServerClosed) {
			r.serveErr = ErrStopped
		}
		close(r.serveDone)
		r.beginStop()
	}()
	return nil
}

func (r *Run) beginStop() {
	r.stopOnce.Do(func() {
		r.cancel()
		go func() {
			<-r.startDone
			r.stopErr = r.cfg.Server.Shutdown(context.Background())
			<-r.serveDone
			if r.cfg.Drain != nil {
				if err := r.cfg.Drain(context.Background()); err != nil {
					r.stopErr = errors.Join(r.stopErr, err)
				}
			}
			close(r.stopped)
		}()
	})
}

// Shutdown cancels immediately but retains the run until startup, handlers and
// child cleanup actually return. A caller deadline does not retire that owner.
// If called before Start, it remains pending until the publisher calls Start.
func (r *Run) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errors.New("local HTTP shutdown requires a context")
	}
	r.beginStop()
	select {
	case <-r.stopped:
		return r.stopErr
	case <-ctx.Done():
		return ctx.Err()
	}
}
