package adapterhost

import (
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBoundedListenerRejectsBeforeAdmissionAndReusesClosedSlots(t *testing.T) {
	raw, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l, err := newBoundedListener(raw, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	var clients, accepted []net.Conn
	t.Cleanup(func() {
		for _, c := range accepted {
			_ = c.Close()
		}
		for _, c := range clients {
			_ = c.Close()
		}
	})
	dial := func() net.Conn {
		t.Helper()
		c, e := net.DialTimeout("tcp4", l.Addr().String(), time.Second)
		if e != nil {
			t.Fatal(e)
		}
		clients = append(clients, c)
		return c
	}
	for i := 0; i < 2; i++ {
		dial()
		c, e := l.Accept()
		if e != nil {
			t.Fatal(e)
		}
		accepted = append(accepted, c)
	}
	if len(l.slots) != 2 {
		t.Fatal("admitted connections did not retain capacity")
	}
	rejected := dial()
	returned := make(chan net.Conn, 1)
	acceptErr := make(chan error, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			acceptErr <- e
			return
		}
		returned <- c
	}()
	_ = rejected.SetReadDeadline(time.Now().Add(time.Second))
	if _, e := rejected.Read(make([]byte, 1)); e == nil {
		t.Fatal("overloaded TCP connection was not closed before HTTP/TLS admission")
	} else if n, ok := e.(net.Error); ok && n.Timeout() {
		t.Fatal("overloaded connection was queued instead of rejected")
	}
	if len(l.slots) != 2 {
		t.Fatal("rejected connection changed live capacity")
	}
	var closeGroup sync.WaitGroup
	for i := 0; i < 20; i++ {
		closeGroup.Add(1)
		go func() { defer closeGroup.Done(); _ = accepted[0].Close() }()
	}
	closeGroup.Wait()
	if len(l.slots) != 1 {
		t.Fatal("concurrent duplicate Close released another connection's slot")
	}
	dial()
	select {
	case c := <-returned:
		accepted = append(accepted, c)
	case e := <-acceptErr:
		t.Fatal(e)
	case <-time.After(time.Second):
		t.Fatal("closed capacity was not reusable")
	}
	if len(l.slots) != 2 {
		t.Fatal("replacement connection was not admitted exactly once")
	}
	if l.Close() != nil || l.Close() != nil {
		t.Fatal("listener Close was not idempotent")
	}
}

type delayedCloseConnection struct {
	net.Conn
	entered chan struct{}
	finish  chan struct{}
	calls   atomic.Int32
}

func (c *delayedCloseConnection) Close() error {
	c.calls.Add(1)
	close(c.entered)
	<-c.finish
	return c.Conn.Close()
}

func TestBoundedConnectionRetainsSlotUntilUnderlyingCloseReturns(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	underlying := &delayedCloseConnection{Conn: a, entered: make(chan struct{}), finish: make(chan struct{})}
	var released atomic.Int32
	c := &admittedConnection{Conn: underlying, release: func() { released.Add(1) }}
	var done sync.WaitGroup
	for i := 0; i < 8; i++ {
		done.Add(1)
		go func() { defer done.Done(); _ = c.Close() }()
	}
	select {
	case <-underlying.entered:
	case <-time.After(time.Second):
		t.Fatal("close did not start")
	}
	if released.Load() != 0 {
		t.Fatal("uncertain underlying cleanup released its slot")
	}
	close(underlying.finish)
	done.Wait()
	if released.Load() != 1 || underlying.calls.Load() != 1 {
		t.Fatal("close/release was not exactly once")
	}
}

func TestBoundedListenerRejectsInvalidCapacity(t *testing.T) {
	if _, err := newBoundedListener(nil, 1); err == nil {
		t.Fatal("nil listener accepted")
	}
	raw, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	for _, capacity := range []int{-1, 0, maxHostedConnections + 1} {
		if _, err := newBoundedListener(raw, capacity); err == nil {
			t.Fatal("invalid capacity accepted")
		}
	}
	if maxHostedConnections != 64 {
		t.Fatal("production cap changed without a reviewed quota decision")
	}
}
