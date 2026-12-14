// Package runtimehost owns the bounded lifecycle of the compiled local services.
// It does not select providers, listen on transports, or present a user interface.
package runtimehost

import (
	"context"
	"errors"
	"io"
	"sync"
)

// MaxStages is the existing bound for the five compiled local listeners.
const MaxStages = 5

var ErrStart = errors.New("required local service could not start")
var ErrClose = errors.New("local service cleanup completed with an error")

// Stage starts one compiled service. A partially started stage must return its
// owned closer even when it returns an error. OnUnavailable receives no provider
// error and is called only for an optional startup failure.
type Stage struct {
	Start         func(context.Context) (io.Closer, error)
	Optional      bool
	OnUnavailable func()
}

// Host cancels requests before cleaning up its owned services in reverse order.
// A caller's shutdown deadline does not relinquish ownership of pending cleanup.
type Host struct {
	ctx       context.Context
	cancel    context.CancelFunc
	startDone chan struct{}
	stopped   chan struct{}
	stopOnce  sync.Once
	closers   []io.Closer // startup-owned until startDone closes
	closeErr  error       // published before stopped closes
}

// Start validates the entire bounded composition before starting any service.
// A startup failure returns the host when it owns partial cleanup.
func Start(parent context.Context, stages []Stage) (*Host, error) {
	if parent == nil || len(stages) == 0 || len(stages) > MaxStages {
		return nil, ErrStart
	}
	for _, stage := range stages {
		if stage.Start == nil {
			return nil, ErrStart
		}
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}

	h := &Host{startDone: make(chan struct{}), stopped: make(chan struct{})}
	h.ctx, h.cancel = context.WithCancel(parent)
	context.AfterFunc(h.ctx, h.RequestStop)
	complete := false
	defer func() {
		if !complete {
			h.RequestStop()
		}
		close(h.startDone)
	}()
	for _, stage := range stages {
		if err := h.ctx.Err(); err != nil {
			return h, err
		}
		closer, err := stage.Start(h.ctx)
		if closer != nil {
			h.closers = append(h.closers, closer)
		}
		if cause := h.ctx.Err(); cause != nil {
			return h, cause // root cancellation is not a provider/startup fault
		}
		if err != nil {
			if !stage.Optional {
				return h, ErrStart
			}
			if stage.OnUnavailable != nil {
				stage.OnUnavailable()
			}
		}
	}
	if err := h.ctx.Err(); err != nil {
		return h, err
	}
	complete = true
	return h, nil
}

// Context is the shared request lifetime passed to each startup stage.
func (h *Host) Context() context.Context { return h.ctx }

// RequestStop cancels requests immediately and starts one cleanup worker. That
// worker waits for startup to finish before reading the owned closer list.
func (h *Host) RequestStop() {
	h.stopOnce.Do(func() {
		h.cancel()
		go func() {
			<-h.startDone
			for i := len(h.closers) - 1; i >= 0; i-- {
				if h.closers[i].Close() != nil {
					h.closeErr = ErrClose
				}
			}
			close(h.stopped)
		}()
	})
}

// Shutdown requests cancellation and waits for actual cleanup or ctx's deadline.
func (h *Host) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return ErrClose
	}
	h.RequestStop()
	select {
	case <-h.stopped:
		return h.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}
