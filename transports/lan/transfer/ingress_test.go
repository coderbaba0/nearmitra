package transfer

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

func TestTransferIngressReviewedLimits(t *testing.T) {
	if transferHeaderLimit != 1<<20 || transferHeaderTimeout != 10*time.Second || transferFileIdleTimeout != 30*time.Second || transferWriteTimeout != 15*time.Second || transferConnectionLimit != 64 || transferStopWait != time.Second {
		t.Fatal("reviewed framing, admission or shutdown bounds changed")
	}
}

func TestTransferIngressHeaderFramingPreservesBinaryPayload(t *testing.T) {
	header := `{"type":"file","name":"fixture.bin","size":12}`
	payload := []byte{'\n', 0, 255, '{', '"', 'x', '"', ':', '1', '}', '\r', '\n'}
	for _, prefix := range []string{"", "\n", " \r\n\n"} {
		for _, terminator := range []string{"\n", "\r\n"} {
			t.Run(fmt.Sprintf("prefix=%q/ending=%q", prefix, terminator), func(t *testing.T) {
				wire := append([]byte(prefix+header+terminator), payload...)
				reader := bufio.NewReaderSize(&transferFragmentReader{data: wire, chunk: 3}, 16)
				got, err := readTransferHeader(reader)
				if err != nil || string(got) != header {
					t.Fatal("fragmented/legacy line header changed", string(got), err)
				}
				remaining, err := io.ReadAll(reader)
				if err != nil || !bytes.Equal(remaining, payload) {
					t.Fatalf("header framing consumed or altered binary: got=%x err=%v", remaining, err)
				}
			})
		}
	}
	if got, err := readTransferHeader(bufio.NewReader(strings.NewReader(header))); err != nil || string(got) != header {
		t.Fatal("bounded complete legacy EOF header was rejected", string(got), err)
	}
	for _, blank := range []string{"", "\n", " \r\n\n"} {
		if _, err := readTransferHeader(bufio.NewReader(strings.NewReader(blank))); err == nil {
			t.Fatal("empty/blank-only EOF yielded a dispatchable header")
		}
	}
}

func TestTransferIngressHeaderBoundIncludesLeadingBlanksAndDelimiter(t *testing.T) {
	const limit = 128
	prefix, suffix := `{"type":"typing","message":"`, "\"}\n"
	exact := prefix + strings.Repeat("a", limit-len(prefix)-len(suffix)) + suffix
	if len(exact) != limit {
		t.Fatal("fixture size calculation changed")
	}
	if _, err := readTransferHeaderLimit(bufio.NewReaderSize(strings.NewReader(exact), 16), limit); err != nil {
		t.Fatal("header at the exact wire bound rejected", err)
	}
	for name, input := range map[string]string{
		"newline_oversize":   exact[:len(exact)-1] + " \n",
		"eof_oversize":       strings.Repeat("a", limit+1),
		"many_fragments":     strings.Repeat("a", limit*4) + "\n",
		"blank_prefix_total": "\n" + exact,
		"blank_flood":        strings.Repeat("\n", limit+1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := readTransferHeaderLimit(bufio.NewReaderSize(&transferFragmentReader{data: []byte(input), chunk: 7}, 16), limit); err == nil {
				t.Fatal("oversized cumulative wire header accepted")
			}
		})
	}
	// A syntactically complete object followed by a timeout is not a clean EOF
	// frame and must not become an authorized request merely by timing out.
	if _, err := readTransferHeader(bufio.NewReader(&transferTerminalErrorReader{data: []byte(`{"type":"typing"}`)})); err == nil {
		t.Fatal("partial/complete JSON on a non-EOF read failure accepted")
	}
}

func TestTransferIngressMalformedAndTimedOutHeadersHaveNoCallbacks(t *testing.T) {
	for name, packet := range map[string]string{
		"malformed":             "{bad-json}\n",
		"array":                 "[]\n",
		"two_objects":           "{\"type\":\"stream_ice\"}{\"type\":\"stream_ice\"}\n",
		"oversize":              strings.Repeat("x", 513) + "\n",
		"timeout_complete_json": `{"type":"stream_ice","sender_id":"fixture"}`,
		"timeout_partial_json":  `{"type":"stream_ice"`,
		"silent":                "",
	} {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Uint32
			ts := &TransferServer{limits: transferLimits{headerBytes: 512, headerTimeout: 100 * time.Millisecond, stopWait: 100 * time.Millisecond}, callbacks: TransferCallbacks{OnStreamSignal: func(string, models.WireHeader) { calls.Add(1) }, OnIncomingMessage: func(models.ChatMessage) error { calls.Add(1); return nil }}}
			address := startTransferIngressFixture(t, ts)
			conn := dialTransferIngressFixture(t, address)
			if packet != "" {
				_, _ = io.WriteString(conn, packet)
			}
			var b [1]byte
			if _, err := conn.Read(b[:]); err == nil {
				t.Fatal("invalid header did not close its connection")
			}
			waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 0 }, "invalid header retained its admission slot")
			if calls.Load() != 0 {
				t.Fatal("malformed/timeout input invoked an operation callback")
			}
		})
	}
}

func TestTransferIngressCleanEOFLegacyControlAndFragmentedNewlineDispatch(t *testing.T) {
	for _, eof := range []bool{false, true} {
		t.Run(fmt.Sprintf("eof=%v", eof), func(t *testing.T) {
			received := make(chan models.WireHeader, 1)
			ts := &TransferServer{limits: transferLimits{headerTimeout: time.Second}, callbacks: TransferCallbacks{OnStreamSignal: func(_ string, h models.WireHeader) { received <- h }}}
			address := startTransferIngressFixture(t, ts)
			conn := dialTransferIngressFixture(t, address)
			packet := `{"type":"stream_ice","sender_id":"fixture","candidate":"unchanged"}`
			for _, part := range []string{packet[:12], packet[12:]} {
				if _, err := io.WriteString(conn, part); err != nil {
					t.Fatal(err)
				}
			}
			if eof {
				if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
					t.Fatal(err)
				}
			} else if _, err := io.WriteString(conn, "\r\n"); err != nil {
				t.Fatal(err)
			}
			select {
			case h := <-received:
				if h.Candidate != "unchanged" || h.SenderID != "fixture" {
					t.Fatal("existing signaling packet changed")
				}
			case <-time.After(time.Second):
				t.Fatal("valid existing control frame was not dispatched")
			}
		})
	}
}

func TestTransferIngressAdmissionStopAndRestart(t *testing.T) {
	ts := &TransferServer{limits: transferLimits{maxConnections: 4, headerTimeout: time.Second, stopWait: 200 * time.Millisecond}}
	address := startTransferIngressFixture(t, ts)
	clients := make([]net.Conn, 0, 4)
	for i := 0; i < 4; i++ {
		clients = append(clients, dialTransferIngressFixture(t, address))
		want := i + 1
		waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == want }, "accepted connection not tracked")
	}
	rejected := dialTransferIngressFixture(t, address)
	var b [1]byte
	if _, err := rejected.Read(b[:]); err == nil {
		t.Fatal("connection beyond admission capacity remained open")
	}
	if transferIngressConnections(ts) != 4 {
		t.Fatal("rejected connection changed occupied admission slots")
	}
	_ = clients[0].Close()
	waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 3 }, "closed client did not release slot")
	_ = dialTransferIngressFixture(t, address)
	waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 4 }, "released slot was not reusable")
	started := time.Now()
	ts.Stop()
	if time.Since(started) > 700*time.Millisecond {
		t.Fatal("Stop waited for the initial header deadline instead of closing accepted sockets")
	}
	waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 0 }, "Stop retained socket handlers")
	for _, conn := range clients[1:] {
		if _, err := conn.Read(b[:]); err == nil {
			t.Fatal("Stop did not close an accepted connection")
		}
	}
	// A new adopted listener has its own accept lifecycle. Old accept cleanup
	// must not close this listener or consume its stop channel.
	var callbacks atomic.Uint32
	ts.SetCallbacks(TransferCallbacks{OnStreamSignal: func(string, models.WireHeader) { callbacks.Add(1) }})
	newAddress := startTransferIngressFixture(t, ts)
	newClient := dialTransferIngressFixture(t, newAddress)
	_, _ = io.WriteString(newClient, "{\"type\":\"stream_ice\",\"sender_id\":\"restart-fixture\"}\n")
	waitTransferIngress(t, func() bool { return callbacks.Load() == 1 }, "server could not dispatch after Stop/restart")
	ts.Stop()
	ts.Stop()
}

func TestTransferIngressBlockedCallbacksRetainSlotsAcrossStopRestart(t *testing.T) {
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	entered := make(chan struct{}, 4)
	ts := &TransferServer{limits: transferLimits{maxConnections: 4, headerTimeout: time.Second, stopWait: 75 * time.Millisecond}, callbacks: TransferCallbacks{OnIncomingMessage: func(models.ChatMessage) error { entered <- struct{}{}; <-release; return nil }}}
	address := startTransferIngressFixture(t, ts)
	for i := 0; i < 4; i++ {
		conn := dialTransferIngressFixture(t, address)
		_, _ = io.WriteString(conn, "{\"type\":\"chat\",\"sender_id\":\"fixture\",\"message\":\"temporary test data\"}\n")
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("blocking callback fixture did not start")
		}
	}
	started := time.Now()
	ts.Stop()
	if time.Since(started) > 500*time.Millisecond || transferIngressConnections(ts) != 4 {
		t.Fatal("Stop waited indefinitely or prematurely released uncooperative callback capacity")
	}
	// A closing owner cannot be replaced merely because its sockets closed.
	// Rejected precreated listeners remain the caller's responsibility.
	rejectedListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := ts.startListener(rejectedListener); !errors.Is(err, ErrRuntimeBusy) {
		_ = rejectedListener.Close()
		t.Fatal("restart replaced outstanding callback owner", err)
	}
	_ = rejectedListener.Close()
	if transferIngressConnections(ts) != 4 {
		t.Fatal("pending callbacks lost their slots")
	}
	releaseOnce.Do(func() { close(release) })
	waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 0 }, "released old callbacks did not drain")
	if err := ts.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	newAddress := startTransferIngressFixture(t, ts)
	var newCalls atomic.Uint32
	ts.SetCallbacks(TransferCallbacks{OnStreamSignal: func(string, models.WireHeader) { newCalls.Add(1) }})
	conn := dialTransferIngressFixture(t, newAddress)
	_, _ = io.WriteString(conn, "{\"type\":\"stream_ice\",\"sender_id\":\"new-fixture\"}\n")
	waitTransferIngress(t, func() bool { return newCalls.Load() == 1 }, "old callback cleanup damaged the current run")
	ts.Stop()
}

func TestTransferIngressUnexpectedListenerFailureClosesOwnedConnections(t *testing.T) {
	ts := &TransferServer{limits: transferLimits{headerTimeout: time.Second, stopWait: 100 * time.Millisecond}}
	address := startTransferIngressFixture(t, ts)
	client := dialTransferIngressFixture(t, address)
	waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 1 }, "fixture socket not accepted")
	ts.mu.RLock()
	listener := ts.listener
	ts.mu.RUnlock()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	var b [1]byte
	if _, err := client.Read(b[:]); err == nil {
		t.Fatal("failed accept loop left its accepted socket alive")
	}
	waitTransferIngress(t, func() bool {
		ts.mu.RLock()
		defer ts.mu.RUnlock()
		return !ts.running && len(ts.connections) == 0
	}, "failed accept loop retained running state or handler capacity")
	var calls atomic.Uint32
	ts.SetCallbacks(TransferCallbacks{OnStreamSignal: func(string, models.WireHeader) { calls.Add(1) }})
	newAddress := startTransferIngressFixture(t, ts)
	newClient := dialTransferIngressFixture(t, newAddress)
	_, _ = io.WriteString(newClient, "{\"type\":\"stream_ice\",\"sender_id\":\"failure-recovery\"}\n")
	waitTransferIngress(t, func() bool { return calls.Load() == 1 }, "failed listener prevented a clean independent restart")
}

func TestTransferIngressBlockedControlWriteTerminatesAtItsDeadline(t *testing.T) {
	var callbacks atomic.Uint32
	ts := &TransferServer{limits: transferLimits{headerTimeout: time.Second, writeTimeout: 75 * time.Millisecond}, callbacks: TransferCallbacks{OnIncomingMessage: func(models.ChatMessage) error { callbacks.Add(1); return nil }}}
	client, server := net.Pipe()
	defer client.Close()
	done := make(chan struct{})
	go func() { ts.handleConnection(server); close(done) }()
	_ = client.SetWriteDeadline(time.Now().Add(time.Second))
	if err := json.NewEncoder(client).Encode(models.WireHeader{Type: "chat", SenderID: "write-deadline-fixture", Message: "temporary test data", RequireAck: true, MsgID: "write-deadline"}); err != nil {
		t.Fatal(err)
	}
	// net.Pipe has no socket buffering: the delivery-ack write cannot complete
	// because this client intentionally does not consume it.
	select {
	case <-done:
		if callbacks.Load() != 1 {
			t.Fatal("valid chat was not stored before its blocked acknowledgement")
		}
	case <-time.After(600 * time.Millisecond):
		t.Fatal("unresponsive client retained a blocked control writer")
	}
}

func TestTransferIngressLargeBinaryFileCommitsBeforeDeliveryAck(t *testing.T) {
	dir := transferIngressSaveDirectory(t)
	stored := make(chan models.ChatMessage, 1)
	ts := &TransferServer{limits: transferLimits{headerBytes: 512, headerTimeout: time.Second, fileIdleTimeout: 2 * time.Second, writeTimeout: time.Second}, callbacks: TransferCallbacks{OnIncomingMessage: func(m models.ChatMessage) error { stored <- m; return nil }}}
	address := startTransferIngressFixture(t, ts)
	conn := dialTransferIngressFixture(t, address)
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	const size = 8 * 1024 * 1024
	header := models.WireHeader{Type: "file", Name: "large-fixture.bin", Size: size, SenderID: "file-fixture", MsgID: "large-fixture", RequireAck: true}
	line, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	expected := sha256.New()
	source := &transferPatternReader{}
	first := make([]byte, 64*1024)
	_, _ = io.ReadFull(source, first)
	_, _ = expected.Write(first)
	// Header and binary share the first write, including binary newline/NUL.
	if _, err := conn.Write(append(append(line, '\n'), first...)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.CopyN(io.MultiWriter(conn, expected), source, size-int64(len(first))); err != nil {
		t.Fatal(err)
	}
	var ack models.WireHeader
	if err := json.NewDecoder(conn).Decode(&ack); err != nil {
		t.Fatal("large file lacked delivery acknowledgement", err)
	}
	if ack.Status != "delivered" || ack.MsgID != header.MsgID {
		t.Fatal("large valid file failed or changed delivery identity", ack.Status, ack.MsgID)
	}
	var message models.ChatMessage
	select {
	case message = <-stored:
	default:
		t.Fatal("delivery acknowledgement preceded the message-storage callback")
	}
	file, err := os.Open(message.FilePath)
	if err != nil {
		t.Fatal("acknowledged file was not committed", err)
	}
	defer file.Close()
	actual := sha256.New()
	n, err := io.Copy(actual, file)
	if err != nil || n != size || !bytes.Equal(expected.Sum(nil), actual.Sum(nil)) || message.FileSize != size || message.PeerID != header.SenderID {
		t.Fatal("large binary payload or sender identity changed", n, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != header.Name {
		t.Fatal("committed transfer left staging artifacts")
	}
}

func TestTransferIngressFileIdleDeadlineSlidesAndFailureCleansPartialFile(t *testing.T) {
	for _, stall := range []bool{false, true} {
		t.Run(fmt.Sprintf("stall=%v", stall), func(t *testing.T) {
			dir := transferIngressSaveDirectory(t)
			var stored atomic.Uint32
			failed := make(chan models.TransferProgress, 1)
			ts := &TransferServer{limits: transferLimits{headerTimeout: 100 * time.Millisecond, fileIdleTimeout: 300 * time.Millisecond, writeTimeout: time.Second}, callbacks: TransferCallbacks{
				OnIncomingMessage: func(models.ChatMessage) error { stored.Add(1); return nil },
				OnTransferProgress: func(p models.TransferProgress) {
					if !p.Active && p.Error != "" {
						failed <- p
					}
				},
			}}
			address := startTransferIngressFixture(t, ts)
			conn := dialTransferIngressFixture(t, address)
			const size = 4 * 4096
			if err := json.NewEncoder(conn).Encode(models.WireHeader{Type: "file", Name: "timed-fixture.bin", Size: size, SenderID: "timed-fixture", MsgID: "timed-fixture", RequireAck: true}); err != nil {
				t.Fatal(err)
			}
			if _, err := conn.Write(make([]byte, 4096)); err != nil {
				t.Fatal(err)
			}
			if !stall {
				for i := 1; i < 4; i++ {
					time.Sleep(70 * time.Millisecond)
					if _, err := conn.Write(make([]byte, 4096)); err != nil {
						t.Fatal("continuous payload inherited the initial header deadline", err)
					}
				}
			}
			var ack models.WireHeader
			if err := json.NewDecoder(conn).Decode(&ack); err != nil {
				t.Fatal("file completion/failure acknowledgement missing", err)
			}
			if stall {
				if ack.Status != "failed" || stored.Load() != 0 {
					t.Fatal("stalled incomplete file was presented as delivered")
				}
				select {
				case p := <-failed:
					if p.ID != "timed-fixture" || p.Error == "" || p.Complete {
						t.Fatal("stalled transfer lost typed failure state")
					}
				case <-time.After(time.Second):
					t.Fatal("stalled transfer had no failure observation")
				}
			} else if ack.Status != "delivered" || stored.Load() != 1 {
				t.Fatal("valid progressing transfer was terminated by a global deadline")
			}
			waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 0 }, "finished file retained connection")
			entries, _ := os.ReadDir(dir)
			if stall && len(entries) != 0 || !stall && len(entries) != 1 {
				t.Fatal("file completion/failure left incorrect stored artifacts", len(entries))
			}
		})
	}
}

func startTransferIngressFixture(t *testing.T, ts *TransferServer) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := ts.startListener(listener); err != nil {
		_ = listener.Close()
		t.Fatal(err)
	}
	t.Cleanup(ts.Stop)
	return listener.Addr().String()
}

func dialTransferIngressFixture(t *testing.T, address string) net.Conn {
	t.Helper()
	conn, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func transferIngressConnections(ts *TransferServer) int {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return len(ts.connections)
}

func waitTransferIngress(t *testing.T, ready func() bool, reason string) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for !ready() {
		if time.Now().After(until) {
			t.Fatal(reason)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func transferIngressSaveDirectory(t *testing.T) string {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	manager := config.Get()
	previous := manager.GetConfig().SaveDirectory
	dir := t.TempDir()
	manager.SetSaveDirectory(dir)
	t.Cleanup(func() { manager.SetSaveDirectory(previous) })
	return dir
}

type transferFragmentReader struct {
	data  []byte
	chunk int
}

func (r *transferFragmentReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	length := min(len(p), len(r.data), r.chunk)
	copy(p, r.data[:length])
	r.data = r.data[length:]
	return length, nil
}

type transferTerminalErrorReader struct{ data []byte }

func (r *transferTerminalErrorReader) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, errors.New("fixture non-EOF read failure")
}

type transferPatternReader struct{ offset int64 }

func (r *transferPatternReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte((r.offset+int64(i))*31 + 7)
	}
	r.offset += int64(len(p))
	return len(p), nil
}
