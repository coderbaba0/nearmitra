package nearbytransport

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeSerial is the injected OS boundary. No test opens a communications port.
type fakeSerial struct {
	readFn                func([]byte, <-chan struct{}) (int, error)
	writeFn               func([]byte, <-chan struct{}) (int, error)
	closeFn               func() error
	reads, writes, closes atomic.Int32
}

func (f *fakeSerial) read(p []byte, cancel <-chan struct{}) (int, error) {
	f.reads.Add(1)
	if f.readFn != nil {
		return f.readFn(p, cancel)
	}
	return copy(p, "metadata"), nil
}
func (f *fakeSerial) write(p []byte, cancel <-chan struct{}) (int, error) {
	f.writes.Add(1)
	if f.writeFn != nil {
		return f.writeFn(p, cancel)
	}
	return len(p), nil
}
func (f *fakeSerial) close() error {
	f.closes.Add(1)
	if f.closeFn != nil {
		return f.closeFn()
	}
	return nil
}

var testEndpoint = SerialEndpoint{Port: "COM7", Baud: 115200}

func testDialer(device streamDevice) *serialDialer {
	return &serialDialer{open: func(SerialEndpoint) (streamDevice, error) { return device, nil }, slots: make(chan struct{}, 1)}
}

func requireSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for deterministic test signal")
	}
}

func mustDial(t *testing.T, d *serialDialer) *streamConn {
	t.Helper()
	conn, err := d.dial(context.Background(), testEndpoint)
	if err != nil {
		t.Fatal(err)
	}
	return conn.(*streamConn)
}

func TestValidateSerialEndpointBeforeAnyOpen(t *testing.T) {
	for _, port := range []string{"COM1", "COM7", "COM256"} {
		for _, baud := range []uint32{1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200, 128000, 256000} {
			if err := ValidateSerialEndpoint(SerialEndpoint{port, baud}); err != nil {
				t.Fatalf("%s %d: %v", port, baud, err)
			}
		}
	}
	var opens atomic.Int32
	d := &serialDialer{slots: make(chan struct{}, 1), open: func(SerialEndpoint) (streamDevice, error) {
		opens.Add(1)
		return &fakeSerial{}, nil
	}}
	for _, endpoint := range []SerialEndpoint{
		{"", 115200}, {"COM0", 115200}, {"COM257", 115200}, {"COM01", 115200},
		{"COM+1", 115200}, {"com7", 115200}, {"COM7 ", 115200}, {`\\.\COM7`, 115200},
		{`C:\private.txt`, 115200}, {"COM7\x00", 115200}, {"COM7", 0}, {"COM7", 12345},
	} {
		if _, err := d.dial(context.Background(), endpoint); !errors.Is(err, ErrInvalidEndpoint) {
			t.Fatalf("%+v: %v", endpoint, err)
		}
	}
	if opens.Load() != 0 {
		t.Fatal("invalid selection reached OS open")
	}
}

func TestDialAlreadyCancelledDoesNotOpen(t *testing.T) {
	var opens atomic.Int32
	d := &serialDialer{slots: make(chan struct{}, 1), open: func(SerialEndpoint) (streamDevice, error) { opens.Add(1); return &fakeSerial{}, nil }}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := d.dial(ctx, testEndpoint); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if opens.Load() != 0 {
		t.Fatal("cancelled dial opened resource")
	}
}

func TestDialTimeoutRetainsAdmissionAndClosesLateDevice(t *testing.T) {
	started, finishOpen, closed := make(chan struct{}), make(chan struct{}), make(chan struct{})
	fake := &fakeSerial{closeFn: func() error { close(closed); return nil }}
	d := &serialDialer{slots: make(chan struct{}, 1), open: func(SerialEndpoint) (streamDevice, error) {
		close(started)
		<-finishOpen
		return fake, nil
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
	defer cancel()
	result := make(chan error, 1)
	go func() { _, err := d.dial(ctx, testEndpoint); result <- err }()
	requireSignal(t, started)
	if err := <-result; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if _, err := d.dial(context.Background(), testEndpoint); !errors.Is(err, ErrBusy) {
		t.Fatalf("open no longer admitted but slot was released: %v", err)
	}
	if fake.closes.Load() != 0 {
		t.Fatal("closed a handle before native open completed")
	}
	close(finishOpen)
	requireSignal(t, closed)
	// Close signalling precedes admission release by a few instructions. A
	// single bounded wait below observes actual worker cleanup, not a new open.
	deadline := time.Now().Add(time.Second)
	for len(d.slots) != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(d.slots) != 0 || fake.closes.Load() != 1 {
		t.Fatal("late device cleanup did not release its slot exactly once")
	}
}

func TestDialFailureAndNilProviderReleaseAdmission(t *testing.T) {
	failure := errors.New("mock OS open failed")
	for _, providerErr := range []error{failure, nil} {
		d := &serialDialer{slots: make(chan struct{}, 1), open: func(SerialEndpoint) (streamDevice, error) { return nil, providerErr }}
		if _, err := d.dial(context.Background(), testEndpoint); err == nil {
			t.Fatal("provider failure accepted")
		}
		if len(d.slots) != 0 {
			t.Fatal("failed open leaked admission")
		}
	}
}

func TestSequentialReadWriteNeverReportsTransientBusy(t *testing.T) {
	fake := &fakeSerial{}
	conn := mustDial(t, testDialer(fake))
	defer conn.Close()
	for i := 0; i < 500; i++ {
		p := make([]byte, 16)
		n, err := conn.Read(p)
		if err != nil || string(p[:n]) != "metadata" {
			t.Fatalf("read %d: %q %v", i, p[:n], err)
		}
		if n, err := conn.Write([]byte("request")); n != 7 || err != nil {
			t.Fatalf("write %d: %d %v", i, n, err)
		}
	}
	if fake.reads.Load() != 500 || fake.writes.Load() != 500 {
		t.Fatal("unexpected native operation count")
	}
	if conn.LocalAddr().Network() != "serial" || conn.RemoteAddr().String() != "selected:COM7" {
		t.Fatal("route address lost")
	}
}

func TestReadWriteUseBoundedPrivateBuffers(t *testing.T) {
	callerRead := bytes.Repeat([]byte{'a'}, maxTransferBytes+100)
	callerWrite := bytes.Repeat([]byte{'b'}, maxTransferBytes+100)
	writeStarted, finishWrite := make(chan struct{}), make(chan struct{})
	fake := &fakeSerial{
		readFn: func(p []byte, _ <-chan struct{}) (int, error) {
			if len(p) != maxTransferBytes || &p[0] == &callerRead[0] {
				t.Error("read did not use bounded private buffer")
			}
			p[0] = 'x'
			return 1, nil
		},
		writeFn: func(p []byte, _ <-chan struct{}) (int, error) {
			if len(p) != maxTransferBytes || &p[0] == &callerWrite[0] {
				t.Error("write did not use bounded private buffer")
			}
			close(writeStarted)
			<-finishWrite
			if p[0] != 'b' {
				t.Error("caller mutated an in-flight native write")
			}
			return len(p), nil
		},
	}
	conn := mustDial(t, testDialer(fake))
	defer conn.Close()
	if n, err := conn.Read(callerRead); n != 1 || err != nil || callerRead[0] != 'x' {
		t.Fatalf("read %d %v", n, err)
	}
	result := make(chan transferResult, 1)
	go func() { n, err := conn.Write(callerWrite); result <- transferResult{n, err} }()
	requireSignal(t, writeStarted)
	callerWrite[0] = 'c'
	close(finishWrite)
	done := <-result
	if done.n != maxTransferBytes || !errors.Is(done.err, io.ErrShortWrite) {
		t.Fatalf("large write: %+v", done)
	}
}

func TestPastDeadlineDoesNotStartNativeIO(t *testing.T) {
	fake := &fakeSerial{}
	conn := mustDial(t, testDialer(fake))
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("x")); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(err)
	}
	if fake.reads.Load() != 0 || fake.writes.Load() != 0 {
		t.Fatal("expired deadline reached OS")
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Read(make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatedDeadlineCancelsNativeReadWithoutTouchingCallerBuffer(t *testing.T) {
	started, cancelled, finishNative := make(chan struct{}), make(chan struct{}), make(chan struct{})
	fake := &fakeSerial{readFn: func(p []byte, cancel <-chan struct{}) (int, error) {
		close(started)
		<-cancel
		close(cancelled)
		<-finishNative
		p[0] = 'x'
		return 1, nil
	}}
	d := testDialer(fake)
	conn := mustDial(t, d)
	p := []byte{'a'}
	result := make(chan error, 1)
	go func() { _, err := conn.Read(p); result <- err }()
	requireSignal(t, started)
	if err := conn.SetReadDeadline(time.Now().Add(25 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(err)
	}
	requireSignal(t, cancelled)
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Read(make([]byte, 1)); !errors.Is(err, ErrBusy) {
		t.Fatalf("old native read was reused: %v", err)
	}
	if err := conn.Close(); !errors.Is(err, ErrCleanupPending) {
		t.Fatalf("unacknowledged cancellation claimed stopped: %v", err)
	}
	if fake.closes.Load() != 0 || len(d.slots) != 1 {
		t.Fatal("pending native I/O lost its handle/admission")
	}
	close(finishNative)
	requireSignal(t, conn.closeDone)
	if p[0] != 'a' {
		t.Fatal("late native completion wrote caller memory")
	}
	if fake.closes.Load() != 1 || len(d.slots) != 0 {
		t.Fatal("native completion did not clean up exactly once")
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentDirectionsCloseAndBusyGuard(t *testing.T) {
	readStarted, writeStarted := make(chan struct{}), make(chan struct{})
	fake := &fakeSerial{
		readFn: func(_ []byte, cancel <-chan struct{}) (int, error) {
			close(readStarted)
			<-cancel
			return 0, net.ErrClosed
		},
		writeFn: func(_ []byte, cancel <-chan struct{}) (int, error) {
			close(writeStarted)
			<-cancel
			return 0, net.ErrClosed
		},
	}
	conn := mustDial(t, testDialer(fake))
	results := make(chan error, 2)
	go func() { _, err := conn.Read(make([]byte, 1)); results <- err }()
	go func() { _, err := conn.Write([]byte("x")); results <- err }()
	requireSignal(t, readStarted)
	requireSignal(t, writeStarted)
	if _, err := conn.Read(make([]byte, 1)); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("x")); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := <-results; !errors.Is(err, net.ErrClosed) {
			t.Fatal(err)
		}
	}
	if err := conn.SetDeadline(time.Time{}); !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
	if _, err := conn.Read(make([]byte, 1)); !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if fake.closes.Load() != 1 {
		t.Fatal("duplicate native close")
	}
}

func TestFailureAfterSuccessfulReadDoesNotReuseBytes(t *testing.T) {
	failure := errors.New("mock device removed")
	var read int
	fake := &fakeSerial{readFn: func(p []byte, _ <-chan struct{}) (int, error) {
		read++
		if read == 1 {
			return copy(p, "first"), nil
		}
		return 0, failure
	}}
	conn := mustDial(t, testDialer(fake))
	defer conn.Close()
	p := make([]byte, 8)
	if n, err := conn.Read(p); n != 5 || err != nil {
		t.Fatalf("first: %d %v", n, err)
	}
	p = bytes.Repeat([]byte{'a'}, 8)
	if n, err := conn.Read(p); n != 0 || !errors.Is(err, failure) {
		t.Fatalf("failed: %d %v", n, err)
	}
	if !bytes.Equal(p, bytes.Repeat([]byte{'a'}, 8)) {
		t.Fatal("failure reused prior native bytes")
	}
}

func TestCloseRetainsAdmissionWhileNativeCloseIsBlocked(t *testing.T) {
	closeStarted, finishClose := make(chan struct{}), make(chan struct{})
	fake := &fakeSerial{closeFn: func() error { close(closeStarted); <-finishClose; return nil }}
	d := testDialer(fake)
	conn := mustDial(t, d)
	result := make(chan error, 1)
	go func() { result <- conn.Close() }()
	requireSignal(t, closeStarted)
	if err := <-result; !errors.Is(err, ErrCleanupPending) {
		t.Fatal(err)
	}
	if _, err := d.dial(context.Background(), testEndpoint); !errors.Is(err, ErrBusy) {
		t.Fatal("slot released before native Close returned")
	}
	close(finishClose)
	requireSignal(t, conn.closeDone)
	if len(d.slots) != 0 {
		t.Fatal("native Close did not release slot")
	}
}

func TestSuccessfulDialContextOnlyGovernsOpening(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	conn, err := testDialer(&fakeSerial{}).dial(ctx, testEndpoint)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	defer conn.Close()
	if _, err := conn.Write([]byte("caller must set I/O deadlines")); err != nil {
		t.Fatal(err)
	}
}

func TestNativeCloseFailureDoesNotReleaseAdmission(t *testing.T) {
	failure := errors.New("mock native Close failed")
	fake := &fakeSerial{closeFn: func() error { return failure }}
	d := testDialer(fake)
	conn := mustDial(t, d)
	if err := conn.Close(); !errors.Is(err, failure) || !errors.Is(err, ErrCleanupPending) {
		t.Fatal(err)
	}
	if _, err := d.dial(context.Background(), testEndpoint); !errors.Is(err, ErrBusy) {
		t.Fatal("unconfirmed close released its slot")
	}
	if err := conn.Close(); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if fake.closes.Load() != 1 {
		t.Fatal("uncertain close was blindly retried")
	}
}

func TestConfigurationFailureClosesOpenedDevice(t *testing.T) {
	failure := errors.New("mock configuration failed")
	fake := &fakeSerial{}
	d := &serialDialer{slots: make(chan struct{}, 1), open: func(SerialEndpoint) (streamDevice, error) { return fake, failure }}
	if _, err := d.dial(context.Background(), testEndpoint); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if fake.closes.Load() != 1 || len(d.slots) != 0 {
		t.Fatal("configuration failure did not close its opened device")
	}
	fake.closeFn = func() error { return errors.New("mock Close failed") }
	if _, err := d.dial(context.Background(), testEndpoint); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if fake.closes.Load() != 2 || len(d.slots) != 1 {
		t.Fatal("configuration failure lost an unconfirmed native close")
	}
}

func TestConcurrentSetDeadlinesAndTransfer(t *testing.T) {
	conn := mustDial(t, testDialer(&fakeSerial{}))
	defer conn.Close()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			_ = conn.SetDeadline(time.Time{})
		}
	}()
	for i := 0; i < 200; i++ {
		if _, err := conn.Read(make([]byte, 8)); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
}
