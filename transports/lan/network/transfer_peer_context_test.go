package network

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func transferPeerContextFixture(t *testing.T) *DiscoveryService {
	t.Helper()
	ds := discoveryLifecycleFixture(t)
	ds.peers["fixture-peer"] = &models.Peer{
		ID: "fixture-peer", InternetDeviceID: "fixture-alias", IP: "192.0.2.20",
		Port: 51234, IsOnline: true, DiscoverySession: 3, NearbyState: "discovered",
		LastSeen: time.Unix(123, 0),
	}
	return ds
}

type transferPeerContextAddr string

func (a transferPeerContextAddr) Network() string { return "tcp" }
func (a transferPeerContextAddr) String() string  { return string(a) }

type transferPeerContextConn struct {
	input    *strings.Reader
	output   bytes.Buffer
	closeFn  func() error
	closes   atomic.Int32
	deadline time.Time
}

func transferPeerHelloConn() *transferPeerContextConn {
	return &transferPeerContextConn{input: strings.NewReader(`{"type":"hello","sender_id":"fixture-peer","internet_device_id":"fixture-alias"}` + "\n")}
}
func (c *transferPeerContextConn) Read(p []byte) (int, error)  { return c.input.Read(p) }
func (c *transferPeerContextConn) Write(p []byte) (int, error) { return c.output.Write(p) }
func (c *transferPeerContextConn) Close() error {
	c.closes.Add(1)
	if c.closeFn != nil {
		return c.closeFn()
	}
	return nil
}
func (*transferPeerContextConn) LocalAddr() net.Addr {
	return transferPeerContextAddr("192.0.2.1:50001")
}
func (*transferPeerContextConn) RemoteAddr() net.Addr {
	return transferPeerContextAddr("192.0.2.20:43889")
}
func (c *transferPeerContextConn) SetDeadline(d time.Time) error  { c.deadline = d; return nil }
func (*transferPeerContextConn) SetReadDeadline(time.Time) error  { return nil }
func (*transferPeerContextConn) SetWriteDeadline(time.Time) error { return nil }

func peerContextResult(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(time.Second):
		t.Fatal("retained confirmation did not return")
		return nil
	}
}

func TestTransferPeerContextSuccessUsesFixedPortAndKeepsClaimsSeparate(t *testing.T) {
	ds := transferPeerContextFixture(t)
	conn := transferPeerHelloConn()
	var dials atomic.Int32
	ds.runtimePorts.dial = func(ctx context.Context, protocol, address string) (net.Conn, error) {
		dials.Add(1)
		if protocol != "tcp" || address != "192.0.2.20:43889" || ctx.Err() != nil {
			t.Error("confirmation used advertised port or wrong caller state")
		}
		return conn, nil
	}
	startDiscovery(t, ds)
	if err := ds.ConfirmTransferPeerContext(context.Background(), "fixture-alias", "192.0.2.20"); err != nil {
		t.Fatal(err)
	}
	p := ds.GetPeers()[0]
	if dials.Load() != 1 || conn.closes.Load() != 1 || p.NearbyState != "reachable" || p.ReachabilityCheckedAt.IsZero() || p.IsAiAllowed || p.SupportsDeliveryAck || p.Port != 51234 || p.DiscoverySession != 3 {
		t.Fatal("hello observation changed identity, permission or route metadata", p)
	}
}

func TestTransferPeerContextCancelledMissingOrStoppedNeverDials(t *testing.T) {
	for _, mode := range []string{"nil", "cancelled", "expired", "missing", "stopped"} {
		t.Run(mode, func(t *testing.T) {
			ds := transferPeerContextFixture(t)
			var dials atomic.Int32
			ds.runtimePorts.dial = func(context.Context, string, string) (net.Conn, error) { dials.Add(1); return nil, io.EOF }
			startDiscovery(t, ds)
			ctx := context.Background()
			switch mode {
			case "nil":
				ctx = nil
			case "cancelled":
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			case "expired":
				c, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
				ctx = c
			case "stopped":
				if err := ds.Shutdown(context.Background()); err != nil {
					t.Fatal(err)
				}
			}
			identity := "fixture-peer"
			if mode == "missing" {
				identity = "other-peer"
			}
			if err := ds.ConfirmTransferPeerContext(ctx, identity, "192.0.2.20"); err == nil || dials.Load() != 0 {
				t.Fatal("unavailable confirmation reached a provider", err)
			}
		})
	}
}

func TestTransferPeerContextUncooperativeDialKeepsAdmissionUntilReturn(t *testing.T) {
	ds := transferPeerContextFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	ds.runtimePorts.dial = func(context.Context, string, string) (net.Conn, error) {
		close(entered)
		<-release
		return nil, io.EOF
	}
	r := startDiscovery(t, ds)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- ds.ConfirmTransferPeerContext(ctx, "fixture-peer", "192.0.2.20") }()
	waitDiscovery(t, entered)
	cancel()
	ds.mu.RLock()
	operations := r.operations
	ds.mu.RUnlock()
	if operations != 1 {
		t.Fatal("cancelled native probe lost its admission")
	}
	select {
	case <-result:
		t.Fatal("uncooperative probe detached")
	default:
	}
	unblock()
	if err := peerContextResult(t, result); !errors.Is(err, context.Canceled) {
		t.Fatal("late dial lost caller cancellation", err)
	}
	p := ds.GetPeers()[0]
	if p.NearbyState != "discovered" || !p.ReachabilityCheckedAt.IsZero() || !p.IsOnline || r.ctx.Err() != nil {
		t.Fatal("caller cancellation published reachability or stopped discovery")
	}
}

func TestTransferPeerContextCancelledCloseRemainsOwnedThroughShutdown(t *testing.T) {
	ds := transferPeerContextFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	conn := transferPeerHelloConn()
	conn.closeFn = func() error { close(entered); <-release; return nil }
	ds.runtimePorts.dial = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	startDiscovery(t, ds)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- ds.ConfirmTransferPeerContext(ctx, "fixture-peer", "192.0.2.20") }()
	waitDiscovery(t, entered)
	cancel()
	shortDiscoveryStop(t, ds)
	if err := ds.StartContext(context.Background()); err != ErrDiscoveryBusy {
		t.Fatal("pending native Close permitted restart", err)
	}
	unblock()
	if err := peerContextResult(t, result); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled cleanup became success", err)
	}
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if conn.closes.Load() != 1 || !ds.GetPeers()[0].ReachabilityCheckedAt.IsZero() {
		t.Fatal("native Close repeated or late reachability accepted")
	}
}

func TestTransferPeerContextDeadlineAndOrdinaryProbeTimeout(t *testing.T) {
	for _, mode := range []string{"caller-first", "root-first", "ordinary-probe-timeout"} {
		t.Run(mode, func(t *testing.T) {
			ds := transferPeerContextFixture(t)
			rootBudget, callerBudget := 400*time.Millisecond, 200*time.Millisecond
			if mode == "root-first" {
				rootBudget, callerBudget = callerBudget, rootBudget
			}
			root, cancelRoot := context.WithTimeout(context.Background(), rootBudget)
			defer cancelRoot()
			caller, cancelCaller := context.WithTimeout(context.Background(), callerBudget)
			defer cancelCaller()
			want, _ := caller.Deadline()
			if mode == "root-first" {
				want, _ = root.Deadline()
			}
			ds.runtimePorts.dial = func(ctx context.Context, _, _ string) (net.Conn, error) {
				if got, ok := ctx.Deadline(); !ok || !got.Equal(want) {
					t.Error("probe lost earlier caller/root deadline")
				}
				if mode == "ordinary-probe-timeout" {
					return nil, context.DeadlineExceeded
				}
				<-ctx.Done()
				return nil, ctx.Err()
			}
			if err := ds.StartContext(root); err != nil {
				t.Fatal(err)
			}
			if err := ds.ConfirmTransferPeerContext(caller, "fixture-peer", "192.0.2.20"); !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("deadline cause changed", err)
			}
			if mode == "ordinary-probe-timeout" && (caller.Err() != nil || root.Err() != nil) {
				t.Fatal("ordinary timeout fixture cancelled caller/root")
			}
			if !ds.GetPeers()[0].ReachabilityCheckedAt.IsZero() {
				t.Fatal("timed-out probe published reachability")
			}
		})
	}
}

type transferPeerPostProbeContext struct {
	context.Context
	afterProbe *atomic.Bool
	checked    chan struct{}
	once       sync.Once
}

func (c *transferPeerPostProbeContext) Err() error {
	err := c.Context.Err()
	if err == nil && c.afterProbe.Load() {
		c.once.Do(func() { close(c.checked) })
	}
	return err
}

func TestTransferPeerContextRechecksCancellationUnderPublicationLock(t *testing.T) {
	ds := identityRouteBaselineDiscovery()
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	afterProbe := &atomic.Bool{}
	ctx := &transferPeerPostProbeContext{Context: base, afterProbe: afterProbe, checked: make(chan struct{})}
	locked, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	result := make(chan error, 1)
	go func() {
		result <- ds.confirmTransferPeerForRunContext(ctx, nil, "fixture-peer", "192.0.2.20", func(models.Peer) (models.WireHeader, error) {
			ds.mu.Lock()
			go func() { close(locked); <-release; ds.mu.Unlock() }()
			afterProbe.Store(true)
			return models.WireHeader{Type: "hello", SenderID: "fixture-peer"}, nil
		})
	}()
	waitDiscovery(t, locked)
	waitDiscovery(t, ctx.checked) // Post-probe Err captured nil; commit still waits for ds.mu.
	cancel()
	unblock()
	if err := peerContextResult(t, result); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled locked publication accepted", err)
	}
	if p := ds.GetPeers()[0]; p.NearbyState != "discovered" || !p.ReachabilityCheckedAt.IsZero() {
		t.Fatal("cancelled probe changed cached evidence")
	}
}

func TestTransferPeerContextCannotPublishIntoReplacedPeer(t *testing.T) {
	ds := identityRouteBaselineDiscovery()
	err := ds.confirmTransferPeerForRunContext(context.Background(), nil, "fixture-peer", "192.0.2.20", func(models.Peer) (models.WireHeader, error) {
		ds.mu.Lock()
		ds.peers["fixture-peer"].DiscoverySession++
		ds.mu.Unlock()
		return models.WireHeader{Type: "hello", SenderID: "fixture-peer"}, nil
	})
	if err == nil || !ds.GetPeers()[0].ReachabilityCheckedAt.IsZero() {
		t.Fatal("old confirmation published into a later selection")
	}
}
