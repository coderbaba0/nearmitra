package calling

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func callWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(time.Second):
		t.Fatal("call lifecycle fixture timed out")
		var zero T
		return zero
	}
}
func callStop(t *testing.T, h *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); err != nil {
		t.Fatal("call cleanup", err)
	}
}
func callPending(t *testing.T, h *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if !errors.Is(h.Shutdown(ctx), context.DeadlineExceeded) {
		t.Fatal("unreturned call worker falsely complete")
	}
}

type callSent struct {
	ip     string
	header models.WireHeader
}

func callFixture() (*CallState, chan time.Time, chan struct{}, chan callSent, *atomic.Int32) {
	ticks := make(chan time.Time, 2)
	ready := make(chan struct{}, 2)
	sent := make(chan callSent, 8)
	stops := new(atomic.Int32)
	cs := &CallState{runtimePorts: &callRuntimePorts{now: func() time.Time { return time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC) }, timer: func(d time.Duration) (<-chan time.Time, func()) {
		if d != 45*time.Second {
			panic("wrong invite interval")
		}
		ready <- struct{}{}
		return ticks, func() { stops.Add(1) }
	}, send: func(_ context.Context, ip string, h models.WireHeader) error { sent <- callSent{ip, h}; return nil }}}
	return cs, ticks, ready, sent, stops
}
func startCallFixture(t *testing.T, cs *CallState) *Runtime {
	t.Helper()
	h, err := cs.StartContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestCallRuntimeLazyBindInvalidAndSilentShutdown(t *testing.T) {
	cs, _, ready, sent, _ := callFixture()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if h, err := cs.StartContext(nil); h != nil || err == nil {
		t.Fatal("nil root accepted")
	}
	if h, err := cs.StartContext(ctx); h != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled root accepted")
	}
	if cs.SetIncoming("192.0.2.1", "fixture", false) {
		t.Fatal("rejected managed bind fell back to unbound")
	}
	h := startCallFixture(t, cs)
	before := cs.Snapshot()
	var callbacks atomic.Int32
	cs.OnStateChange = func() { callbacks.Add(1) }
	if other, err := cs.StartContext(context.Background()); other != nil || err == nil {
		t.Fatal("busy bind adopted owner")
	}
	if h.Shutdown(nil) == nil {
		t.Fatal("nil shutdown accepted")
	}
	callStop(t, h)
	callStop(t, h)
	if !reflect.DeepEqual(before, cs.Snapshot()) || callbacks.Load() != 0 || len(sent) != 0 || len(ready) != 0 {
		t.Fatal("shutdown activated/reset/notified/sent")
	}
	if cs.SetIncoming("192.0.2.1", "fixture", false) {
		t.Fatal("stopped root resurrected")
	}
}

func TestCallRuntimeIncomingAndOutgoingExpireOnce(t *testing.T) {
	for _, incoming := range []bool{true, false} {
		t.Run(map[bool]string{true: "incoming", false: "outgoing"}[incoming], func(t *testing.T) {
			cs, ticks, ready, sent, stops := callFixture()
			h := startCallFixture(t, cs)
			defer callStop(t, h)
			if incoming {
				if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "fixture", true) {
					t.Fatal("incoming rejected")
				}
			} else {
				if err := cs.InviteCallContext(context.Background(), "192.0.2.1", "peer", "fixture", true); err != nil {
					t.Fatal(err)
				}
				first := callWait(t, sent)
				if first.header.Type != "call_invite" || !first.header.RequireAck || first.header.CallType != "video" {
					t.Fatal("invite wire changed", first)
				}
			}
			callWait(t, ready)
			ticks <- time.Time{}
			packet := callWait(t, sent)
			want := "call_ended"
			if incoming {
				want = "call_declined"
			}
			if packet.ip != "192.0.2.1" || packet.header.Type != want {
				t.Fatal("expiry route/kind", packet)
			}
			ticks <- time.Time{}
			callStop(t, h)
			if len(sent) != 0 || stops.Load() != 1 || cs.Snapshot()["peer_ip"] != "" {
				t.Fatal("duplicate expiry or missing timer cleanup")
			}
		})
	}
}

func TestCallRuntimeSameClockAndPeerUsesDistinctEpoch(t *testing.T) {
	cs, _, ready, sent, _ := callFixture()
	h := startCallFixture(t, cs)
	defer callStop(t, h)
	if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "first", false) {
		t.Fatal("first")
	}
	callWait(t, ready)
	old := cs.SessionReference()
	if !cs.EndCallIfCurrentContext(context.Background(), old) {
		t.Fatal("end failed")
	}
	callWait(t, sent)
	if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "second", false) {
		t.Fatal("second")
	}
	callWait(t, ready)
	current := cs.SessionReference()
	if old == current {
		t.Fatal("same-clock peer inherited old reference")
	}
	if err := cs.AnswerCallIfCurrentContext(context.Background(), old); !errors.Is(err, ErrCallSessionChanged) {
		t.Fatal("old answer affected successor", err)
	}
	if len(sent) != 0 || cs.Snapshot()["peer_name"] != "second" {
		t.Fatal("old control sent or state replaced")
	}
}

func TestCallRuntimeFastAcceptanceKeepsReferenceAndRetiresTimer(t *testing.T) {
	cs, _, _, _, _ := callFixture()
	cs.runtimePorts.send = func(ctx context.Context, ip string, h models.WireHeader) error {
		if h.Type == "call_invite" {
			before := cs.SessionReference()
			if !cs.ApplyRemoteContext(ctx, "call_accepted", ip) {
				t.Error("fast accept rejected")
			}
			if cs.SessionReference() != before {
				t.Error("acceptance changed generation")
			}
		}
		return nil
	}
	h := startCallFixture(t, cs)
	defer callStop(t, h)
	if err := cs.InviteCallContext(context.Background(), "192.0.2.1", "peer", "fixture", false); err != nil {
		t.Fatal(err)
	}
	if cs.Snapshot()["active"] != true {
		t.Fatal("fast acceptance lost")
	}
	callStop(t, h)
	if cs.Snapshot()["active"] != true {
		t.Fatal("root shutdown ended active call")
	}
}

func TestCallRuntimeBlockedFactoryAndStopRemainOwned(t *testing.T) {
	cs, ticks, _, sent, _ := callFixture()
	entered, release, stopEntered, stopRelease := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce, stopOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }); stopOnce.Do(func() { close(stopRelease) }) }
	cs.runtimePorts.timer = func(time.Duration) (<-chan time.Time, func()) {
		close(entered)
		<-release
		return ticks, func() { close(stopEntered); <-stopRelease }
	}
	h := startCallFixture(t, cs)
	defer func() { unblock(); callStop(t, h) }()
	if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "fixture", false) {
		t.Fatal("incoming")
	}
	callWait(t, entered)
	before := cs.Snapshot()
	callPending(t, h)
	if next, err := cs.StartContext(context.Background()); next != nil || err == nil {
		t.Fatal("pending factory owner replaced")
	}
	ticks <- time.Time{}
	releaseOnce.Do(func() { close(release) })
	callWait(t, stopEntered)
	callPending(t, h)
	stopOnce.Do(func() { close(stopRelease) })
	callStop(t, h)
	if len(sent) != 0 || !reflect.DeepEqual(before, cs.Snapshot()) {
		t.Fatal("cancelled factory fabricated expiry")
	}
}

func TestCallRuntimeBlockedCallbackRootStopDoesNotArmOrSignal(t *testing.T) {
	cs, _, ready, sent, _ := callFixture()
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	cs.OnStateChange = func() { close(entered); <-release }
	h := startCallFixture(t, cs)
	done := make(chan struct{})
	defer func() { unblock(); callWait(t, done); callStop(t, h) }()
	go func() { defer close(done); cs.SetIncomingContext(context.Background(), "192.0.2.1", "fixture", false) }()
	callWait(t, entered)
	before := cs.Snapshot()
	callPending(t, h)
	unblock()
	callWait(t, done)
	callStop(t, h)
	if len(ready) != 0 || len(sent) != 0 || !reflect.DeepEqual(before, cs.Snapshot()) {
		t.Fatal("stopped callback armed/sent/reset")
	}
}

func TestCallRuntimeExpiryCallbackReplacementSuppressesOldPacket(t *testing.T) {
	cs, ticks, ready, sent, _ := callFixture()
	h := startCallFixture(t, cs)
	defer callStop(t, h)
	if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "first", false) {
		t.Fatal("incoming")
	}
	callWait(t, ready)
	var callbacks atomic.Int32
	cs.mu.Lock()
	cs.OnStateChange = func() {
		if callbacks.Add(1) == 1 {
			cs.SetIncomingContext(context.Background(), "192.0.2.1", "replacement", false)
		}
	}
	cs.mu.Unlock()
	ticks <- time.Time{}
	callWait(t, ready)
	callStop(t, h)
	if cs.Snapshot()["peer_name"] != "replacement" || len(sent) != 0 {
		t.Fatal("old timeout packet reached replacement", len(sent), cs.Snapshot())
	}
}

func TestCallRuntimeUncooperativeSendRetainsStateAndOwner(t *testing.T) {
	cs, _, ready, _, _ := callFixture()
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	cs.runtimePorts.send = func(context.Context, string, models.WireHeader) error { close(entered); <-release; return nil }
	h := startCallFixture(t, cs)
	done := make(chan error, 1)
	defer func() { unblock(); callStop(t, h) }()
	go func() { done <- cs.InviteCallContext(context.Background(), "192.0.2.1", "peer", "fixture", false) }()
	callWait(t, entered)
	before := cs.Snapshot()
	callPending(t, h)
	select {
	case <-done:
		t.Fatal("send detached")
	default:
	}
	unblock()
	if err := callWait(t, done); err == nil {
		t.Fatal("late send accepted after root stop")
	}
	callStop(t, h)
	if len(ready) != 0 || !reflect.DeepEqual(before, cs.Snapshot()) {
		t.Fatal("cancelled invite cleared/armed later state")
	}
}

func TestCallRuntimeThousandIdleCyclesOldHandleCannotStopSuccessor(t *testing.T) {
	cs, _, ready, sent, _ := callFixture()
	var old *Runtime
	for i := 0; i < 1000; i++ {
		h := startCallFixture(t, cs)
		if old != nil {
			callStop(t, old)
			if h.ctx.Err() != nil {
				t.Fatal("old owner stopped successor")
			}
		}
		callStop(t, h)
		old = h
	}
	if len(ready) != 0 || len(sent) != 0 {
		t.Fatal("idle lifecycle activated provider")
	}
}

func TestCallRuntimeEndCallbackCannotSignalSameAddressReplacement(t *testing.T) {
	for _, peer := range []string{"192.0.2.1", "192.0.2.2"} {
		for _, decline := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/decline=%v", peer, decline), func(t *testing.T) {
				cs, _, ready, sent, _ := callFixture()
				h := startCallFixture(t, cs)
				defer callStop(t, h)
				if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "original", false) {
					t.Fatal("initial session rejected")
				}
				callWait(t, ready)
				var callbacks atomic.Int32
				cs.mu.Lock()
				cs.OnStateChange = func() {
					if callbacks.Add(1) == 1 && !cs.SetIncomingContext(context.Background(), peer, "replacement", false) {
						t.Error("callback could not start replacement")
					}
				}
				cs.mu.Unlock()
				var ok bool
				if decline {
					ok = cs.DeclineCallContext(context.Background())
				} else {
					ok = cs.EndCallContext(context.Background())
				}
				callWait(t, ready)
				if !ok || cs.Snapshot()["peer_name"] != "replacement" {
					t.Fatal("completion changed replacement state")
				}
				if peer == "192.0.2.1" && len(sent) != 0 {
					t.Fatal("old control packet reached same-address replacement")
				}
				if peer != "192.0.2.1" {
					packet := callWait(t, sent)
					if packet.ip != "192.0.2.1" {
						t.Fatal("different-address callback changed captured original route")
					}
				}
			})
		}
	}
}

func TestCallRuntimeAnswerCallbackCancellationCannotReturnSuccess(t *testing.T) {
	cs, _, ready, _, _ := callFixture()
	root, cancel := context.WithCancel(context.Background())
	defer cancel()
	h, err := cs.StartContext(root)
	if err != nil {
		t.Fatal(err)
	}
	defer callStop(t, h)
	if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "fixture", false) {
		t.Fatal("incoming rejected")
	}
	callWait(t, ready)
	cs.mu.Lock()
	cs.OnStateChange = cancel
	cs.mu.Unlock()
	if err := cs.AnswerCallContext(context.Background()); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled acceptance callback returned success", err)
	}
}

func callFaultStop(t *testing.T, h *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); !errors.Is(err, errCallFault) {
		t.Fatal("native cleanup uncertainty was lost", err)
	}
	if next, err := h.cs.StartContext(context.Background()); next != nil || !errors.Is(err, errCallFault) {
		t.Fatal("faulted native owner was replaced", err)
	}
}

func TestCallRuntimeNativeCloseFaultCannotReleaseOwner(t *testing.T) {
	for _, panics := range []bool{false, true} {
		t.Run(fmt.Sprint(panics), func(t *testing.T) {
			conn := &callReviewConn{callAuditConn: &callAuditConn{}, closeFn: func() error {
				if panics {
					panic("PRIVATE synthetic Close")
				}
				return errors.New("PRIVATE synthetic Close")
			}}
			cs := &CallState{runtimePorts: &callRuntimePorts{dial: func(context.Context, string, string) (net.Conn, error) { return conn, nil }}}
			h := startCallFixture(t, cs)
			result, done := make(chan error, 1), make(chan struct{})
			go callReviewTransmit(cs, context.Background(), models.WireHeader{Type: "call_ended"}, result, done)
			if err := callWait(t, result); err == nil {
				t.Fatal("native Close fault was reported as successful completion")
			}
			callWait(t, done)
			callFaultStop(t, h)
			if conn.closes.Load() != 1 {
				t.Fatal("Close was retried")
			}
		})
	}
}

func TestCallRuntimeTimerPanicFencesBeforeBlockedStop(t *testing.T) {
	cs, ticks, ready, _, _ := callFixture()
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	cs.runtimePorts.timer = func(time.Duration) (<-chan time.Time, func()) {
		ready <- struct{}{}
		return ticks, func() { close(entered); <-release }
	}
	h := startCallFixture(t, cs)
	defer func() { unblock(); callFaultStop(t, h) }()
	if !cs.SetIncomingContext(context.Background(), "192.0.2.1", "fixture", false) {
		t.Fatal("incoming rejected")
	}
	callWait(t, ready)
	cs.mu.Lock()
	cs.OnStateChange = func() { panic("PRIVATE synthetic callback") }
	cs.mu.Unlock()
	ticks <- time.Time{}
	callWait(t, entered)
	if op, err := cs.beginCallOperation(context.Background()); op != nil || err == nil {
		if op != nil {
			op.done()
		}
		t.Fatal("callback panic left admission open during native Stop")
	}
	callPending(t, h)
	unblock()
	callFaultStop(t, h)
}
