package nearbytransport

import (
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"time"
)

type streamAddr struct{ network, value string }

func (a streamAddr) Network() string { return a.network }
func (a streamAddr) String() string  { return a.value }

type transferResult struct {
	n   int
	err error
}

type streamConn struct {
	local, remote               net.Addr
	device                      streamDevice
	release                     func()
	mu                          sync.Mutex
	closed                      bool
	closedCh                    chan struct{}
	closeDone                   chan struct{}
	closeErr                    error
	ops                         int
	closing                     bool
	reading                     bool
	writing                     bool
	readDeadline, writeDeadline time.Time
	deadlineChanged             chan struct{}
}

var _ net.Conn = (*streamConn)(nil)

func newStreamConn(local, remote net.Addr, device streamDevice, release func()) *streamConn {
	return &streamConn{local: local, remote: remote, device: device, release: release,
		closedCh: make(chan struct{}), closeDone: make(chan struct{}), deadlineChanged: make(chan struct{})}
}

func (c *streamConn) LocalAddr() net.Addr  { return c.local }
func (c *streamConn) RemoteAddr() net.Addr { return c.remote }

func (c *streamConn) Read(p []byte) (int, error)  { return c.transfer(p, true) }
func (c *streamConn) Write(p []byte) (int, error) { return c.transfer(p, false) }

func (c *streamConn) transfer(p []byte, read bool) (int, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return 0, net.ErrClosed
	}
	deadline := c.writeDeadline
	busy := &c.writing
	if read {
		deadline, busy = c.readDeadline, &c.reading
	}
	if !deadline.IsZero() && !time.Now().Before(deadline) {
		c.mu.Unlock()
		return 0, os.ErrDeadlineExceeded
	}
	if len(p) == 0 {
		c.mu.Unlock()
		return 0, nil
	}
	if *busy {
		c.mu.Unlock()
		return 0, ErrBusy
	}
	*busy = true
	c.ops++
	c.mu.Unlock()
	requestedLength := len(p)
	size := requestedLength
	if size > maxTransferBytes {
		size = maxTransferBytes
	}
	// Native I/O must never retain the caller's slice after a timeout. Each
	// direction has one bounded private buffer until the driver completes.
	buffer := make([]byte, size)
	if !read {
		copy(buffer, p[:size])
	}
	cancel := make(chan struct{})
	defer close(cancel)
	result := make(chan transferResult, 1)
	go func() {
		var n int
		var err error
		if read {
			n, err = c.device.read(buffer, cancel)
		} else {
			n, err = c.device.write(buffer, cancel)
		}
		if n < 0 || n > len(buffer) {
			n, err = 0, io.ErrUnexpectedEOF
		}
		if !read && err == nil && n < requestedLength {
			err = io.ErrShortWrite
		}
		c.mu.Lock()
		*busy = false
		c.ops--
		c.startCloseLocked()
		c.mu.Unlock()
		result <- transferResult{n, err}
	}()
	for {
		c.mu.Lock()
		deadline = c.writeDeadline
		if read {
			deadline = c.readDeadline
		}
		changed := c.deadlineChanged
		closed := c.closed
		c.mu.Unlock()
		if closed {
			return 0, net.ErrClosed
		}
		var timer *time.Timer
		var timeout <-chan time.Time
		if !deadline.IsZero() {
			delay := time.Until(deadline)
			if delay <= 0 {
				return 0, os.ErrDeadlineExceeded
			}
			timer = time.NewTimer(delay)
			timeout = timer.C
		}
		select {
		case <-c.closedCh:
			if timer != nil {
				timer.Stop()
			}
			return 0, net.ErrClosed
		case <-timeout:
			return 0, os.ErrDeadlineExceeded
		case <-changed:
			if timer != nil {
				timer.Stop()
			}
			continue
		case done := <-result:
			if timer != nil {
				timer.Stop()
			}
			c.mu.Lock()
			closed = c.closed
			c.mu.Unlock()
			if closed {
				return 0, net.ErrClosed
			}
			if read {
				copy(p, buffer[:done.n])
			}
			return done.n, done.err
		}
	}
}

// startCloseLocked retains both the native handle and admission slot until all
// outstanding I/O has actually completed, then until native Close returns.
func (c *streamConn) startCloseLocked() {
	if !c.closed || c.ops != 0 || c.closing {
		return
	}
	c.closing = true
	go func() {
		err := c.device.close()
		if err != nil {
			// A failed native Close does not prove the resource was released.
			// Retain admission instead of allowing repeated leaked handles.
			err = errors.Join(ErrCleanupPending, err)
		} else {
			c.release()
		}
		c.mu.Lock()
		c.closeErr = err
		c.mu.Unlock()
		close(c.closeDone)
	}()
}

func (c *streamConn) Close() error {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		close(c.closedCh)
	}
	c.startCloseLocked()
	c.mu.Unlock()
	timer := time.NewTimer(closeTimeout)
	defer timer.Stop()
	select {
	case <-c.closeDone:
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.closeErr
	case <-timer.C:
		return ErrCleanupPending
	}
}

func (c *streamConn) SetDeadline(t time.Time) error      { return c.setDeadline(t, true, true) }
func (c *streamConn) SetReadDeadline(t time.Time) error  { return c.setDeadline(t, true, false) }
func (c *streamConn) SetWriteDeadline(t time.Time) error { return c.setDeadline(t, false, true) }

func (c *streamConn) setDeadline(t time.Time, read, write bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return net.ErrClosed
	}
	if read {
		c.readDeadline = t
	}
	if write {
		c.writeDeadline = t
	}
	close(c.deadlineChanged)
	c.deadlineChanged = make(chan struct{})
	return nil
}
