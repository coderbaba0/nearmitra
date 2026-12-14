package adapterhost

import (
	"errors"
	"net"
	"sync"
)

const maxHostedConnections = 64

// Admission precedes TLS and the net/http goroutine. A full host closes excess
// connections without a queue, handshake, provider call or new worker. A slot
// includes header reads, active requests, idle time and response writes.
type boundedListener struct {
	net.Listener
	slots     chan struct{}
	closeOnce sync.Once
	closeErr  error
}

func newBoundedListener(listener net.Listener, capacity int) (*boundedListener, error) {
	if listener == nil || capacity < 1 || capacity > maxHostedConnections {
		return nil, errors.New("invalid adapter connection capacity")
	}
	return &boundedListener{Listener: listener, slots: make(chan struct{}, capacity)}, nil
}

func (l *boundedListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		select {
		case l.slots <- struct{}{}:
			return &admittedConnection{Conn: conn, release: func() { <-l.slots }}, nil
		default:
			// Production accepts only TCP connections, whose Close unblocks I/O.
			// Do not move rejected sockets into a goroutine or retry queue.
			_ = conn.Close()
		}
	}
}

func (l *boundedListener) Close() error {
	l.closeOnce.Do(func() { l.closeErr = l.Listener.Close() })
	return l.closeErr
}

type admittedConnection struct {
	net.Conn
	once    sync.Once
	release func()
	err     error
}

func (c *admittedConnection) Close() error {
	c.once.Do(func() {
		c.err = c.Conn.Close()
		c.release() // Never release while the underlying close is still pending.
	})
	return c.err
}
