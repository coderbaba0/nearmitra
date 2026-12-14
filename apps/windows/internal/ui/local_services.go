package ui

import (
	"context"
	"io"
	"log"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/runtime/runtimehost"
)

var errLocalServiceStart = runtimehost.ErrStart

// The legacy composition facade retains the five concrete local listeners.
// Runtimehost owns their lifecycle; this package supplies bindings and logging.
type localServiceStage struct {
	name     string
	optional bool
	start    func(context.Context) (io.Closer, error)
}

type localServiceHost = runtimehost.Host
type localServiceCloser func() error

func (f localServiceCloser) Close() error { return f() }

func startLocalServiceHost(parent context.Context, stages []localServiceStage) (*localServiceHost, error) {
	if parent == nil || len(stages) == 0 || len(stages) > runtimehost.MaxStages {
		return nil, errLocalServiceStart
	}
	bound := make([]runtimehost.Stage, len(stages))
	for i, stage := range stages {
		bound[i] = runtimehost.Stage{Start: stage.start, Optional: stage.optional}
		if stage.optional {
			// Fixed composition labels only; provider errors and paths never
			// enter this diagnostic. No UI callback participates in authority.
			name := stage.name
			bound[i].OnUnavailable = func() {
				log.Printf("[Launcher] Optional %s IPC unavailable.", name)
			}
		}
	}
	return runtimehost.Start(parent, bound)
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
