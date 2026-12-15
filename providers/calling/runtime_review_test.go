package calling

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

type callReviewConn struct {
	*callAuditConn
	closeFn func() error
	closes  atomic.Int32
}

func (c *callReviewConn) Close() error {
	c.closes.Add(1)
	if c.closeFn != nil {
		return c.closeFn()
	}
	return nil
}

// Exercise the state-local owned transport without the process singleton or
// settings lookup; the exact header is supplied by this fixture's caller.
func callReviewTransmit(cs *CallState, ctx context.Context, header models.WireHeader, result chan<- error, done chan<- struct{}) {
	defer close(done)
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		result <- err
		return
	}
	defer op.complete()
	err = cs.sendJSONContext(op.ctx, "192.0.2.17", header)
	if !op.alive() {
		err = op.err()
	}
	result <- err
}

func TestCallRuntimeReviewPacketContextKeepsLegacyACKContract(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		readErr    error
		busy       bool
	}{
		{"ringing", `{"type":"call_ringing","status":"ringing"}`, nil, false},
		{"busy", `{"type":"call_ringing","status":"busy"}`, nil, true},
		{"unknown-status", `{"type":"call_ringing","status":"unknown"}`, nil, false},
		{"wrong-ack", `{"type":"other"}`, nil, false},
		{"ordinary-timeout", "", context.DeadlineExceeded, false},
		{"ordinary-eof", "", io.EOF, false},
		{"ack-bound", strings.Repeat(" ", 4096) + `{"type":"call_ringing","status":"busy"}`, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			captureOutboundCallAudit(t)
			conn := &callAuditConn{input: strings.NewReader(tc.body), readErr: tc.readErr}
			header := callAuditHeader()
			before := time.Now()
			err := writeCallPacketContext(context.Background(), conn, "ignored-claim", header)
			after := time.Now()
			if tc.busy != (err != nil) || !bytes.Equal(conn.output.Bytes(), callAuditWire(t, header)) || conn.closed || conn.writes != 1 || conn.readBytes > 4096 {
				t.Fatal("context packet helper changed ACK, write or connection ownership")
			}
			if len(conn.writeDeadlines) != 1 || len(conn.readDeadlines) != 1 || conn.writeDeadlines[0].Before(before.Add(4*time.Second)) || conn.writeDeadlines[0].After(after.Add(4*time.Second)) || conn.readDeadlines[0].Before(before.Add(2*time.Second)) || conn.readDeadlines[0].After(after.Add(2*time.Second)) {
				t.Fatal("context packet helper changed existing deadlines")
			}
		})
	}
}

func TestCallRuntimeReviewPipeCancellationCannotAcceptUnconfirmedACK(t *testing.T) {
	logs := captureOutboundCallAudit(t)
	desktop, peer := net.Pipe()
	caller, cancel := context.WithTimeout(context.Background(), time.Second)
	deadline, _ := caller.Deadline()
	decoded, release := make(chan models.WireHeader, 1), make(chan struct{})
	peerDone := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	cs := &CallState{runtimePorts: &callRuntimePorts{dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		if d, ok := ctx.Deadline(); !ok || !d.Equal(deadline) || network != "tcp" || address != "192.0.2.17:43889" {
			t.Error("transport lost actual request deadline or route")
		}
		return desktop, nil
	}}}
	h := startCallFixture(t, cs)
	result, done := make(chan error, 1), make(chan struct{})
	defer func() {
		cancel()
		unblock()
		_ = peer.Close()
		_ = desktop.Close()
		callWait(t, done)
		callWait(t, peerDone)
		callStop(t, h)
	}()
	go func() {
		defer close(peerDone)
		var header models.WireHeader
		if err := json.NewDecoder(peer).Decode(&header); err == nil {
			decoded <- header
		}
		<-release
	}()
	header := callAuditHeader()
	go callReviewTransmit(cs, caller, header, result, done)
	if got := callWait(t, decoded); !reflect.DeepEqual(got, header) {
		t.Fatal("owned transport changed the original header")
	}
	cancel()
	if err := callWait(t, result); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled ACK read became unconfirmed success", err)
	}
	callWait(t, done)
	if logs.Len() != 0 {
		t.Fatal("canceled ACK was logged as accepted or unconfirmed delivery")
	}
}

func TestCallRuntimeReviewPartialDialRetainsNativeClose(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	conn := &callReviewConn{callAuditConn: &callAuditConn{}, closeFn: func() error { close(entered); <-release; return nil }}
	cs := &CallState{runtimePorts: &callRuntimePorts{dial: func(context.Context, string, string) (net.Conn, error) {
		return conn, errors.New("synthetic partial dial")
	}}}
	h := startCallFixture(t, cs)
	result, done := make(chan error, 1), make(chan struct{})
	defer func() { unblock(); callWait(t, done); callStop(t, h) }()
	go callReviewTransmit(cs, context.Background(), models.WireHeader{Type: "call_ended"}, result, done)
	callWait(t, entered)
	callPending(t, h)
	if next, err := cs.StartContext(context.Background()); next != nil || !errors.Is(err, errCallBusy) {
		t.Fatal("partial dial native Close lost its owner", err)
	}
	unblock()
	if err := callWait(t, result); !errors.Is(err, context.Canceled) {
		t.Fatal("late partial dial accepted after root stop", err)
	}
	callWait(t, done)
	callStop(t, h)
	if conn.closes.Load() != 1 || conn.writes != 0 || conn.reads != 0 {
		t.Fatal("partial dial was not closed exactly once before any packet")
	}
}

func TestCallRuntimeReviewSuccessfulWriteRetainsNativeClose(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	conn := &callReviewConn{callAuditConn: &callAuditConn{}, closeFn: func() error { close(entered); <-release; return nil }}
	cs := &CallState{runtimePorts: &callRuntimePorts{dial: func(context.Context, string, string) (net.Conn, error) { return conn, nil }}}
	h := startCallFixture(t, cs)
	result, done := make(chan error, 1), make(chan struct{})
	defer func() { unblock(); callWait(t, done); callStop(t, h) }()
	go callReviewTransmit(cs, context.Background(), models.WireHeader{Type: "call_ended"}, result, done)
	callWait(t, entered)
	callPending(t, h)
	if next, err := cs.StartContext(context.Background()); next != nil || !errors.Is(err, errCallBusy) {
		t.Fatal("pending Close permitted runtime replacement", err)
	}
	unblock()
	if err := callWait(t, result); !errors.Is(err, context.Canceled) {
		t.Fatal("late successful write ignored cancellation", err)
	}
	callWait(t, done)
	callStop(t, h)
	if conn.closes.Load() != 1 || conn.writes != 1 || conn.reads != 0 {
		t.Fatal("native Close ownership changed")
	}
}

func TestCallRuntimeReviewRootAndCallerDeadlineBudget(t *testing.T) {
	for _, rootFirst := range []bool{false, true} {
		t.Run(map[bool]string{true: "root-earlier", false: "caller-earlier"}[rootFirst], func(t *testing.T) {
			rootDuration, callerDuration := 5*time.Second, time.Second
			if rootFirst {
				rootDuration, callerDuration = callerDuration, rootDuration
			}
			root, rootCancel := context.WithTimeout(context.Background(), rootDuration)
			defer rootCancel()
			caller, callerCancel := context.WithTimeout(context.Background(), callerDuration)
			defer callerCancel()
			expected, _ := caller.Deadline()
			if rootFirst {
				expected, _ = root.Deadline()
			}
			cs := &CallState{runtimePorts: &callRuntimePorts{dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
				if got, ok := ctx.Deadline(); !ok || !got.Equal(expected) {
					t.Error("transport lost earlier caller/root deadline")
				}
				return &callReviewConn{callAuditConn: &callAuditConn{}}, nil
			}}}
			h, err := cs.StartContext(root)
			if err != nil {
				t.Fatal(err)
			}
			defer callStop(t, h)
			result, done := make(chan error, 1), make(chan struct{})
			go callReviewTransmit(cs, caller, models.WireHeader{Type: "call_ended"}, result, done)
			if err := callWait(t, result); err != nil {
				t.Fatal(err)
			}
			callWait(t, done)
		})
	}
	t.Run("root-expiry-cause", func(t *testing.T) {
		root, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		cs := &CallState{runtimePorts: &callRuntimePorts{dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}}}
		h, err := cs.StartContext(root)
		if err != nil {
			t.Fatal(err)
		}
		defer callStop(t, h)
		result, done := make(chan error, 1), make(chan struct{})
		go callReviewTransmit(cs, context.Background(), models.WireHeader{Type: "call_ended"}, result, done)
		if err := callWait(t, result); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("root deadline cause became generic cancellation", err)
		}
		callWait(t, done)
	})
}

type callReviewPanicContext struct{ context.Context }

func (callReviewPanicContext) Done() <-chan struct{} { panic("PRIVATE call context fixture") }

func TestCallRuntimeReviewConstructorPanicReleasesOwnership(t *testing.T) {
	cs, _, _, _, _ := callFixture()
	h := startCallFixture(t, cs)
	func() {
		defer func() { _ = recover() }()
		op, _ := cs.beginCallOperation(callReviewPanicContext{context.Background()})
		if op != nil {
			op.done()
		}
	}()
	cs.lifeMu.Lock()
	active := cs.activeOps
	cs.lifeMu.Unlock()
	if active != 0 {
		t.Fatal("constructor panic stranded operation ownership")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); err != errCallFault || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("constructor fault was lost or disclosed", err)
	}
}

func TestCallRuntimeReviewCapacityAndTimerHandoff(t *testing.T) {
	for _, holders := range []int{callRuntimeSlots, callRuntimeSlots - 1} {
		t.Run(map[int]string{callRuntimeSlots: "full", callRuntimeSlots - 1: "timer-handoff"}[holders], func(t *testing.T) {
			cs, _, ready, sent, _ := callFixture()
			h := startCallFixture(t, cs)
			var ops []*callOperation
			defer func() {
				for _, op := range ops {
					op.done()
				}
				callStop(t, h)
			}()
			for i := 0; i < holders; i++ {
				op, err := cs.beginCallOperation(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				ops = append(ops, op)
			}
			if holders == callRuntimeSlots {
				if err := cs.InviteCallContext(context.Background(), "192.0.2.17", "peer", "fixture", false); err != errCallSlots || len(sent) != 0 || cs.Snapshot()["peer_ip"] != "" {
					t.Fatal("saturated invite admitted state or provider work", err)
				}
			} else {
				if !cs.SetIncomingContext(context.Background(), "192.0.2.17", "fixture", false) {
					t.Fatal("last admission slot lost its timer reservation")
				}
				callWait(t, ready)
			}
			callPending(t, h)
			for _, op := range ops {
				op.done()
			}
			callStop(t, h)
		})
	}
}

func TestCallRuntimeReviewCancellationBridgeJoinsRunningCallback(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	entered, release, joined := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	bridge := bridgeCallCancellation(parent, func() { close(entered); <-release })
	defer func() { cancel(); unblock(); callWait(t, joined) }()
	cancel()
	callWait(t, entered)
	go func() { bridge.join(); close(joined) }()
	select {
	case <-joined:
		t.Fatal("AfterFunc stop(false) was mistaken for callback completion")
	case <-time.After(15 * time.Millisecond):
	}
	unblock()
	callWait(t, joined)
}

func TestCallRuntimeReviewAnswerCallbackCancellationCannotReturnSuccess(t *testing.T) {
	for _, source := range []string{"caller", "root"} {
		t.Run(source, func(t *testing.T) {
			caller, cancel := context.WithCancel(context.Background())
			defer cancel()
			var sends, callbacks atomic.Int32
			cs := sessionControlFixture("192.0.2.17", time.Unix(100, 0))
			cs.runtimePorts = &callRuntimePorts{send: func(context.Context, string, models.WireHeader) error { sends.Add(1); return nil }}
			h := startCallFixture(t, cs)
			defer callStop(t, h)
			cs.OnStateChange = func() {
				callbacks.Add(1)
				if source == "root" {
					h.cancel()
				} else {
					cancel()
				}
			}
			if err := cs.AnswerCallIfCurrentContext(caller, cs.SessionReference()); !errors.Is(err, context.Canceled) {
				t.Fatal("canceled answer callback returned accepted success", err)
			}
			callStop(t, h)
			if callbacks.Load() != 1 || sends.Load() != 1 || cs.Snapshot()["active"] != true {
				t.Fatal("shutdown changed an already established answer or emitted extra work")
			}
		})
	}
}

func TestCallRuntimeReviewNativeCloseFaultIsTerminalAndStatic(t *testing.T) {
	for _, source := range []string{"error", "panic"} {
		t.Run(source, func(t *testing.T) {
			conn := &callReviewConn{callAuditConn: &callAuditConn{}, closeFn: func() error {
				if source == "panic" {
					panic("PRIVATE native Close fixture")
				}
				return errors.New("PRIVATE native Close fixture")
			}}
			cs := &CallState{runtimePorts: &callRuntimePorts{dial: func(context.Context, string, string) (net.Conn, error) { return conn, nil }}}
			h := startCallFixture(t, cs)
			result, done := make(chan error, 1), make(chan struct{})
			go callReviewTransmit(cs, context.Background(), models.WireHeader{Type: "call_ended"}, result, done)
			callWait(t, result)
			callWait(t, done)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if err := h.Shutdown(ctx); err != errCallFault || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("native cleanup fault lost or leaked", err)
			}
			if next, err := cs.StartContext(context.Background()); next != nil || err != errCallFault || conn.closes.Load() != 1 {
				t.Fatal("uncertain native Close admitted a successor or repeated Close", err)
			}
		})
	}
}
