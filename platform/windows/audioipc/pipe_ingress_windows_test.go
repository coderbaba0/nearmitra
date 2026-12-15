package audioipc

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
)

type ingressTestListener struct {
	entered    chan struct{}
	release    <-chan struct{}
	conn       net.Conn
	err        error
	active     atomic.Bool
	closes     atomic.Int32
	earlyClose atomic.Bool
}

func (l *ingressTestListener) Accept() (net.Conn, error) {
	l.active.Store(true)
	close(l.entered)
	<-l.release
	l.active.Store(false)
	return l.conn, l.err
}

func (l *ingressTestListener) Close() error {
	l.closes.Add(1)
	l.earlyClose.Store(l.active.Load())
	return nil
}

func (l *ingressTestListener) Addr() net.Addr { return lifecycleAddress("ingress") }

func TestPipeIngressStopQuiescesAcceptAndRetainsWake(t *testing.T) {
	release, unblock := lifecycleRelease()
	defer unblock()
	accepted, wake := newLifecycleConnection(), newLifecycleConnection()
	raw := &ingressTestListener{entered: make(chan struct{}), release: release, conn: accepted}
	waking := make(chan struct{})
	var wakes atomic.Int32
	p := newPipeIngress(raw, func(context.Context) (net.Conn, error) {
		wakes.Add(1)
		close(waking)
		return wake, nil
	})
	first := make(chan error, 1)
	go func() {
		conn, err := p.Accept()
		if conn != nil {
			t.Error("shutdown wake escaped as a live connection")
		}
		first <- err
	}()
	lifecycleWait(t, raw.entered)
	var callers sync.WaitGroup
	for i := 0; i < 20; i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			if err := p.Close(); err != nil {
				t.Error(err)
			}
		}()
	}
	lifecycleWait(t, waking)
	lifecyclePending(t, p.closed)
	if raw.closes.Load() != 0 || wake.closes.Load() != 0 {
		t.Fatal("native Close or wake cleanup raced pending acceptance")
	}
	queued := make(chan error, 1)
	go func() { _, err := p.Accept(); queued <- err }()
	unblock()
	lifecycleWait(t, p.closed)
	callers.Wait()
	if !errors.Is(<-first, net.ErrClosed) || !errors.Is(<-queued, net.ErrClosed) || raw.earlyClose.Load() || raw.closes.Load() != 1 || wakes.Load() != 1 || accepted.closes.Load() != 1 || wake.closes.Load() != 1 {
		t.Fatal("shutdown did not fence acceptance and join exactly one native Close/wake")
	}
}

func TestPipeIngressFailedWakeStaysPendingUntilActualAcceptReturn(t *testing.T) {
	release, unblock := lifecycleRelease()
	defer unblock()
	raw := &ingressTestListener{entered: make(chan struct{}), release: release, err: net.ErrClosed}
	waking := make(chan struct{})
	var wakes atomic.Int32
	p := newPipeIngress(raw, func(context.Context) (net.Conn, error) {
		wakes.Add(1)
		close(waking)
		return nil, errors.New("PRIVATE_WAKE_FAILURE")
	})
	accepted := make(chan struct{})
	go func() { defer close(accepted); _, _ = p.Accept() }()
	lifecycleWait(t, raw.entered)
	closed := make(chan error, 1)
	go func() { closed <- p.Close() }()
	lifecycleWait(t, waking)
	lifecyclePending(t, p.closed)
	if raw.closes.Load() != 0 {
		t.Fatal("failed wake triggered unsafe Close or a retry")
	}
	// Allow an independent native completion; failure was not closure evidence.
	unblock()
	lifecycleWait(t, accepted)
	if err := <-closed; err != errSnapshotListenerClose || wakes.Load() != 1 || raw.closes.Load() != 1 || raw.earlyClose.Load() {
		t.Fatal("wake failure lost static fault or actual native drain", err)
	}
}

func TestPipeIngressCloseRetainsWakeCleanupAndFaults(t *testing.T) {
	for _, scenario := range []string{"blocked close", "owner verification", "accepted close"} {
		t.Run(scenario, func(t *testing.T) {
			release, unblock := lifecycleRelease()
			defer unblock()
			closeRelease, unblockClose := lifecycleRelease()
			defer unblockClose()
			accepted, wake := newLifecycleConnection(), newLifecycleConnection()
			private := errors.New("PRIVATE_NATIVE_CLEANUP")
			var wakeErr error
			if scenario == "owner verification" {
				wakeErr = private
			}
			if scenario == "accepted close" {
				accepted.closeErr = private
			}
			closingWake := make(chan struct{})
			wake.closeHook = func() { close(closingWake); <-closeRelease }
			raw := &ingressTestListener{entered: make(chan struct{}), release: release, conn: accepted}
			waking := make(chan struct{})
			p := newPipeIngress(raw, func(context.Context) (net.Conn, error) { close(waking); return wake, wakeErr })
			go func() { _, _ = p.Accept() }()
			lifecycleWait(t, raw.entered)
			closed := make(chan error, 1)
			go func() { closed <- p.Close() }()
			lifecycleWait(t, waking)
			unblock()
			lifecycleWait(t, closingWake)
			lifecyclePending(t, p.closed)
			if raw.closes.Load() != 0 {
				t.Fatal("native owner retired before wake Close returned")
			}
			unblockClose()
			want := error(nil)
			if scenario != "blocked close" {
				want = errSnapshotListenerClose
			}
			if err := <-closed; err != want || raw.closes.Load() != 1 || raw.earlyClose.Load() || wake.closes.Load() != 1 || accepted.closes.Load() != 1 {
				t.Fatal("shutdown lost owned cleanup/error", err)
			}
		})
	}
}

func TestPipeIngressIdleCloseDoesNotDialOrActivate(t *testing.T) {
	release, unblock := lifecycleRelease()
	defer unblock()
	raw := &ingressTestListener{entered: make(chan struct{}), release: release}
	var wakes atomic.Int32
	p := newPipeIngress(raw, func(context.Context) (net.Conn, error) { wakes.Add(1); return nil, nil })
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if conn, err := p.Accept(); conn != nil || !errors.Is(err, net.ErrClosed) || wakes.Load() != 0 || raw.closes.Load() != 1 {
		t.Fatal("stopped/idle ingress initiated native work")
	}
}

func TestPipeIngressCompletedAcceptCancelsUnneededWake(t *testing.T) {
	release, unblock := lifecycleRelease()
	defer unblock()
	raw := &ingressTestListener{entered: make(chan struct{}), release: release, err: net.ErrClosed}
	waking := make(chan struct{})
	wakeDone := make(chan struct{})
	p := newPipeIngress(raw, func(ctx context.Context) (net.Conn, error) {
		close(waking)
		defer close(wakeDone)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	go func() { _, _ = p.Accept() }()
	lifecycleWait(t, raw.entered)
	closed := make(chan error, 1)
	go func() { closed <- p.Close() }()
	lifecycleWait(t, waking)
	unblock()
	lifecycleWait(t, wakeDone)
	if err := <-closed; err != nil || raw.closes.Load() != 1 || raw.earlyClose.Load() {
		t.Fatal("independent acceptance did not cancel and join unnecessary wake", err)
	}
}
