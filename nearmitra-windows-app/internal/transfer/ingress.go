package transfer

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"nearmitra-windows-app/internal/models"
)

const transferHeaderLimit = 1 << 20
const transferHeaderTimeout = 10 * time.Second
const transferFileIdleTimeout = 30 * time.Second
const transferWriteTimeout = 15 * time.Second
const transferConnectionLimit = 64
const transferStopWait = time.Second

// Private fixture seam; zero values select production bounds. These are socket
// admission limits, never identity authentication or a resource permission.
type transferLimits struct {
	headerBytes     int
	headerTimeout   time.Duration
	fileIdleTimeout time.Duration
	writeTimeout    time.Duration
	stopWait        time.Duration
	maxConnections  int
}

func (ts *TransferServer) ingressLimits() transferLimits {
	l := ts.limits
	if l.headerBytes <= 0 {
		l.headerBytes = transferHeaderLimit
	}
	if l.headerTimeout <= 0 {
		l.headerTimeout = transferHeaderTimeout
	}
	if l.fileIdleTimeout <= 0 {
		l.fileIdleTimeout = transferFileIdleTimeout
	}
	if l.writeTimeout <= 0 {
		l.writeTimeout = transferWriteTimeout
	}
	if l.stopWait <= 0 {
		l.stopWait = transferStopWait
	}
	if l.maxConnections <= 0 {
		l.maxConnections = transferConnectionLimit
	}
	return l
}

type transferRun struct {
	listener    net.Listener
	ctx         context.Context
	cancel      context.CancelFunc
	done        chan struct{}
	stopping    bool
	acceptEnded bool
	active      int
	settled     bool
}

// Start retains the existing LAN listener and wire protocol. Each run captures
// its own listener/context instead of reading mutable fields after a restart.
func (ts *TransferServer) Start() error {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.running {
		return nil
	}
	listener, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", models.TransferPort))
	if err != nil {
		return err
	}
	ts.startLocked(listener)
	return nil
}

func (ts *TransferServer) startListener(listener net.Listener) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if listener == nil || ts.running {
		return errors.New("transfer listener unavailable or already running")
	}
	ts.startLocked(listener)
	return nil
}

func (ts *TransferServer) startLocked(listener net.Listener) {
	ctx, cancel := context.WithCancel(context.Background())
	run := &transferRun{listener: listener, ctx: ctx, cancel: cancel, done: make(chan struct{})}
	if ts.connections == nil {
		ts.connections = make(map[net.Conn]*transferRun)
	}
	ts.listener, ts.run, ts.running = listener, run, true
	go ts.acceptLoop(run)
}

// Stop closes this generation's listener and sockets, cancels its context, and
// waits only a bounded time. An arbitrary callback cannot be killed by Go; its
// admission slot remains occupied until it actually returns, even after restart.
func (ts *TransferServer) Stop() {
	ts.mu.Lock()
	run := ts.run
	if run == nil || !ts.running {
		ts.mu.Unlock()
		return
	}
	ts.running, ts.run, ts.listener = false, nil, nil
	run.stopping = true
	run.cancel()
	connections := make([]net.Conn, 0, run.active)
	for conn, owner := range ts.connections {
		if owner == run {
			connections = append(connections, conn)
		}
	}
	ts.mu.Unlock()
	_ = run.listener.Close()
	for _, conn := range connections {
		_ = conn.Close()
	}
	timer := time.NewTimer(ts.ingressLimits().stopWait)
	defer timer.Stop()
	select {
	case <-run.done:
	case <-timer.C:
		// Still-owned callbacks remain tracked; this is not a "fully stopped"
		// assertion. Root runtime/provider lifecycle is a separate extraction.
	}
}

// Must hold ts.mu. No waiter goroutine is created for blocked callbacks.
func (ts *TransferServer) settleLocked(run *transferRun) {
	if run.stopping && run.acceptEnded && run.active == 0 && !run.settled {
		run.settled = true
		close(run.done)
	}
}

func (ts *TransferServer) acceptLoop(run *transferRun) {
	defer func() {
		ts.mu.Lock()
		run.acceptEnded = true
		var stranded []net.Conn
		if !run.stopping {
			run.stopping = true
			run.cancel()
			if ts.run == run {
				ts.running, ts.run, ts.listener = false, nil, nil
			}
			for conn, owner := range ts.connections {
				if owner == run {
					stranded = append(stranded, conn)
				}
			}
		}
		ts.settleLocked(run)
		ts.mu.Unlock()
		_ = run.listener.Close()
		for _, conn := range stranded {
			_ = conn.Close()
		}
	}()
	for {
		conn, err := run.listener.Accept()
		if err != nil {
			if run.ctx.Err() != nil {
				return
			}
			if temporary, ok := err.(net.Error); !ok || !temporary.Temporary() {
				return
			}
			timer := time.NewTimer(100 * time.Millisecond)
			select {
			case <-run.ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				continue
			}
		}
		ts.mu.Lock()
		if ts.run != run || !ts.running || run.ctx.Err() != nil || len(ts.connections) >= ts.ingressLimits().maxConnections {
			ts.mu.Unlock()
			_ = conn.Close()
			continue
		}
		ts.connections[conn] = run
		run.active++
		ts.mu.Unlock()
		go func() {
			defer func() {
				_ = conn.Close()
				ts.mu.Lock()
				if ts.connections[conn] == run {
					delete(ts.connections, conn)
					run.active--
				}
				ts.settleLocked(run)
				ts.mu.Unlock()
			}()
			ts.handleConnectionContext(run.ctx, conn)
		}()
	}
}

func readTransferHeader(reader *bufio.Reader) ([]byte, error) {
	return readTransferHeaderLimit(reader, transferHeaderLimit)
}

func readTransferHeaderLimit(reader *bufio.Reader, limit int) ([]byte, error) {
	var line []byte
	total := 0
	for {
		fragment, err := reader.ReadSlice('\n')
		total += len(fragment)
		if total > limit {
			return nil, errors.New("transfer header exceeds size limit")
		}
		line = append(line, fragment...)
		if err == bufio.ErrBufferFull {
			continue
		}
		// Only clean EOF may terminate a non-newline legacy header. A timeout
		// with a valid JSON prefix must never dispatch that partial request.
		if err != nil && err != io.EOF {
			return nil, errors.New("transfer header read failed or timed out")
		}
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) != 0 {
			return trimmed, nil
		}
		if err == io.EOF {
			return nil, errors.New("empty transfer header")
		}
		// Preserve bounded leading blank lines without the old unbounded ReadAll.
		line = line[:0]
	}
}

// Header parsing uses the fixed initial deadline. Only file payload mode
// refreshes an idle deadline per underlying read; total file size/duration is
// independent from the header cap and remains governed by existing file logic.
type transferReader struct {
	conn net.Conn
	idle time.Duration
}

func (r *transferReader) Read(p []byte) (int, error) {
	if r.idle > 0 {
		_ = r.conn.SetReadDeadline(time.Now().Add(r.idle))
	}
	return r.conn.Read(p)
}
