package ui

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

var errLocalHTTPStarted = errors.New("local HTTP owner has already been started")
var errLocalHTTPStopped = errors.New("local HTTP service stopped unexpectedly")

// One run owns its listener, request contexts and actual drain. A caller timing
// out does not retire that owner or start another shutdown worker.
type localHTTPRun struct {
	ctx       context.Context
	cancel    context.CancelFunc
	server    *http.Server
	startDone chan struct{}
	serveDone chan struct{}
	stopped   chan struct{}
	stopOnce  sync.Once
	serveErr  error // published before serveDone closes
	stopErr   error // published before stopped closes
}

// StartContext preserves Start's listener and routes while making retries and
// established request contexts children of the composition root.
func (hs *HTTPServer) StartContext(ctx context.Context) error {
	_, err := hs.startOwnedHTTP(ctx)
	return err
}

func (hs *HTTPServer) startOwnedHTTP(ctx context.Context) (*localHTTPRun, error) {
	if ctx == nil {
		return nil, errors.New("local HTTP startup requires a context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return hs.startLocalHTTP(ctx, hs.localHTTPServer(), func() (net.Listener, error) {
		return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", hs.port))
	}, 300*time.Millisecond)
}

func (hs *HTTPServer) startLocalHTTP(parent context.Context, server *http.Server, listen func() (net.Listener, error), retry time.Duration) (*localHTTPRun, error) {
	if parent == nil || server == nil || server.Handler == nil || listen == nil {
		return nil, errors.New("invalid local HTTP composition")
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	run := &localHTTPRun{server: server, startDone: make(chan struct{}), serveDone: make(chan struct{}), stopped: make(chan struct{})}
	run.ctx, run.cancel = context.WithCancel(parent)
	hs.serveMu.Lock()
	if hs.serveRun != nil {
		hs.serveMu.Unlock()
		run.cancel()
		return nil, errLocalHTTPStarted
	}
	hs.serveRun = run
	hs.serveMu.Unlock()
	// No route, including an already accepted keep-alive request, can acquire
	// new work after cancellation has become visible at this ingress boundary.
	handler := server.Handler
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if run.ctx.Err() != nil {
			rejectLocalIngress(w, "Local runtime is stopping", http.StatusServiceUnavailable)
			return
		}
		handler.ServeHTTP(w, r)
	})
	server.BaseContext = func(net.Listener) context.Context { return run.ctx }
	context.AfterFunc(run.ctx, run.beginStop)
	started := false
	defer func() {
		if !started {
			close(run.serveDone)
			run.beginStop()
		}
		close(run.startDone)
	}()
	var listener net.Listener
	var err error
	for attempt := 0; attempt < 10; attempt++ {
		if err = run.ctx.Err(); err != nil {
			return run, err
		}
		listener, err = listen()
		if err == nil {
			break
		}
		if attempt == 9 {
			return run, fmt.Errorf("failed to bind local port %d: %w", hs.port, err)
		}
		timer := time.NewTimer(retry)
		select {
		case <-run.ctx.Done():
			timer.Stop()
			return run, run.ctx.Err()
		case <-timer.C:
		}
	}
	if err = run.ctx.Err(); err != nil {
		_ = listener.Close()
		return run, err
	}
	started = true
	go func() {
		err := server.Serve(listener)
		if !errors.Is(err, http.ErrServerClosed) {
			run.serveErr = errLocalHTTPStopped
		}
		close(run.serveDone)
		run.beginStop()
	}()
	hs.AddLog(fmt.Sprintf("NearMitra Windows 11 Fluent Engine online on port %d.", hs.port))
	return run, nil
}

func (r *localHTTPRun) beginStop() {
	r.stopOnce.Do(func() {
		r.cancel()
		go func() {
			<-r.startDone // no Shutdown-before-Serve startup race
			r.stopErr = r.server.Shutdown(context.Background())
			<-r.serveDone
			close(r.stopped)
		}()
	})
}

// Shutdown waits only within the caller's budget. Request cancellation and
// listener closure are requested once; blocked handlers retain their run until
// they actually finish. A deadline is not a successful capture/handler drain.
func (hs *HTTPServer) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errors.New("local HTTP shutdown requires a context")
	}
	hs.serveMu.Lock()
	run := hs.serveRun
	hs.serveMu.Unlock()
	if run == nil {
		return nil
	}
	return run.Shutdown(ctx)
}

func (run *localHTTPRun) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errors.New("local HTTP shutdown requires a context")
	}
	run.beginStop()
	select {
	case <-run.stopped:
		return run.stopErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (hs *HTTPServer) localHTTPRun() *localHTTPRun {
	hs.serveMu.Lock()
	defer hs.serveMu.Unlock()
	return hs.serveRun
}
