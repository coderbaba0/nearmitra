package extensions

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

type adapterRuntime struct {
	stopping atomic.Bool
	once     sync.Once
	done     chan struct{}
	err      error // Published by closing done; no state read before completion.
}

func newAdapterRuntime() *adapterRuntime { return &adapterRuntime{done: make(chan struct{})} }

func (s *AdapterServer) isStopping() bool {
	return s.runtime != nil && s.runtime.stopping.Load()
}

// Close requests stop once and bounds only this caller's wait. One retained
// owner waits for actual provider/observer completion, even if either ignores
// cancellation. Expiry does not prove their code stopped. No saved grant or key
// is modified: stopping a process is distinct from durable revocation.
func (s *AdapterServer) Close(ctx context.Context) error {
	if s.runtime == nil {
		return errors.New("adapter runtime was not initialized")
	}
	runtime := s.runtime
	runtime.stopping.Store(true)
	runtime.once.Do(func() {
		go func() {
			s.mu.Lock()
			read := s.activeRead
			if read != nil {
				read.lease.RequestCancel()
				read.cancel()
			}
			observer := s.countObserver
			var observed <-chan struct{}
			if observer != nil {
				observed = observer.stop()
			}
			s.mu.Unlock()
			if read != nil {
				<-read.done
			}
			if observed != nil {
				<-observed
				runtime.err = observer.failure()
			}
			close(runtime.done)
		}()
	})
	select {
	case <-runtime.done:
		return runtime.err
	default:
	}
	select {
	case <-runtime.done:
		return runtime.err
	case <-ctx.Done():
		return ctx.Err()
	}
}
