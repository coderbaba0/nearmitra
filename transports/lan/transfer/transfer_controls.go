package transfer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"sort"
	"sync"

	"nearmitra-windows-app/protocols/models"
)

// FileTransferRef is a local, ephemeral reference to an already admitted owner.
// It is never a wire message, durable grant, path or authority for a later send.
// The full tuple prevents a stale UI row from adopting a duplicate remote ID.
type FileTransferRef struct {
	Ref       string `json:"ref"`
	ID        string `json:"id"`
	PeerID    string `json:"peer_id"`
	PeerIP    string `json:"peer_ip"`
	Direction string `json:"direction"`
}

type FileTransferControl struct {
	FileTransferRef
	CancelRequested bool `json:"cancel_requested"`
}

var ErrTransferControlUnavailable = errors.New("this exact transfer is not controlled or has already finished")
var ErrTransferControlCleanup = errors.New("transfer cleanup could not be confirmed")

type fileTransferControl struct {
	server     *TransferServer
	ref        FileTransferRef
	cancel     context.CancelFunc
	close      func() error // Incoming only; outgoing already owns its cancellation bridge.
	run        *transferRun
	done       chan struct{}
	closed     chan struct{}
	once       sync.Once
	finishOnce sync.Once
	requested  bool  // server.mu
	closeErr   error // Written before closed; read only after closed.
	err        error // Written before done; read only after done.
}

func (ts *TransferServer) registerFileControl(ref FileTransferRef, cancel context.CancelFunc, closeSocket func() error, run *transferRun) (*fileTransferControl, error) {
	if ref.ID == "" || ref.PeerID == "" || ref.PeerIP == "" || cancel == nil || (ref.Direction != "upload" && ref.Direction != "download") {
		return nil, ErrTransferControlUnavailable
	}
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		return nil, ErrTransferControlUnavailable
	}
	ref.Ref = hex.EncodeToString(token[:])
	c := &fileTransferControl{server: ts, ref: ref, cancel: cancel, close: closeSocket, run: run, done: make(chan struct{}), closed: make(chan struct{})}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if run != nil && (ts.run != run || !ts.running || run.stopping || run.ctx.Err() != nil || run.closeErr != nil) || ts.controlFault {
		return nil, ErrTransferControlUnavailable
	}
	if ts.fileControls == nil {
		ts.fileControls = make(map[string]*fileTransferControl)
	}
	// The admitted incoming/outgoing owners already impose 64+64 bounds. This
	// secondary cap also contains private fixture/unmanaged callers.
	if len(ts.fileControls) >= transferConnectionLimit+outgoingControlLimit {
		return nil, ErrTransferControlUnavailable
	}
	if _, exists := ts.fileControls[ref.Ref]; exists {
		return nil, ErrTransferControlUnavailable
	}
	ts.fileControls[ref.Ref] = c
	return c, nil
}

func (ts *TransferServer) beginIncomingFileControl(parent context.Context, conn *ownedTransferConn, id, peerID, peerIP string) (context.Context, *fileTransferControl, error) {
	ctx, cancel := context.WithCancel(parent)
	c, err := ts.registerFileControl(FileTransferRef{ID: id, PeerID: peerID, PeerIP: peerIP, Direction: "download"}, cancel, conn.Close, conn.run)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	return ctx, c, nil
}

func (op *outgoingControl) beginFileControl(ip string, metadata []models.ChatMessage) (*fileTransferControl, error) {
	// Old unbound public facades have no stable message/peer tuple. They remain
	// functional, but must not expose a name/IP-only cancellation shortcut.
	if len(metadata) != 1 || metadata[0].ID == "" || metadata[0].PeerID == "" {
		return nil, nil
	}
	m := metadata[0]
	return op.server.registerFileControl(FileTransferRef{ID: m.ID, PeerID: m.PeerID, PeerIP: ip, Direction: "upload"}, op.cancel, nil, op.run)
}

func (op *outgoingControl) finishFileControl(result *error) {
	if op.fileControl == nil {
		return
	}
	var cleanup error
	// Source Close and archive-removal failures retain their original causes.
	// They still fault this exact native owner even when that cause does not
	// wrap the socket cleanup sentinel. Do not report a clean cancelled stop.
	op.server.mu.RLock()
	fault := op.cleanupFault
	op.server.mu.RUnlock()
	if fault || result != nil && (errors.Is(*result, errRuntimeCleanup) || isArchiveCleanupFailure(*result)) {
		cleanup = ErrTransferControlCleanup
	}
	op.fileControl.finish(cleanup)
}

// TransferControls observes current owners without activating a socket/provider.
// Consumers must keep these local refs out of Home, MCP and saved layouts.
func (ts *TransferServer) TransferControls() []FileTransferControl {
	if ts == nil {
		return nil
	}
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	result := make([]FileTransferControl, 0, len(ts.fileControls))
	for _, c := range ts.fileControls {
		result = append(result, FileTransferControl{FileTransferRef: c.ref, CancelRequested: c.requested})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Ref < result[j].Ref })
	return result
}

func (c *fileTransferControl) requestCancel() {
	c.once.Do(func() {
		c.cancel()
		if c.close == nil {
			close(c.closed)
			return
		}
		// The existing socket owner still owns Close and records its fault. The
		// admitted stack must join this exact native Close before retiring c.done.
		go func() {
			defer func() {
				if recover() != nil {
					c.closeErr = ErrTransferControlCleanup
					if c.run != nil {
						c.run.recordClose(errRuntimeCleanup)
					}
				}
				close(c.closed)
			}()
			if err := c.close(); err != nil && !errors.Is(err, net.ErrClosed) {
				c.closeErr = ErrTransferControlCleanup
			}
		}()
	})
}

func (c *fileTransferControl) finish(cleanupErr error) {
	if c == nil {
		return
	}
	c.finishOnce.Do(func() {
		// Natural completion has already joined native cleanup. Win the same
		// once without starting another Close. An admitted cancellation wins it
		// instead, and is joined below before releasing the reference.
		c.once.Do(func() { c.cancel(); close(c.closed) })
		<-c.closed
		if c.closeErr != nil || cleanupErr != nil && !errors.Is(cleanupErr, net.ErrClosed) {
			c.err = ErrTransferControlCleanup
		}
		c.server.mu.Lock()
		if c.server.fileControls[c.ref.Ref] == c {
			delete(c.server.fileControls, c.ref.Ref)
		}
		close(c.done)
		c.server.mu.Unlock()
	})
}

// CancelTransfer requests cancellation of the exact existing owner and waits
// only for the caller budget. Deadline means still pending, never completion or
// rollback of a file/history entry which may already have committed.
func (ts *TransferServer) CancelTransfer(ctx context.Context, ref FileTransferRef) error {
	if ts == nil || ctx == nil {
		return ErrTransferControlUnavailable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	ts.mu.Lock()
	c := ts.fileControls[ref.Ref]
	if c == nil || c.ref != ref {
		ts.mu.Unlock()
		return ErrTransferControlUnavailable
	}
	c.requested = true
	ts.mu.Unlock()
	c.requestCancel()
	select {
	case <-c.done:
		return c.err
	default:
	}
	select {
	case <-c.done:
		return c.err
	case <-ctx.Done():
		return ctx.Err()
	}
}
