package nearbycontrol

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Cancellation may close the selected carrier between installing the callback
// and setting its deadline. That setup error still belongs to the caller's
// cancellation, and must not start a handshake or trigger another transport.
type deadlineCancellationConn struct {
	net.Conn
	cancel                    context.CancelFunc
	deadlineError             error
	closed                    chan struct{}
	closeOnce                 sync.Once
	deadlineCalls, closeCalls atomic.Int32
	reads, writes             atomic.Int32
}

func (c *deadlineCancellationConn) SetDeadline(time.Time) error {
	c.deadlineCalls.Add(1)
	if c.cancel != nil {
		c.cancel()
		<-c.closed // Observe the actual cancellation Close, not just ctx.Done.
	}
	if c.deadlineError != nil {
		return c.deadlineError
	}
	return net.ErrClosed
}

func (c *deadlineCancellationConn) Close() error {
	c.closeOnce.Do(func() {
		_ = c.Conn.Close()
		c.closeCalls.Add(1)
		close(c.closed)
	})
	return nil
}

func (c *deadlineCancellationConn) Read([]byte) (int, error) {
	c.reads.Add(1)
	return 0, net.ErrClosed
}

func (c *deadlineCancellationConn) Write([]byte) (int, error) {
	c.writes.Add(1)
	return 0, net.ErrClosed
}

func TestDescribeConnDeadlineSetupPreservesCallerCancellation(t *testing.T) {
	local := controlTestIdentity(t, -time.Hour, time.Hour)
	for _, cancelled := range []bool{true, false} {
		t.Run(map[bool]string{true: "cancelled while setting deadline", false: "live caller retains unavailable"}[cancelled], func(t *testing.T) {
			a, b := net.Pipe()
			defer b.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			raw := &deadlineCancellationConn{Conn: a, closed: make(chan struct{})}
			if cancelled {
				raw.cancel = cancel
			}
			got, err := DescribeConn(ctx, raw, local, local.Fingerprint())
			want := ErrUnavailable
			if cancelled {
				want = context.Canceled
			}
			if got != (Description{}) || !errors.Is(err, want) {
				t.Fatalf("deadline setup lost caller outcome: description=%+v err=%v want=%v", got, err, want)
			}
			if raw.deadlineCalls.Load() != 1 || raw.closeCalls.Load() != 1 || raw.reads.Load() != 0 || raw.writes.Load() != 0 {
				t.Fatal("deadline failure performed IO, retried setup or escaped actual cleanup")
			}
		})
	}
}

type deadlineSetupTimeout struct{}

func (deadlineSetupTimeout) Error() string   { return "synthetic deadline setup timeout" }
func (deadlineSetupTimeout) Timeout() bool   { return true }
func (deadlineSetupTimeout) Temporary() bool { return false }

func TestDescribeConnLiveDeadlineSetupRetainsStaticUnavailable(t *testing.T) {
	local := controlTestIdentity(t, -time.Hour, time.Hour)
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"closed", net.ErrClosed},
		{"timeout", deadlineSetupTimeout{}},
		{"protocol", ErrProtocol},
		{"unauthorized", ErrUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := net.Pipe()
			defer b.Close()
			raw := &deadlineCancellationConn{Conn: a, closed: make(chan struct{}), deadlineError: tc.err}
			got, err := DescribeConn(context.Background(), raw, local, local.Fingerprint())
			if got != (Description{}) || err != ErrUnavailable || raw.deadlineCalls.Load() != 1 || raw.closeCalls.Load() != 1 || raw.reads.Load() != 0 || raw.writes.Load() != 0 {
				t.Fatal("live deadline setup changed error classification, performed IO or escaped cleanup", err)
			}
		})
	}
}
