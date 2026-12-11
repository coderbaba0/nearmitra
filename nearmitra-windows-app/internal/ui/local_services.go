package ui

import (
	"context"
	"errors"
	"io"
	"log"
	"sync"

	"nearmitra-windows-app/internal/audioipc"
	"nearmitra-windows-app/internal/resource"
)

var errLocalServiceStart = errors.New("required local service could not start")
var errLocalServiceClose = errors.New("local service cleanup completed with an error")

// These are the five compiled local listeners, not an extension registry or a
// new command service. A partially started stage must return its owned closer.
type localServiceStage struct {
	name     string
	optional bool
	start    func(context.Context) (io.Closer, error)
}

type localServiceHost struct {
	ctx       context.Context
	cancel    context.CancelFunc
	startDone chan struct{}
	stopped   chan struct{}
	stopOnce  sync.Once
	closers   []io.Closer // startup-owned until startDone closes
	closeErr  error       // published before stopped closes
}

type localServiceCloser func() error

func (f localServiceCloser) Close() error { return f() }

func startLocalServiceHost(parent context.Context, stages []localServiceStage) (*localServiceHost, error) {
	if parent == nil || len(stages) == 0 || len(stages) > 5 {
		return nil, errLocalServiceStart
	}
	for _, stage := range stages {
		if stage.start == nil {
			return nil, errLocalServiceStart
		}
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	h := &localServiceHost{startDone: make(chan struct{}), stopped: make(chan struct{})}
	h.ctx, h.cancel = context.WithCancel(parent)
	context.AfterFunc(h.ctx, h.beginStop)
	complete := false
	defer func() {
		if !complete {
			h.beginStop()
		}
		close(h.startDone)
	}()
	for _, stage := range stages {
		if err := h.ctx.Err(); err != nil {
			return h, err
		}
		closer, err := stage.start(h.ctx)
		if closer != nil {
			h.closers = append(h.closers, closer)
		}
		if cause := h.ctx.Err(); cause != nil {
			return h, cause // root cancellation is not a provider/startup fault
		}
		if err != nil {
			if !stage.optional {
				return h, errLocalServiceStart
			}
			// Names are fixed composition labels; provider errors and paths
			// never enter this diagnostic.
			log.Printf("[Launcher] Optional %s IPC unavailable.", stage.name)
		}
	}
	if err := h.ctx.Err(); err != nil {
		return h, err
	}
	complete = true
	return h, nil
}

func (h *localServiceHost) beginStop() {
	h.stopOnce.Do(func() {
		h.cancel() // cancels HTTP requests before waiting on any pipe Close
		go func() {
			<-h.startDone
			for i := len(h.closers) - 1; i >= 0; i-- {
				if h.closers[i].Close() != nil {
					h.closeErr = errLocalServiceClose
				}
			}
			close(h.stopped)
		}()
	})
}

func (h *localServiceHost) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errLocalServiceClose
	}
	h.beginStop()
	select {
	case <-h.stopped:
		return h.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (al *AppLauncher) startLocalServices(ctx context.Context) (*localServiceHost, error) {
	hs := al.httpServer
	return startLocalServiceHost(ctx, []localServiceStage{
		{name: "HTTP", start: func(ctx context.Context) (io.Closer, error) {
			run, err := hs.startOwnedHTTP(ctx)
			if run == nil {
				return nil, err // busy/cancelled startup owns no other run
			}
			return localServiceCloser(func() error { return run.Shutdown(context.Background()) }), err
		}},
		{name: "bootstrap", start: func(ctx context.Context) (io.Closer, error) {
			return audioipc.ListenUIBootstrapContext(ctx, func() audioipc.UIBootstrap {
				if ctx.Err() != nil {
					return audioipc.UIBootstrap{Version: 1, Reason: "Local runtime is stopping."}
				}
				return hs.localAuthority().bootstrap()
			})
		}},
		{name: "audio", optional: true, start: func(ctx context.Context) (io.Closer, error) {
			return audioipc.ListenContext(ctx, func() audioipc.Snapshot {
				if ctx.Err() != nil {
					return audioipc.Snapshot{Version: 1, Reason: "Local runtime is stopping."}
				}
				return hs.audioObservation()
			})
		}},
		{name: "workspace", optional: true, start: func(ctx context.Context) (io.Closer, error) {
			return audioipc.ListenResourceWorkspaceContext(ctx, func() any {
				if ctx.Err() != nil {
					return resource.ResourceWorkspace{Version: 1, Reason: "Local runtime is stopping."}
				}
				return hs.resourceWorkspace().Snapshot()
			})
		}},
		{name: "replay", optional: true, start: func(ctx context.Context) (io.Closer, error) {
			return audioipc.ListenReplayResultContext(ctx, func() audioipc.ReplaySnapshot {
				if ctx.Err() != nil {
					return audioipc.ReplaySnapshot{Version: 1, Status: "desktop_unavailable", Reason: "Local runtime is stopping."}
				}
				return hs.replayState.Snapshot()
			})
		}},
	})
}
