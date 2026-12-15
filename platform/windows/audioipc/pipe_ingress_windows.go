package audioipc

import (
	"context"
	"errors"
	"net"
	"sync"

	winio "github.com/Microsoft/go-winio"
)

// go-winio v0.6.2 can consume its Close signal inside a pending ConnectNamedPipe
// and return ERROR_OPERATION_ABORTED instead of its terminal listener error.
// Its Close then waits forever. Keep the pinned implementation, but retire the
// single native Accept before calling its Close. The owned wake connection stays
// open until Accept returns; it is rejected before any snapshot callback.
type pipeIngress struct {
	raw       net.Listener
	wake      func(context.Context) (net.Conn, error)
	acceptMu  sync.Mutex
	mu        sync.Mutex
	stopping  bool
	accepting chan struct{}
	closeErr  error
	closeOnce sync.Once
	closed    chan struct{}
}

func listenSnapshotPipe(path, sid string) (net.Listener, error) {
	raw, err := winio.ListenPipe(path, &winio.PipeConfig{SecurityDescriptor: pipeSecurity(sid), InputBufferSize: maximumSnapshot, OutputBufferSize: maximumSnapshot})
	if raw == nil {
		return nil, err
	}
	return newPipeIngress(raw, func(ctx context.Context) (net.Conn, error) {
		conn, err := winio.DialPipeContext(ctx, path)
		if err != nil {
			return nil, err
		}
		// This exact listener retains the first-instance pipe handle. Still use
		// the existing same-user owner check, with no read/write or ticket.
		return conn, verifyOwner(conn, sid)
	}), err
}

func newPipeIngress(raw net.Listener, wake func(context.Context) (net.Conn, error)) *pipeIngress {
	return &pipeIngress{raw: raw, wake: wake, closed: make(chan struct{})}
}

func (p *pipeIngress) Accept() (net.Conn, error) {
	// The native implementation already accepts serially. Make that ownership
	// explicit so shutdown can fence queued callers before any native IO.
	p.acceptMu.Lock()
	defer p.acceptMu.Unlock()
	p.mu.Lock()
	if p.stopping {
		p.mu.Unlock()
		return nil, net.ErrClosed
	}
	done := make(chan struct{})
	p.accepting = done
	p.mu.Unlock()
	conn, err := p.raw.Accept()
	p.mu.Lock()
	stopped := p.stopping
	p.mu.Unlock()
	if stopped && conn != nil {
		p.recordClose(conn.Close())
		conn, err = nil, net.ErrClosed
	}
	p.mu.Lock()
	p.accepting = nil
	close(done)
	p.mu.Unlock()
	return conn, err
}

func (p *pipeIngress) Addr() net.Addr { return p.raw.Addr() }

func (p *pipeIngress) recordClose(err error) {
	if err != nil {
		p.mu.Lock()
		p.closeErr = errSnapshotListenerClose
		p.mu.Unlock()
	}
}

func (p *pipeIngress) Close() error {
	p.closeOnce.Do(func() {
		p.mu.Lock()
		p.stopping = true
		active := p.accepting
		p.mu.Unlock()
		go p.finishClose(active)
	})
	<-p.closed
	return p.closeErr
}

func (p *pipeIngress) finishClose(active <-chan struct{}) {
	if active != nil {
		ctx, cancel := context.WithTimeout(context.Background(), ipcTimeout)
		watchDone := make(chan struct{})
		go func() {
			defer close(watchDone)
			select {
			case <-active:
				cancel()
			case <-ctx.Done():
			}
		}()
		conn, err := p.wake(ctx)
		cancel()
		<-watchDone
		if err != nil {
			unneeded := false
			if conn == nil && errors.Is(err, context.Canceled) {
				select {
				case <-active:
					unneeded = true // completed Accept cancelled an unnecessary dial
				default:
				}
			}
			if !unneeded {
				p.recordClose(err)
			}
		} else if conn == nil {
			p.recordClose(errSnapshotListenerClose)
		}
		// A failed wake does not justify racing native Close with Connect again.
		// Keep actual unfinished acceptance owned; bounded Shutdown stays pending.
		<-active
		if conn != nil {
			p.recordClose(conn.Close())
		}
	}
	p.recordClose(p.raw.Close())
	close(p.closed)
}
