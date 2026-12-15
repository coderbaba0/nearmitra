package transfer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

type controlTestConn struct {
	*receiveContextConn
	closeFn       func() error
	writeFn       func([]byte) (int, error)
	closes        atomic.Int32
	writeDeadline time.Time
}

func (c *controlTestConn) Close() error {
	c.closes.Add(1)
	if c.closeFn != nil {
		return c.closeFn()
	}
	return nil
}
func (c *controlTestConn) Write(b []byte) (int, error) {
	if c.writeFn != nil {
		return c.writeFn(b)
	}
	return c.output.Write(b)
}
func (c *controlTestConn) SetWriteDeadline(d time.Time) error { c.writeDeadline = d; return nil }
func controlWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(time.Second):
		t.Fatal("owned control did not complete")
	}
	var z T
	return z
}
func controlFixture(t *testing.T, parent context.Context) (*TransferServer, *Runtime) {
	t.Helper()
	l := newReviewTransferListener()
	ts := &TransferServer{runtimePorts: &transferPorts{listen: func(context.Context) (net.Listener, error) { return l, nil }}, controlPorts: &outgoingControlPorts{identity: func() (string, string) { return "fixture-host", "fixture-id" }}}
	h, err := ts.StartOwnedContext(parent)
	if err != nil {
		t.Fatal(err)
	}
	return ts, h
}
func controlStop(t *testing.T, h *Runtime, want error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); !errors.Is(err, want) {
		t.Fatalf("control shutdown=%v want=%v", err, want)
	}
}

func TestOutgoingControlWireAndActualSource(t *testing.T) {
	ts, h := controlFixture(t, context.Background())
	defer controlStop(t, h, nil)
	for _, kind := range []string{"typing", "reaction", "signal"} {
		t.Run(kind, func(t *testing.T) {
			conn := &controlTestConn{receiveContextConn: &receiveContextConn{input: bytes.NewReader(nil)}}
			ts.controlPorts.dial = func(ctx context.Context, network, address string) (net.Conn, error) {
				if network != "tcp" || address != "192.0.2.17:43889" {
					t.Error("changed control route")
				}
				return conn, nil
			}
			var err error
			if kind == "signal" {
				err = ts.sendSignal(context.Background(), "192.0.2.17", map[string]interface{}{"type": "stream_ice", "candidate": "private-fixture", "session_id": "selected-session"})
			} else {
				err = ts.sendControlHeader(context.Background(), "192.0.2.17", models.WireHeader{Type: kind, Message: "true", IsTyping: true, Reaction: "+1", TargetMsgID: "selected-message"})
			}
			if err != nil {
				t.Fatal(err)
			}
			var wire map[string]interface{}
			if json.Unmarshal(conn.output.Bytes(), &wire) != nil || wire["sender"] != "fixture-host" || wire["sender_id"] != "fixture-id" || conn.closes.Load() != 1 || conn.reads != 0 {
				t.Fatal("control wire/close/ACK behavior changed", wire)
			}
			if kind == "signal" {
				if wire["sender_ip"] != "192.0.2.1" || wire["id"] != "fixture-id" || wire["candidate"] != "private-fixture" || wire["session_id"] != "selected-session" {
					t.Fatal("signal lost selected payload or socket source")
				}
			} else if wire["internet_device_id"] != "fixture-id" || wire["delivery_ack"] != true {
				t.Fatal("legacy control capabilities changed", wire)
			}
			if conn.writeDeadline.Before(time.Now()) {
				t.Fatal("missing write bound")
			}
		})
	}
}

func TestOutgoingControlCancelledAndUnhostedNeverPrepareOrDial(t *testing.T) {
	for _, mode := range []string{"cancelled", "expired", "invalid-bind", "stopped"} {
		t.Run(mode, func(t *testing.T) {
			ts := &TransferServer{}
			var calls atomic.Int32
			ts.controlPorts = &outgoingControlPorts{identity: func() (string, string) { calls.Add(1); return "", "" }, dial: func(context.Context, string, string) (net.Conn, error) { calls.Add(1); return nil, io.EOF }}
			ctx := context.Background()
			if mode == "cancelled" {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			if mode == "expired" {
				c, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
				ctx = c
			}
			if mode == "invalid-bind" {
				if h, err := ts.StartOwnedContext(nil); h != nil || err == nil {
					t.Fatal("invalid bind admitted")
				}
			}
			if mode == "stopped" {
				var h *Runtime
				ts, h = controlFixture(t, ctx)
				controlStop(t, h, nil)
				ts.controlPorts.identity = func() (string, string) { calls.Add(1); return "", "" }
			}
			payload := map[string]interface{}{"type": "stream_offer"}
			before := map[string]interface{}{"type": "stream_offer"}
			if err := ts.sendSignal(ctx, "192.0.2.17", payload); err == nil || calls.Load() != 0 || !reflect.DeepEqual(payload, before) {
				t.Fatal("unavailable control reached identity/transport or changed payload", err)
			}
			if err := ts.queueTypingStatus(ctx, "192.0.2.17", true); err == nil || calls.Load() != 0 {
				t.Fatal("unavailable async control admitted")
			}
		})
	}
}

func TestOutgoingControlNativeCloseRetainsIncomingOwner(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(map[bool]string{true: "partial-dial", false: "written"}[partial], func(t *testing.T) {
			ts, h := controlFixture(t, context.Background())
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			conn := &controlTestConn{receiveContextConn: &receiveContextConn{}, closeFn: func() error { close(entered); <-release; return nil }}
			ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) {
				if partial {
					return conn, io.EOF
				}
				return conn, nil
			}
			done := make(chan error, 1)
			defer func() { unblock(); controlStop(t, h, nil) }()
			go func() {
				done <- ts.sendControlHeader(context.Background(), "192.0.2.17", models.WireHeader{Type: "reaction"})
			}()
			controlWait(t, entered)
			stopTransferPending(t, h)
			if next, err := ts.StartOwnedContext(context.Background()); next != nil || err != ErrRuntimeBusy {
				t.Fatal("native Close lost exact runtime owner", err)
			}
			unblock()
			if err := controlWait(t, done); !errors.Is(err, context.Canceled) {
				t.Fatal("late control became success", err)
			}
			controlStop(t, h, nil)
			if conn.closes.Load() != 1 {
				t.Fatal("native Close repeated")
			}
		})
	}
}

type controlWriteEntryConn struct {
	net.Conn
	entered chan struct{}
}

func (c *controlWriteEntryConn) Write(data []byte) (int, error) {
	close(c.entered)
	return c.Conn.Write(data)
}

func TestOutgoingControlPipeCancellationJoinsClose(t *testing.T) {
	ts, h := controlFixture(t, context.Background())
	defer controlStop(t, h, nil)
	desktop, peer := net.Pipe()
	defer peer.Close()
	defer desktop.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered := make(chan struct{})
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) {
		return &controlWriteEntryConn{Conn: desktop, entered: entered}, nil
	}
	done := make(chan error, 1)
	go func() { done <- ts.sendSignal(ctx, "192.0.2.17", map[string]interface{}{"type": "stream_offer"}) }()
	// No receiver reads: native Write blocks until caller cancellation closes it.
	controlWait(t, entered)
	cancel()
	if err := controlWait(t, done); !errors.Is(err, context.Canceled) {
		t.Fatal("blocked write accepted after cancellation", err)
	}
}

func TestOutgoingControlQueueIsRetainedBeforeIdentityReturns(t *testing.T) {
	ts, h := controlFixture(t, context.Background())
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	var dials atomic.Int32
	ts.controlPorts.identity = func() (string, string) { close(entered); <-release; return "fixture", "fixture" }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { dials.Add(1); return nil, io.EOF }
	caller, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := ts.queueTypingStatus(caller, "192.0.2.17", true); err != nil {
		t.Fatal(err)
	}
	controlWait(t, entered)
	cancel() // Handoff already accepted; root still owns native work.
	stopTransferPending(t, h)
	unblock()
	controlStop(t, h, nil)
	if dials.Load() != 0 {
		t.Fatal("cancelled root sent queued typing after slow identity returned")
	}
}

func TestOutgoingControlCapacityIsBoundedAndIndependent(t *testing.T) {
	ts, h := controlFixture(t, context.Background())
	var ops []*outgoingControl
	defer func() {
		for _, op := range ops {
			op.done()
		}
		controlStop(t, h, nil)
	}()
	for i := 0; i < outgoingControlLimit; i++ {
		op, err := ts.beginOutgoingControl(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		ops = append(ops, op)
	}
	if op, err := ts.beginOutgoingControl(context.Background()); op != nil || err != errOutgoingControlBusy {
		t.Fatal("unbounded control admission", err)
	}
	ts.mu.RLock()
	incoming := ts.run.active
	ts.mu.RUnlock()
	if incoming != 0 {
		t.Fatal("outgoing controls consumed incoming socket counter")
	}
	stopTransferPending(t, h)
	for _, op := range ops {
		op.done()
	}
	controlStop(t, h, nil)
}

func TestOutgoingControlFaultsAreStaticAndTerminal(t *testing.T) {
	for _, panics := range []bool{false, true} {
		t.Run(map[bool]string{true: "panic", false: "error"}[panics], func(t *testing.T) {
			ts, h := controlFixture(t, context.Background())
			defer controlStop(t, h, errRuntimeCleanup)
			conn := &controlTestConn{receiveContextConn: &receiveContextConn{}, closeFn: func() error {
				if panics {
					panic("PRIVATE fixture")
				}
				return errors.New("PRIVATE fixture")
			}}
			ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
			if err := ts.sendSignal(context.Background(), "192.0.2.17", map[string]interface{}{"type": "stream_ice"}); err == nil {
				t.Fatal("cleanup failure became success")
			}
			controlStop(t, h, errRuntimeCleanup)
			if next, err := ts.StartOwnedContext(context.Background()); next != nil || err != errRuntimeCleanup || conn.closes.Load() != 1 {
				t.Fatal("faulted control descriptor allowed restart", err)
			}
		})
	}
}

func TestOutgoingControlEarlierRootAndCallerDeadline(t *testing.T) {
	for _, rootFirst := range []bool{false, true} {
		t.Run(map[bool]string{true: "root", false: "caller"}[rootFirst], func(t *testing.T) {
			d1, d2 := time.Second, 5*time.Second
			if !rootFirst {
				d1, d2 = d2, d1
			}
			root, cancelRoot := context.WithTimeout(context.Background(), d1)
			defer cancelRoot()
			caller, cancelCaller := context.WithTimeout(context.Background(), d2)
			defer cancelCaller()
			ts, h := controlFixture(t, root)
			defer controlStop(t, h, nil)
			want, _ := caller.Deadline()
			if rootFirst {
				want, _ = root.Deadline()
			}
			ts.controlPorts.dial = func(ctx context.Context, _, _ string) (net.Conn, error) {
				if d, ok := ctx.Deadline(); !ok || !d.Equal(want) {
					t.Error("lost earlier actual deadline")
				}
				return &controlTestConn{receiveContextConn: &receiveContextConn{}}, nil
			}
			if err := ts.sendSignal(caller, "192.0.2.17", map[string]interface{}{"type": "stream_ice"}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOutgoingControlThousandIdleCycles(t *testing.T) {
	ts := &TransferServer{}
	for i := 0; i < 1000; i++ {
		l := newReviewTransferListener()
		ts.runtimePorts = &transferPorts{listen: func(context.Context) (net.Listener, error) { return l, nil }}
		h, err := ts.StartOwnedContext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		controlStop(t, h, nil)
	}
}

func TestOutgoingControlTypingHandoffSurvivesRequestCompletion(t *testing.T) {
	ts, h := controlFixture(t, context.Background())
	entered, release, closed := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	ts.controlPorts.identity = func() (string, string) { close(entered); <-release; return "fixture-host", "fixture-id" }
	conn := &controlTestConn{receiveContextConn: &receiveContextConn{}, closeFn: func() error { close(closed); return nil }}
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	caller, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := ts.queueTypingStatus(caller, "192.0.2.17", true); err != nil {
		t.Fatal(err)
	}
	controlWait(t, entered)
	cancel() // net/http cancels a request after the immediate acknowledgment.
	unblock()
	controlWait(t, closed)
	controlStop(t, h, nil)
	var header models.WireHeader
	if json.Unmarshal(conn.output.Bytes(), &header) != nil || header.Type != "typing" || !header.IsTyping || header.Message != "true" || conn.closes.Load() != 1 {
		t.Fatal("request completion discarded an accepted typing handoff")
	}
}

type controlPanicContext struct{ context.Context }

func (controlPanicContext) Done() <-chan struct{} { panic("PRIVATE context fixture") }

func TestOutgoingControlConstructorPanicCannotStrandReservation(t *testing.T) {
	ts, h := controlFixture(t, context.Background())
	defer controlStop(t, h, errRuntimeCleanup)
	func() {
		defer func() { _ = recover() }()
		op, _ := ts.beginOutgoingControl(controlPanicContext{context.Background()})
		if op != nil {
			op.done()
		}
	}()
	ts.mu.RLock()
	count := ts.outgoingControls
	ts.mu.RUnlock()
	if count != 0 {
		t.Fatal("panicking context stranded an admission slot")
	}
	controlStop(t, h, errRuntimeCleanup)
}
