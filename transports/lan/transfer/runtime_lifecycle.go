package transfer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/transports/lan/network"
)

var ErrRuntimeBusy = errors.New("transfer runtime still owns a starting, active or draining run")
var errRuntimeCleanup = errors.New("transfer cleanup completed with a socket error")
var errRuntimeUnavailable = errors.New("transfer runtime unavailable")

type transferPorts struct {
	listen          func(context.Context) (net.Listener, error)
	observe         func() func(models.WireHeader, string)
	stream          func(context.Context, string, func(string) error) error
	loadingInterval time.Duration
}

type transferRun struct {
	server     *TransferServer
	listener   *ownedTransferListener
	ctx        context.Context
	cancel     context.CancelFunc
	ports      transferPorts
	observe    func(models.WireHeader, string)
	ready      chan struct{}
	acceptDone chan struct{}
	cancelDone chan struct{}
	done       chan struct{}
	stopOnce   sync.Once
	wg         sync.WaitGroup // Admission/Wait fence is server.mu + cancelled context.
	active     int            // server.mu
	stopping   bool           // server.mu
	closeErr   error          // server.mu
}

// Runtime is the exact inbound run admitted by StartOwnedContext, not the
// server's later current run. It also retains admitted outgoing controls;
// legacy file/folder/chat clients and physical media are separate lifetimes.
type Runtime struct{ run *transferRun }

func (h *Runtime) Shutdown(ctx context.Context) error {
	if h == nil || h.run == nil || ctx == nil {
		return errRuntimeUnavailable
	}
	r := h.run
	r.stop()
	result := func() error { r.server.mu.RLock(); defer r.server.mu.RUnlock(); return r.closeErr }
	select {
	case <-r.done:
		return result()
	default:
	}
	select {
	case <-r.done:
		return result()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (ts *TransferServer) Start() error {
	ts.mu.RLock()
	existing := ts.run
	live := existing != nil && ts.running && existing.ctx.Err() == nil
	ts.mu.RUnlock()
	if live {
		return nil
	}
	_, err := ts.StartOwnedContext(context.Background())
	return err
}
func (ts *TransferServer) StartContext(ctx context.Context) error {
	_, err := ts.StartOwnedContext(ctx)
	return err
}
func (ts *TransferServer) StartOwnedContext(ctx context.Context) (*Runtime, error) {
	ports := transferPorts{listen: func(ctx context.Context) (net.Listener, error) {
		return (&net.ListenConfig{}).Listen(ctx, "tcp", fmt.Sprintf("0.0.0.0:%d", models.TransferPort))
	}, observe: func() func(models.WireHeader, string) { return network.GetDiscovery().CapturePeerObserver() }}
	if ts.runtimePorts != nil {
		ports = *ts.runtimePorts
	}
	return ts.startOwned(ctx, ports)
}

// The precreated-listener compatibility seam leaves rejection ownership with
// its caller. Once its factory is invoked, this run owns any partial resource.
func (ts *TransferServer) startListener(listener net.Listener) error {
	if listener == nil {
		return errRuntimeUnavailable
	}
	_, err := ts.startOwned(context.Background(), transferPorts{listen: func(context.Context) (net.Listener, error) { return listener, nil }})
	return err
}

func (ts *TransferServer) startOwned(parent context.Context, ports transferPorts) (*Runtime, error) {
	ts.mu.Lock()
	ts.runtimeManaged = true // Explicit binding must never restore unowned fallback.
	ts.mu.Unlock()
	if parent == nil || ports.listen == nil {
		return nil, errRuntimeUnavailable
	}
	ts.mu.Lock()
	if parent.Err() != nil {
		ts.mu.Unlock()
		return nil, parent.Err()
	}
	if old := ts.run; old != nil {
		select {
		case <-old.done:
			if old.closeErr != nil {
				ts.mu.Unlock()
				return nil, old.closeErr
			}
		default:
			ts.mu.Unlock()
			return nil, ErrRuntimeBusy
		}
	}
	if ts.controlFault {
		ts.mu.Unlock()
		return nil, errRuntimeCleanup
	}
	if ts.outgoingControls != 0 {
		ts.mu.Unlock()
		return nil, ErrRuntimeBusy
	}
	r := &transferRun{server: ts, ports: ports, ready: make(chan struct{}), acceptDone: make(chan struct{}), cancelDone: make(chan struct{}), done: make(chan struct{})}
	r.ctx, r.cancel = context.WithCancel(parent)
	context.AfterFunc(r.ctx, func() { r.stop(); close(r.cancelDone) })
	if ts.connections == nil {
		ts.connections = make(map[net.Conn]*transferRun)
	}
	ts.run = r
	ts.mu.Unlock()
	handle := &Runtime{run: r}
	if ports.observe != nil && r.ctx.Err() == nil {
		r.observe = ports.observe()
	}
	var listener net.Listener
	var err error
	if r.ctx.Err() != nil {
		err = r.ctx.Err()
	} else {
		listener, err = ports.listen(r.ctx)
	}
	if listener != nil {
		r.listener = &ownedTransferListener{Listener: listener, run: r}
	}
	ts.mu.Lock()
	if err == nil && listener != nil && r.ctx.Err() == nil {
		ts.listener = r.listener
		ts.running = true
	}
	start := err == nil && listener != nil && r.ctx.Err() == nil
	ts.mu.Unlock()
	if start {
		go ts.acceptLoop(r)
	} else {
		close(r.acceptDone)
	}
	close(r.ready)
	if !start {
		if err == nil {
			err = r.ctx.Err()
		}
		if err == nil {
			err = errRuntimeUnavailable
		}
		r.stop()
	}
	return handle, err
}

func (ts *TransferServer) Shutdown(ctx context.Context) error {
	ts.mu.RLock()
	r := ts.run
	ts.mu.RUnlock()
	if r == nil {
		return nil
	}
	return (&Runtime{run: r}).Shutdown(ctx)
}
func (ts *TransferServer) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), ts.ingressLimits().stopWait)
	defer cancel()
	_ = ts.Shutdown(ctx)
}

func (r *transferRun) stop() {
	ts := r.server
	ts.mu.Lock()
	r.cancel()
	r.stopping = true
	r.stopOnce.Do(func() {
		go func() {
			<-r.ready
			ts.mu.RLock()
			closers := make([]interface{ Close() error }, 0, r.active+1)
			if r.listener != nil {
				closers = append(closers, r.listener)
			}
			for conn, owner := range ts.connections {
				if owner == r {
					closers = append(closers, conn)
				}
			}
			ts.mu.RUnlock()
			var closing sync.WaitGroup
			for _, c := range closers {
				closing.Add(1)
				go func(c interface{ Close() error }) { defer closing.Done(); _ = c.Close() }(c)
			}
			closing.Wait()
			<-r.acceptDone
			r.wg.Wait()
			<-r.cancelDone
			ts.mu.Lock()
			if ts.run == r {
				ts.running = false
				ts.listener = nil
			}
			close(r.done)
			ts.mu.Unlock()
		}()
	})
	ts.mu.Unlock()
}

func (r *transferRun) recordClose(err error) {
	if err != nil && !errors.Is(err, net.ErrClosed) {
		r.server.mu.Lock()
		r.closeErr = errRuntimeCleanup
		r.server.mu.Unlock()
		// A failed native Close does not prove descriptor release. Stop admission
		// rather than reusing its capacity for an unbounded series of failures.
		r.stop()
	}
}

type ownedTransferConn struct {
	net.Conn
	run  *transferRun
	once sync.Once
	err  error
}

func (c *ownedTransferConn) Close() error {
	c.once.Do(func() { c.err = c.Conn.Close(); c.run.recordClose(c.err) })
	return c.err
}

type ownedTransferListener struct {
	net.Listener
	run  *transferRun
	once sync.Once
	err  error
}

func (l *ownedTransferListener) Close() error {
	l.once.Do(func() { l.err = l.Listener.Close(); l.run.recordClose(l.err) })
	return l.err
}
