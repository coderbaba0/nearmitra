package network

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func TestDiscoveryDelayedScanCancelledBeforeAnySourceWork(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	entered := make(chan struct{})
	var work atomic.Int32
	ds.runtimePorts.initialScanDelay = time.Hour
	ds.runtimePorts.localIP = func() string { work.Add(1); return "192.0.2.254" }
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) { close(entered); ds.lanScannerLoop(r) }}
	startDiscovery(t, ds)
	waitDiscovery(t, entered)
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if work.Load() != 0 {
		t.Fatal("cancelled delay started a scan")
	}
	if ds.RequestLANScan() != ErrDiscoveryStopped {
		t.Fatal("rescan restarted a stopped service")
	}
}

func TestDiscoveryDuplicateScansCoalesceAndLateARPIsDiscarded(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var arps, dials, callbacks atomic.Int32
	ds.runtimePorts.prefixes = func() []string { return []string{"192.0.2."} }
	ds.runtimePorts.arp = func(context.Context) (string, error) {
		arps.Add(1)
		close(entered)
		<-release
		return "192.0.2.1 aa-bb-cc-dd-ee-ff dynamic", nil
	}
	ds.runtimePorts.dial = func(context.Context, string, string) (net.Conn, error) { dials.Add(1); return nil, io.EOF }
	ds.SetOnLANUpdate(func([]*models.LANDevice) { callbacks.Add(1) })
	r := startDiscovery(t, ds)
	if err := ds.RequestLANScan(); err != nil {
		t.Fatal(err)
	}
	waitDiscovery(t, entered)
	for i := 0; i < 20; i++ {
		if err := ds.RequestLANScan(); err != nil {
			t.Fatal("same-run requests did not coalesce", err)
		}
	}
	shortDiscoveryStop(t, ds)
	close(release)
	waitDiscovery(t, r.done)
	if arps.Load() != 1 || dials.Load() != 0 || callbacks.Load() != 0 || len(ds.GetLANDevices()) != 0 {
		t.Fatal("late ARP published or queued probes continued")
	}
}

func TestDiscoveryScanCancellationDrains64ProbesAndDropsQueuedTargets(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	var arps, dials, callbacks atomic.Int32
	ready := make(chan struct{})
	ds.runtimePorts.prefixes = func() []string { return []string{"192.0.2."} }
	ds.runtimePorts.arp = func(context.Context) (string, error) { arps.Add(1); return "", nil }
	ds.runtimePorts.dial = func(ctx context.Context, _, _ string) (net.Conn, error) {
		if dials.Add(1) == 64 {
			close(ready)
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	ds.SetOnLANUpdate(func([]*models.LANDevice) { callbacks.Add(1) })
	startDiscovery(t, ds)
	if err := ds.RequestLANScan(); err != nil {
		t.Fatal(err)
	}
	waitDiscovery(t, ready)
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if dials.Load() != 64 || arps.Load() != 1 || callbacks.Load() != 0 || len(ds.GetLANDevices()) != 0 {
		t.Fatalf("queued work escaped cancellation: dial%d arp%d", dials.Load(), arps.Load())
	}
}

type discoveryLateConn struct {
	closed *atomic.Int32
	writes *atomic.Int32
}

func (c *discoveryLateConn) Read([]byte) (int, error)         { return 0, io.EOF }
func (c *discoveryLateConn) Write([]byte) (int, error)        { c.writes.Add(1); return 0, io.ErrClosedPipe }
func (c *discoveryLateConn) Close() error                     { c.closed.Add(1); return nil }
func (c *discoveryLateConn) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (c *discoveryLateConn) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
func (c *discoveryLateConn) SetDeadline(time.Time) error      { return nil }
func (c *discoveryLateConn) SetReadDeadline(time.Time) error  { return nil }
func (c *discoveryLateConn) SetWriteDeadline(time.Time) error { return nil }

func TestDiscoveryLateDialSuccessClosesWithoutHelloOrPublication(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	var dials, closed, writes atomic.Int32
	ready, release := make(chan struct{}), make(chan struct{})
	ds.runtimePorts.prefixes = func() []string { return []string{"192.0.2."} }
	ds.runtimePorts.arp = func(context.Context) (string, error) { return "", nil }
	ds.runtimePorts.dial = func(context.Context, string, string) (net.Conn, error) {
		if dials.Add(1) == 64 {
			close(ready)
		}
		<-release
		return &discoveryLateConn{closed: &closed, writes: &writes}, nil
	}
	r := startDiscovery(t, ds)
	if err := ds.RequestLANScan(); err != nil {
		t.Fatal(err)
	}
	waitDiscovery(t, ready)
	shortDiscoveryStop(t, ds)
	if ds.StartContext(context.Background()) != ErrDiscoveryBusy {
		t.Fatal("restart abandoned blocked dial")
	}
	close(release)
	waitDiscovery(t, r.done)
	if dials.Load() != 64 || closed.Load() != 64 || writes.Load() != 0 || len(ds.GetPeers()) != 0 || len(ds.GetLANDevices()) != 0 {
		t.Fatal("late successful sockets escaped close or sent hello")
	}
}

func TestDiscoveryLatePresenceCannotRevivePeerOrEmitCallback(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var callbacks atomic.Int32
	before := time.Now().Add(-time.Minute)
	ds.peers["fixture"] = &models.Peer{ID: "fixture", Name: "Fixture", IP: "192.0.2.1", Port: models.TransferPort, InternetDeviceID: "original-alias", IsOnline: true, LastSeen: before, DiscoverySession: 7}
	ds.SetOnPeerUpdate(func([]*models.Peer) { callbacks.Add(1) })
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) {
		ds.refreshPeerPresenceForRun(r, time.Now(), func(models.Peer) (models.WireHeader, error) {
			close(entered)
			<-release
			return models.WireHeader{Type: "hello", SenderID: "fixture", InternetDeviceID: "late-alias"}, nil
		})
	}}
	r := startDiscovery(t, ds)
	waitDiscovery(t, entered)
	shortDiscoveryStop(t, ds)
	close(release)
	waitDiscovery(t, r.done)
	p := ds.GetPeers()[0]
	if p.IsOnline || !p.LastSeen.Equal(before) || p.InternetDeviceID != "original-alias" || callbacks.Load() != 0 {
		t.Fatal("late presence rewrote a stopped observation")
	}
}

func TestDiscoveryOldRunCannotWriteIntoRestartedState(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	old := startDiscovery(t, ds)
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	current := startDiscovery(t, ds)
	ds.addLANDeviceForRun(old, "192.0.2.1", "old", "", "phone", 1, []int{80}, false, "")
	ds.registerPeerHelloForRun(old, models.WireHeader{Type: "hello", SenderID: "old"}, "192.0.2.1")
	ds.setPeerIdentityForRun(old, "old", "old-alias", true)
	if len(ds.GetPeers()) != 0 || len(ds.GetLANDevices()) != 0 || ds.run != current {
		t.Fatal("old publication touched new run")
	}
	if err := ds.requestLANScan(old); !errors.Is(err, ErrDiscoveryStopped) {
		t.Fatal("old run requested new scan")
	}
}

func TestDiscoveryCompletedSyntheticScanPreservesHelloAndLANResult(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	var arps, dials atomic.Int32
	completed, helloDone := make(chan struct{}), make(chan struct{})
	ds.runtimePorts.prefixes = func() []string { return []string{"192.0.2."} }
	ds.runtimePorts.arp = func(context.Context) (string, error) { arps.Add(1); return "192.0.2.1 00-11-22-33-44-55 dynamic", nil }
	ds.runtimePorts.dial = func(_ context.Context, _, address string) (net.Conn, error) {
		dials.Add(1)
		if address != "192.0.2.1:43889" {
			return nil, io.EOF
		}
		client, server := net.Pipe()
		go func() {
			defer close(helloDone)
			defer server.Close()
			var request models.WireHeader
			if json.NewDecoder(server).Decode(&request) != nil || request.Type != "hello" {
				t.Error("missing original hello request")
				return
			}
			response, _ := json.Marshal(models.WireHeader{Type: "hello", SenderID: "fixture-phone", Sender: "Fixture phone", InternetDeviceID: "fixture-alias", SupportsDeliveryAck: true})
			split := len(response) / 2
			_, _ = server.Write(response[:split])
			_, _ = server.Write(append(response[split:], '\n'))
		}()
		return client, nil
	}
	ds.SetOnLANUpdate(func(snapshot []*models.LANDevice) {
		if len(snapshot) != 1 {
			t.Error("unexpected fixture LAN count")
		}
		snapshot[0].OpenPorts[0] = 999
		close(completed)
	})
	startDiscovery(t, ds)
	if err := ds.RequestLANScan(); err != nil {
		t.Fatal(err)
	}
	waitDiscovery(t, completed)
	waitDiscovery(t, helloDone)
	peers, lan := ds.GetPeers(), ds.GetLANDevices()
	if len(peers) != 1 || peers[0].ID != "fixture-phone" || peers[0].InternetDeviceID != "fixture-alias" || peers[0].NearbyState != "reachable" || !peers[0].SupportsDeliveryAck || len(lan) != 1 || !lan[0].IsNearMitra || lan[0].OpenPorts[0] != models.TransferPort || arps.Load() != 2 || dials.Load() != 506 {
		t.Fatalf("scan protocol/result changed: peers%d LAN%d arp%d dial%d", len(peers), len(lan), arps.Load(), dials.Load())
	}
}

func TestDiscoveryManualPairCallerCancellationRetainsRootAndFixedPorts(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	client, server := net.Pipe()
	defer server.Close()
	sent, serverDone := make(chan struct{}), make(chan struct{})
	var writes, closed atomic.Int32
	var addresses []string
	ds.runtimePorts.dial = func(_ context.Context, network, address string) (net.Conn, error) {
		addresses = append(addresses, network+"/"+address)
		if network == "udp4" {
			return &discoveryLateConn{closed: &closed, writes: &writes}, nil
		}
		return client, nil
	}
	// UDP writes are allowed by this fixture; the sensor/camera paths are absent.
	go func() {
		defer close(serverDone)
		var request models.WireHeader
		if json.NewDecoder(server).Decode(&request) == nil && request.Type == "hello" {
			close(sent)
		}
		var b [1]byte
		_, _ = server.Read(b[:])
	}()
	r := startDiscovery(t, ds)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- ds.ManualPairContext(ctx, "192.0.2.1") }()
	waitDiscovery(t, sent)
	cancel()
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("cancelled pair succeeded")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("manual pair ignored caller cancellation")
	}
	waitDiscovery(t, serverDone)
	if r.ctx.Err() != nil || len(ds.GetPeers()) != 0 || len(addresses) != 2 || !strings.HasSuffix(addresses[0], ":43888") || !strings.HasSuffix(addresses[1], ":43889") || writes.Load() != 1 || closed.Load() != 1 {
		t.Fatal("pair cancellation changed root, route, or published late state")
	}
}
