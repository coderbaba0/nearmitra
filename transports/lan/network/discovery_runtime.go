package network

import (
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"time"

	"nearmitra-windows-app/protocols/models"
)

var ErrDiscoveryStopped = errors.New("discovery is not running or is stopping")
var ErrDiscoveryBusy = errors.New("discovery still owns an existing run or operation")
var errDiscoveryCleanup = errors.New("discovery cleanup completed with a socket error")

// Private platform/test ports; immutable after a run is published. They grant no
// peer trust and cannot be registered by a remote announcement.
type discoveryPorts struct {
	workers          []func(*discoveryRun)
	dial             func(context.Context, string, string) (net.Conn, error)
	listen           func(bool) (*net.UDPConn, error)
	arp              func(context.Context) (string, error)
	localIP          func() string
	prefixes         func() []string
	initialScanDelay time.Duration
}

func defaultDiscoveryPorts() discoveryPorts {
	return discoveryPorts{dial: (&net.Dialer{}).DialContext, listen: listenDiscoveryUDP, arp: discoveryARP,
		localIP: GetLocalIPv4, prefixes: GetAllPhysicalSubnetPrefixes, initialScanDelay: time.Second}
}

type discoveryRun struct {
	service            *DiscoveryService
	ctx                context.Context
	cancel             context.CancelFunc
	ports              discoveryPorts
	wg                 sync.WaitGroup // Add is fenced by service.mu; stopping closes admission first.
	done               chan struct{}
	cancelCallbackDone chan struct{}
	stopOnce           sync.Once
	operations         int  // service.mu
	scanning           bool // service.mu
	mu                 sync.Mutex
	sockets            map[*discoverySocket]struct{}
	closeErr           error
}

// StartContext retains the previous owner until real cleanup, including slow
// callbacks/Close, completes. Optional UDP bind failures retain legacy behavior;
// successful startup alone does not establish discovery reachability.
func (ds *DiscoveryService) StartContext(parent context.Context) error {
	if parent == nil {
		return ErrDiscoveryStopped
	}
	ds.mu.Lock()
	if parent.Err() != nil {
		ds.mu.Unlock()
		return parent.Err()
	}
	if old := ds.run; old != nil {
		select {
		case <-old.done:
			old.mu.Lock()
			closeErr := old.closeErr
			old.mu.Unlock()
			if closeErr != nil {
				ds.mu.Unlock()
				return closeErr
			}
		default:
			ds.mu.Unlock()
			return ErrDiscoveryBusy
		}
	}
	ports := defaultDiscoveryPorts()
	if ds.runtimePorts != nil {
		ports = *ds.runtimePorts
	}
	r := &discoveryRun{service: ds, ports: ports, done: make(chan struct{}), sockets: make(map[*discoverySocket]struct{})}
	r.ctx, r.cancel = context.WithCancel(parent)
	r.cancelCallbackDone = make(chan struct{})
	context.AfterFunc(r.ctx, func() { ds.stopRun(r); close(r.cancelCallbackDone) })
	workers := ports.workers
	if workers == nil {
		workers = []func(*discoveryRun){ds.listenMulticast, ds.listenBroadcast, ds.broadcastLoop, ds.cleanupLoop, ds.lanScannerLoop}
	}
	r.wg.Add(len(workers))
	if ds.peers == nil {
		ds.peers = make(map[string]*models.Peer)
	}
	if ds.lanDevices == nil {
		ds.lanDevices = make(map[string]*models.LANDevice)
	}
	ds.run = r
	ds.mu.Unlock()
	for _, worker := range workers {
		go func(work func(*discoveryRun)) {
			defer r.wg.Done()
			if r.ctx.Err() == nil {
				work(r)
			}
		}(worker)
	}
	return nil
}

func (ds *DiscoveryService) Start() { _ = ds.StartContext(context.Background()) }

func (ds *DiscoveryService) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = ds.Shutdown(ctx) // Compatibility facade; pending owner is still retained.
}

func (ds *DiscoveryService) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return ErrDiscoveryStopped
	}
	ds.mu.RLock()
	r := ds.run
	ds.mu.RUnlock()
	if r == nil {
		return nil
	}
	ds.stopRun(r)
	select {
	case <-r.done:
		r.mu.Lock()
		err := r.closeErr
		r.mu.Unlock()
		return err
	default:
	}
	select {
	case <-r.done:
		r.mu.Lock()
		err := r.closeErr
		r.mu.Unlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (ds *DiscoveryService) stopRun(r *discoveryRun) {
	ds.mu.Lock()
	if ds.run != r {
		ds.mu.Unlock()
		return
	}
	r.cancel()
	r.stopOnce.Do(func() {
		// Cached discovery is no longer current evidence. A later beacon/hello
		// advances the existing peer observation generation; no trust is granted.
		for _, p := range ds.peers {
			p.IsOnline = false
			p.NearbyState = "disconnected"
		}
		go func() {
			r.mu.Lock()
			sockets := make([]*discoverySocket, 0, len(r.sockets))
			for s := range r.sockets {
				sockets = append(sockets, s)
			}
			r.mu.Unlock()
			// Initiate every close before joining any one slow provider Close.
			var closing sync.WaitGroup
			for _, s := range sockets {
				closing.Add(1)
				go func(s *discoverySocket) { defer closing.Done(); _ = s.Close() }(s)
			}
			closing.Wait()
			r.wg.Wait()
			<-r.cancelCallbackDone
			close(r.done)
		}()
	})
	ds.mu.Unlock()
}

func (ds *DiscoveryService) validRunLocked(r *discoveryRun) bool {
	return r == nil && ds.run == nil || r != nil && ds.run == r && r.ctx.Err() == nil
}

// Incoming legacy TCP metadata remains compatible before a managed runtime is
// started. Once managed, each publication/callback must join that live owner.
func (ds *DiscoveryService) admitMetadata() (*discoveryRun, func(), error) {
	ds.mu.Lock()
	if ds.run == nil {
		ds.mu.Unlock()
		return nil, func() {}, nil
	}
	r := ds.run
	if r.ctx.Err() != nil {
		ds.mu.Unlock()
		return nil, nil, ErrDiscoveryStopped
	}
	if r.operations >= 64 {
		ds.mu.Unlock()
		return nil, nil, ErrDiscoveryBusy
	}
	r.operations++
	r.wg.Add(1)
	ds.mu.Unlock()
	return r, func() { ds.mu.Lock(); r.operations--; ds.mu.Unlock(); r.wg.Done() }, nil
}

func (ds *DiscoveryService) admitRun(expected *discoveryRun, scan bool) (*discoveryRun, func(), error) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	r := ds.run
	if r == nil || r.ctx.Err() != nil || expected != nil && expected != r {
		return nil, nil, ErrDiscoveryStopped
	}
	if scan && r.scanning {
		return nil, nil, ErrDiscoveryBusy
	}
	if r.operations >= 64 {
		return nil, nil, ErrDiscoveryBusy
	}
	r.operations++
	if scan {
		r.scanning = true
	}
	r.wg.Add(1)
	return r, func() {
		ds.mu.Lock()
		r.operations--
		if scan {
			r.scanning = false
		}
		ds.mu.Unlock()
		r.wg.Done()
	}, nil
}

func (ds *DiscoveryService) RequestLANScan() error { return ds.requestLANScan(nil) }
func (ds *DiscoveryService) requestLANScan(expected *discoveryRun) error {
	r, release, err := ds.admitRun(expected, true)
	if err != nil { // Repeated requests coalesce with the current single scan.
		ds.mu.RLock()
		coalesced := err == ErrDiscoveryBusy && ds.run != nil && (expected == nil || ds.run == expected) && ds.run.ctx.Err() == nil && ds.run.scanning
		ds.mu.RUnlock()
		if coalesced {
			return nil
		}
		return err
	}
	go func() { defer release(); ds.scanLAN(r) }()
	return nil
}

// Capture the owner before a saved-profile callback is scheduled. A delayed
// callback cannot attach itself to a subsequent discovery generation.
func (ds *DiscoveryService) RescanCallback() func() {
	if ds == nil {
		return func() {}
	}
	ds.mu.RLock()
	r := ds.run
	ds.mu.RUnlock()
	return func() {
		if r != nil {
			_ = ds.requestLANScan(r)
		}
	}
}

func (ds *DiscoveryService) ScanLANNow() {
	r, release, err := ds.admitRun(nil, true)
	if err != nil {
		return
	}
	defer release()
	ds.scanLAN(r)
}

// Each socket has one real Close and a joined context callback. Late sockets
// close themselves while their admitting worker still owns its wait-group slot.
type discoverySocket struct {
	run          *discoveryRun
	io           io.Closer
	ready        chan struct{}
	callbackDone chan struct{}
	stopCallback func() bool
	once         sync.Once
	stopOnce     sync.Once
	err          error
}

func (r *discoveryRun) own(ctx context.Context, c io.Closer) *discoverySocket {
	s := &discoverySocket{run: r, io: c, ready: make(chan struct{}), callbackDone: make(chan struct{})}
	r.mu.Lock()
	r.sockets[s] = struct{}{}
	r.mu.Unlock()
	s.stopCallback = context.AfterFunc(ctx, func() { <-s.ready; s.closeIO(); close(s.callbackDone) })
	close(s.ready)
	if r.ctx.Err() != nil || ctx.Err() != nil {
		_ = s.Close()
	}
	return s
}
func (s *discoverySocket) closeIO() {
	s.once.Do(func() {
		s.err = s.io.Close()
		s.run.mu.Lock()
		if s.err != nil && !errors.Is(s.err, net.ErrClosed) {
			s.run.closeErr = errDiscoveryCleanup
		}
		delete(s.run.sockets, s)
		s.run.mu.Unlock()
		if s.err != nil && !errors.Is(s.err, net.ErrClosed) {
			s.run.service.stopRun(s.run)
		}
	})
}
func (s *discoverySocket) Close() error {
	<-s.ready
	s.stopOnce.Do(func() {
		if s.stopCallback() {
			close(s.callbackDone)
		}
	})
	<-s.callbackDone
	s.closeIO()
	return s.err
}

func (r *discoveryRun) dial(ctx context.Context, network, address string, timeout time.Duration) (net.Conn, *discoverySocket, error) {
	if ctx.Err() != nil || r.ctx.Err() != nil {
		return nil, nil, ErrDiscoveryStopped
	}
	bounded, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c, err := r.ports.dial(bounded, network, address)
	if c != nil {
		s := r.own(ctx, c)
		if err != nil || ctx.Err() != nil || r.ctx.Err() != nil {
			_ = s.Close()
			return nil, nil, ErrDiscoveryStopped
		}
		return c, s, nil
	}
	if err == nil {
		err = ErrDiscoveryStopped
	}
	return nil, nil, err
}

func (r *discoveryRun) probe(ctx context.Context, p models.Peer) (models.WireHeader, error) {
	port := p.Port
	if port <= 0 {
		port = models.TransferPort
	}
	c, owned, err := r.dial(ctx, "tcp", net.JoinHostPort(p.IP, strconv.Itoa(port)), 800*time.Millisecond)
	if err != nil {
		return models.WireHeader{}, err
	}
	defer owned.Close()
	h, err := exchangePeerHelloContext(ctx, c)
	if err == nil && helloID(h) != p.ID && p.ID != "manual_"+p.IP && p.ID != p.IP {
		err = errors.New("different device at previous peer address")
	}
	return h, err
}
