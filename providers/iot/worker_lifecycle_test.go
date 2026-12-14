package iot

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func workerWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(time.Second):
		t.Fatal("worker fixture timed out")
		var zero T
		return zero
	}
}
func workerStop(t *testing.T, owner interface{ Shutdown(context.Context) error }) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := owner.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}
func workerPending(t *testing.T, owner interface{ Shutdown(context.Context) error }) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if !errors.Is(owner.Shutdown(ctx), context.DeadlineExceeded) {
		t.Fatal("unreturned work falsely completed")
	}
}

func managerFixturePorts() managerWorkerPorts {
	return managerWorkerPorts{
		support:   func() HardwareSupportMatrix { return HardwareSupportMatrix{WiFiAdapterName: "fixture"} },
		configDir: func() (string, error) { return "fixture", nil }, loadGateway: func(string, bool) {}, loadSchedules: func(string, bool) {}, runSchedules: func(context.Context, time.Time) {},
	}
}

func TestIOTWorkerCancelledAndNilConstructorsDoNoWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, input := range []context.Context{nil, ctx} {
		p := managerFixturePorts()
		p.support = func() HardwareSupportMatrix { t.Fatal("cancelled startup probed"); return HardwareSupportMatrix{} }
		if m, err := newManagerContext(input, p); m != nil || err == nil {
			t.Fatal("cancelled manager acquired")
		}
		if a, err := newAutomationEngineContext(input, nil, nil, automationWorkerPorts{}); a != nil || err == nil {
			t.Fatal("cancelled automation acquired")
		}
	}
}

func TestIOTManagerInitializationOrderAndPartialCancellation(t *testing.T) {
	for _, cancelStep := range []string{"", "support", "directory", "gateway", "schedules"} {
		t.Run(cancelStep, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var steps []string
			step := func(name string) {
				steps = append(steps, name)
				if name == cancelStep {
					cancel()
				}
			}
			p := managerFixturePorts()
			p.support = func() HardwareSupportMatrix {
				step("support")
				return HardwareSupportMatrix{WiFiAdapterName: "fixture"}
			}
			p.configDir = func() (string, error) { step("directory"); return "fixture", nil }
			p.loadGateway = func(path string, ok bool) {
				if path != filepath.Join("fixture", "NearMitra", "hardware.json") || !ok {
					t.Error("gateway binding changed")
				}
				step("gateway")
			}
			p.loadSchedules = func(path string, ok bool) {
				if path != filepath.Join("fixture", "NearMitra", "relay-schedules.json") || !ok {
					t.Error("schedule binding changed")
				}
				step("schedules")
			}
			p.ticks = func(interval time.Duration) (<-chan time.Time, func()) {
				if interval != time.Second {
					t.Error("manager interval")
				}
				return make(chan time.Time), func() {}
			}
			m, err := newManagerContext(ctx, p)
			if m == nil {
				t.Fatal("lost partial handle")
			}
			if cancelStep != "" {
				if !errors.Is(err, context.Canceled) || m.worker != nil || steps[len(steps)-1] != cancelStep {
					t.Fatal("cancelled init advanced", steps, err)
				}
			} else if err != nil || !reflect.DeepEqual(steps, []string{"support", "directory", "gateway", "schedules"}) {
				t.Fatal("order", steps, err)
			}
			workerStop(t, m)
			m.Close()
			m.Close()
		})
	}
}

func TestIOTManagerRetainsBlockedInitializationOnCallerStack(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := managerFixturePorts()
	p.support = func() HardwareSupportMatrix { close(entered); <-release; return HardwareSupportMatrix{} }
	type result struct {
		m   *Manager
		err error
	}
	done := make(chan result, 1)
	finished := make(chan struct{})
	go func() { defer close(finished); m, err := newManagerContext(ctx, p); done <- result{m, err} }()
	defer func() { cancel(); unblock(); workerWait(t, finished) }()
	workerWait(t, entered)
	cancel()
	select {
	case <-done:
		t.Fatal("native initialization detached")
	case <-time.After(15 * time.Millisecond):
	}
	unblock()
	r := workerWait(t, done)
	if r.m == nil || !errors.Is(r.err, context.Canceled) {
		t.Fatal(r.err)
	}
	workerStop(t, r.m)
}

func TestIOTManagerRetainsActionAndTickerStop(t *testing.T) {
	ticks := make(chan time.Time, 1)
	ready, entered, release, stopEntered, stopRelease := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var actionRelease, cleanupRelease sync.Once
	unblock := func() { actionRelease.Do(func() { close(release) }); cleanupRelease.Do(func() { close(stopRelease) }) }
	var actions atomic.Int32
	p := managerFixturePorts()
	p.ticks = func(d time.Duration) (<-chan time.Time, func()) {
		if d != time.Second {
			t.Error("interval changed")
		}
		close(ready)
		return ticks, func() { close(stopEntered); <-stopRelease }
	}
	p.runSchedules = func(context.Context, time.Time) { actions.Add(1); close(entered); <-release }
	m, err := newManagerContext(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); workerStop(t, m) }()
	workerWait(t, ready)
	ticks <- time.Time{}
	workerWait(t, entered)
	workerPending(t, m)
	ticks <- time.Time{}
	actionRelease.Do(func() { close(release) })
	workerWait(t, stopEntered)
	workerPending(t, m)
	cleanupRelease.Do(func() { close(stopRelease) })
	workerStop(t, m)
	m.Close()
	m.Close()
	if actions.Load() != 1 {
		t.Fatal("queued tick admitted after cancel")
	}
}

func TestIOTAutomationRetainsCallbackAndSkipsLaterRows(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	ticks := make(chan time.Time, 1)
	ready, entered, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	var actions atomic.Int32
	p := automationWorkerPorts{now: func() time.Time { return now }, toggleRelay: func(string) (bool, error) { actions.Add(1); return false, errors.New("fixture action failure") }, testPrint: func(string) error { t.Error("unexpected print"); return nil }, ticks: func(d time.Duration) (<-chan time.Time, func()) {
		if d != 5*time.Second {
			t.Error("automation interval")
		}
		close(ready)
		return ticks, func() {}
	}}
	a, err := newAutomationEngineContext(context.Background(), &Manager{}, func(event string) {
		if event != "Automation failed: fixture action failure" {
			t.Error(event)
		}
		close(entered)
		<-release
	}, p)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); workerStop(t, a) }()
	a.mu.Lock()
	a.schedules["one"] = &AITaskSchedule{ID: "one", Action: "turn_on_timer", IsActive: true, ScheduledAt: now.Add(-time.Second)}
	a.schedules["two"] = &AITaskSchedule{ID: "two", Action: "turn_on_timer", IsActive: true, ScheduledAt: now.Add(-time.Second)}
	a.mu.Unlock()
	workerWait(t, ready)
	ticks <- now
	workerWait(t, entered)
	workerPending(t, a)
	ticks <- now
	unblock()
	workerStop(t, a)
	a.Close()
	a.Close()
	rescheduled := 0
	for _, row := range a.GetSchedules() {
		if row.ScheduledAt.Equal(now.Add(24 * time.Hour)) {
			rescheduled++
		}
	}
	if actions.Load() != 1 || rescheduled != 1 {
		t.Fatal("admitted result lost or later action admitted", actions.Load(), rescheduled)
	}
}

func TestIOTWorkerThousandCyclesAndNilShutdown(t *testing.T) {
	var actions atomic.Int32
	for i := 0; i < 1000; i++ {
		ticks := make(chan time.Time, 1)
		ready, actionDone := make(chan struct{}), make(chan struct{})
		p := managerFixturePorts()
		p.runSchedules = func(context.Context, time.Time) { actions.Add(1); close(actionDone) }
		p.ticks = func(time.Duration) (<-chan time.Time, func()) { close(ready); return ticks, func() {} }
		m, err := newManagerContext(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		workerWait(t, ready)
		if m.Shutdown(nil) == nil || m.worker.ctx.Err() != nil {
			t.Fatal("nil Shutdown cancelled valid worker")
		}
		ticks <- time.Time{}
		workerWait(t, actionDone)
		workerStop(t, m)
		workerStop(t, m)
	}
	if actions.Load() != 1000 {
		t.Fatal("cycle mismatch")
	}
}

func TestIOTWorkerPanicReturnsStaticFaultAfterCleanup(t *testing.T) {
	var cleanup atomic.Int32
	ticks := make(chan time.Time, 1)
	p := managerFixturePorts()
	p.runSchedules = func(context.Context, time.Time) { panic("PRIVATE fixture panic") }
	p.ticks = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() { cleanup.Add(1) } }
	m, err := newManagerContext(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	ticks <- time.Time{}
	workerWait(t, m.worker.done)
	if err := m.Shutdown(context.Background()); err != errWorkerFailure || cleanup.Load() != 1 {
		t.Fatal("fault lost/leaked or cleanup incomplete", err)
	}
}
