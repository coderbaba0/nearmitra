package transfer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

type reviewTransferAddr string

func (a reviewTransferAddr) Network() string { return "tcp" }
func (a reviewTransferAddr) String() string  { return string(a) }

type reviewTransferListener struct {
	accepted     chan net.Conn
	closed       chan struct{}
	closeEntered chan struct{}
	closeRelease <-chan struct{}
	closeCalls   atomic.Int32
	acceptCalls  atomic.Int32
}

func newReviewTransferListener() *reviewTransferListener {
	return &reviewTransferListener{accepted: make(chan net.Conn, 2), closed: make(chan struct{}), closeEntered: make(chan struct{})}
}
func (l *reviewTransferListener) Accept() (net.Conn, error) {
	l.acceptCalls.Add(1)
	select {
	case conn := <-l.accepted:
		return conn, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}
func (l *reviewTransferListener) Close() error {
	if l.closeCalls.Add(1) != 1 {
		return errors.New("duplicate native listener close")
	}
	close(l.closed)
	close(l.closeEntered)
	if l.closeRelease != nil {
		<-l.closeRelease
	}
	return nil
}
func (*reviewTransferListener) Addr() net.Addr { return reviewTransferAddr("127.0.0.1:1") }

type reviewTransferConn struct {
	closed       chan struct{}
	readEntered  chan struct{}
	closeEntered chan struct{}
	closeRelease <-chan struct{}
	readCalls    atomic.Int32
	closeCalls   atomic.Int32
}

func newReviewTransferConn() *reviewTransferConn {
	return &reviewTransferConn{closed: make(chan struct{}), readEntered: make(chan struct{}), closeEntered: make(chan struct{})}
}
func (c *reviewTransferConn) Read([]byte) (int, error) {
	if c.readCalls.Add(1) == 1 {
		close(c.readEntered)
	}
	<-c.closed
	return 0, io.EOF
}
func (c *reviewTransferConn) Write(data []byte) (int, error) {
	select {
	case <-c.closed:
		return 0, net.ErrClosed
	default:
		return len(data), nil
	}
}
func (c *reviewTransferConn) Close() error {
	if c.closeCalls.Add(1) != 1 {
		return errors.New("duplicate native connection close")
	}
	close(c.closed)
	close(c.closeEntered)
	if c.closeRelease != nil {
		<-c.closeRelease
	}
	return nil
}
func (*reviewTransferConn) LocalAddr() net.Addr              { return reviewTransferAddr("127.0.0.1:1") }
func (*reviewTransferConn) RemoteAddr() net.Addr             { return reviewTransferAddr("192.0.2.20:50000") }
func (*reviewTransferConn) SetDeadline(time.Time) error      { return nil }
func (*reviewTransferConn) SetReadDeadline(time.Time) error  { return nil }
func (*reviewTransferConn) SetWriteDeadline(time.Time) error { return nil }

func waitReviewTransfer(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("synthetic retained transfer child did not reach expected state")
	}
}

func stopReviewTransfer(t *testing.T, owner *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := owner.Shutdown(ctx); err != nil {
		t.Error("synthetic owner did not drain", err)
	}
}

func reviewTransferPorts(listen func(context.Context) (net.Listener, error)) transferPorts {
	return transferPorts{listen: listen, observe: func() func(models.WireHeader, string) { return func(models.WireHeader, string) {} }}
}

func TestTransferLifecycleReviewBlockedBindRetainsExactOwner(t *testing.T) {
	listener := newReviewTransferListener()
	entered, release := make(chan struct{}), make(chan struct{})
	var binds atomic.Int32
	ports := reviewTransferPorts(func(context.Context) (net.Listener, error) {
		binds.Add(1)
		close(entered)
		<-release // Native factories may finish after cancellation.
		return listener, nil
	})
	ts := &TransferServer{runtimePorts: &ports}
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		owner *Runtime
		err   error
	}
	returned := make(chan result, 1)
	var started result
	released := false
	unblock := func() {
		if !released {
			released = true
			close(release)
		}
	}
	defer func() {
		unblock()
		if started.owner == nil {
			select {
			case started = <-returned:
			case <-time.After(time.Second):
				t.Error("fixture startup did not return after release")
			}
		}
		if started.owner != nil {
			stopReviewTransfer(t, started.owner)
		}
	}()
	go func() { owner, err := ts.StartOwnedContext(parent); returned <- result{owner, err} }()
	waitReviewTransfer(t, entered)
	cancel()
	short, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	if err := ts.Shutdown(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("blocked bind was reported drained", err)
	}
	if owner, err := ts.StartOwnedContext(context.Background()); owner != nil || err != ErrRuntimeBusy || binds.Load() != 1 {
		t.Fatal("second start adopted or replaced a binding owner", err)
	}
	unblock()
	select {
	case started = <-returned:
	case <-time.After(time.Second):
		t.Fatal("cancelled late bind did not return its owner")
	}
	if started.owner == nil || !errors.Is(started.err, context.Canceled) {
		t.Fatal("cancelled startup lost its partial resource owner", started.err)
	}
	stopReviewTransfer(t, started.owner)
	if listener.closeCalls.Load() != 1 || listener.acceptCalls.Load() != 0 {
		t.Fatal("cancelled late listener escaped close or began accepting")
	}
}

func TestTransferLifecycleReviewClosesAllBeforeJoiningSlowNativeClose(t *testing.T) {
	listener := newReviewTransferListener()
	listenerRelease, connRelease := make(chan struct{}), make(chan struct{})
	listener.closeRelease = listenerRelease
	slow, fast := newReviewTransferConn(), newReviewTransferConn()
	slow.closeRelease = connRelease
	ports := reviewTransferPorts(func(context.Context) (net.Listener, error) { return listener, nil })
	ts := &TransferServer{runtimePorts: &ports}
	owner, err := ts.StartOwnedContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { close(listenerRelease); close(connRelease); stopReviewTransfer(t, owner) }()
	listener.accepted <- slow
	listener.accepted <- fast
	waitReviewTransfer(t, slow.readEntered)
	waitReviewTransfer(t, fast.readEntered)
	short, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := owner.Shutdown(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("blocked native closes were reported complete", err)
	}
	waitReviewTransfer(t, listener.closeEntered)
	waitReviewTransfer(t, slow.closeEntered)
	waitReviewTransfer(t, fast.closeEntered)
	select {
	case <-owner.run.done:
		t.Fatal("run finished before actual native close returned")
	default:
	}
	if next, err := ts.StartOwnedContext(context.Background()); next != nil || err != ErrRuntimeBusy {
		t.Fatal("pending native close permitted restart", err)
	}
	if listener.closeCalls.Load() != 1 || slow.closeCalls.Load() != 1 || fast.closeCalls.Load() != 1 {
		t.Fatal("handler and stop path duplicated native Close")
	}
}

func TestTransferLifecycleReviewOldHandleCannotStopSuccessor(t *testing.T) {
	ts := &TransferServer{}
	first := newReviewTransferListener()
	ports := reviewTransferPorts(func(context.Context) (net.Listener, error) { return first, nil })
	ts.runtimePorts = &ports
	old, err := ts.StartOwnedContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	stopReviewTransfer(t, old)
	second := newReviewTransferListener()
	ports.listen = func(context.Context) (net.Listener, error) { return second, nil }
	current, err := ts.StartOwnedContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer stopReviewTransfer(t, current)
	stopReviewTransfer(t, old)
	if current.run.ctx.Err() != nil || second.closeCalls.Load() != 0 || ts.run != current.run {
		t.Fatal("stale runtime handle cancelled or replaced the successor")
	}
}

func TestTransferLifecycleReviewAIChildrenJoinBlockedLoadingAndMonitor(t *testing.T) {
	conn := newReviewTransferConn()
	entered, release := make(chan struct{}), make(chan struct{})
	var packets atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finish := startTransferAIChildren(ctx, cancel, conn, func(map[string]interface{}) error {
		if packets.Add(1) == 1 {
			close(entered)
		}
		<-release
		return nil
	}, time.Millisecond)
	done := make(chan struct{})
	finishStarted, released := false, false
	unblock := func() {
		if !released {
			released = true
			close(release)
		}
	}
	defer func() {
		cancel()
		unblock()
		if finishStarted {
			waitReviewTransfer(t, done)
		} else {
			finish()
		}
	}()
	waitReviewTransfer(t, conn.readEntered)
	waitReviewTransfer(t, entered)
	finishStarted = true
	go func() { finish(); close(done) }()
	waitReviewTransfer(t, conn.closeEntered)
	select {
	case <-done:
		t.Fatal("AI response abandoned a blocked loading helper")
	case <-time.After(20 * time.Millisecond):
	}
	unblock()
	waitReviewTransfer(t, done)
	if conn.closeCalls.Load() != 1 || packets.Load() != 1 || ctx.Err() == nil {
		t.Fatal("AI teardown duplicated close or sent work after cancellation")
	}
}

func TestTransferLifecycleReviewCancellationStopsLaterCallbackPhases(t *testing.T) {
	for _, kind := range []string{"typing", "cctv_ctrl"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			ts := &TransferServer{callbacks: TransferCallbacks{
				OnTypingStatus: func(string, bool) { calls++; cancel() },
				OnCctvControl:  func(string, string) { calls++; cancel() },
				OnStreamSignal: func(string, models.WireHeader) { calls++ },
			}}
			wire, err := json.Marshal(models.WireHeader{Type: kind, SenderID: "fixture-peer", IsTyping: true, CctvAction: "synthetic"})
			if err != nil {
				t.Fatal(err)
			}
			conn := &receiveContextConn{input: bytes.NewReader(append(wire, '\n'))}
			ts.handleConnectionObserved(ctx, conn, func(models.WireHeader, string) {}, transferPorts{})
			if calls != 1 || !conn.closed || ctx.Err() == nil {
				t.Fatal("a later callback phase started after admitted callback cancellation", calls)
			}
		})
	}
}

type reviewTransferCloseFaultConn struct{ *reviewTransferConn }

func (c *reviewTransferCloseFaultConn) Read([]byte) (int, error) {
	if c.readCalls.Add(1) == 1 {
		close(c.readEntered)
	}
	return 0, io.EOF // A completed handler reaches its normal Close path.
}
func (c *reviewTransferCloseFaultConn) Close() error {
	_ = c.reviewTransferConn.Close()
	return errors.New("PRIVATE uncertain native close fixture")
}

func TestTransferLifecycleReviewActiveCloseFaultClosesAdmission(t *testing.T) {
	listener := newReviewTransferListener()
	ports := reviewTransferPorts(func(context.Context) (net.Listener, error) { return listener, nil })
	ts := &TransferServer{runtimePorts: &ports}
	owner, err := ts.StartOwnedContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := owner.Shutdown(ctx); err != errRuntimeCleanup {
			t.Error("active close fault was not retained as a static terminal error", err)
		}
	}()
	active := newReviewTransferConn()
	listener.accepted <- active
	waitReviewTransfer(t, active.readEntered)
	fault := &reviewTransferCloseFaultConn{newReviewTransferConn()}
	listener.accepted <- fault
	waitReviewTransfer(t, fault.closeEntered)
	// A failed native Close cannot free a slot while leaving the same run open
	// for more peers. Cancellation must also close unrelated accepted ingress.
	waitReviewTransfer(t, owner.run.ctx.Done())
	waitReviewTransfer(t, listener.closeEntered)
	waitReviewTransfer(t, active.closeEntered)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := owner.Shutdown(ctx); err != errRuntimeCleanup {
		t.Fatal("active close fault was lost after drain", err)
	}
	if successor, err := ts.StartOwnedContext(context.Background()); successor != nil || err != errRuntimeCleanup {
		t.Fatal("uncertain native close permitted a successor listener", err)
	}
	if listener.closeCalls.Load() != 1 || active.closeCalls.Load() != 1 || fault.closeCalls.Load() != 1 {
		t.Fatal("fault cleanup repeated a native Close")
	}
}
