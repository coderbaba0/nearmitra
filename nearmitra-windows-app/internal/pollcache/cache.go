// Package pollcache owns serial, lazily requested diagnostic refreshes. It is
// internal lifecycle plumbing, not a resource registry or readiness provider.
package pollcache

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	errBusy    = errors.New("diagnostic refresh owner is still running")
	errProbe   = errors.New("diagnostic refresh failed")
	errContext = errors.New("diagnostic context is required")
)

type tickSource struct {
	c    <-chan time.Time
	stop func()
}

// Cache stores values copied by value. Callers must use immutable values (or
// provide their own deep copies); the two diagnostic consumers contain scalars.
type Cache[T any] struct {
	mu      sync.Mutex
	value   T
	managed bool
	run     *run
	probe   func(context.Context) T
	ticks   func() tickSource
}

type run struct {
	ctx          context.Context
	cancel       context.CancelFunc
	requested    chan struct{}
	hasRequested bool // guarded by Cache.mu
	firstDone    chan struct{}
	done         chan struct{}
	err          error // written by the sole worker; read only after done
}

// Runtime is a handle to exactly one run, including any pending native probe.
// A timeout does not release that run or assert native cancellation.
type Runtime struct{ run *run }

// New starts no work. The first Get requests the initial synchronous refresh;
// later reads use the cache, and only the worker's interval refreshes it.
func New[T any](interval time.Duration, probe func(context.Context) T) *Cache[T] {
	if interval <= 0 || probe == nil {
		panic("invalid diagnostic cache configuration")
	}
	return &Cache[T]{probe: probe, ticks: func() tickSource {
		ticker := time.NewTicker(interval)
		return tickSource{c: ticker.C, stop: ticker.Stop}
	}}
}

// Start binds this cache to a managed lifetime without probing. Once managed,
// Get never implicitly starts another run, including after cancellation/failure.
// Failed or busy starts never return a handle to somebody else's run.
func (c *Cache[T]) Start(ctx context.Context) (*Runtime, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.managed = true
	if ctx == nil {
		return nil, errContext
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.run != nil {
		select {
		case <-c.run.done:
			if c.run.err != nil {
				return nil, c.run.err
			}
		default:
			return nil, errBusy
		}
	}
	r := c.startLocked(ctx)
	return &Runtime{run: r}, nil
}

func (c *Cache[T]) startLocked(ctx context.Context) *run {
	ctx, cancel := context.WithCancel(ctx)
	r := &run{ctx: ctx, cancel: cancel, requested: make(chan struct{}, 1), firstDone: make(chan struct{}), done: make(chan struct{})}
	c.run = r
	go c.work(r)
	return r
}

// Get preserves the legacy unmanaged first-call startup facade. Desktop root
// binds Start before any getter; headless never initializes these caches.
func (c *Cache[T]) Get() T {
	c.mu.Lock()
	r := c.run
	if r == nil && !c.managed {
		r = c.startLocked(context.Background())
	}
	if r != nil && !r.hasRequested && r.ctx.Err() == nil {
		r.hasRequested = true
		r.requested <- struct{}{}
	}
	c.mu.Unlock()
	if r != nil {
		select {
		case <-r.firstDone:
		case <-r.ctx.Done():
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func (c *Cache[T]) work(r *run) {
	defer func() {
		if recover() != nil {
			r.err = errProbe
		}
		r.cancel()
		close(r.done)
	}()
	select {
	case <-r.ctx.Done():
		return
	case <-r.requested:
	}
	if !c.refresh(r) {
		return
	}
	close(r.firstDone)
	ticks := c.ticks()
	defer ticks.stop()
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticks.c:
			if !c.refresh(r) {
				return
			}
		}
	}
}

func (c *Cache[T]) refresh(r *run) bool {
	// Native enumeration may ignore ctx; it stays on this retained worker. No
	// mutex is held during the call, and no detached replacement is permitted.
	if r.ctx.Err() != nil {
		return false
	}
	value := c.probe(r.ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.run != r || r.ctx.Err() != nil {
		return false
	}
	c.value = value
	return true
}

func (r *Runtime) Shutdown(ctx context.Context) error {
	if r == nil || r.run == nil {
		return nil
	}
	if ctx == nil {
		return errContext
	}
	r.run.cancel()
	select {
	case <-r.run.done:
		return r.run.err
	default:
	}
	select {
	case <-r.run.done:
		return r.run.err
	case <-ctx.Done():
		return ctx.Err()
	}
}
