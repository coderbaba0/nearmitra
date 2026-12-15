package transfer

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net"
	"time"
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

func (ts *TransferServer) acceptLoop(run *transferRun) {
	defer func() { r := run; r.stop(); close(r.acceptDone) }()

	for {
		raw, err := run.listener.Accept()
		var conn net.Conn
		if raw != nil {
			conn = &ownedTransferConn{Conn: raw, run: run}
		}
		if err != nil {
			if temporary, ok := err.(net.Error); !ok || !temporary.Temporary() || run.ctx.Err() != nil {
				run.stop()
			}
			if conn != nil {
				_ = conn.Close()
			}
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
		if conn == nil {
			return
		}
		ts.mu.Lock()
		if ts.run != run || !ts.running || run.ctx.Err() != nil || len(ts.connections) >= ts.ingressLimits().maxConnections {
			ts.mu.Unlock()
			_ = conn.Close()
			continue
		}
		ts.connections[conn] = run
		run.active++
		run.wg.Add(1)
		ts.mu.Unlock()
		go func() {
			defer func() {
				_ = conn.Close()
				ts.mu.Lock()
				if ts.connections[conn] == run {
					delete(ts.connections, conn)
					run.active--
				}
				ts.mu.Unlock()
				run.wg.Done()
			}()
			ts.handleConnectionObserved(run.ctx, conn, run.observe, run.ports)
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
