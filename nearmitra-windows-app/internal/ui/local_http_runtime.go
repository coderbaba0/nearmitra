package ui

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"nearmitra-windows-app/internal/localserver"
)

var errLocalHTTPStarted = localserver.ErrStarted
var errLocalHTTPStopped = localserver.ErrStopped

// The facade retains concrete children under the existing admission fence.
// All listener/context/startup/drain state belongs to the single embedded run.
type localHTTPRun struct {
	*localserver.Run
	workflow   *audioWorkflowRuntime   // published before core startup barrier closes
	background *localBackgroundRuntime // published under serveMu before ingress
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
	run := &localHTTPRun{}
	core, err := localserver.New(parent, localserver.Config{
		Server: server, Listen: listen, Port: hs.port, Retry: retry,
		Reject:  rejectLocalIngress,
		Prepare: func(ctx context.Context) error { return hs.prepareHTTPChildren(run, ctx) },
		Drain: func(ctx context.Context) error {
			var err error
			if run.workflow != nil {
				err = run.workflow.Shutdown(ctx)
			}
			if run.background != nil {
				err = errors.Join(err, run.background.Shutdown(ctx))
			}
			return err
		},
	})
	if err != nil {
		return nil, err
	}
	run.Run = core
	hs.serveMu.Lock()
	if hs.serveRun != nil {
		hs.serveMu.Unlock()
		core.RequestStop() // unused constructor: no worker waits for Start
		return nil, errLocalHTTPStarted
	}
	hs.serveRun = run
	hs.serveMu.Unlock()
	if err := core.Start(); err != nil {
		return run, err
	}
	hs.AddLog(fmt.Sprintf("NearMitra Windows 11 Fluent Engine online on port %d.", hs.port))
	return run, nil
}

func (hs *HTTPServer) prepareHTTPChildren(run *localHTTPRun, ctx context.Context) error {
	if hs.resourceMode {
		return nil
	}
	background := newLocalBackgroundRuntime(ctx)
	hs.serveMu.Lock()
	run.background = background
	hs.serveMu.Unlock()
	// Preserve partial startup and release the sentinel even on bind failure/panic.
	defer background.finishStartup()
	cleanup, bindErr := hs.incomingMedia().bindBackground(background)
	background.finishStartup(cleanup)
	if bindErr != nil {
		return bindErr
	}
	child, childErr := hs.activityWorkflow().StartContext(ctx)
	run.workflow = child
	return childErr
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

func (hs *HTTPServer) localHTTPRun() *localHTTPRun {
	hs.serveMu.Lock()
	defer hs.serveMu.Unlock()
	return hs.serveRun
}
