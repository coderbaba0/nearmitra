package pollcache

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func reviewCache(probe func(context.Context) int) *Cache[int] {
	c := New(time.Hour, probe)
	c.ticks = func() tickSource { return tickSource{c: make(chan time.Time), stop: func() {}} }
	return c
}

func reviewWait(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("synthetic poll-cache worker did not reach expected state")
	}
}

func reviewStop(t *testing.T, owner *Runtime, expected error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := owner.Shutdown(ctx); err != expected {
		t.Error("retained poll-cache cleanup result changed", err)
	}
}

func TestCacheReviewBusyAndOldHandleCannotAdoptSuccessor(t *testing.T) {
	var probes atomic.Int32
	c := reviewCache(func(context.Context) int { probes.Add(1); return 42 })
	old, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if other, err := c.Start(context.Background()); other != nil || err != errBusy || probes.Load() != 0 || c.run != old.run {
		t.Fatal("busy bind adopted another owner or requested a lazy probe", err)
	}
	reviewStop(t, old, nil)
	current, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer reviewStop(t, current, nil)
	reviewStop(t, old, nil)
	if current.run.ctx.Err() != nil || c.run != current.run || c.Get() != 42 || probes.Load() != 1 {
		t.Fatal("old handle stopped or replaced the successor")
	}
}

func TestCacheReviewTickerStopRemainsOwnedUntilActualReturn(t *testing.T) {
	c := reviewCache(func(context.Context) int { return 7 })
	stopEntered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	var stops atomic.Int32
	c.ticks = func() tickSource {
		return tickSource{c: make(chan time.Time), stop: func() {
			stops.Add(1)
			close(stopEntered)
			<-release
		}}
	}
	owner, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); reviewStop(t, owner, nil) }()
	if c.Get() != 7 {
		t.Fatal("first getter returned before initial refresh")
	}
	short, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := owner.Shutdown(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("blocked ticker stop was falsely reported complete", err)
	}
	reviewWait(t, stopEntered)
	if successor, err := c.Start(context.Background()); successor != nil || err != errBusy || c.Get() != 7 {
		t.Fatal("pending ticker stop permitted replacement or getter resurrection", err)
	}
	select {
	case <-owner.run.done:
		t.Fatal("worker done preceded ticker Stop completion")
	default:
	}
	unblock()
	reviewStop(t, owner, nil)
	if stops.Load() != 1 {
		t.Fatal("ticker Stop was duplicated")
	}
}

func TestCacheReviewPanicIsStaticTerminalFailure(t *testing.T) {
	for _, onTick := range []bool{false, true} {
		t.Run(map[bool]string{false: "first_probe", true: "tick_probe"}[onTick], func(t *testing.T) {
			var probes, stops atomic.Int32
			c := reviewCache(func(context.Context) int {
				if probes.Add(1) == 1 && onTick {
					return 9
				}
				panic("PRIVATE native diagnostic failure")
			})
			ticks := make(chan time.Time, 1)
			c.ticks = func() tickSource { return tickSource{c: ticks, stop: func() { stops.Add(1) }} }
			owner, err := c.Start(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer reviewStop(t, owner, errProbe)
			want, count := 0, int32(1)
			if onTick {
				want, count = 9, 2
				if c.Get() != want {
					t.Fatal("initial observation missing")
				}
				ticks <- time.Now()
			} else if c.Get() != want {
				t.Fatal("failed initial refresh invented an observation")
			}
			reviewWait(t, owner.run.done)
			if err := owner.Shutdown(context.Background()); err != errProbe || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("panic payload escaped the static failure or failure was hidden", err)
			}
			for i := 0; i < 10; i++ {
				if c.Get() != want {
					t.Fatal("terminal failure changed saved observation")
				}
			}
			if next, err := c.Start(context.Background()); next != nil || err != errProbe || probes.Load() != count {
				t.Fatal("terminal failure implicitly or explicitly resurrected a worker", err)
			}
			if onTick && stops.Load() != 1 {
				t.Fatal("panic on interval refresh abandoned ticker cleanup")
			}
		})
	}
}

func TestCacheReviewFailedManagedBindCannotFallBackToLegacyProbe(t *testing.T) {
	for _, nilContext := range []bool{false, true} {
		t.Run(map[bool]string{false: "cancelled", true: "nil"}[nilContext], func(t *testing.T) {
			var probes atomic.Int32
			c := reviewCache(func(context.Context) int { probes.Add(1); return 4 })
			var ctx context.Context
			if !nilContext {
				cancelled, cancel := context.WithCancel(context.Background())
				cancel()
				ctx = cancelled
			}
			if owner, err := c.Start(ctx); owner != nil || err == nil {
				t.Fatal("failed managed bind acquired a worker")
			}
			for i := 0; i < 10; i++ {
				if c.Get() != 0 || probes.Load() != 0 || c.run != nil {
					t.Fatal("failed managed bind fell back to an unmanaged probe")
				}
			}
			owner, err := c.Start(context.Background())
			if err != nil {
				t.Fatal("later explicit valid bind was not usable", err)
			}
			defer reviewStop(t, owner, nil)
			if c.Get() != 4 || probes.Load() != 1 {
				t.Fatal("explicit valid bind did not retain first-get behavior")
			}
		})
	}
}

func TestCacheReviewNilShutdownDoesNotCancelValidOwner(t *testing.T) {
	c := reviewCache(func(context.Context) int { return 3 })
	owner, err := c.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer reviewStop(t, owner, nil)
	if err := owner.Shutdown(nil); err == nil || owner.run.ctx.Err() != nil || c.Get() != 3 {
		t.Fatal("invalid cleanup caller cancelled or adopted a valid owner", err)
	}
}

func TestCacheReviewCancelledFirstProbeCannotPublishAfterReturning(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	var probes atomic.Int32
	c := reviewCache(func(context.Context) int { probes.Add(1); close(entered); <-release; return 99 })
	c.value = 11 // Saved observation from an earlier completed process-local run.
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	owner, err := c.Start(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); reviewStop(t, owner, nil) }()
	result := make(chan int, 1)
	go func() { result <- c.Get() }()
	reviewWait(t, entered)
	cancel()
	select {
	case got := <-result:
		if got != 11 {
			t.Fatal("cancelled getter invented a first observation")
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled getter remained blocked behind native enumeration")
	}
	short, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	if err := owner.Shutdown(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("native first probe was abandoned", err)
	}
	if next, err := c.Start(context.Background()); next != nil || err != errBusy {
		t.Fatal("blocked native probe allowed a replacement", err)
	}
	unblock()
	reviewStop(t, owner, nil)
	if c.Get() != 11 || probes.Load() != 1 {
		t.Fatal("cancelled late native result was published or restarted")
	}
}
