package audioipc

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	winio "github.com/Microsoft/go-winio"
)

type lifecycleListener struct {
	next       chan net.Conn
	closed     chan struct{}
	closeOnce  sync.Once
	closes     atomic.Int32
	acceptHook func() (net.Conn, error)
	closeErr   error
}

func newLifecycleListener() *lifecycleListener {
	return &lifecycleListener{next: make(chan net.Conn), closed: make(chan struct{})}
}

func (l *lifecycleListener) Accept() (net.Conn, error) {
	if l.acceptHook != nil {
		return l.acceptHook()
	}
	select {
	case c := <-l.next:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}
func (l *lifecycleListener) Close() error {
	l.closes.Add(1)
	l.closeOnce.Do(func() { close(l.closed) })
	return l.closeErr
}
func (l *lifecycleListener) Addr() net.Addr { return lifecycleAddress("fixture") }

type lifecycleAddress string

func (a lifecycleAddress) Network() string { return "fixture" }
func (a lifecycleAddress) String() string  { return string(a) }

type lifecycleConnection struct {
	closed         chan struct{}
	closeOnce      sync.Once
	closes         atomic.Int32
	writeHook      func([]byte) (int, error)
	closeHook      func()
	closeErr       error
	deadlineMu     sync.Mutex
	deadline       time.Time
	deadlineBudget time.Duration
}

func newLifecycleConnection() *lifecycleConnection {
	return &lifecycleConnection{closed: make(chan struct{})}
}
func (c *lifecycleConnection) Read([]byte) (int, error) { return 0, io.EOF }
func (c *lifecycleConnection) Write(b []byte) (int, error) {
	if c.writeHook != nil {
		return c.writeHook(b)
	}
	select {
	case <-c.closed:
		return 0, net.ErrClosed
	default:
		return len(b), nil
	}
}
func (c *lifecycleConnection) Close() error {
	c.closes.Add(1)
	c.closeOnce.Do(func() {
		close(c.closed)
		if c.closeHook != nil {
			c.closeHook()
		}
	})
	return c.closeErr
}
func (c *lifecycleConnection) LocalAddr() net.Addr  { return lifecycleAddress("local") }
func (c *lifecycleConnection) RemoteAddr() net.Addr { return lifecycleAddress("remote") }
func (c *lifecycleConnection) SetDeadline(deadline time.Time) error {
	c.deadlineMu.Lock()
	c.deadline = deadline
	c.deadlineBudget = time.Until(deadline)
	c.deadlineMu.Unlock()
	return nil
}
func (c *lifecycleConnection) SetReadDeadline(time.Time) error  { return nil }
func (c *lifecycleConnection) SetWriteDeadline(time.Time) error { return nil }

func lifecycleWait(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("lifecycle barrier did not complete")
	}
}

func lifecyclePending(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
		t.Fatal("unfinished work was reported drained")
	default:
	}
}

func lifecycleRelease() (<-chan struct{}, func()) {
	release := make(chan struct{})
	var once sync.Once
	return release, func() { once.Do(func() { close(release) }) }
}

func lifecycleStart(t *testing.T, parent context.Context, l *lifecycleListener, snapshot func() any) *snapshotListener {
	t.Helper()
	return lifecycleStartWithCleanupResult(t, parent, l, snapshot, nil)
}

func lifecycleStartWithCleanupResult(t *testing.T, parent context.Context, l *lifecycleListener, snapshot func() any, wantCleanup error) *snapshotListener {
	t.Helper()
	r, err := startSnapshotListener(parent, func() (net.Listener, error) { return l, nil }, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := r.Shutdown(ctx); err != wantCleanup {
			t.Error("fixture did not drain", err)
		}
	})
	return r
}

func TestSnapshotListenerCloseFailuresAreStaticAndRetained(t *testing.T) {
	for _, scenario := range []string{"listener", "completed_callback", "pending_callback", "late_accept", "overflow"} {
		t.Run(scenario, func(t *testing.T) {
			privateFailure := errors.New("PRIVATE_CLOSE_FAILURE_WITH_PROVIDER_BODY")
			l := newLifecycleListener()
			c := newLifecycleConnection()
			c.closeErr = privateFailure
			release, unblock := lifecycleRelease()
			defer unblock()
			entered := make(chan struct{}, 4)
			var calls atomic.Int32
			snapshot := func() any { calls.Add(1); return "SYNTHETIC_SAVED_BODY" }
			switch scenario {
			case "listener":
				l.closeErr = privateFailure
			case "pending_callback", "overflow":
				snapshot = func() any { calls.Add(1); entered <- struct{}{}; <-release; return "SYNTHETIC_SAVED_BODY" }
			case "late_accept":
				l.acceptHook = func() (net.Conn, error) { entered <- struct{}{}; <-release; return c, nil }
			}
			r := lifecycleStartWithCleanupResult(t, context.Background(), l, snapshot, errSnapshotListenerClose)
			switch scenario {
			case "completed_callback":
				written := make(chan struct{})
				c.writeHook = func(b []byte) (int, error) { close(written); return len(b), nil }
				lifecycleOffer(t, l, c)
				lifecycleWait(t, written)
				lifecycleWait(t, c.closed)
			case "pending_callback":
				lifecycleOffer(t, l, c)
				lifecycleWait(t, entered)
				if r.Shutdown(lifecycleStopContext()) != context.Canceled {
					t.Fatal("failed close fabricated completion before the callback returned")
				}
				lifecycleWait(t, c.closed)
				lifecyclePending(t, r.drained)
			case "late_accept":
				lifecycleWait(t, entered)
				if r.Shutdown(lifecycleStopContext()) != context.Canceled {
					t.Fatal("late Accept fabricated completion")
				}
				lifecycleWait(t, l.closed)
			case "overflow":
				for i := 0; i < 4; i++ {
					lifecycleOffer(t, l, newLifecycleConnection())
					lifecycleWait(t, entered)
				}
				lifecycleOffer(t, l, c)
				lifecycleWait(t, c.closed)
			}
			unblock()
			var callers sync.WaitGroup
			for i := 0; i < 20; i++ {
				callers.Add(1)
				go func() {
					defer callers.Done()
					if err := r.Shutdown(context.Background()); err != errSnapshotListenerClose {
						t.Error("cleanup did not return its static aggregate failure")
					}
				}()
			}
			callers.Wait()
			if err := r.Close(); err != errSnapshotListenerClose || err.Error() != "snapshot listener cleanup completed with an error" || l.closes.Load() != 1 || len(r.slots) != 0 {
				t.Fatal("repeat Close lost the static aggregate result or duplicated cleanup")
			}
			if scenario != "listener" && c.closes.Load() != 1 {
				t.Fatal("failed connection close was invoked more than once")
			}
			wantCalls := int32(0)
			if scenario == "completed_callback" || scenario == "pending_callback" {
				wantCalls = 1
			} else if scenario == "overflow" {
				wantCalls = 4
			}
			if calls.Load() != wantCalls {
				t.Fatal("cleanup changed callback admission")
			}
		})
	}
}

func lifecycleOffer(t *testing.T, l *lifecycleListener, c net.Conn) {
	t.Helper()
	select {
	case l.next <- c:
	case <-time.After(5 * time.Second):
		t.Fatal("fixture connection was not accepted")
	}
}

func lifecycleStopContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestSnapshotListenerValidationStartsNothing(t *testing.T) {
	var starts atomic.Int32
	listen := func() (net.Listener, error) { starts.Add(1); return newLifecycleListener(), nil }
	for _, ctx := range []context.Context{nil, lifecycleStopContext()} {
		if r, err := startSnapshotListener(ctx, listen, func() any { return nil }); r != nil || err == nil {
			t.Fatal("invalid/cancelled context acquired a listener")
		}
	}
	if r, err := startSnapshotListener(context.Background(), listen, nil); r != nil || err == nil {
		t.Fatal("nil callback acquired a listener")
	}
	if starts.Load() != 0 {
		t.Fatal("validation invoked the listener factory")
	}
	ctx := lifecycleStopContext()
	constructors := []func() (net.Listener, error){
		func() (net.Listener, error) {
			return ListenContext(ctx, func() Snapshot { t.Error("audio callback invoked"); return Snapshot{} })
		},
		func() (net.Listener, error) {
			return ListenUIBootstrapContext(ctx, func() UIBootstrap { t.Error("bootstrap callback invoked"); return UIBootstrap{} })
		},
		func() (net.Listener, error) {
			return ListenResourceWorkspaceContext(ctx, func() any { t.Error("workspace callback invoked"); return nil })
		},
		func() (net.Listener, error) {
			return ListenReplayResultContext(ctx, func() ReplaySnapshot { t.Error("replay callback invoked"); return ReplaySnapshot{} })
		},
	}
	for _, construct := range constructors {
		if l, err := construct(); l != nil || err != context.Canceled {
			t.Fatal("cancelled public constructor acquired a production listener", err)
		}
	}
}

func TestSnapshotListenerBindCancellationAndPartialFailureRetainOwner(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(map[bool]string{false: "cancelled", true: "partial"}[partial], func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			l := newLifecycleListener()
			failure := errors.New("fixture bind failure")
			var calls atomic.Int32
			r, err := startSnapshotListener(ctx, func() (net.Listener, error) {
				if partial {
					return l, failure
				}
				cancel()
				return l, nil
			}, func() any { calls.Add(1); return nil })
			want := error(context.Canceled)
			if partial {
				want = failure
			}
			if r == nil || err != want {
				t.Fatal("startup lost its partial cleanup owner", err)
			}
			if err := r.Close(); err != nil || l.closes.Load() != 1 || calls.Load() != 0 {
				t.Fatal("startup rollback did not close once without callbacks", err)
			}
		})
	}
}

func TestSnapshotListenerIdleConcurrentCloseInvokesNoCallback(t *testing.T) {
	l := newLifecycleListener()
	var calls atomic.Int32
	r := lifecycleStart(t, context.Background(), l, func() any { calls.Add(1); return nil })
	var callers sync.WaitGroup
	for i := 0; i < 20; i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			if err := r.Close(); err != nil {
				t.Error(err)
			}
		}()
	}
	callers.Wait()
	if calls.Load() != 0 || l.closes.Load() != 1 || r.Addr().String() != "fixture" {
		t.Fatal("idle shutdown invoked work or duplicated listener closure")
	}
}

func TestSnapshotListenerBlockedCallbackRetainsDrainAcrossCallerDeadlines(t *testing.T) {
	entered := make(chan struct{})
	release, unblock := lifecycleRelease()
	defer unblock()
	l := newLifecycleListener()
	r := lifecycleStart(t, context.Background(), l, func() any { close(entered); <-release; return "saved" })
	c := newLifecycleConnection()
	lifecycleOffer(t, l, c)
	lifecycleWait(t, entered)
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	for i := 0; i < 20; i++ {
		if err := r.Shutdown(ctx); err != context.DeadlineExceeded {
			t.Fatal("blocked callback fabricated completion", err)
		}
	}
	lifecycleWait(t, l.closed)
	lifecycleWait(t, c.closed)
	lifecyclePending(t, r.drained)
	closed := make(chan struct{})
	go func() { _ = r.Close(); close(closed) }()
	lifecyclePending(t, closed)
	c.deadlineMu.Lock()
	remaining := c.deadlineBudget
	c.deadlineMu.Unlock()
	if remaining <= 0 || remaining > ipcTimeout {
		t.Fatal("the original two-second I/O deadline was not applied")
	}
	unblock()
	lifecycleWait(t, closed)
	if r.Shutdown(context.Background()) != nil || l.closes.Load() != 1 || c.closes.Load() != 1 || len(r.slots) != 0 {
		t.Fatal("released callback did not finish its original cleanup owner")
	}
}

type lifecycleJSON struct {
	entered chan struct{}
	release <-chan struct{}
}

func (v lifecycleJSON) MarshalJSON() ([]byte, error) {
	close(v.entered)
	<-v.release
	return []byte(`{"saved":true}`), nil
}

func TestSnapshotListenerBlockedMarshalRetainsDrain(t *testing.T) {
	entered := make(chan struct{})
	release, unblock := lifecycleRelease()
	defer unblock()
	l := newLifecycleListener()
	r := lifecycleStart(t, context.Background(), l, func() any { return lifecycleJSON{entered, release} })
	c := newLifecycleConnection()
	lifecycleOffer(t, l, c)
	lifecycleWait(t, entered)
	if r.Shutdown(lifecycleStopContext()) != context.Canceled {
		t.Fatal("blocked MarshalJSON fabricated completion")
	}
	lifecycleWait(t, c.closed)
	lifecyclePending(t, r.drained)
	unblock()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotListenerStopClosesBlockedWriterAndJoinsItsReturn(t *testing.T) {
	entered, returned := make(chan struct{}), make(chan struct{})
	l := newLifecycleListener()
	c := newLifecycleConnection()
	c.writeHook = func([]byte) (int, error) {
		close(entered)
		defer close(returned)
		<-c.closed
		return 0, net.ErrClosed
	}
	r := lifecycleStart(t, context.Background(), l, func() any { return "saved" })
	lifecycleOffer(t, l, c)
	lifecycleWait(t, entered)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	lifecycleWait(t, returned)
	if c.closes.Load() != 1 || len(r.slots) != 0 {
		t.Fatal("writer returned without completing connection/slot cleanup")
	}
}

func TestSnapshotListenerDrainIncludesConnectionClose(t *testing.T) {
	entered := make(chan struct{})
	release, unblock := lifecycleRelease()
	defer unblock()
	l := newLifecycleListener()
	c := newLifecycleConnection()
	c.closeHook = func() { close(entered); <-release }
	r := lifecycleStart(t, context.Background(), l, func() any { return "saved" })
	lifecycleOffer(t, l, c)
	lifecycleWait(t, entered)
	if r.Shutdown(lifecycleStopContext()) != context.Canceled {
		t.Fatal("unfinished connection close fabricated completion")
	}
	lifecyclePending(t, r.drained)
	unblock()
	if err := r.Close(); err != nil || c.closes.Load() != 1 || len(r.slots) != 0 {
		t.Fatal("connection close did not complete once", err)
	}
}

func TestSnapshotListenerAcceptStopRaceRejectsLateConnection(t *testing.T) {
	entered := make(chan struct{})
	release, unblock := lifecycleRelease()
	defer unblock()
	l := newLifecycleListener()
	c := newLifecycleConnection()
	l.acceptHook = func() (net.Conn, error) { close(entered); <-release; return c, nil }
	var calls atomic.Int32
	r := lifecycleStart(t, context.Background(), l, func() any { calls.Add(1); return nil })
	lifecycleWait(t, entered)
	if r.Shutdown(lifecycleStopContext()) != context.Canceled {
		t.Fatal("unreturned Accept was reported drained")
	}
	lifecycleWait(t, l.closed)
	lifecyclePending(t, r.drained)
	unblock()
	if err := r.Close(); err != nil || calls.Load() != 0 || c.closes.Load() != 1 {
		t.Fatal("late accepted connection acquired callback work", err)
	}
}

func TestSnapshotListenerFourSlotsOverflowAndParentCancellation(t *testing.T) {
	entered := make(chan struct{}, 4)
	release, unblock := lifecycleRelease()
	defer unblock()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l := newLifecycleListener()
	var calls atomic.Int32
	r := lifecycleStart(t, ctx, l, func() any { calls.Add(1); entered <- struct{}{}; <-release; return nil })
	connections := make([]*lifecycleConnection, 4)
	for i := range connections {
		connections[i] = newLifecycleConnection()
		lifecycleOffer(t, l, connections[i])
		lifecycleWait(t, entered)
	}
	overflow := newLifecycleConnection()
	lifecycleOffer(t, l, overflow)
	lifecycleWait(t, overflow.closed)
	if calls.Load() != 4 || len(r.slots) != 4 {
		t.Fatal("snapshot admission did not retain the four-slot bound")
	}
	cancel() // no caller needs to reach Close before this owner stops ingress
	lifecycleWait(t, l.closed)
	for _, c := range connections {
		lifecycleWait(t, c.closed)
	}
	lifecyclePending(t, r.drained)
	unblock()
	if err := r.Close(); err != nil || calls.Load() != 4 || len(r.slots) != 0 {
		t.Fatal("parent cancellation failed to retain all admitted work", err)
	}
}

func TestSnapshotListenerAcceptFailureClosesIdleOwner(t *testing.T) {
	l := newLifecycleListener()
	l.acceptHook = func() (net.Conn, error) { return nil, errors.New("fixture accept failure") }
	var calls atomic.Int32
	r := lifecycleStart(t, context.Background(), l, func() any { calls.Add(1); return nil })
	lifecycleWait(t, r.drained)
	if err := r.Close(); err != nil || l.closes.Load() != 1 || calls.Load() != 0 {
		t.Fatal("accept failure lost its cleanup owner", err)
	}
}

func TestSnapshotListenerSharedParentStopsOtherIngressBeforeBlockedDrain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered := make(chan struct{})
	release, unblock := lifecycleRelease()
	defer unblock()
	blockedListener, idleListener := newLifecycleListener(), newLifecycleListener()
	blocked := lifecycleStart(t, ctx, blockedListener, func() any { close(entered); <-release; return nil })
	var idleCalls atomic.Int32
	idle := lifecycleStart(t, ctx, idleListener, func() any { idleCalls.Add(1); return nil })
	lifecycleOffer(t, blockedListener, newLifecycleConnection())
	lifecycleWait(t, entered)
	cancel()
	lifecycleWait(t, blockedListener.closed)
	lifecycleWait(t, idle.drained)
	lifecyclePending(t, blocked.drained)
	if idleListener.closes.Load() != 1 || idleCalls.Load() != 0 {
		t.Fatal("blocked callback prevented another listener from stopping")
	}
	unblock()
	if err := blocked.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotListenerNativePendingCloseAndPathReuse(t *testing.T) {
	sid, path := testIdentity(t)
	entered := make(chan struct{})
	release, unblock := lifecycleRelease()
	defer unblock()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listener, err := listenJSONAtContext(ctx, path, sid, func() any { close(entered); <-release; return "saved" })
	if err != nil {
		t.Fatal(err)
	}
	r := listener.(*snapshotListener)
	t.Cleanup(func() {
		stop, finish := context.WithTimeout(context.Background(), 5*time.Second)
		defer finish()
		if err := r.Shutdown(stop); err != nil {
			t.Error(err)
		}
	})
	dial, finishDial := context.WithTimeout(context.Background(), time.Second)
	defer finishDial()
	c, err := winio.DialPipeContext(dial, path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := verifyOwner(c, sid); err != nil {
		t.Fatal("native fixture owner was not the current SID", err)
	}
	lifecycleWait(t, entered)
	cancel()
	if r.Shutdown(lifecycleStopContext()) != context.Canceled {
		t.Fatal("native callback was reported complete while blocked")
	}
	_ = c.SetReadDeadline(time.Now().Add(time.Second))
	var b [1]byte
	if n, err := c.Read(b[:]); n != 0 || err == nil {
		t.Fatal("shutdown did not close the accepted native connection", n, err)
	} else if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
		t.Fatal("native connection timed out instead of closing", err)
	}
	lifecyclePending(t, r.drained)
	unblock()
	stop, finishStop := context.WithTimeout(context.Background(), 5*time.Second)
	defer finishStop()
	if err := r.Shutdown(stop); err != nil {
		t.Fatal("released native callback did not drain", err)
	}
	var state State
	replacement, err := listenAt(path, sid, state.Snapshot)
	if err != nil {
		t.Fatal("drained native listener left its path owned", err)
	}
	defer replacement.Close()
	if got := readAt(stop, path, sid); !got.Available || got.Active {
		t.Fatal("reused native path did not preserve the v1 snapshot", got)
	}
}
