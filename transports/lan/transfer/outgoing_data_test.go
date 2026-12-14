package transfer

import (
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

func dataFixture(t *testing.T) (*TransferServer, *Runtime) {
	t.Helper()
	ts, h := controlFixture(t, context.Background())
	ts.controlPorts.delivery = func(*models.WireHeader, string) {}
	ts.controlPorts.confirm = func(context.Context, string, []models.ChatMessage) error { return nil }
	return ts, h
}

func TestOutgoingDataCancellationIsNotOrdinaryDialTimeout(t *testing.T) {
	for _, actual := range []bool{false, true} {
		t.Run(map[bool]string{true: "actual-caller-expiry", false: "ordinary-dial-timeout"}[actual], func(t *testing.T) {
			ts, h := dataFixture(t)
			defer controlStop(t, h, nil)
			ctx := context.Background()
			cancel := func() {}
			if actual {
				ctx, cancel = context.WithTimeout(ctx, 20*time.Millisecond)
			}
			defer cancel()
			ts.controlPorts.dial = func(ctx context.Context, _, _ string) (net.Conn, error) {
				if actual {
					<-ctx.Done()
				}
				return nil, context.DeadlineExceeded
			}
			err := ts.sendText(ctx, "192.0.2.17", "original", "fixture")
			if !errors.Is(err, context.DeadlineExceeded) || IsSendCancellation(err) != actual || IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) {
				t.Fatal("dial phase or caller cause misclassified", err)
			}
		})
	}
}

func TestOutgoingDataCancelledBeforeAdmissionHasNoSideEffects(t *testing.T) {
	ts, h := dataFixture(t)
	defer controlStop(t, h, nil)
	var calls atomic.Int32
	ts.controlPorts.identity = func() (string, string) { calls.Add(1); return "", "" }
	ts.controlPorts.confirm = func(context.Context, string, []models.ChatMessage) error { calls.Add(1); return nil }
	ts.controlPorts.open = func(string) (outgoingSource, error) { calls.Add(1); return nil, io.EOF }
	ts.controlPorts.archive = func(context.Context, string, string) error { calls.Add(1); return nil }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { calls.Add(1); return nil, io.EOF }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, call := range []func() error{
		func() error { return ts.sendText(ctx, "192.0.2.17", "id", "text") },
		func() error { return ts.sendFile(ctx, "192.0.2.17", "no-file", nil) },
		func() error { return ts.sendFolder(ctx, "192.0.2.17", "no-folder", nil) },
		func() error { return ts.archiveFolder(ctx, "no-folder", "no-destination") },
	} {
		if err := call(); !IsSendCancellation(err) || !errors.Is(err, context.Canceled) || IsDeliveryUncertain(err) {
			t.Fatal("pre-admission cancellation lost", err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("cancelled operation touched provider/config/transport")
	}
}

func TestOutgoingDataShortWriteIsUncertainWithoutRetry(t *testing.T) {
	ts, h := dataFixture(t)
	defer controlStop(t, h, nil)
	var writes, dials atomic.Int32
	conn := &controlTestConn{receiveContextConn: &receiveContextConn{}, writeFn: func([]byte) (int, error) { writes.Add(1); return 0, nil }}
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { dials.Add(1); return conn, nil }
	err := ts.sendText(context.Background(), "192.0.2.17", "id", "text")
	if !errors.Is(err, io.ErrShortWrite) || !IsDeliveryUncertain(err) || IsSendCancellation(err) || IsDeliveryConfirmed(err) || writes.Load() != 1 || dials.Load() != 1 || conn.closes.Load() != 1 {
		t.Fatal("short native write was treated as safe retry or confirmed delivery", err)
	}
}

func TestOutgoingDataMatchingACKSurvivesLaterCleanupCancellation(t *testing.T) {
	ts, h := dataFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	ack, _ := json.Marshal(models.WireHeader{Type: "delivery_ack", Status: "delivered", MsgID: "metadata-id"})
	conn := &controlTestConn{receiveContextConn: &receiveContextConn{input: bytes.NewReader(ack)}, closeFn: func() error { close(entered); <-release; return nil }}
	ts.controlPorts.delivery = func(header *models.WireHeader, _ string) { header.RequireAck = true }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	done := make(chan error, 1)
	go func() {
		done <- ts.sendText(context.Background(), "192.0.2.17", "original-id", "text", models.ChatMessage{ID: "metadata-id"})
	}()
	controlWait(t, entered)
	stopTransferPending(t, h)
	unblock()
	err := controlWait(t, done)
	controlStop(t, h, nil)
	if !IsDeliveryConfirmed(err) || !IsDeliveryUncertain(err) || !IsSendCancellation(err) || !errors.Is(err, context.Canceled) || conn.closes.Load() != 1 {
		t.Fatal("valid receiver ACK was erased or cleanup accepted after cancellation", err)
	}
}

type dataTestSource struct {
	info    os.FileInfo
	read    func([]byte) (int, error)
	closeFn func() error
	closes  atomic.Int32
}

func (s *dataTestSource) Stat() (os.FileInfo, error) { return s.info, nil }
func (s *dataTestSource) Read(b []byte) (int, error) { return s.read(b) }
func (s *dataTestSource) Close() error {
	s.closes.Add(1)
	if s.closeFn != nil {
		return s.closeFn()
	}
	return nil
}

func TestOutgoingDataBlockedSourceReadRemainsOwned(t *testing.T) {
	ts, h := dataFixture(t)
	p := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(p, []byte("a"), 0600); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(p)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	source := &dataTestSource{info: info, read: func(b []byte) (int, error) { close(entered); <-release; b[0] = 'a'; return 1, io.EOF }}
	conn := &controlTestConn{receiveContextConn: &receiveContextConn{}}
	ts.controlPorts.open = func(string) (outgoingSource, error) { return source, nil }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	var complete atomic.Int32
	done := make(chan error, 1)
	go func() {
		done <- ts.sendFile(context.Background(), "192.0.2.17", p, func(p models.TransferProgress) {
			if p.Complete {
				complete.Add(1)
			}
		})
	}()
	controlWait(t, entered)
	stopTransferPending(t, h)
	if next, err := ts.StartOwnedContext(context.Background()); next != nil || err != ErrRuntimeBusy {
		t.Fatal("pending native source lost run owner", err)
	}
	unblock()
	err := controlWait(t, done)
	controlStop(t, h, nil)
	if !IsSendCancellation(err) || !IsDeliveryUncertain(err) || complete.Load() != 0 || source.closes.Load() != 1 || conn.closes.Load() != 1 {
		t.Fatal("late source read emitted more data or completion", err)
	}
}

type dataErrContext struct {
	context.Context
	block   atomic.Bool
	once    sync.Once
	entered chan struct{}
	release <-chan struct{}
}

func (c *dataErrContext) Err() error {
	if c.block.Load() {
		c.once.Do(func() { close(c.entered) })
		<-c.release
	}
	return c.Context.Err()
}

func TestOutgoingDataResultClassificationRemainsOwned(t *testing.T) {
	ts, h := dataFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() { unblock(); controlStop(t, h, nil) }()
	caller := &dataErrContext{Context: context.Background(), entered: entered, release: release}
	conn := &controlTestConn{receiveContextConn: &receiveContextConn{}, closeFn: func() error { caller.block.Store(true); return nil }}
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	done := make(chan error, 1)
	go func() { done <- ts.sendText(caller, "192.0.2.17", "id", "text") }()
	controlWait(t, entered)
	stopTransferPending(t, h)
	unblock()
	err := controlWait(t, done)
	controlStop(t, h, nil)
	if !IsSendCancellation(err) || !IsDeliveryUncertain(err) || !errors.Is(err, context.Canceled) {
		t.Fatal("result classification outlived owner or ignored root stop", err)
	}
}

func TestOutgoingDataACKReadIsBounded(t *testing.T) {
	ts, h := dataFixture(t)
	defer controlStop(t, h, nil)
	conn := &controlTestConn{receiveContextConn: &receiveContextConn{input: bytes.NewReader([]byte(strings.Repeat(" ", transferHeaderLimit) + `{"type":"delivery_ack","status":"delivered","msg_id":"id"}`))}}
	ts.controlPorts.delivery = func(h *models.WireHeader, _ string) { h.RequireAck = true }
	ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	err := ts.sendText(context.Background(), "192.0.2.17", "id", "text")
	if err == nil || !IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) || IsSendCancellation(err) {
		t.Fatal("oversize ACK escaped frame bound or became known delivery", err)
	}
}

func TestOutgoingDataAdmissionBackpressureCannotTriggerRouteFallback(t *testing.T) {
	ts, h := dataFixture(t)
	var ops []*outgoingControl
	defer func() {
		for _, op := range ops {
			op.done()
		}
		controlStop(t, h, nil)
	}()
	for i := 0; i < outgoingControlLimit; i++ {
		op, err := ts.beginOutgoingControl(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		ops = append(ops, op)
	}
	err := ts.sendText(context.Background(), "192.0.2.17", "id", "text")
	if !IsSendCancellation(err) || !errors.Is(err, errOutgoingControlBusy) || IsDeliveryUncertain(err) || errors.Is(err, context.Canceled) {
		t.Fatal("local backpressure became network retry or fabricated cancellation cause", err)
	}
}

func TestOutgoingDataTempCleanupFailureSuppressesCompletion(t *testing.T) {
	for _, ack := range []bool{false, true} {
		t.Run(map[bool]string{true: "confirmed", false: "unconfirmed"}[ack], func(t *testing.T) {
			ts, h := dataFixture(t)
			defer controlStop(t, h, errRuntimeCleanup)
			src := t.TempDir()
			if err := os.WriteFile(filepath.Join(src, "value"), []byte("fixture"), 0600); err != nil {
				t.Fatal(err)
			}
			folderArchiveTemp(t)
			conn := &controlTestConn{receiveContextConn: &receiveContextConn{input: bytes.NewReader([]byte(`{"type":"delivery_ack","status":"delivered","msg_id":"id"}`))}}
			ts.controlPorts.delivery = func(h *models.WireHeader, _ string) { h.RequireAck = ack }
			ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
			cleanupErr := errors.New("synthetic owned-temp cleanup failure")
			var removes, completes atomic.Int32
			ts.controlPorts.removeTemp = func(dir string) error {
				removes.Add(1)
				if err := os.RemoveAll(dir); err != nil {
					return err
				}
				return cleanupErr
			}
			err := ts.sendFolder(context.Background(), "192.0.2.17", src, func(p models.TransferProgress) {
				if p.Complete {
					completes.Add(1)
				}
			}, models.ChatMessage{ID: "id"})
			if !errors.Is(err, cleanupErr) || !IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) != ack || IsSendCancellation(err) || removes.Load() != 1 || completes.Load() != 0 {
				t.Fatal("temp cleanup error became completion or erased delivery evidence", err)
			}
		})
	}
}

func TestOutgoingDataTempCleanupFaultBlocksReadmission(t *testing.T) {
	for _, ack := range []bool{false, true} {
		for _, callerCancel := range []bool{false, true} {
			name := map[bool]string{true: "confirmed", false: "unconfirmed"}[ack] + "/" + map[bool]string{true: "caller_cancelled", false: "live_caller"}[callerCancel]
			t.Run(name, func(t *testing.T) {
				ts, h := dataFixture(t)
				// Teardown handles the pre-fix RED state too; the required fault
				// and shutdown outcomes are asserted explicitly below.
				defer func() {
					ts.mu.RLock()
					faulted := ts.controlFault
					ts.mu.RUnlock()
					var want error
					if faulted {
						want = errRuntimeCleanup
					}
					controlStop(t, h, want)
				}()
				src := t.TempDir()
				if err := os.WriteFile(filepath.Join(src, "value"), []byte("synthetic owned archive"), 0600); err != nil {
					t.Fatal(err)
				}
				temp := folderArchiveTemp(t)
				var owned string
				validOwner := func(dir string) bool {
					absolute, err := filepath.Abs(dir)
					root, rootErr := filepath.Abs(temp)
					return err == nil && rootErr == nil && filepath.Dir(absolute) == root && strings.HasPrefix(filepath.Base(absolute), "nearmitra-folder-")
				}
				t.Cleanup(func() {
					// Test-only recovery after the sending stack and runtime have
					// retired. Never call the failed production cleanup a success.
					if owned != "" {
						if !validOwner(owned) {
							t.Error("owned fixture cleanup escaped its exact temporary parent")
							return
						}
						if err := os.RemoveAll(owned); err != nil {
							t.Error(err)
						}
					}
				})
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				conn := &controlTestConn{receiveContextConn: &receiveContextConn{input: bytes.NewReader([]byte(`{"type":"delivery_ack","status":"delivered","msg_id":"id"}`))}}
				var dials, removes, completes atomic.Int32
				ts.controlPorts.delivery = func(h *models.WireHeader, _ string) { h.RequireAck = ack }
				ts.controlPorts.dial = func(context.Context, string, string) (net.Conn, error) {
					dials.Add(1)
					return conn, nil
				}
				cleanupErr := errors.New("synthetic retained-temp cleanup failure")
				ts.controlPorts.removeTemp = func(dir string) error {
					removes.Add(1)
					if !validOwner(dir) {
						t.Error("archive cleanup owner escaped fixture parent")
						return cleanupErr
					}
					owned = dir
					if callerCancel {
						cancel()
					}
					// Deliberately retain the real, tiny archive. An error does
					// not establish deletion or permit capacity reuse.
					return cleanupErr
				}
				err := ts.sendFolder(ctx, "192.0.2.17", src, func(p models.TransferProgress) {
					if p.Complete {
						completes.Add(1)
					}
				}, models.ChatMessage{ID: "id"})
				if !errors.Is(err, cleanupErr) || !IsDeliveryUncertain(err) || IsDeliveryConfirmed(err) != ack || IsSendCancellation(err) != callerCancel || dials.Load() != 1 || removes.Load() != 1 || completes.Load() != 0 || conn.closes.Load() != 1 {
					t.Fatal("cleanup fault changed original cause, delivery/caller evidence or completion", err)
				}
				if !validOwner(owned) {
					t.Fatal("missing retained fixture owner")
				}
				entries, statErr := os.ReadDir(owned)
				if statErr != nil || len(entries) != 1 || entries[0].IsDir() {
					t.Fatal("failed cleanup did not retain the actual owned archive", statErr)
				}
				ts.mu.RLock()
				faulted, remaining := ts.controlFault, ts.outgoingControls
				ts.mu.RUnlock()
				if !faulted || remaining != 0 {
					t.Fatal("failed archive cleanup returned capacity without terminal admission fault")
				}
				if next, nextErr := ts.beginOutgoingControl(context.Background()); next != nil || !errors.Is(nextErr, errRuntimeCleanup) {
					if next != nil {
						next.done()
					}
					t.Fatal("retained archive cleanup failure allowed readmission", nextErr)
				}
				controlStop(t, h, errRuntimeCleanup)
				controlStop(t, h, errRuntimeCleanup)
				if next, nextErr := ts.StartOwnedContext(context.Background()); next != nil || !errors.Is(nextErr, errRuntimeCleanup) {
					t.Fatal("retained cleanup fault allowed restart", nextErr)
				}
				listener, ok := h.run.listener.Listener.(*reviewTransferListener)
				if !ok || listener.closeCalls.Load() != 1 || removes.Load() != 1 || conn.closes.Load() != 1 {
					t.Fatal("fault shutdown repeated an actual close or cleanup attempt")
				}
			})
		}
	}
}
