package ui

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

type testIncomingTimer struct {
	tick        chan time.Time
	stopEntered chan struct{}
	stopRelease <-chan struct{}
	stopped     chan struct{}
}

func (t *testIncomingTimer) channel() <-chan time.Time { return t.tick }
func (t *testIncomingTimer) stop() bool {
	if t.stopEntered != nil {
		close(t.stopEntered)
	}
	if t.stopRelease != nil {
		<-t.stopRelease
	}
	if t.stopped != nil {
		close(t.stopped)
	}
	return false
}

func managedMediaFixture(t *testing.T) (*incomingMediaFixture, *localBackgroundRuntime) {
	t.Helper()
	f := newIncomingMediaFixture(t)
	r := newLocalBackgroundRuntime(context.Background())
	cleanup, err := f.m.bindBackground(r)
	if err != nil {
		t.Fatal(err)
	}
	r.finishStartup(cleanup)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := r.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	return f, r
}

func TestIncomingMediaRuntimePureBindAndSilentShutdown(t *testing.T) {
	f, r := managedMediaFixture(t)
	if f.m.request != nil || f.m.uiID != "" {
		t.Fatal("bind authorized media")
	}
	f.attach(t)
	request := f.offer(t)
	f.start(t, request)
	if _, err := f.m.bindBackground(newLocalBackgroundRuntimeCancelled(t)); err == nil {
		t.Fatal("cancelled owner accepted")
	}
	if err := r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(f.notices) != 0 || f.m.request.State != "closed" || f.m.request.ctx.Err() == nil || f.m.uiID != "" {
		t.Fatal("shutdown fabricated notification or kept authorization")
	}
	if _, err := f.m.action(incomingMediaAction{Action: "attach"}); !errors.Is(err, errLocalBackgroundStopped) {
		t.Fatal(err)
	}
}
func newLocalBackgroundRuntimeCancelled(t *testing.T) *localBackgroundRuntime {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := newLocalBackgroundRuntime(ctx)
	r.finishStartup()
	if err := r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestIncomingMediaRuntimeBlockedTimerFactoryAndStopRetainOwner(t *testing.T) {
	for _, phase := range []string{"factory", "stop"} {
		t.Run(phase, func(t *testing.T) {
			f, r := managedMediaFixture(t)
			entered, release := make(chan struct{}), make(chan struct{})
			timer := &testIncomingTimer{tick: make(chan time.Time)}
			if phase == "stop" {
				timer.stopEntered = entered
				timer.stopRelease = release
			}
			made := make(chan struct{})
			f.m.timerFactory = func(time.Duration) incomingMediaTimer {
				if phase == "factory" {
					close(entered)
					<-release
				}
				close(made)
				return timer
			}
			f.attach(t)
			f.offer(t)
			if phase == "factory" {
				localHostTestWait(t, entered)
			} else {
				localHostTestWait(t, made)
				r.cancel()
				localHostTestWait(t, entered)
			}
			backgroundExpectPending(t, r.Shutdown)
			close(release)
			if err := r.Shutdown(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(f.notices) != 0 || f.m.request.State != "closed" {
				t.Fatal("timer cleanup generated notice or retained request")
			}
		})
	}
}

func TestIncomingMediaRuntimeNormalDenialNoticeIsLiveAndRetained(t *testing.T) {
	f, r := managedMediaFixture(t)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var cancelled atomic.Bool
	f.m.notifyContext = func(ctx context.Context, _ incomingMediaBinding, kind, reason string) {
		if ctx.Err() != nil || kind != "stream_rejected" {
			t.Error("ordinary rejection lost live notice scope", kind, ctx.Err())
		}
		close(entered)
		<-release
		cancelled.Store(ctx.Err() != nil)
	}
	f.attach(t)
	request := f.offer(t)
	no := false
	a := f.act(request, "decide")
	a.Allow = &no
	go func() { defer close(done); _, _ = f.m.action(a) }()
	localHostTestWait(t, entered)
	if f.m.request.ctx.Err() == nil {
		t.Fatal("denial did not cancel capture authorization")
	}
	backgroundExpectPending(t, r.Shutdown)
	close(release)
	localHostTestWait(t, done)
	if err := r.Shutdown(context.Background()); err != nil || !cancelled.Load() {
		t.Fatal("notification not cancelled/joined", err)
	}
}

func TestIncomingMediaRuntimeOldTimerCannotExpireNewRequest(t *testing.T) {
	f, r := managedMediaFixture(t)
	timers := make(chan *testIncomingTimer, 8)
	f.m.timerFactory = func(time.Duration) incomingMediaTimer {
		timer := &testIncomingTimer{tick: make(chan time.Time, 1), stopped: make(chan struct{})}
		timers <- timer
		return timer
	}
	f.attach(t)
	first := f.offer(t)
	old := <-timers
	_, err := f.m.action(f.act(first, "cancel"))
	if err != nil {
		t.Fatal(err)
	}
	localHostTestWait(t, old.stopped)
	f.m.mu.Lock()
	f.at = f.at.Add(time.Second)
	f.m.mu.Unlock()
	h := models.WireHeader{Type: "stream_offer", SenderID: "peer-a", InternetDeviceID: "internet-a", SessionID: "second", StreamType: "camera", SDPType: "offer", SDP: incomingTestSDP("recvonly", "recvonly")}
	b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer-a", InternetID: "internet-a", DiscoverySession: f.epoch}
	if err = f.m.offer(b, h); err != nil {
		t.Fatal(err)
	}
	next := <-timers
	old.tick <- time.Now()
	f.m.mu.Lock()
	if f.m.request.ID == first.ID || f.m.request.State != "pending" {
		t.Error("old timer changed replacement")
	}
	f.m.mu.Unlock()
	if err = r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	localHostTestWait(t, next.stopped)
}

func TestIncomingMediaRuntimeExpiryCallbackAndStateLockAreRetained(t *testing.T) {
	f, r := managedMediaFixture(t)
	timer := &testIncomingTimer{tick: make(chan time.Time, 1), stopped: make(chan struct{})}
	made := make(chan struct{})
	f.m.timerFactory = func(time.Duration) incomingMediaTimer { close(made); return timer }
	f.attach(t)
	f.offer(t)
	localHostTestWait(t, made)
	f.m.mu.Lock()
	f.at = f.at.Add(incomingMediaLease + time.Second)
	timer.tick <- time.Now()
	backgroundExpectPending(t, r.Shutdown) // Neither root caller nor timer waits under the lifetime lock.
	f.m.mu.Unlock()
	if err := r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	localHostTestWait(t, timer.stopped)
	if len(f.notices) != 0 {
		t.Fatal("cancelled expiry generated a new packet")
	}
}

func TestIncomingMediaRuntimeTimerCapacityFailsClosed(t *testing.T) {
	f, r := managedMediaFixture(t)
	f.attach(t)
	leases := make([]*localBackgroundLease, 0, localBackgroundLimit)
	for i := 0; i < localBackgroundLimit; i++ {
		l, err := r.acquire(localMediaNoticeTask)
		if err != nil {
			t.Fatal(err)
		}
		leases = append(leases, l)
	}
	b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer-a", InternetID: "internet-a", DiscoverySession: f.epoch}
	h := models.WireHeader{Type: "stream_offer", SenderID: "peer-a", InternetDeviceID: "internet-a", SessionID: "capacity", StreamType: "camera", SDPType: "offer", SDP: incomingTestSDP("recvonly", "recvonly")}
	if err := f.m.offer(b, h); err == nil || f.m.request.State != "closed" || f.m.request.ctx.Err() == nil {
		t.Fatal("live request without owned expiry")
	}
	for _, l := range leases {
		l.release()
	}
}

func TestIncomingMediaRuntimeLegacyStateCannotBeAdopted(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	request := f.offer(t)
	r := newLocalBackgroundRuntime(context.Background())
	cleanup, err := f.m.bindBackground(r)
	if err == nil {
		t.Fatal("legacy request adopted")
	}
	r.finishStartup(cleanup)
	if err = r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.m.request.ID != request.ID || f.m.request.State != "closed" || len(f.notices) != 0 {
		t.Fatal("legacy cleanup or request identity changed")
	}
}

func TestIncomingMediaRuntimeLegacyFactoryStaysOwnedOnFailedBind(t *testing.T) {
	f := newIncomingMediaFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	f.m.timerFactory = func(time.Duration) incomingMediaTimer {
		close(entered)
		<-release
		return &testIncomingTimer{tick: make(chan time.Time)}
	}
	f.attach(t)
	f.offer(t)
	localHostTestWait(t, entered)
	r := newLocalBackgroundRuntime(context.Background())
	cleanup, err := f.m.bindBackground(r)
	if err == nil {
		t.Fatal("old request adopted")
	}
	r.finishStartup(cleanup)
	backgroundExpectPending(t, r.Shutdown)
	close(release)
	if err = r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestIncomingMediaRuntimeValidExpiryNotifiesOnce(t *testing.T) {
	f, r := managedMediaFixture(t)
	timer := &testIncomingTimer{tick: make(chan time.Time, 1), stopped: make(chan struct{})}
	made := make(chan struct{})
	var notices atomic.Int32
	f.m.timerFactory = func(time.Duration) incomingMediaTimer { close(made); return timer }
	f.m.notifyContext = func(ctx context.Context, _ incomingMediaBinding, kind, reason string) {
		if ctx.Err() != nil || kind != "stream_rejected" {
			t.Error("invalid expiry notice", ctx.Err(), kind)
		}
		notices.Add(1)
	}
	f.attach(t)
	f.offer(t)
	localHostTestWait(t, made)
	f.m.mu.Lock()
	f.at = f.at.Add(incomingMediaLease + time.Second)
	f.m.mu.Unlock()
	timer.tick <- time.Now()
	localHostTestWait(t, timer.stopped)
	waitBackgroundCount(t, r, 0)
	if notices.Load() != 1 || f.m.request.State != "closed" {
		t.Fatal(notices.Load(), f.m.request.State)
	}
}
