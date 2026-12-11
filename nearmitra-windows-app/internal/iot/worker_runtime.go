package iot

import (
	"context"
	"errors"
	"time"
)

var (
	errWorkerContext = errors.New("IoT worker context is required")
	errWorkerFailure = errors.New("IoT worker failed; cleanup review is required")
)

// A worker owns its ticker, admitted action and ticker cleanup until done closes.
// Actions remain synchronous, including any native operation or callback they use.
type serialWorker struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	err    error // Written by the worker and read only after done closes.
}

type workerTickerFactory func(time.Duration) (<-chan time.Time, func())

func defaultWorkerTicker(interval time.Duration) (<-chan time.Time, func()) {
	ticker := time.NewTicker(interval)
	return ticker.C, ticker.Stop
}

func workerContextError(ctx context.Context) error {
	if ctx == nil {
		return errWorkerContext
	}
	return ctx.Err()
}

func startSerialWorker(parent context.Context, interval time.Duration, ticks workerTickerFactory, action func(context.Context, time.Time)) (*serialWorker, error) {
	if err := workerContextError(parent); err != nil {
		return nil, err
	}
	if ticks == nil {
		ticks = defaultWorkerTicker
	}
	ctx, cancel := context.WithCancel(parent)
	worker := &serialWorker{ctx: ctx, cancel: cancel, done: make(chan struct{})}
	go func() {
		defer func() {
			if recover() != nil {
				worker.err = errWorkerFailure
			}
			cancel()
			close(worker.done)
		}()
		if ctx.Err() != nil {
			return
		}
		ch, stop := ticks(interval)
		if stop != nil {
			defer stop()
		}
		for {
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case now, ok := <-ch:
				if !ok || ctx.Err() != nil {
					return
				}
				action(ctx, now)
			}
		}
	}()
	return worker, nil
}

func (worker *serialWorker) shutdown(ctx context.Context) error {
	if ctx == nil {
		return errWorkerContext
	}
	if worker == nil {
		return nil
	}
	worker.cancel()
	select {
	case <-worker.done:
		return worker.err
	default:
	}
	select {
	case <-worker.done:
		return worker.err
	case <-ctx.Done():
		select {
		case <-worker.done:
			return worker.err
		default:
			return ctx.Err()
		}
	}
}
