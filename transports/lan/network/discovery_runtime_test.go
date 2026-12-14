package network

import (
	"context"
	"encoding/json"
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

func discoveryLifecycleFixture(t *testing.T, expectedCleanup ...error) *DiscoveryService {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	ports := defaultDiscoveryPorts()
	ports.workers = []func(*discoveryRun){}
	ports.localIP = func() string { return "192.0.2.254" }
	ports.prefixes = func() []string { return nil }
	ports.arp = func(context.Context) (string, error) { t.Error("unexpected ARP command"); return "", nil }
	ports.dial = func(context.Context, string, string) (net.Conn, error) {
		t.Error("unexpected network dial")
		return nil, io.EOF
	}
	ds := &DiscoveryService{peers: make(map[string]*models.Peer), lanDevices: make(map[string]*models.LANDevice), runtimePorts: &ports}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		var expected error
		if len(expectedCleanup) != 0 {
			expected = expectedCleanup[0]
		}
		if err := ds.Shutdown(ctx); err != expected {
			t.Error("fixture cleanup", err)
		}
	})
	return ds
}
func waitDiscovery(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("owned operation did not complete")
	}
}
func shortDiscoveryStop(t *testing.T, ds *DiscoveryService) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if !errors.Is(ds.Shutdown(ctx), context.DeadlineExceeded) {
		t.Fatal("slow owner was falsely reported stopped")
	}
}
func startDiscovery(t *testing.T, ds *DiscoveryService) *discoveryRun {
	t.Helper()
	if err := ds.StartContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	return ds.run
}

func TestDiscoveryCancelledStartAndDuplicateOwnership(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(ds.StartContext(ctx), context.Canceled) || ds.run != nil {
		t.Fatal("cancelled startup created an owner")
	}
	if ds.StartContext(nil) != ErrDiscoveryStopped {
		t.Fatal("nil root accepted")
	}
	r := startDiscovery(t, ds)
	for i := 0; i < 10; i++ {
		ds.Start()
		if ds.run != r || ds.StartContext(context.Background()) != ErrDiscoveryBusy {
			t.Fatal("duplicate start replaced owner")
		}
	}
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := ds.StartContext(context.Background()); err != nil || ds.run == r {
		t.Fatal("completed owner did not permit a fresh run", err)
	}
}

func TestDiscoveryParentCancellationAndConcurrentStopJoin(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	started, finished := make(chan struct{}), make(chan struct{})
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) { close(started); <-r.ctx.Done(); close(finished) }}
	ctx, cancel := context.WithCancel(context.Background())
	if err := ds.StartContext(ctx); err != nil {
		t.Fatal(err)
	}
	r := ds.run
	waitDiscovery(t, started)
	cancel()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ds.Shutdown(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	waitDiscovery(t, finished)
	waitDiscovery(t, r.done)
	waitDiscovery(t, r.cancelCallbackDone)
	past, stop := context.WithCancel(context.Background())
	stop()
	if err := ds.Shutdown(past); err != nil {
		t.Fatal("completed drain lost to expired caller", err)
	}
}

type discoveryCloseFixture struct {
	calls   atomic.Int32
	started chan struct{}
	release <-chan struct{}
	err     error
}

func (c *discoveryCloseFixture) Close() error {
	if c.calls.Add(1) != 1 {
		return errors.New("duplicate native Close")
	}
	close(c.started)
	if c.release != nil {
		<-c.release
	}
	return c.err
}

func TestDiscoverySlowCloseRetainedAndOtherSocketsStop(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	release := make(chan struct{})
	defer close(release)
	slow := &discoveryCloseFixture{started: make(chan struct{}), release: release}
	fast := &discoveryCloseFixture{started: make(chan struct{})}
	ready := make(chan struct{})
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) {
		a := r.own(r.ctx, slow)
		b := r.own(r.ctx, fast)
		defer a.Close()
		defer b.Close()
		close(ready)
		<-r.ctx.Done()
	}}
	r := startDiscovery(t, ds)
	waitDiscovery(t, ready)
	shortDiscoveryStop(t, ds)
	waitDiscovery(t, slow.started)
	waitDiscovery(t, fast.started)
	if ds.StartContext(context.Background()) != ErrDiscoveryBusy {
		t.Fatal("restart lost pending socket")
	}
	select {
	case <-r.done:
		t.Fatal("slow close was abandoned")
	default:
	}
	// Releasing the fixture is deliberately last; t.Cleanup joins actual drain.
}

func TestDiscoveryLateSocketAdmissionClosesBeforeDrain(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	ready, release := make(chan struct{}), make(chan struct{})
	c := &discoveryCloseFixture{started: make(chan struct{})}
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) { close(ready); <-release; owned := r.own(r.ctx, c); defer owned.Close() }}
	r := startDiscovery(t, ds)
	waitDiscovery(t, ready)
	shortDiscoveryStop(t, ds)
	close(release)
	waitDiscovery(t, c.started)
	waitDiscovery(t, r.done)
	if c.calls.Load() != 1 {
		t.Fatal("late socket not closed exactly once")
	}
}

func TestDiscoveryCompletedCloseErrorIsStaticAndRetained(t *testing.T) {
	ds := discoveryLifecycleFixture(t, errDiscoveryCleanup)
	ready := make(chan struct{})
	c := &discoveryCloseFixture{started: make(chan struct{}), err: errors.New("PRIVATE path/credential fixture")}
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) { owned := r.own(r.ctx, c); defer owned.Close(); close(ready); <-r.ctx.Done() }}
	startDiscovery(t, ds)
	waitDiscovery(t, ready)
	for i := 0; i < 2; i++ {
		if err := ds.Shutdown(context.Background()); err != errDiscoveryCleanup || strings.Contains(err.Error(), "PRIVATE") {
			t.Fatal("cleanup error was hidden or leaked", err)
		}
	}
	if ds.StartContext(context.Background()) != errDiscoveryCleanup {
		t.Fatal("uncertain failed Close permitted restart")
	}
}

func TestDiscoveryBlockedCallbackRetainsOwnerAndFencesHelloStages(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	ds.SetOnPeerUpdate(func([]*models.Peer) { _ = ds.GetPeers(); close(entered); <-release })
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) {
		ds.registerPeerHelloForRun(r, models.WireHeader{Type: "hello", SenderID: "fixture", InternetDeviceID: "late-alias", SupportsDeliveryAck: true}, "192.0.2.1")
	}}
	r := startDiscovery(t, ds)
	waitDiscovery(t, entered)
	shortDiscoveryStop(t, ds)
	if ds.StartContext(context.Background()) != ErrDiscoveryBusy {
		t.Fatal("slow callback lost ownership")
	}
	close(release)
	waitDiscovery(t, r.done)
	p := ds.GetPeers()[0]
	if p.IsOnline || p.NearbyState != "disconnected" || p.InternetDeviceID != "" || p.SupportsDeliveryAck {
		t.Fatal("late hello stage revived stopped peer")
	}
}

func TestDiscoveryOperationBudgetAndClosedAdmission(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	r := startDiscovery(t, ds)
	var releases []func()
	for i := 0; i < 64; i++ {
		_, release, err := ds.admitRun(r, false)
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, release)
	}
	if _, _, err := ds.admitRun(r, false); err != ErrDiscoveryBusy {
		t.Fatal("unbounded operation admission")
	}
	shortDiscoveryStop(t, ds)
	if _, _, err := ds.admitRun(r, false); err != ErrDiscoveryStopped {
		t.Fatal("new work admitted while stopping")
	}
	for _, release := range releases {
		release()
	}
	waitDiscovery(t, r.done)
	if err := ds.ManualPairContext(context.Background(), "192.0.2.1"); err != ErrDiscoveryStopped {
		t.Fatal("stopped manual pair touched config/network", err)
	}
	if err := ds.ConfirmTransferPeer("fixture", "192.0.2.1"); err != ErrDiscoveryStopped {
		t.Fatal("stopped confirmation touched network", err)
	}
}

func TestDiscoveryCapturedRescanDoesNotAdoptLaterOwner(t *testing.T) {
	// A missing optional discovery owner must not run before a profile-save
	// failure can be reported by the existing HTTP facade.
	var missing *DiscoveryService
	missing.RescanCallback()()
	ds := discoveryLifecycleFixture(t)
	var scans atomic.Int32
	scanned := make(chan struct{}, 1)
	ds.runtimePorts.localIP = func() string { scans.Add(1); scanned <- struct{}{}; return "192.0.2.254" }
	startDiscovery(t, ds)
	old := ds.RescanCallback()
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	startDiscovery(t, ds)
	old()
	if scans.Load() != 0 {
		t.Fatal("old callback attached to new run")
	}
	ds.RescanCallback()()
	waitDiscovery(t, scanned)
}

func TestDiscoveryManagedHelloCancellationClosesActualPipe(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	client, server := net.Pipe()
	defer server.Close()
	sent := make(chan struct{})
	finished := make(chan struct{})
	ds.runtimePorts.dial = func(context.Context, string, string) (net.Conn, error) { return client, nil }
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) {
		defer close(finished)
		_, err := r.probe(r.ctx, models.Peer{ID: "fixture", IP: "192.0.2.1"})
		if err == nil {
			t.Error("cancelled hello succeeded")
		}
	}}
	go func() {
		var request models.WireHeader
		if json.NewDecoder(server).Decode(&request) == nil && request.Type == "hello" {
			close(sent)
		}
		var b [1]byte
		_, _ = server.Read(b[:])
	}()
	startDiscovery(t, ds)
	waitDiscovery(t, sent)
	stopCtx, cancelStop := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelStop()
	if err := ds.Shutdown(stopCtx); err != nil {
		t.Fatal(err)
	}
	waitDiscovery(t, finished)
}

func TestDiscoveryLANPortsAreIndependentSnapshots(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	ports := []int{80, models.TransferPort}
	ds.addOrUpdateLANDevice("192.0.2.1", "fixture", "", "phone", 1, ports, true, "")
	ports[0] = 1
	view := ds.GetLANDevices()
	view[0].OpenPorts[0] = 2
	if ds.GetLANDevices()[0].OpenPorts[0] != 80 {
		t.Fatal("external slice altered saved LAN state")
	}
}

func TestDiscoveryActualUDPListenerPathsCloseAndPermitPortReuse(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	bound := make(chan *net.UDPConn, 2)
	ds.runtimePorts.listen = func(bool) (*net.UDPConn, error) {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err == nil {
			bound <- c
		}
		return c, err
	}
	ds.runtimePorts.workers = []func(*discoveryRun){ds.listenMulticast, ds.listenBroadcast}
	startDiscovery(t, ds)
	var addresses []*net.UDPAddr
	for i := 0; i < 2; i++ {
		select {
		case c := <-bound:
			addresses = append(addresses, c.LocalAddr().(*net.UDPAddr))
		case <-time.After(time.Second):
			t.Fatal("local listener not created")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if err := ds.Shutdown(ctx); err != nil {
		t.Fatal("UDP ingress not promptly closed", err)
	}
	for _, address := range addresses {
		c, err := net.ListenUDP("udp4", address)
		if err != nil {
			t.Fatal("owned port not released", err)
		}
		_ = c.Close()
	}
}

func TestDiscoveryActualListenerLateBindClosesBeforeRestart(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	bound := make(chan *net.UDPConn, 1)
	ds.runtimePorts.listen = func(bool) (*net.UDPConn, error) {
		close(entered)
		<-release
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err == nil {
			bound <- c
		}
		return c, err
	}
	ds.runtimePorts.workers = []func(*discoveryRun){ds.listenBroadcast}
	r := startDiscovery(t, ds)
	waitDiscovery(t, entered)
	shortDiscoveryStop(t, ds)
	if ds.StartContext(context.Background()) != ErrDiscoveryBusy {
		t.Fatal("late bind owner was lost")
	}
	close(release)
	waitDiscovery(t, r.done)
	select {
	case c := <-bound:
		if _, err := c.WriteToUDP([]byte("x"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1}); !errors.Is(err, net.ErrClosed) {
			t.Fatal("late listener still open", err)
		}
	default:
		t.Fatal("listener did not finish binding")
	}
}

func TestDiscoveryThousandSyntheticLifecyclesRetireEveryOwner(t *testing.T) {
	ds := discoveryLifecycleFixture(t)
	var active atomic.Int32
	started := make(chan struct{}, 1)
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) { active.Add(1); defer active.Add(-1); started <- struct{}{}; <-r.ctx.Done() }}
	for i := 0; i < 1000; i++ {
		r := startDiscovery(t, ds)
		waitDiscovery(t, started)
		if err := ds.Shutdown(context.Background()); err != nil {
			t.Fatal(i, err)
		}
		if active.Load() != 0 || r.operations != 0 || len(r.sockets) != 0 {
			t.Fatal("a completed run retained work", i)
		}
	}
}

func TestDiscoveryActiveCloseFaultTerminatesAdmission(t *testing.T) {
	ds := discoveryLifecycleFixture(t, errDiscoveryCleanup)
	c := &discoveryCloseFixture{started: make(chan struct{}), err: errors.New("PRIVATE active close fault")}
	entered, release := make(chan struct{}), make(chan struct{})
	ds.runtimePorts.workers = []func(*discoveryRun){func(r *discoveryRun) {
		owned := r.own(r.ctx, c)
		defer owned.Close()
		close(entered)
		<-release
		_ = owned.Close()
		<-r.ctx.Done()
	}}
	r := startDiscovery(t, ds)
	waitDiscovery(t, entered)
	close(release)
	waitDiscovery(t, r.done)
	if r.ctx.Err() == nil || ds.RequestLANScan() != ErrDiscoveryStopped || ds.StartContext(context.Background()) != errDiscoveryCleanup || c.calls.Load() != 1 {
		t.Fatal("active Close fault reused uncertain native resources")
	}
}
