package extensions

import (
	"errors"
	"sync"
)

var errAdapterObserverTerminated = errors.New("adapter statistics observer terminated before completion")

// Statistics are an optional, best-effort projection. Counts() remains exact.
// There is at most one callback in flight and one replacement snapshot pending;
// a slow sink cannot retain the state lock or grow a queue of goroutines.
type adapterCountObserver struct {
	mu       sync.Mutex
	callback func(SimulatorCounts)
	wake     chan struct{}
	done     chan struct{}
	pending  SimulatorCounts
	hasValue bool
	started  bool
	closed   bool
	err      error
}

func newAdapterCountObserver(callback func(SimulatorCounts)) *adapterCountObserver {
	if callback == nil {
		return nil
	}
	return &adapterCountObserver{callback: callback, wake: make(chan struct{}, 1), done: make(chan struct{})}
}

// Called while the state owner is locked, preserving snapshot order. This
// method runs no callback or I/O, and never waits for observer capacity.
func (s *AdapterServer) notifyCountsLocked() {
	if s.countObserver != nil {
		s.countObserver.publish(s.counts)
	}
}

// PublishCounts schedules the current numeric snapshot for the optional local
// host observer. It does not contact a provider or wait for a statistics sink.
func (s *AdapterServer) PublishCounts() {
	s.mu.Lock()
	s.notifyCountsLocked()
	s.mu.Unlock()
}

func (o *adapterCountObserver) publish(value SimulatorCounts) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		return
	}
	o.pending, o.hasValue = value, true
	if !o.started {
		o.started = true
		go o.run()
	}
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

func (o *adapterCountObserver) run() {
	normal := false
	defer func() {
		// Callback panic/Goexit cannot escape into the accept loop, and cannot
		// silently cause a replacement worker on the next request.
		if !normal {
			_ = recover()
			o.mu.Lock()
			o.closed, o.hasValue, o.err = true, false, errAdapterObserverTerminated
			o.mu.Unlock()
		}
		close(o.done)
	}()
	for {
		<-o.wake
		o.mu.Lock()
		if o.closed {
			o.hasValue = false
			o.mu.Unlock()
			normal = true
			return
		}
		value, present := o.pending, o.hasValue
		o.hasValue = false
		o.mu.Unlock()
		if present {
			o.callback(value)
		}
	}
}

func (o *adapterCountObserver) stop() <-chan struct{} {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.closed {
		o.closed, o.hasValue = true, false
		if !o.started {
			o.started = true
			close(o.done)
		} else {
			select {
			case o.wake <- struct{}{}:
			default:
			}
		}
	}
	return o.done
}

func (o *adapterCountObserver) failure() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.err
}
