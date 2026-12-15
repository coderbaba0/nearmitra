package nearbycontrol

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// A selected byte stream is only a route. It must prove the same peer key,
// strict v1 profile and one-use challenge as the existing TCP client.
func TestDescribeConnUsesExistingMutualTLSAndRejectsReplacement(t *testing.T) {
	for _, replacement := range []bool{false, true} {
		t.Run(map[bool]string{false: "approved", true: "replacement"}[replacement], func(t *testing.T) {
			s, serverID, clientID := controlTestServer(t, time.Minute)
			raw, err := net.DialTimeout("tcp4", s.Addr().String(), time.Second)
			if err != nil {
				t.Fatal(err)
			}
			pin := serverID.Fingerprint()
			if replacement {
				pin = controlTestIdentity(t, -time.Hour, time.Hour).Fingerprint()
			}
			got, err := DescribeConn(context.Background(), raw, clientID, pin)
			if replacement {
				if err == nil || got != (Description{}) {
					t.Fatal("selected route substituted for key proof", got, err)
				}
			} else if err != nil || got != description() {
				t.Fatal("stream did not use the current protocol", got, err)
			}
			if _, err := raw.Write([]byte("closed")); err == nil {
				t.Fatal("consumed stream remained open")
			}
			operations, _, _ := controlStats(s)
			if operations != map[bool]uint64{false: 1, true: 0}[replacement] {
				t.Fatal("unexpected metadata dispatch count", operations)
			}
		})
	}
}

type observedControlConn struct {
	net.Conn
	reads, writes, closes atomic.Int32
	deadlineErr           error
	closeErr              error
}

func (c *observedControlConn) Read(p []byte) (int, error) {
	c.reads.Add(1)
	return c.Conn.Read(p)
}
func (c *observedControlConn) Write(p []byte) (int, error) {
	c.writes.Add(1)
	return c.Conn.Write(p)
}
func (c *observedControlConn) Close() error {
	c.closes.Add(1)
	_ = c.Conn.Close()
	return c.closeErr
}
func (c *observedControlConn) SetDeadline(deadline time.Time) error {
	if c.deadlineErr != nil {
		return c.deadlineErr
	}
	return c.Conn.SetDeadline(deadline)
}

func TestDescribeConnFailsBeforeIOAndAlwaysClosesSelectedStream(t *testing.T) {
	local := controlTestIdentity(t, -time.Hour, time.Hour)
	for _, mode := range []string{"cancelled", "invalid pin", "invalid identity", "no deadlines"} {
		t.Run(mode, func(t *testing.T) {
			a, b := net.Pipe()
			defer b.Close()
			raw := &observedControlConn{Conn: a}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			pin, identity := local.Fingerprint(), local
			switch mode {
			case "cancelled":
				cancel()
			case "invalid pin":
				pin = "not-a-pin"
			case "invalid identity":
				identity = nil
			case "no deadlines":
				raw.deadlineErr = errors.New("unsupported deadline")
			}
			if got, err := DescribeConn(ctx, raw, identity, pin); err == nil || got != (Description{}) {
				t.Fatal("invalid/cancelled stream produced metadata", got, err)
			}
			if raw.reads.Load() != 0 || raw.writes.Load() != 0 || raw.closes.Load() == 0 {
				t.Fatal("rejected stream did IO or escaped cleanup")
			}
		})
	}
	if _, err := DescribeConn(context.Background(), nil, local, local.Fingerprint()); !errors.Is(err, ErrConfiguration) {
		t.Fatal("nil stream not rejected", err)
	}
}

func TestDescribeConnTimeoutCancelsOwnedStream(t *testing.T) {
	local := controlTestIdentity(t, -time.Hour, time.Hour)
	a, b := net.Pipe()
	defer b.Close()
	raw := &observedControlConn{Conn: a}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	start := time.Now()
	got, err := DescribeConn(ctx, raw, local, local.Fingerprint())
	if !errors.Is(err, context.DeadlineExceeded) || got != (Description{}) || time.Since(start) > time.Second || raw.closes.Load() == 0 {
		t.Fatal("blocked TLS stream did not observe bounded cancellation", got, err)
	}
}

func TestDescribeConnDoesNotHideIncompleteNativeCleanup(t *testing.T) {
	s, serverID, clientID := controlTestServer(t, time.Minute)
	a, err := net.DialTimeout("tcp4", s.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	raw := &observedControlConn{Conn: a, closeErr: errors.New("native cleanup pending")}
	if got, err := DescribeConn(context.Background(), raw, clientID, serverID.Fingerprint()); err == nil || got != (Description{}) {
		t.Fatal("incomplete cleanup was silently reported as successful", got, err)
	}
}
