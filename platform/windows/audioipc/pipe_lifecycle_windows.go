package audioipc

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"
)

var errSnapshotListenerStart = errors.New("invalid snapshot listener startup")
var errSnapshotListenerShutdown = errors.New("snapshot listener shutdown requires a context")
var errSnapshotListenerClose = errors.New("snapshot listener cleanup completed with an error")

// snapshotListener owns both ingress and admitted callback/encoding work. A
// connection deadline cannot interrupt a callback or MarshalJSON, so those
// remain owned until they return even when a Shutdown caller runs out of time.
type snapshotListener struct {
	listener   net.Listener
	ctx        context.Context
	cancel     context.CancelFunc
	mu         sync.Mutex
	stopping   bool
	parentStop func() bool
	active     map[*snapshotConnection]struct{}
	slots      chan struct{}
	workers    sync.WaitGroup
	acceptDone chan struct{}
	drained    chan struct{}
	stopOnce   sync.Once
	closeErr   error // static aggregate, mutex-written and published before drained closes
}

type snapshotConnection struct {
	net.Conn
	closeOnce sync.Once
	closeErr  error
}

func (c *snapshotConnection) Close() error {
	c.closeOnce.Do(func() { c.closeErr = c.Conn.Close() })
	return c.closeErr
}

func snapshotListenerContextError(ctx context.Context) error {
	if ctx == nil {
		return errSnapshotListenerStart
	}
	return ctx.Err()
}

func startSnapshotListener(parent context.Context, listen func() (net.Listener, error), snapshot func() any) (*snapshotListener, error) {
	if err := snapshotListenerContextError(parent); err != nil {
		return nil, err
	}
	if listen == nil || snapshot == nil {
		return nil, errSnapshotListenerStart
	}
	listener, err := listen()
	if listener == nil {
		if err == nil {
			err = errSnapshotListenerStart
		}
		return nil, err
	}
	r := &snapshotListener{listener: listener, active: make(map[*snapshotConnection]struct{}), slots: make(chan struct{}, 4), acceptDone: make(chan struct{}), drained: make(chan struct{})}
	r.ctx, r.cancel = context.WithCancel(parent)
	// Register before starting acceptance. The mutex also covers cancellation
	// occurring before AfterFunc returns its unregister function.
	r.mu.Lock()
	r.parentStop = context.AfterFunc(r.ctx, r.beginStop)
	r.mu.Unlock()
	if err != nil || r.ctx.Err() != nil {
		r.beginStop()
	}
	go r.serve(snapshot)
	if cause := parent.Err(); cause != nil {
		r.beginStop()
		return r, cause // cancellation during bind retains the cleanup owner
	}
	return r, err
}

func (r *snapshotListener) serve(snapshot func() any) {
	defer close(r.acceptDone)
	for {
		if r.ctx.Err() != nil {
			return
		}
		conn, err := r.listener.Accept()
		if err != nil {
			r.beginStop()
			return
		}
		c := &snapshotConnection{Conn: conn}
		r.mu.Lock()
		if r.stopping || r.ctx.Err() != nil {
			r.mu.Unlock()
			r.recordClose(c.Close())
			return
		}
		select {
		case r.slots <- struct{}{}:
			r.active[c] = struct{}{}
			r.workers.Add(1)
			r.mu.Unlock()
			go r.publish(c, snapshot)
		default:
			r.mu.Unlock()
			r.recordClose(c.Close())
		}
	}
}

func (r *snapshotListener) publish(c *snapshotConnection, snapshot func() any) {
	defer func() {
		r.recordClose(c.Close())
		r.mu.Lock()
		delete(r.active, c)
		r.mu.Unlock()
		<-r.slots
		r.workers.Done()
	}()
	_ = c.SetDeadline(time.Now().Add(ipcTimeout))
	if r.ctx.Err() != nil {
		return
	}
	value := snapshot()
	if r.ctx.Err() == nil {
		_ = json.NewEncoder(c).Encode(value)
	}
}

func (r *snapshotListener) beginStop() {
	r.stopOnce.Do(func() {
		r.mu.Lock()
		r.stopping = true
		connections := make([]*snapshotConnection, 0, len(r.active))
		for c := range r.active {
			connections = append(connections, c)
		}
		stopParent := r.parentStop
		r.parentStop = nil
		r.mu.Unlock()
		r.cancel()
		if stopParent != nil {
			stopParent()
		}
		go func() {
			r.recordClose(r.listener.Close())
			for _, c := range connections {
				r.recordClose(c.Close())
			}
			<-r.acceptDone // all worker Add calls precede Wait
			r.workers.Wait()
			close(r.drained)
		}()
	})
}

func (r *snapshotListener) recordClose(err error) {
	if err != nil {
		r.mu.Lock()
		r.closeErr = errSnapshotListenerClose
		r.mu.Unlock()
	}
}

func (r *snapshotListener) Accept() (net.Conn, error) { return r.listener.Accept() }
func (r *snapshotListener) Addr() net.Addr            { return r.listener.Addr() }

// Close joins the actual drain. A bounded caller should use Shutdown; a timed
// out wait never starts a replacement worker or abandons admitted work.
func (r *snapshotListener) Close() error { return r.Shutdown(context.Background()) }

func (r *snapshotListener) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errSnapshotListenerShutdown
	}
	r.beginStop()
	select {
	case <-r.drained:
		return r.closeErr
	default:
	}
	select {
	case <-r.drained:
		return r.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}
