package pollcache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func waitTest[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(time.Second):
		t.Fatal("timed out")
		var zero T
		return zero
	}
}

func stopTest(t *testing.T, r *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := r.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestManagedStartIsLazyAndCancelledStartCannotResurrect(t *testing.T) {
	var calls atomic.Int32
	c := New(time.Hour, func(context.Context) int { return int(calls.Add(1)) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r, err := c.Start(ctx); r != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("%v %v", r, err)
	}
	if c.Get() != 0 || calls.Load() != 0 {
		t.Fatal("cancelled managed cache started a probe")
	}
	r, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer stopTest(t, r)
	if calls.Load() != 0 {
		t.Fatal("startup probed")
	}
	if c.Get() != 1 || c.Get() != 1 || calls.Load() != 1 {
		t.Fatal("first/cached read changed")
	}
}

func TestConcurrentFirstGettersShareOneProbeAndSerialTicks(t *testing.T) {
	var calls atomic.Int32
	entered := make(chan int, 3)
	release := make(chan struct{}, 3)
	ticks := make(chan time.Time, 1)
	clockReady := make(chan struct{})
	c := New(time.Hour, func(context.Context) int { n := int(calls.Add(1)); entered <- n; <-release; return n })
	c.ticks = func() tickSource { close(clockReady); return tickSource{ticks, func() {}} }
	r, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer stopTest(t, r)
	results := make(chan int, 20)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- c.Get() }()
	}
	if waitTest(t, entered) != 1 {
		t.Fatal("first probe")
	}
	select {
	case <-results:
		t.Fatal("getter returned before first probe")
	default:
	}
	release <- struct{}{}
	wg.Wait()
	for i := 0; i < 20; i++ {
		if waitTest(t, results) != 1 {
			t.Fatal("getters disagree")
		}
	}
	waitTest(t, clockReady)
	ticks <- time.Time{}
	if waitTest(t, entered) != 2 {
		t.Fatal("tick probe")
	}
	if c.Get() != 1 {
		t.Fatal("read waited for periodic refresh or replaced saved value")
	}
	ticks <- time.Time{} // A slow probe retains exactly one worker, not one worker per tick.
	if calls.Load() != 2 {
		t.Fatal("overlapping probes")
	}
	release <- struct{}{}
	if waitTest(t, entered) != 3 {
		t.Fatal("queued tick")
	}
	release <- struct{}{}
}

func TestBlockedInitialProbeRetainedAndCancelledGetterReturnsCache(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	c := New(time.Hour, func(context.Context) int { calls.Add(1); close(entered); <-release; return 999 })
	r, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan int, 1)
	go func() { result <- c.Get() }()
	waitTest(t, entered)
	expired, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(r.Shutdown(expired), context.Canceled) {
		t.Fatal("false completion")
	}
	if waitTest(t, result) != 0 {
		t.Fatal("cancelled getter fabricated a result")
	}
	if c.Get() != 0 || calls.Load() != 1 {
		t.Fatal("managed stop restarted probe")
	}
	if next, err := c.Start(context.Background()); next != nil || !errors.Is(err, errBusy) {
		t.Fatal("lost pending owner")
	}
	close(release)
	stopTest(t, r)
	if c.Get() != 0 {
		t.Fatal("late native result published")
	}
}

func TestCancelledPeriodicProbeKeepsLastObservation(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	ready := make(chan struct{})
	ticks := make(chan time.Time, 1)
	var calls atomic.Int32
	c := New(time.Hour, func(context.Context) int {
		if calls.Add(1) == 1 {
			return 17
		}
		close(entered)
		<-release
		return 99
	})
	c.ticks = func() tickSource { close(ready); return tickSource{ticks, func() {}} }
	r, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if c.Get() != 17 {
		t.Fatal("first observation")
	}
	waitTest(t, ready)
	ticks <- time.Time{}
	waitTest(t, entered)
	expired, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(r.Shutdown(expired), context.Canceled) {
		t.Fatal("native work falsely stopped")
	}
	if c.Get() != 17 {
		t.Fatal("prior observation lost")
	}
	close(release)
	stopTest(t, r)
	if c.Get() != 17 || calls.Load() != 2 {
		t.Fatal("cancelled refresh published or getter resurrected")
	}
}

func TestLegacyFirstGetterRemainsSynchronousWithoutAdoptingItsOwner(t *testing.T) {
	c := New(time.Hour, func(context.Context) string { return "cached" })
	if c.Get() != "cached" {
		t.Fatal("legacy first read")
	}
	if r, err := c.Start(context.Background()); r != nil || !errors.Is(err, errBusy) {
		t.Fatal("managed startup adopted a legacy worker")
	}
	c.mu.Lock()
	r := &Runtime{run: c.run}
	c.mu.Unlock()
	stopTest(t, r)
	if c.Get() != "cached" {
		t.Fatal("saved value changed")
	}
}

func TestDiagnosticLifecycleThousandCycles(t *testing.T) {
	var calls atomic.Int32
	c := New(time.Hour, func(context.Context) int { return int(calls.Add(1)) })
	for i := 1; i <= 1000; i++ {
		r, err := c.Start(context.Background())
		if err != nil {
			t.Fatal(i, err)
		}
		if c.Get() != i {
			t.Fatal("wrong generation", i)
		}
		stopTest(t, r)
		if c.Get() != i || int(calls.Load()) != i {
			t.Fatal("resurrection", i)
		}
	}
	t.Log("1000 serial synthetic refresh/start/stop cycles; no native providers")
}
