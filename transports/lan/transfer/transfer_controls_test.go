package transfer

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

func fileControlRef() FileTransferRef {
	return FileTransferRef{ID: "same-remote-id", PeerID: "fixture-peer", PeerIP: "192.0.2.17", Direction: "download"}
}

func TestFileTransferControlPendingCloseRetainsExactOwnerAndRejectsStaleTuple(t *testing.T) {
	ts := &TransferServer{}
	ctx, cancel := context.WithCancel(context.Background())
	entered, release := make(chan struct{}), make(chan struct{})
	var closes atomic.Int32
	c, err := ts.registerFileControl(fileControlRef(), cancel, func() error { closes.Add(1); close(entered); <-release; return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	defer unblock()
	worker := make(chan struct{})
	go func() { <-ctx.Done(); c.finish(nil); close(worker) }()
	bad := c.ref
	bad.PeerID = "different-peer"
	if err := ts.CancelTransfer(context.Background(), bad); !errors.Is(err, ErrTransferControlUnavailable) {
		t.Fatal("wrong peer reached owner", err)
	}
	select {
	case <-ctx.Done():
		t.Fatal("wrong tuple cancelled transfer")
	default:
	}
	bounded, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	err = ts.CancelTransfer(bounded, c.ref)
	stop()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("blocked native close falsely completed", err)
	}
	waitTransferLife(t, entered)
	if rows := ts.TransferControls(); len(rows) != 1 || !rows[0].CancelRequested || rows[0].Ref != c.ref.Ref {
		t.Fatal("pending owner lost", rows)
	}
	bounded, stop = context.WithTimeout(context.Background(), 20*time.Millisecond)
	err = ts.CancelTransfer(bounded, c.ref)
	stop()
	if !errors.Is(err, context.DeadlineExceeded) || closes.Load() != 1 {
		t.Fatal("repeat cancellation started another close", err, closes.Load())
	}
	nextCtx, nextCancel := context.WithCancel(context.Background())
	next, err := ts.registerFileControl(fileControlRef(), nextCancel, nil, nil)
	if err != nil || next.ref.Ref == c.ref.Ref {
		t.Fatal("successor ref was reused", err)
	}
	defer next.finish(nil)
	unblock()
	waitTransferLife(t, worker)
	if err := ts.CancelTransfer(context.Background(), c.ref); !errors.Is(err, ErrTransferControlUnavailable) {
		t.Fatal("retired ref stayed usable", err)
	}
	select {
	case <-nextCtx.Done():
		t.Fatal("old cancellation reached successor")
	default:
	}
	if len(ts.TransferControls()) != 1 {
		t.Fatal("successor owner disappeared")
	}
}

func TestFileTransferControlPreCancelledAndCleanupFailureAreHonest(t *testing.T) {
	for _, panicClose := range []bool{false, true} {
		t.Run(map[bool]string{false: "error", true: "panic"}[panicClose], func(t *testing.T) {
			ts := &TransferServer{}
			ctx, cancel := context.WithCancel(context.Background())
			var calls atomic.Int32
			c, err := ts.registerFileControl(fileControlRef(), cancel, func() error {
				calls.Add(1)
				if panicClose {
					panic("private native panic")
				}
				return errors.New("private native failure")
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			pre, stop := context.WithCancel(context.Background())
			stop()
			if !errors.Is(ts.CancelTransfer(pre, c.ref), context.Canceled) || calls.Load() != 0 {
				t.Fatal("pre-cancelled request touched close")
			}
			go func() { <-ctx.Done(); c.finish(nil) }()
			bounded, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			if !errors.Is(ts.CancelTransfer(bounded, c.ref), ErrTransferControlCleanup) {
				t.Fatal("cleanup failure was reported complete")
			}
			if calls.Load() != 1 || len(ts.TransferControls()) != 0 {
				t.Fatal("cleanup worker leaked registry owner")
			}
		})
	}
}

func TestFileTransferControlIncomingActualSocketCancellation(t *testing.T) {
	if os.Getenv("NEARMITRA_FILE_CONTROL_CHILD") != "receive" {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFileTransferControlIncomingActualSocketCancellation$", "-test.v")
		cmd.Env = append(os.Environ(), "NEARMITRA_FILE_CONTROL_CHILD=receive")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated actual socket fixture: %v\n%s", err, output)
		}
		return
	}
	ts := lifecycleTransfer(t)
	dir := t.TempDir()
	if err := config.Get().SetSaveDirectory(dir); err != nil {
		t.Fatal(err)
	}
	progress := make(chan models.TransferProgress, 16)
	var saved atomic.Int32
	ts.SetCallbacks(TransferCallbacks{OnTransferProgress: func(p models.TransferProgress) { progress <- p }, OnIncomingMessage: func(models.ChatMessage) error { saved.Add(1); return nil }})
	h := startTransferLife(t, ts)
	defer h.Shutdown(context.Background())
	start := func() (net.Conn, FileTransferRef) {
		conn, err := net.Dial("tcp", h.run.listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		header := models.WireHeader{Type: "file", MsgID: "duplicate-id", SenderID: "fixture-peer", Sender: "Fixture", Name: "not-committed.bin", Size: 4096}
		if err := json.NewEncoder(conn).Encode(header); err != nil {
			t.Fatal(err)
		}
		select {
		case p := <-progress:
			if !p.Active {
				t.Fatal("transfer never admitted", p)
			}
		case <-time.After(time.Second):
			t.Fatal("initial progress missing")
		}
		controls := ts.TransferControls()
		if len(controls) != 1 {
			t.Fatal("actual socket has no exact control", controls)
		}
		return conn, controls[0].FileTransferRef
	}
	first, ref := start()
	bounded, stop := context.WithTimeout(context.Background(), time.Second)
	err := ts.CancelTransfer(bounded, ref)
	stop()
	if err != nil {
		t.Fatal("actual socket did not drain", err)
	}
	first.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := first.Read(make([]byte, 1)); err == nil {
		t.Fatal("cancelled socket stayed open")
	}
	select {
	case p := <-progress:
		if p.Active || p.Complete || p.Error == "" {
			t.Fatal("cancelled receive reported success", p)
		}
	case <-time.After(time.Second):
		t.Fatal("terminal progress missing")
	}
	if saved.Load() != 0 {
		t.Fatal("cancelled receive entered saved history")
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal("partial file remained", files)
	}
	second, next := start()
	defer second.Close()
	if next.Ref == ref.Ref {
		t.Fatal("duplicate remote ID reused local capability")
	}
	if !errors.Is(ts.CancelTransfer(context.Background(), ref), ErrTransferControlUnavailable) {
		t.Fatal("old ref controlled new receive")
	}
	if len(ts.TransferControls()) != 1 {
		t.Fatal("old cancellation changed successor")
	}
	bounded, stop = context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if err := ts.CancelTransfer(bounded, next); err != nil {
		t.Fatal(err)
	}
	// Generating a local progress/control ID must not rewrite an older sender's
	// original ACK correlation field when its legacy header omitted MsgID.
	legacy, err := net.Dial("tcp", h.run.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()
	legacy.SetReadDeadline(time.Now().Add(time.Second))
	if err := json.NewEncoder(legacy).Encode(models.WireHeader{Type: "file", SenderID: "fixture-peer", Sender: "Fixture", Name: "legacy-empty-id.bin", Size: 0, RequireAck: true}); err != nil {
		t.Fatal(err)
	}
	var ack models.WireHeader
	if err := json.NewDecoder(legacy).Decode(&ack); err != nil || ack.Type != "delivery_ack" || ack.Status != "delivered" || ack.MsgID != "" {
		t.Fatal("legacy ACK field changed", ack, err)
	}
}

type fileControlSource struct {
	*os.File
	entered, release chan struct{}
	once             sync.Once
}

func (f *fileControlSource) Close() error {
	f.once.Do(func() { close(f.entered) })
	<-f.release
	return f.File.Close()
}

func TestFileTransferControlOutgoingCancelRetainsSourceCleanupAndUncertainty(t *testing.T) {
	ts, h := dataFixture(t)
	path := filepath.Join(t.TempDir(), "source.bin")
	if err := os.WriteFile(path, make([]byte, 8192), 0600); err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	ts.controlPorts.open = func(string) (outgoingSource, error) {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		return &fileControlSource{File: file, entered: entered, release: release}, nil
	}
	local, remote := net.Pipe()
	defer remote.Close()
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return local, nil }
	headerRead := make(chan struct{})
	go func() { bufio.NewReader(remote).ReadString('\n'); close(headerRead) }()
	result := make(chan error, 1)
	go func() {
		result <- ts.sendFile(context.Background(), "192.0.2.17", path, nil, models.ChatMessage{ID: "outgoing-id", PeerID: "fixture-peer"})
	}()
	waitTransferLife(t, headerRead)
	controls := ts.TransferControls()
	if len(controls) != 1 || controls[0].Direction != "upload" {
		t.Fatal("outgoing owner missing", controls)
	}
	bounded, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	err := ts.CancelTransfer(bounded, controls[0].FileTransferRef)
	stop()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("blocked source cleanup falsely retired", err)
	}
	waitTransferLife(t, entered)
	if len(ts.TransferControls()) != 1 {
		t.Fatal("pending source lost control reference")
	}
	ts.mu.RLock()
	active := ts.outgoingControls
	ts.mu.RUnlock()
	if active != 1 {
		t.Fatal("source cleanup released admission", active)
	}
	unblock()
	select {
	case err := <-result:
		if !IsSendCancellation(err) || !IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) {
			t.Fatal("explicit cancellation became retryable or confirmed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled send did not retire")
	}
	if len(ts.TransferControls()) != 0 {
		t.Fatal("completed outgoing control retained")
	}
}

type fileControlFailureSource struct {
	*outgoingReviewSource
	entered, release chan struct{}
	failure          error
}

func (f *fileControlFailureSource) Close() error {
	f.closes.Add(1)
	close(f.entered)
	<-f.release
	return f.failure
}

func TestFileTransferControlCancellationReportsFailedSourceAndArchiveCleanup(t *testing.T) {
	for _, kind := range []string{"source close", "archive removal"} {
		t.Run(kind, func(t *testing.T) {
			ts, h := dataFixture(t)
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			defer func() { unblock(); controlStop(t, h, errRuntimeCleanup) }()
			failure := errors.New("synthetic retained cleanup failure")
			meta := models.ChatMessage{ID: "cleanup-id", PeerID: "cleanup-peer"}
			conn := outgoingReviewConnection("")
			ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
			source := &fileControlFailureSource{outgoingReviewSource: &outgoingReviewSource{size: 0}, entered: entered, release: release, failure: failure}
			var stagedArchive string
			var cleanupCalls atomic.Int32
			if kind == "source close" {
				ts.controlPorts.open = func(string) (outgoingSource, error) { return source, nil }
			} else {
				ts.controlPorts.archive = func(_ context.Context, _, target string) error {
					stagedArchive = target
					return os.WriteFile(target, []byte("generated bounded archive fixture"), 0600)
				}
				ts.controlPorts.removeTemp = func(string) error {
					cleanupCalls.Add(1)
					close(entered)
					<-release
					return failure
				}
				defer func() {
					// Only this fixture's exact generated file and then empty parent.
					if stagedArchive != "" {
						if err := os.Remove(stagedArchive); err != nil {
							t.Error(err)
						}
						if err := os.Remove(filepath.Dir(stagedArchive)); err != nil {
							t.Error(err)
						}
					}
				}()
			}
			sendDone := make(chan error, 1)
			go func() {
				if kind == "source close" {
					sendDone <- ts.sendFile(context.Background(), "192.0.2.17", "source.bin", nil, meta)
				} else {
					sendDone <- ts.sendFolder(context.Background(), "192.0.2.17", "source-folder", nil, meta)
				}
			}()
			controlWait(t, entered)
			controls := ts.TransferControls()
			if len(controls) != 1 {
				t.Fatal("pending native cleanup lost its exact control")
			}
			cancelDone := make(chan error, 1)
			go func() { cancelDone <- ts.CancelTransfer(context.Background(), controls[0].FileTransferRef) }()
			// Wait until the exact owner has accepted cancellation, not a timed
			// guess before releasing the native cleanup gate.
			deadline := time.After(time.Second)
			for {
				rows := ts.TransferControls()
				if len(rows) == 1 && rows[0].CancelRequested {
					break
				}
				select {
				case <-deadline:
					t.Fatal("cancellation was not admitted")
				case <-time.After(time.Millisecond):
				}
			}
			select {
			case <-cancelDone:
				t.Fatal("cancellation retired before actual cleanup returned")
			default:
			}
			unblock()
			sendErr := controlWait(t, sendDone)
			cancelErr := controlWait(t, cancelDone)
			if !errors.Is(cancelErr, ErrTransferControlCleanup) {
				t.Error("known native cleanup failure was reported as a clean stop", cancelErr)
			}
			if !errors.Is(sendErr, failure) || !IsSendCancellation(sendErr) || !IsDeliveryUncertain(sendErr) || IsDeliveryConfirmed(sendErr) {
				t.Error("original source error/cancellation/delivery uncertainty changed", sendErr)
			}
			if kind == "source close" && source.closes.Load() != 1 || kind == "archive removal" && (cleanupCalls.Load() != 1 || !isArchiveCleanupFailure(sendErr)) {
				t.Error("cleanup was retried or its original marker was lost")
			}
			if len(ts.TransferControls()) != 0 {
				t.Error("completed owner did not retire")
			}
			if _, err := ts.beginOutgoingControl(context.Background()); !errors.Is(err, errRuntimeCleanup) {
				t.Error("failed cleanup reopened outgoing admission", err)
			}
		})
	}
}
