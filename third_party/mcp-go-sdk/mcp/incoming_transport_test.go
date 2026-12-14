// Copyright 2026 The NearMitra Authors. All rights reserved.
// Use of this source code is governed by the license in LICENSE.

package mcp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/internal/jsonrpc2"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

type budgetTestCarrier struct {
	net.Conn
	writeStarted chan struct{}
	once         sync.Once
}

func (c *budgetTestCarrier) Write(p []byte) (int, error) {
	c.once.Do(func() { close(c.writeStarted) })
	return c.Conn.Write(p)
}

type budgetTestConnection struct {
	peer        net.Conn
	carrier     *budgetTestCarrier
	transport   *ioConn
	done        chan error
	controlDone chan struct{}
	logs        *bytes.Buffer
}

type observedBudgetCanceller struct {
	canceller
	done chan struct{}
}

func (c *observedBudgetCanceller) Preempt(ctx context.Context, req *jsonrpc.Request) (any, error) {
	result, err := c.canceller.Preempt(ctx, req)
	if req.Method == notificationCancelled {
		c.done <- struct{}{}
	}
	return result, err
}

func boundedReceive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("owned fixture did not make progress")
		var zero T
		return zero
	}
}

func newBudgetTestConnection(t *testing.T, limits IncomingLimits, handler jsonrpc2.HandlerFunc) *budgetTestConnection {
	t.Helper()
	server, peer := net.Pipe()
	carrier := &budgetTestCarrier{Conn: server, writeStarted: make(chan struct{})}
	transport, err := newIOConnBudgeted(carrier, 4096, limits)
	if err != nil {
		t.Fatal(err)
	}
	controlDone := make(chan struct{}, 1)
	logs := new(bytes.Buffer)
	preempter := &observedBudgetCanceller{canceller: canceller{logger: slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})), synchronous: true}, done: controlDone}
	conn := jsonrpc2.NewConnection(context.Background(), jsonrpc2.ConnectionConfig{
		Reader: transport, Writer: transport, Closer: transport, AbortOnDisconnect: true,
		OnIncomingDone: transport.retireIncoming,
		Preempter:      preempter, Bind: func(c *jsonrpc2.Connection) jsonrpc2.Handler { preempter.conn = c; return handler },
		OnInternalError: func(err error) { t.Errorf("unexpected internal error: %v", err) },
	})
	f := &budgetTestConnection{peer: peer, carrier: carrier, transport: transport, done: make(chan error, 1), controlDone: controlDone, logs: logs}
	go func() { f.done <- conn.Wait() }()
	t.Cleanup(func() { _ = peer.Close(); _ = transport.Close() })
	return f
}

func (f *budgetTestConnection) send(t *testing.T, s string) {
	t.Helper()
	_ = f.peer.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(f.peer, s+"\n"); err != nil {
		t.Fatal(err)
	}
}

func budgetRequest(i int, notification bool) string {
	if notification {
		return `{"jsonrpc":"2.0","method":"hold","params":{}}`
	}
	return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"hold","params":{}}`, i)
}

func TestBoundedTransportSixteenRequestsAndNotifications(t *testing.T) {
	for _, notifications := range []bool{false, true} {
		t.Run(fmt.Sprint("notifications=", notifications), func(t *testing.T) {
			entered := make(chan struct{}, 16)
			var called atomic.Int32
			f := newBudgetTestConnection(t, IncomingLimits{16, 32 << 20}, func(ctx context.Context, req *jsonrpc.Request) (any, error) {
				jsonrpc2.Async(ctx)
				called.Add(1)
				entered <- struct{}{}
				<-ctx.Done()
				return nil, ctx.Err()
			})
			for i := 1; i <= 16; i++ {
				f.send(t, budgetRequest(i, notifications))
				boundedReceive(t, entered)
			}
			f.transport.budget.mu.Lock()
			count, bytes := f.transport.budget.messages, f.transport.budget.bytes
			f.transport.budget.mu.Unlock()
			if count != 16 || bytes <= 0 || bytes > 32<<20 {
				t.Fatalf("retained work=%d/%d", count, bytes)
			}
			f.send(t, budgetRequest(17, notifications))
			if err := boundedReceive(t, f.done); !errors.Is(err, ErrIncomingLimit) {
				t.Fatalf("overflow=%v", err)
			}
			if called.Load() != 16 {
				t.Fatalf("dispatched %d requests", called.Load())
			}
			assertIncomingBudget(t, f.transport.budget, 0, 0)
		})
	}
}

func TestBoundedTransportEOFIncludesUncooperativeNotification(t *testing.T) {
	entered, cancelled, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	defer close(release)
	f := newBudgetTestConnection(t, IncomingLimits{16, 32 << 20}, func(ctx context.Context, _ *jsonrpc.Request) (any, error) {
		jsonrpc2.Async(ctx)
		close(entered)
		<-ctx.Done()
		close(cancelled)
		<-release
		return nil, ctx.Err()
	})
	f.send(t, budgetRequest(0, true))
	boundedReceive(t, entered)
	_ = f.peer.Close()
	boundedReceive(t, cancelled)
	f.transport.budget.mu.Lock()
	count, bytes := f.transport.budget.messages, f.transport.budget.bytes
	f.transport.budget.mu.Unlock()
	if count != 1 || bytes == 0 {
		t.Fatal("EOF released work before the notification actually returned")
	}
	select {
	case <-f.done:
		t.Fatal("reported shutdown complete while owned worker still active")
	default:
	}
	// Release before waiting, while keeping the deferred failure-path release safe.
	release <- struct{}{}
	boundedReceive(t, f.done)
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

func TestBoundedTransportCancellationMakesProgressAtCapacity(t *testing.T) {
	entered, cancelled := make(chan struct{}, 16), make(chan struct{}, 16)
	f := newBudgetTestConnection(t, IncomingLimits{16, 32 << 20}, func(ctx context.Context, _ *jsonrpc.Request) (any, error) {
		jsonrpc2.Async(ctx)
		entered <- struct{}{}
		<-ctx.Done()
		cancelled <- struct{}{}
		return nil, ctx.Err()
	})
	for i := 1; i <= 16; i++ {
		f.send(t, budgetRequest(i, false))
		boundedReceive(t, entered)
	}
	f.send(t, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`)
	boundedReceive(t, cancelled)
	boundedReceive(t, f.carrier.writeStarted)
	// The cancelled old-protocol response is blocked on the peer's unread stdout.
	// Its slot remains owned, alongside the other fifteen workers.
	f.transport.budget.mu.Lock()
	count := f.transport.budget.messages
	f.transport.budget.mu.Unlock()
	if count != 16 {
		t.Fatalf("blocked cancelled response prematurely released: %d", count)
	}
	_ = f.peer.Close()
	boundedReceive(t, f.done)
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

func TestBoundedTransportBatchRetainsUntilLastActualWrite(t *testing.T) {
	secondEntered, releaseSecond := make(chan struct{}), make(chan struct{})
	defer close(releaseSecond)
	f := newBudgetTestConnection(t, IncomingLimits{2, 32 << 20}, func(ctx context.Context, req *jsonrpc.Request) (any, error) {
		if req.ID.Raw() == int64(2) {
			close(secondEntered)
			<-releaseSecond
		}
		return map[string]any{"ok": true}, nil
	})
	f.send(t, "["+budgetRequest(1, false)+","+budgetRequest(2, false)+"]")
	boundedReceive(t, secondEntered) // first worker and its partial batch write finished
	f.transport.budget.mu.Lock()
	count, bytes := f.transport.budget.messages, f.transport.budget.bytes
	f.transport.budget.mu.Unlock()
	if count != 2 || bytes == 0 {
		t.Fatal("shared batch released after only its first response")
	}
	releaseSecond <- struct{}{}
	boundedReceive(t, f.carrier.writeStarted)
	assertIncomingBudget(t, f.transport.budget, 2, bytes)
	_ = f.peer.Close()
	boundedReceive(t, f.done)
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

func TestBoundedTransportOversizeLegacyBatchDispatchesNothing(t *testing.T) {
	var calls atomic.Int32
	f := newBudgetTestConnection(t, IncomingLimits{16, 32 << 20}, func(context.Context, *jsonrpc.Request) (any, error) { calls.Add(1); return map[string]any{}, nil })
	var messages []string
	for i := 0; i < 17; i++ {
		messages = append(messages, budgetRequest(i, true))
	}
	f.send(t, "["+strings.Join(messages, ",")+"]")
	if err := boundedReceive(t, f.done); !errors.Is(err, ErrIncomingLimit) {
		t.Fatalf("batch overflow=%v", err)
	}
	if calls.Load() != 0 {
		t.Fatal("part of rejected batch was dispatched")
	}
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

func TestBoundedTransportUnknownFieldsChargedBeforeDispatch(t *testing.T) {
	var calls atomic.Int32
	f := newBudgetTestConnection(t, IncomingLimits{16, 256}, func(context.Context, *jsonrpc.Request) (any, error) { calls.Add(1); return map[string]any{}, nil })
	f.send(t, `{"jsonrpc":"2.0","id":1,"method":"hold","params":{},"unknown":"`+strings.Repeat("x", 1024)+`"}`)
	if err := boundedReceive(t, f.done); !errors.Is(err, ErrIncomingLimit) {
		t.Fatalf("retained byte overflow=%v", err)
	}
	if calls.Load() != 0 {
		t.Fatal("retained unknown-field overflow dispatched")
	}
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

func TestBoundedTransportPartialInputEOF(t *testing.T) {
	var calls atomic.Int32
	f := newBudgetTestConnection(t, IncomingLimits{16, 32 << 20}, func(context.Context, *jsonrpc.Request) (any, error) { calls.Add(1); return nil, nil })
	f.send(t, `{"jsonrpc":"2.0","method":`)
	_ = f.peer.Close()
	boundedReceive(t, f.done)
	if calls.Load() != 0 {
		t.Fatal("partial input dispatched")
	}
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

func TestBoundedTransportConstructorFailsBeforeIO(t *testing.T) {
	for _, tc := range []struct {
		frame  int
		limits IncomingLimits
	}{{4096, IncomingLimits{}}, {-1, IncomingLimits{16, 32 << 20}}} {
		if _, err := newIOConnBudgeted(nil, tc.frame, tc.limits); err == nil {
			t.Fatal("invalid composition accepted")
		}
	}
}

func TestBoundedTransportCancellationFloodBehindBlockedHandler(t *testing.T) {
	entered, cancelled, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	defer close(release)
	var calls atomic.Int32
	f := newBudgetTestConnection(t, IncomingLimits{1, 4096}, func(ctx context.Context, _ *jsonrpc.Request) (any, error) {
		calls.Add(1)
		close(entered)
		<-ctx.Done()
		close(cancelled)
		<-release
		return nil, ctx.Err()
	})
	f.send(t, budgetRequest(1, false))
	boundedReceive(t, entered)
	f.transport.budget.mu.Lock()
	bytes := f.transport.budget.bytes
	f.transport.budget.mu.Unlock()
	for i := 0; i < 100; i++ {
		f.send(t, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`)
		boundedReceive(t, f.controlDone)
	}
	boundedReceive(t, cancelled)
	assertIncomingBudget(t, f.transport.budget, 1, bytes)
	if calls.Load() != 1 {
		t.Fatal("cancellation escaped into the ordinary handler queue")
	}
	_ = f.peer.Close()
	release <- struct{}{}
	boundedReceive(t, f.done)
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

func TestBoundedTransportCancellationReasonDoesNotEscapeTransientStorage(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	cause := make(chan error, 1)
	f := newBudgetTestConnection(t, IncomingLimits{1, 256}, func(ctx context.Context, _ *jsonrpc.Request) (any, error) {
		close(entered)
		<-ctx.Done()
		cause <- context.Cause(ctx)
		<-release
		return nil, ctx.Err()
	})
	f.send(t, budgetRequest(1, false))
	boundedReceive(t, entered)
	secret := strings.Repeat("private-cancel-reason", 100)
	f.send(t, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1,"reason":"`+secret+`"}}`)
	boundedReceive(t, f.controlDone)
	if err := boundedReceive(t, cause); err == nil || err.Error() != "request cancelled by the peer" {
		t.Fatalf("uncharged cause retained peer text: %v", err)
	}
	if strings.Contains(f.logs.String(), "private-cancel-reason") {
		t.Fatal("control log retained peer payload")
	}
	_ = f.peer.Close()
	release <- struct{}{}
	boundedReceive(t, f.done)
	assertIncomingBudget(t, f.transport.budget, 0, 0)
}

type boundedFixedTransport struct{ Connection }

func (t boundedFixedTransport) Connect(context.Context) (Connection, error) { return t.Connection, nil }

func TestBoundedTransportLimitsAreNotLifetimeTrafficQuota(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a, b := net.Pipe()
	serverConn, err := newIOConnBudgeted(a, DefaultMaxLineLength, IncomingLimits{16, 32 << 20})
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(&Implementation{Name: "bounded-fixture", Version: "1"}, &ServerOptions{SupportedProtocolVersions: []string{"2025-03-26"}})
	ss, err := server.Connect(ctx, boundedFixedTransport{serverConn}, nil)
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient(&Implementation{Name: "old-client-fixture", Version: "1"}, nil)
	cs, err := client.Connect(ctx, boundedFixedTransport{newIOConn(b)}, &ClientSessionOptions{ProtocolVersion: "2025-03-26"})
	if err != nil {
		_ = serverConn.Close()
		t.Fatal(err)
	}
	defer cs.Close()
	defer ss.Close()
	for i := 0; i < 100; i++ {
		result, err := cs.ListTools(ctx, &ListToolsParams{})
		if err != nil || len(result.Tools) != 0 {
			t.Fatalf("ordinary request %d failed: %v", i, err)
		}
	}
	if err := cs.Close(); err != nil {
		t.Fatal(err)
	}
	if err := ss.Wait(); err != nil {
		t.Fatal(err)
	}
	assertIncomingBudget(t, serverConn.budget, 0, 0)
}

func TestBoundedTransportLegacyCancelBatchAdmission(t *testing.T) {
	cancel := `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`
	largeCancel := `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1,"extra":"` + strings.Repeat("p", 256) + `"},"unknown":"` + strings.Repeat("u", 256) + `"}`
	for _, version := range []string{"2024-11-05", "2025-03-26"} {
		t.Run(version, func(t *testing.T) {
			for _, tc := range []struct {
				name          string
				limits        IncomingLimits
				frame         string
				wantLimit     bool
				retireBarrier bool
			}{
				{"standalone_at_capacity", IncomingLimits{1, 256}, largeCancel, false, false},
				{"single_batch_under_budget", IncomingLimits{2, 4096}, "[" + largeCancel + "]", false, true},
				{"single_batch_count", IncomingLimits{1, 32 << 20}, "[" + cancel + "]", true, false},
				{"single_batch_bytes", IncomingLimits{16, 256}, "[" + largeCancel + "]", true, false},
				{"multi_cancel_batch", IncomingLimits{1, 32 << 20}, "[" + cancel + "," + cancel + "]", true, false},
				{"mixed_batch", IncomingLimits{1, 32 << 20}, "[" + cancel + "," + budgetRequest(0, true) + "]", true, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					entered, cancelled, release := make(chan struct{}), make(chan error, 1), make(chan struct{})
					var calls atomic.Int32
					f := newBudgetTestConnection(t, tc.limits, func(ctx context.Context, _ *jsonrpc.Request) (any, error) {
						jsonrpc2.Async(ctx)
						first := calls.Add(1) == 1
						if first {
							close(entered)
						}
						<-ctx.Done()
						if first {
							cancelled <- context.Cause(ctx)
						}
						<-release
						return nil, ctx.Err()
					})
					f.transport.serverSessionUpdated(ServerSessionState{NegotiatedProtocolVersion: version})
					var doneErr error
					doneObserved := false
					defer func() {
						close(release)
						_ = f.peer.Close()
						if !doneObserved {
							doneErr = boundedReceive(t, f.done)
						}
						if tc.wantLimit && !errors.Is(doneErr, ErrIncomingLimit) {
							t.Errorf("legacy batch termination=%v, want admission limit", doneErr)
						}
						if !tc.wantLimit && errors.Is(doneErr, ErrIncomingLimit) {
							t.Errorf("valid control input caused admission limit: %v", doneErr)
						}
						if calls.Load() != 1 {
							t.Errorf("control input dispatched %d ordinary handlers, want 1 original handler", calls.Load())
						}
						assertIncomingBudget(t, f.transport.budget, 0, 0)
					}()
					f.send(t, budgetRequest(1, false))
					boundedReceive(t, entered)
					f.transport.budget.mu.Lock()
					beforeCount, beforeBytes := f.transport.budget.messages, f.transport.budget.bytes
					f.transport.budget.mu.Unlock()
					if beforeCount != 1 || beforeBytes <= 0 || beforeBytes > tc.limits.MaxBytes {
						t.Fatalf("initial retained work=%d/%d, want 1/nonzero in-budget bytes", beforeCount, beforeBytes)
					}
					f.send(t, tc.frame)
					cause := boundedReceive(t, cancelled)
					if errors.Is(cause, ErrIncomingLimit) != tc.wantLimit {
						t.Fatalf("cancellation cause=%v, admission limit expected=%t", cause, tc.wantLimit)
					}
					if !tc.wantLimit {
						boundedReceive(t, f.controlDone)
						if !errors.Is(cause, context.Canceled) || cause.Error() != "request cancelled by the peer" {
							t.Fatalf("peer cancellation contract changed: %v", cause)
						}
						if tc.retireBarrier {
							// This second synchronous control message cannot reach Preempt
							// until the first singleton batch has actually retired.
							f.send(t, cancel)
							boundedReceive(t, f.controlDone)
						}
					} else {
						select {
						case <-f.controlDone:
							t.Fatal("rejected legacy batch reached cancellation preempter")
						default:
						}
					}
					if calls.Load() != 1 {
						t.Fatal("control input escaped into the ordinary handler")
					}
					assertIncomingBudget(t, f.transport.budget, 1, beforeBytes)
					select {
					case doneErr = <-f.done:
						doneObserved = true
						t.Fatalf("connection finished while the original worker still owns input: %v", doneErr)
					default:
					}
				})
			}
		})
	}
}
