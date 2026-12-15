package transfer

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

type outgoingReviewInfo struct{ size int64 }

func (i outgoingReviewInfo) Name() string     { return "source.bin" }
func (i outgoingReviewInfo) Size() int64      { return i.size }
func (outgoingReviewInfo) Mode() os.FileMode  { return 0600 }
func (outgoingReviewInfo) ModTime() time.Time { return time.Unix(100, 0) }
func (outgoingReviewInfo) IsDir() bool        { return false }
func (outgoingReviewInfo) Sys() any           { return nil }

type outgoingReviewSource struct {
	input         *bytes.Reader
	size          int64
	reads, closes atomic.Int32
	readFn        func([]byte) (int, error)
}

func (s *outgoingReviewSource) Read(p []byte) (int, error) {
	s.reads.Add(1)
	if s.readFn != nil {
		return s.readFn(p)
	}
	return s.input.Read(p)
}
func (s *outgoingReviewSource) Close() error               { s.closes.Add(1); return nil }
func (s *outgoingReviewSource) Stat() (os.FileInfo, error) { return outgoingReviewInfo{s.size}, nil }

type outgoingReviewConn struct {
	*controlTestConn
	readErr       error
	readDeadlines []time.Time
}

func (c *outgoingReviewConn) Read(p []byte) (int, error) {
	if c.readErr != nil {
		return 0, c.readErr
	}
	return c.receiveContextConn.Read(p)
}
func (c *outgoingReviewConn) SetReadDeadline(d time.Time) error {
	c.readDeadlines = append(c.readDeadlines, d)
	return nil
}

func outgoingReviewFixture(t *testing.T) (*TransferServer, *Runtime) {
	t.Helper()
	ts, h := controlFixture(t, context.Background())
	ts.controlPorts.confirm = func(context.Context, string, []models.ChatMessage) error { return nil }
	ts.controlPorts.delivery = func(header *models.WireHeader, _ string) { header.RequireAck = true }
	return ts, h
}
func outgoingReviewConnection(reply string) *outgoingReviewConn {
	return &outgoingReviewConn{controlTestConn: &controlTestConn{receiveContextConn: &receiveContextConn{input: bytes.NewReader([]byte(reply))}}}
}
func outgoingReviewMetadata() models.ChatMessage {
	return models.ChatMessage{ID: "metadata-id", PeerID: "selected-peer", ReplyToID: "reply-id", ReplyToSender: "reply-sender", ReplyToText: "reply-text", IsForwarded: true}
}
func outgoingReviewWire(t *testing.T, data []byte) (models.WireHeader, []byte) {
	t.Helper()
	line, payload, ok := bytes.Cut(data, []byte{'\n'})
	if !ok {
		t.Fatal("missing wire frame delimiter")
	}
	var h models.WireHeader
	if err := json.Unmarshal(line, &h); err != nil {
		t.Fatal(err)
	}
	return h, payload
}

func TestOutgoingDataReviewExactTextFileAndFolderContracts(t *testing.T) {
	for _, kind := range []string{"text", "file", "folder"} {
		t.Run(kind, func(t *testing.T) {
			ts, h := outgoingReviewFixture(t)
			defer controlStop(t, h, nil)
			meta := outgoingReviewMetadata()
			conn := outgoingReviewConnection(`{"type":"delivery_ack","status":"delivered","msg_id":"metadata-id"}`)
			var confirms int
			ts.controlPorts.confirm = func(ctx context.Context, ip string, rows []models.ChatMessage) error {
				confirms++
				if ctx.Err() != nil || ip != "192.0.2.17" || len(rows) != 1 || rows[0].PeerID != meta.PeerID {
					t.Error("selected recipient metadata lost")
				}
				return nil
			}
			ts.controlPorts.dial = func(_ context.Context, network, address string) (net.Conn, error) {
				if network != "tcp" || address != "192.0.2.17:43889" {
					t.Error("payload route changed")
				}
				return conn, nil
			}
			payload := bytes.Repeat([]byte("box-data"), 17000)
			source := &outgoingReviewSource{input: bytes.NewReader(payload), size: int64(len(payload))}
			var progress []models.TransferProgress
			var archivePath string
			progressName := "selected.bin"
			callback := func(p models.TransferProgress) {
				progress = append(progress, p)
				if p.Complete && (conn.closes.Load() != 1 || kind == "file" && source.closes.Load() != 1) {
					t.Error("success progress preceded native cleanup")
				}
			}
			var err error
			if kind == "text" {
				err = ts.sendText(context.Background(), "192.0.2.17", "argument-id", "selected text", meta)
			} else if kind == "file" {
				ts.controlPorts.open = func(string) (outgoingSource, error) { return source, nil }
				err = ts.sendFile(context.Background(), "192.0.2.17", filepath.Join("chosen", "selected.bin"), callback, meta)
			} else {
				root := t.TempDir()
				src := filepath.Join(root, "Lane")
				if err := os.Mkdir(src, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(src, "value.txt"), []byte("selected folder value"), 0600); err != nil {
					t.Fatal(err)
				}
				folderArchiveTemp(t)
				progressName = "Lane"
				ts.controlPorts.archive = func(ctx context.Context, src, dest string) error {
					archivePath = dest
					return zipFolderContext(ctx, src, dest)
				}
				err = ts.sendFolder(context.Background(), "192.0.2.17", src, callback, meta)
			}
			if err != nil {
				t.Fatal(err)
			}
			wire, body := outgoingReviewWire(t, conn.output.Bytes())
			if wire.Sender != "fixture-host" || wire.SenderID != "fixture-id" || wire.InternetDeviceID != "fixture-id" || !wire.SupportsDeliveryAck || !wire.RequireAck || wire.MsgID != meta.ID || wire.ReplyToID != meta.ReplyToID || wire.ReplyToSender != meta.ReplyToSender || wire.ReplyToText != meta.ReplyToText || !wire.IsForwarded || conn.closes.Load() != 1 {
				t.Fatal("wire identity/metadata/ACK contract changed", wire)
			}
			if kind == "text" {
				if wire.Type != "chat" || wire.TargetMsgID != "argument-id" || wire.Text != "selected text" || wire.Message != wire.Text || len(body) != 0 || confirms != 1 {
					t.Fatal("text framing or ID override changed", wire)
				}
			} else {
				if wire.Type != "file" || wire.Size != int64(len(body)) || len(progress) < 2 || !progress[len(progress)-1].Complete {
					t.Fatal("file framing or completion changed", wire, len(body), progress)
				}
				for _, p := range progress {
					if p.FileName != progressName || p.Direction != "upload" || p.BytesTotal != wire.Size || p.BytesSent > wire.Size {
						t.Fatal("progress metadata changed", p)
					}
				}
				if kind == "file" {
					if wire.Name != "selected.bin" || wire.Folder || !bytes.Equal(body, payload) || source.closes.Load() != 1 || confirms != 1 {
						t.Fatal("file payload changed", wire)
					}
				} else {
					if wire.Name != "Lane.zip" || !wire.Folder || confirms != 2 {
						t.Fatal("folder wire name or post-archive route check changed", wire, confirms)
					}
					z, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
					if err != nil || len(z.File) != 1 || z.File[0].Name != "value.txt" {
						t.Fatal("unfinished/invalid archive reached wire", err)
					}
					r, err := z.File[0].Open()
					if err != nil {
						t.Fatal(err)
					}
					content, readErr := io.ReadAll(r)
					closeErr := r.Close()
					if errors.Join(readErr, closeErr) != nil || string(content) != "selected folder value" {
						t.Fatal("folder payload changed", readErr, closeErr)
					}
					if archivePath == "" {
						t.Fatal("folder did not receive an owned archive path")
					}
					if _, err := os.Stat(filepath.Dir(archivePath)); !os.IsNotExist(err) {
						t.Fatal("finished folder retained its temporary namespace", err)
					}
				}
			}
		})
	}
}

func TestOutgoingDataReviewCancellationFromProgressSuppressesCompletion(t *testing.T) {
	ts, h := outgoingReviewFixture(t)
	defer controlStop(t, h, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	data := bytes.Repeat([]byte("x"), 130000)
	src := &outgoingReviewSource{input: bytes.NewReader(data), size: int64(len(data))}
	conn := outgoingReviewConnection("")
	ts.controlPorts.open = func(string) (outgoingSource, error) { return src, nil }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	ts.controlPorts.delivery = func(*models.WireHeader, string) {}
	var events []models.TransferProgress
	err := ts.sendFile(ctx, "192.0.2.17", "source.bin", func(p models.TransferProgress) { events = append(events, p); cancel() }, outgoingReviewMetadata())
	_, body := outgoingReviewWire(t, conn.output.Bytes())
	if !errors.Is(err, context.Canceled) || !IsSendCancellation(err) || !IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) || len(events) != 1 || events[0].Complete || len(body) != 64*1024 || src.reads.Load() != 1 || src.closes.Load() != 1 || conn.closes.Load() != 1 {
		t.Fatal("cancelled callback sent another chunk or emitted success", err, len(events), len(body), src.reads.Load())
	}
}

func TestOutgoingDataReviewUncooperativeReadRemainsOwned(t *testing.T) {
	ts, h := outgoingReviewFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	src := &outgoingReviewSource{size: 1, readFn: func(p []byte) (int, error) { close(entered); <-release; p[0] = 'x'; return 1, nil }}
	conn := outgoingReviewConnection("")
	ts.controlPorts.open = func(string) (outgoingSource, error) { return src, nil }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	result := make(chan error, 1)
	var complete atomic.Int32
	go func() {
		result <- ts.sendFile(context.Background(), "192.0.2.17", "source.bin", func(p models.TransferProgress) {
			if p.Complete {
				complete.Add(1)
			}
		})
	}()
	controlWait(t, entered)
	stopTransferPending(t, h)
	unblock()
	err := controlWait(t, result)
	controlStop(t, h, nil)
	_, body := outgoingReviewWire(t, conn.output.Bytes())
	if !IsSendCancellation(err) || !IsDeliveryUncertain(err) || len(body) != 0 || src.closes.Load() != 1 || conn.closes.Load() != 1 || complete.Load() != 0 {
		t.Fatal("native Read was detached or late bytes accepted", err, len(body))
	}
}

func TestOutgoingDataReviewBlockedProgressRemainsOwned(t *testing.T) {
	ts, h := outgoingReviewFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	src := &outgoingReviewSource{input: bytes.NewReader([]byte("x")), size: 1}
	conn := outgoingReviewConnection("")
	ts.controlPorts.open = func(string) (outgoingSource, error) { return src, nil }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	result := make(chan error, 1)
	var complete atomic.Int32
	go func() {
		result <- ts.sendFile(context.Background(), "192.0.2.17", "source.bin", func(p models.TransferProgress) {
			if p.Complete {
				complete.Add(1)
				return
			}
			close(entered)
			<-release
		})
	}()
	controlWait(t, entered)
	stopTransferPending(t, h)
	unblock()
	err := controlWait(t, result)
	controlStop(t, h, nil)
	if !IsSendCancellation(err) || !IsDeliveryUncertain(err) || complete.Load() != 0 || src.closes.Load() != 1 || conn.closes.Load() != 1 {
		t.Fatal("callback completion lost owner or fabricated success", err)
	}
}

func TestOutgoingDataReviewACKAndTimeoutClassification(t *testing.T) {
	for _, tc := range []struct {
		name, reply      string
		dialErr, readErr error
		uncertain        bool
	}{
		{"pre-write-timeout", "", context.DeadlineExceeded, nil, false},
		{"missing-ACK", "", nil, nil, true},
		{"wrong-ID", `{"type":"delivery_ack","status":"delivered","msg_id":"other"}`, nil, nil, true},
		{"malformed", "{", nil, nil, true},
		{"phase-read-timeout", "", nil, context.DeadlineExceeded, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts, h := outgoingReviewFixture(t)
			defer controlStop(t, h, nil)
			conn := outgoingReviewConnection(tc.reply)
			conn.readErr = tc.readErr
			ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) {
				if tc.dialErr != nil {
					return nil, tc.dialErr
				}
				return conn, nil
			}
			start := time.Now()
			err := ts.sendText(context.Background(), "192.0.2.17", "argument", "text", outgoingReviewMetadata())
			end := time.Now()
			if err == nil || IsSendCancellation(err) || IsDeliveryConfirmed(err) || IsDeliveryUncertain(err) != tc.uncertain {
				t.Fatal("ordinary phase error became caller cancellation or retryable uncertain send", err)
			}
			if (tc.dialErr != nil || tc.readErr != nil) && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("ordinary timeout cause lost", err)
			}
			if tc.dialErr == nil {
				if len(conn.readDeadlines) != 1 || conn.readDeadlines[0].Before(start.Add(60*time.Second)) || conn.readDeadlines[0].After(end.Add(60*time.Second)) {
					t.Fatal("legacy ACK deadline changed")
				}
				if conn.closes.Load() != 1 {
					t.Fatal("ACK failure did not close transport once")
				}
			}
			if tc.name == "wrong-ID" && err.Error() != deliveryAckMismatchReason {
				t.Fatal("ACK mismatch disclosed IDs or changed category", err)
			}
		})
	}
}

func TestOutgoingDataReviewConfirmedACKThenCancelledCloseKeepsEvidence(t *testing.T) {
	ts, h := outgoingReviewFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	conn := outgoingReviewConnection(`{"type":"delivery_ack","status":"delivered","msg_id":"metadata-id"}`)
	conn.closeFn = func() error { close(entered); <-release; return nil }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	result := make(chan error, 1)
	go func() {
		result <- ts.sendText(context.Background(), "192.0.2.17", "argument", "text", outgoingReviewMetadata())
	}()
	controlWait(t, entered)
	stopTransferPending(t, h)
	unblock()
	err := controlWait(t, result)
	controlStop(t, h, nil)
	if !errors.Is(err, context.Canceled) || !IsSendCancellation(err) || !IsDeliveryUncertain(err) || !IsDeliveryConfirmed(err) || conn.closes.Load() != 1 {
		t.Fatal("confirmed delivery was forgotten or native Close was detached", err)
	}
}

func TestOutgoingDataReviewOversizePrecedesIdentityAndDial(t *testing.T) {
	for _, archived := range []bool{false, true} {
		t.Run(map[bool]string{true: "archive", false: "file"}[archived], func(t *testing.T) {
			ts, h := outgoingReviewFixture(t)
			defer controlStop(t, h, nil)
			var identity, dials atomic.Int32
			src := &outgoingReviewSource{size: MaxTransferBytes + 1}
			ts.controlPorts.identity = func() (string, string) { identity.Add(1); return "", "" }
			ts.controlPorts.open = func(string) (outgoingSource, error) { return src, nil }
			ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { dials.Add(1); return nil, io.EOF }
			var err error
			if archived {
				err = ts.sendArchived(context.Background(), "invalid-no-dial", "folder", "temp.zip", nil)
			} else {
				err = ts.sendFile(context.Background(), "invalid-no-dial", "source.bin", nil)
			}
			if !errors.Is(err, ErrTransferLimit) || IsSendCancellation(err) || IsDeliveryUncertain(err) || src.reads.Load() != 0 || src.closes.Load() != 1 || identity.Load() != 0 || dials.Load() != 0 {
				t.Fatal("oversized preflight reached identity, payload or native dial", err)
			}
		})
	}
}

func TestOutgoingDataReviewPartialDialCleanupHasNoWriteClaim(t *testing.T) {
	ts, h := outgoingReviewFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	conn := outgoingReviewConnection("")
	conn.closeFn = func() error { close(entered); <-release; return nil }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, io.EOF }
	result := make(chan error, 1)
	go func() {
		result <- ts.sendText(context.Background(), "192.0.2.17", "argument", "text", outgoingReviewMetadata())
	}()
	controlWait(t, entered)
	stopTransferPending(t, h)
	unblock()
	err := controlWait(t, result)
	controlStop(t, h, nil)
	if !IsSendCancellation(err) || IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) || conn.output.Len() != 0 || conn.closes.Load() != 1 {
		t.Fatal("partial dial cleanup fabricated wire delivery or lost lifetime", err)
	}
}

func TestOutgoingDataReviewFailureAfterSuccessCannotReuseConfirmation(t *testing.T) {
	ts, h := outgoingReviewFixture(t)
	defer controlStop(t, h, nil)
	for i, reply := range []string{`{"type":"delivery_ack","status":"delivered","msg_id":"metadata-id"}`, ""} {
		conn := outgoingReviewConnection(reply)
		ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
		err := ts.sendText(context.Background(), "192.0.2.17", "argument", "text", outgoingReviewMetadata())
		if i == 0 && err != nil {
			t.Fatal("initial confirmed send failed", err)
		}
		if i == 1 && (err == nil || !IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) || !strings.HasPrefix(err.Error(), "receiver did not confirm delivery:")) {
			t.Fatal("later failure reused prior confirmation", err)
		}
		if conn.closes.Load() != 1 {
			t.Fatal("attempt did not own exactly one native Close")
		}
	}
}
