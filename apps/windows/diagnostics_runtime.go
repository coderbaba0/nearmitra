package main

import (
	"context"
	"errors"
	"time"

	"nearmitra-windows-app/providers/iot"
	"nearmitra-windows-app/transports/lan/network"
)

type diagnosticOwner interface{ Shutdown(context.Context) error }
type diagnosticStarter func(context.Context) (diagnosticOwner, error)

type desktopDiagnosticsRuntime struct {
	cancel context.CancelFunc
	owners []diagnosticOwner
}

func startDesktopDiagnostics(ctx context.Context) (*desktopDiagnosticsRuntime, error) {
	return startDiagnosticOwners(ctx,
		func(ctx context.Context) (diagnosticOwner, error) { return network.StartRouterDiagnostics(ctx) },
		func(ctx context.Context) (diagnosticOwner, error) { return iot.StartHardwareDiagnostics(ctx) },
	)
}

func startDiagnosticOwners(ctx context.Context, starters ...diagnosticStarter) (*desktopDiagnosticsRuntime, error) {
	if ctx == nil {
		return nil, errors.New("diagnostic context is required")
	}
	ctx, cancel := context.WithCancel(ctx)
	r := &desktopDiagnosticsRuntime{cancel: cancel}
	for _, start := range starters {
		if err := ctx.Err(); err != nil {
			cancel()
			return r, err
		}
		owner, err := start(ctx)
		if owner != nil {
			r.owners = append(r.owners, owner)
		}
		if err != nil {
			cancel()
			return r, err
		}
	}
	if err := ctx.Err(); err != nil {
		cancel()
		return r, err
	}
	return r, nil
}

// Cancel the entire group before reverse joins. Each native refresh remains
// retained by its actual owner if the caller's shared budget expires.
func (r *desktopDiagnosticsRuntime) Shutdown(ctx context.Context) error {
	if r == nil {
		return nil
	}
	r.cancel()
	var result error
	for i := len(r.owners) - 1; i >= 0; i-- {
		result = errors.Join(result, r.owners[i].Shutdown(ctx))
	}
	return result
}

func stopDesktopDiagnostics(r *desktopDiagnosticsRuntime) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return r.Shutdown(ctx)
}
