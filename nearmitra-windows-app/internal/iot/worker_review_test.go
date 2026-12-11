package iot

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Capture the first admission observation before cancellation so this test
// deterministically exercises the context check after acquiring ae.mu.
type workerReviewAdmissionContext struct {
	context.Context
	checked chan struct{}
	once    sync.Once
}

func (ctx *workerReviewAdmissionContext) Err() error {
	err := ctx.Context.Err()
	ctx.once.Do(func() { close(ctx.checked) })
	return err
}

func TestIOTWorkerReviewCancelledAutomationMutexWaiterDoesNoWork(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	ctx := &workerReviewAdmissionContext{Context: parent, checked: make(chan struct{})}
	var actions, events atomic.Int32
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	a := &AutomationEngine{
		schedules: map[string]*AITaskSchedule{"due": {ID: "due", IsActive: true, Action: "turn_on_timer", ScheduledAt: now.Add(-time.Second)}},
		onEvent:   func(string) { events.Add(1) },
		ports: automationWorkerPorts{
			toggleRelay: func(string) (bool, error) { actions.Add(1); return false, errors.New("fixture action") },
			testPrint:   func(string) error { actions.Add(1); return nil },
		},
	}
	a.mu.Lock()
	var unlockOnce sync.Once
	unlock := func() { unlockOnce.Do(a.mu.Unlock) }
	done := make(chan struct{})
	go func() { defer close(done); a.evaluate(ctx, now) }()
	defer func() { cancel(); unlock(); workerWait(t, done) }()
	workerWait(t, ctx.checked)
	cancel()
	select {
	case <-done:
		t.Fatal("automation bypassed held schedule mutex")
	case <-time.After(15 * time.Millisecond):
	}
	unlock()
	workerWait(t, done)
	if actions.Load() != 0 || events.Load() != 0 || !a.GetSchedules()[0].ScheduledAt.Equal(now.Add(-time.Second)) {
		t.Fatal("cancelled mutex waiter acted, published or advanced its schedule")
	}
}

func TestIOTWorkerReviewFactoryAndCleanupPanicRemainStaticFaults(t *testing.T) {
	for _, phase := range []string{"factory", "cleanup"} {
		t.Run(phase, func(t *testing.T) {
			ready := make(chan struct{})
			p := managerFixturePorts()
			p.ticks = func(time.Duration) (<-chan time.Time, func()) {
				if phase == "factory" {
					panic("PRIVATE ticker factory fixture")
				}
				close(ready)
				return make(chan time.Time), func() { panic("PRIVATE ticker cleanup fixture") }
			}
			m, err := newManagerContext(context.Background(), p)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				_ = m.Shutdown(ctx)
			}()
			if phase == "cleanup" {
				workerWait(t, ready)
				m.worker.cancel()
			}
			workerWait(t, m.worker.done)
			for i := 0; i < 2; i++ {
				err := m.Shutdown(context.Background())
				if err != errWorkerFailure || strings.Contains(err.Error(), "PRIVATE") || m.worker.ctx.Err() == nil {
					t.Fatal("panic lost its static fault or retained worker context", err)
				}
			}
		})
	}
}

func TestIOTWorkerReviewBlockedFactoryRetainsLateTickerCleanup(t *testing.T) {
	entered, release, stopEntered, stopRelease := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce, stopOnce sync.Once
	unblockFactory := func() { releaseOnce.Do(func() { close(release) }) }
	unblockStop := func() { stopOnce.Do(func() { close(stopRelease) }) }
	var actions atomic.Int32
	ticks := make(chan time.Time, 1)
	ticks <- time.Time{}
	p := managerFixturePorts()
	p.runSchedules = func(context.Context, time.Time) { actions.Add(1) }
	p.ticks = func(time.Duration) (<-chan time.Time, func()) {
		close(entered)
		<-release
		return ticks, func() { close(stopEntered); <-stopRelease }
	}
	m, err := newManagerContext(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblockFactory(); unblockStop(); workerStop(t, m) }()
	workerWait(t, entered)
	workerPending(t, m)
	unblockFactory()
	workerWait(t, stopEntered)
	workerPending(t, m)
	unblockStop()
	workerStop(t, m)
	if actions.Load() != 0 {
		t.Fatal("late ticker admitted work after cancellation")
	}
}
