package transfer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

const outgoingControlLimit = 64

var errOutgoingControlBusy = errors.New("outgoing control capacity is occupied")

// Installed before use; production uses the existing configuration and TCP
// protocol. A test supplies identity and dial without touching settings/peers.
type outgoingControlPorts struct {
	identity   func() (string, string)
	dial       func(context.Context, string, string) (net.Conn, error)
	confirm    func(context.Context, string, []models.ChatMessage) error
	delivery   func(*models.WireHeader, string)
	open       func(string) (outgoingSource, error)
	archive    func(context.Context, string, string) error
	removeTemp func(string) error
}

type outgoingSource interface {
	io.Reader
	io.Closer
	Stat() (os.FileInfo, error)
}

type outgoingControl struct {
	server            *TransferServer
	run               *transferRun
	ctx               context.Context
	parent            context.Context
	cancel            context.CancelFunc
	ports             outgoingControlPorts
	bridgeStop        func() bool
	bridgeDone        chan struct{}
	once              sync.Once
	writeAttempted    bool // Accessed only by the synchronous sending stack.
	deliveryConfirmed bool
	fileControl       *fileTransferControl // Explicit file cancellation, distinct from release's own cancel.
	cleanupFault      bool                 // server.mu; fault of this exact owner, not another concurrent send.
}

func (ts *TransferServer) beginOutgoingControl(parent context.Context) (*outgoingControl, error) {
	if parent == nil {
		return nil, errRuntimeUnavailable
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	ts.mu.Lock()
	r := ts.run
	if ts.controlFault || r != nil && r.closeErr != nil {
		ts.mu.Unlock()
		return nil, errRuntimeCleanup
	}
	if ts.runtimeManaged && (r == nil || !ts.running || r.stopping || r.ctx.Err() != nil) {
		ts.mu.Unlock()
		return nil, errRuntimeUnavailable
	}
	if ts.outgoingControls >= outgoingControlLimit {
		ts.mu.Unlock()
		return nil, errOutgoingControlBusy
	}
	op := &outgoingControl{server: ts, run: r, parent: parent}
	if ts.controlPorts != nil {
		op.ports = *ts.controlPorts
	}
	ts.outgoingControls++
	if r != nil {
		r.wg.Add(1)
	}
	ts.mu.Unlock()
	ready := false
	defer func() {
		if !ready {
			p := recover()
			if p != nil {
				op.fault()
			}
			op.done()
			if p != nil {
				panic(p)
			}
		}
	}()
	if r != nil {
		rootDeadline, rootLimited := r.ctx.Deadline()
		callerDeadline, callerLimited := parent.Deadline()
		if rootLimited && (!callerLimited || rootDeadline.Before(callerDeadline)) {
			op.ctx, op.cancel = context.WithDeadline(parent, rootDeadline)
		} else {
			op.ctx, op.cancel = context.WithCancel(parent)
		}
		op.bridgeDone = make(chan struct{})
		op.bridgeStop = context.AfterFunc(r.ctx, func() { defer close(op.bridgeDone); op.cancel() })
	} else {
		op.ctx, op.cancel = context.WithCancel(parent)
	}
	if err := op.check(); err != nil {
		return nil, err
	}
	ready = true
	return op, nil
}

func (op *outgoingControl) check() error {
	if op.run != nil {
		if err := op.run.ctx.Err(); err != nil {
			return err
		}
	}
	if err := op.ctx.Err(); err != nil {
		return err
	}
	op.server.mu.RLock()
	defer op.server.mu.RUnlock()
	if op.server.controlFault {
		return errRuntimeCleanup
	}
	if op.run == nil && op.server.runtimeManaged {
		return errRuntimeUnavailable
	}
	return nil
}

func (op *outgoingControl) fault() {
	op.server.mu.Lock()
	op.cleanupFault = true
	op.server.controlFault = true
	op.server.mu.Unlock()
	if op.cancel != nil {
		op.cancel()
	}
	if op.run != nil {
		op.run.recordClose(errRuntimeCleanup)
	}
}

func (op *outgoingControl) done() {
	op.release(nil)
}

func (op *outgoingControl) release(beforeRelease func()) {
	op.once.Do(func() {
		defer func() {
			p := recover()
			if p != nil {
				op.fault()
			}
			op.server.mu.Lock()
			op.server.outgoingControls--
			op.server.mu.Unlock()
			if op.run != nil {
				op.run.wg.Done()
			}
			if p != nil {
				panic(p)
			}
		}()
		if op.cancel != nil {
			op.cancel()
		}
		if op.bridgeStop != nil && !op.bridgeStop() {
			<-op.bridgeDone
		}
		if beforeRelease != nil {
			beforeRelease()
		}
	})
}

func (op *outgoingControl) finish() {
	p := recover()
	if p != nil {
		op.fault()
	}
	op.done()
	if p != nil {
		panic(p)
	}
}

func (op *outgoingControl) identity() (string, string) {
	if op.ports.identity != nil {
		return op.ports.identity()
	}
	cfg := config.Get().GetConfig()
	return cfg.DeviceName, cfg.DeviceID
}

// The sending stack, not an untracked AfterFunc, owns actual native Close.
// A deadline bounds a caller; it cannot force an uncooperative Close to finish.
func (op *outgoingControl) closeConn(conn net.Conn) (fault bool) {
	defer func() {
		if recover() != nil {
			fault = true
			op.fault()
		}
	}()
	if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		op.fault()
		return true
	}
	return false
}

func (op *outgoingControl) writeJSON(ip string, value any, dialBudget time.Duration) (err error) {
	return op.withConn(ip, dialBudget, func(conn net.Conn) error {
		if payload, ok := value.(map[string]interface{}); ok {
			if host, _, splitErr := net.SplitHostPort(conn.LocalAddr().String()); splitErr == nil {
				payload["sender_ip"] = host
			}
		}
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		deadline := time.Now().Add(transferWriteTimeout)
		if caller, limited := op.ctx.Deadline(); limited && caller.Before(deadline) {
			deadline = caller
		}
		_ = conn.SetWriteDeadline(deadline)
		if err := op.check(); err != nil {
			return err
		}
		_, err = conn.Write(append(data, '\n'))
		if cancelled := op.check(); cancelled != nil {
			return cancelled
		}
		return err
	})
}

// Controls and bulk data share this socket owner and the same admitted run.
func (op *outgoingControl) withConn(ip string, dialBudget time.Duration, use func(net.Conn) error) (err error) {
	if err := op.check(); err != nil {
		return err
	}
	dial := (&net.Dialer{Timeout: dialBudget}).DialContext
	if op.ports.dial != nil {
		dial = op.ports.dial
	}
	conn, err := dial(op.ctx, "tcp", net.JoinHostPort(ip, strconv.Itoa(models.TransferPort)))
	if err != nil {
		if conn != nil {
			op.closeConn(conn)
		}
		if cancelled := op.check(); cancelled != nil {
			return cancelled
		}
		return err
	}
	if conn == nil {
		return errRuntimeUnavailable
	}
	closed := make(chan bool, 1)
	stop := context.AfterFunc(op.ctx, func() { closed <- op.closeConn(conn) })
	defer func() {
		p := recover()
		if p != nil {
			op.fault()
		}
		var fault bool
		if stop() {
			fault = op.closeConn(conn)
		} else {
			fault = <-closed
		}
		if fault {
			err = errRuntimeCleanup
		} else if cancelled := op.check(); cancelled != nil {
			err = cancelled
		}
		if p != nil {
			panic(p)
		}
	}()
	if err := op.check(); err != nil {
		return err
	}
	return use(conn)
}

func (ts *TransferServer) sendControlHeader(ctx context.Context, ip string, header models.WireHeader) error {
	op, err := ts.beginOutgoingControl(ctx)
	if err != nil {
		return err
	}
	defer op.finish()
	if err := op.check(); err != nil {
		return err
	}
	name, id := op.identity()
	if err := op.check(); err != nil {
		return err
	}
	header.Sender, header.SenderID = name, id
	header.InternetDeviceID, header.SupportsDeliveryAck = id, true
	return op.writeJSON(ip, header, 3*time.Second)
}

func (ts *TransferServer) sendSignal(ctx context.Context, ip string, payload map[string]interface{}) error {
	if ctx == nil {
		return errRuntimeUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	op, err := ts.beginOutgoingControl(ctx)
	if err != nil {
		return err
	}
	defer op.finish()
	return op.signal(ip, payload)
}

func (op *outgoingControl) signal(ip string, payload map[string]interface{}) error {
	if err := op.check(); err != nil {
		return err
	}
	name, id := op.identity()
	if err := op.check(); err != nil {
		return err
	}
	payload["sender"], payload["sender_id"], payload["name"], payload["id"] = name, id, name, id
	// The shared socket writer supplies sender_ip from the actual connection.
	return op.writeJSON(ip, payload, 4*time.Second)
}

// Keep asynchronous typing's immediate HTTP acknowledgment. Admission happens
// before launching the worker; after handoff the existing runtime owns it.
func QueueTypingStatus(ctx context.Context, ip string, typing bool) error {
	return GetServer().queueTypingStatus(ctx, ip, typing)
}

func (ts *TransferServer) queueTypingStatus(ctx context.Context, ip string, typing bool) error {
	if ctx == nil {
		return errRuntimeUnavailable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	op, err := ts.beginOutgoingControl(context.Background())
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		op.done()
		return err
	}
	go func() {
		defer func() {
			if recover() != nil {
				op.fault()
			}
			op.done()
		}()
		if op.check() != nil {
			return
		}
		name, id := op.identity()
		if op.check() != nil {
			return
		}
		value := "false"
		if typing {
			value = "true"
		}
		_ = op.writeJSON(ip, models.WireHeader{Type: "typing", Sender: name, SenderID: id, InternetDeviceID: id, SupportsDeliveryAck: true, IsTyping: typing, Message: value}, 3*time.Second)
	}()
	return nil
}
