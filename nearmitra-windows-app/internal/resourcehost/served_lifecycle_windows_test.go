//go:build windows

package resourcehost

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

// Observe completion of the accepted connection's actual Close before stopping
// its host. Actual listener/Run/HTTP retirement are required gates. Same-port
// reuse is a separate diagnostic: Windows may retain TCP TIME_WAIT after Close.
// No retry, socket-reuse flag or inferred OS/root-cause classification is added.
type p7CycleHTTPProbe struct {
	accepted       atomic.Int32
	closed         chan struct{}
	once           sync.Once
	listenerClosed chan struct{}
	listenerOnce   sync.Once
	listenerCloses atomic.Int32
}

type p7CycleListener struct {
	net.Listener
	probe *p7CycleHTTPProbe
}

func (l *p7CycleListener) Close() error {
	err := l.Listener.Close()
	l.probe.listenerCloses.Add(1)
	if err == nil || errors.Is(err, net.ErrClosed) {
		l.probe.listenerOnce.Do(func() { close(l.probe.listenerClosed) })
	}
	return err
}

func (l *p7CycleListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	l.probe.accepted.Add(1)
	return &p7CycleConnection{Conn: conn, probe: l.probe}, nil
}

type p7CycleConnection struct {
	net.Conn
	probe *p7CycleHTTPProbe
}

func (c *p7CycleConnection) Close() error {
	err := c.Conn.Close()
	if err == nil || errors.Is(err, net.ErrClosed) {
		c.probe.once.Do(func() { close(c.probe.closed) })
	}
	return err
}

func TestP7ResourceHostThousandServedLifecycles(t *testing.T) {
	// One generated manager namespace with injected memory stores is reused only
	// sequentially. Each cycle gets a fresh Host/Workspace/Authority and real HTTP
	// owner; four IPC factories remain the existing synthetic closer fixtures.
	seed, preferences, access := fixture(t)
	manager := seed.manager
	transport := &http.Transport{Proxy: nil, MaxIdleConnsPerHost: 1}
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second}
	defer client.CloseIdleConnections()
	const expectedBody = "NearMitra resource-only runtime: use the local runtime CLI or MCP. Desktop/media operations are unavailable in this mode.\n"
	wantTrace := []string{"start:bootstrap", "start:audio", "start:workspace", "start:replay", "close:replay", "close:workspace", "close:audio", "close:bootstrap"}
	completed, reboundOK, reboundFailed, listenerCloseCalls := 0, 0, 0, 0
	firstRebindFailure := ""
	for cycle := 0; cycle < 1000; cycle++ {
		func() {
			h := newHost(manager, localPort)
			address := reserveHTTP(t, h)
			listen := h.bindings.listen
			probe := &p7CycleHTTPProbe{closed: make(chan struct{}), listenerClosed: make(chan struct{})}
			h.bindings.listen = func() (net.Listener, error) {
				listener, err := listen()
				if err != nil {
					return nil, err
				}
				return &p7CycleListener{Listener: listener, probe: probe}, nil
			}
			trace, ready := &lifecycleTrace{}, make(chan struct{})
			saved := fakeIPC(t, h, trace, "", ready)
			ctx, cancel := context.WithCancel(context.Background())
			returned, retired := make(chan error, 1), make(chan struct{})
			go func() {
				defer close(retired)
				returned <- h.Run(ctx)
			}()
			defer func() {
				client.CloseIdleConnections()
				cancel()
				select {
				case <-retired:
				case <-time.After(5 * time.Second):
					t.Errorf("cycle %d retained its Run owner after fixture cleanup", cycle)
				}
			}()
			wait(t, ready)
			response, err := client.Get("http://" + address + "/")
			if err != nil {
				t.Fatalf("cycle %d did not serve the loopback request: %v", cycle, err)
			}
			body, readErr := io.ReadAll(io.LimitReader(response.Body, int64(len(expectedBody)+1)))
			closeErr := response.Body.Close()
			if readErr != nil || closeErr != nil || response.StatusCode != http.StatusServiceUnavailable || string(body) != expectedBody || response.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("cycle %d changed the served resource-only fallback", cycle)
			}
			client.CloseIdleConnections()
			wait(t, probe.closed)
			if probe.accepted.Load() != 1 {
				t.Fatalf("cycle %d opened an unexpected number of HTTP connections", cycle)
			}
			view, ok := saved.workspace().(resource.ResourceWorkspace)
			if !ok {
				t.Fatalf("cycle %d changed the saved workspace type", cycle)
			}
			assertUnhosted(t, view)
			if snapshot := saved.audio(); snapshot.Available || snapshot.Active || snapshot.Session != nil {
				t.Fatalf("cycle %d fabricated a media owner", cycle)
			}
			if snapshot := saved.replay(); !snapshot.Available || snapshot.Status != "no_completed_replay" || snapshot.Result != nil {
				t.Fatalf("cycle %d changed idle replay semantics", cycle)
			}
			cancel()
			wait(t, retired)
			if runErr := <-returned; runErr != context.Canceled {
				t.Fatalf("cycle %d returned an unexpected Run/cleanup outcome: %v", cycle, runErr)
			}
			h.httpMu.Lock()
			httpRun := h.httpRun
			h.httpMu.Unlock()
			if httpRun == nil {
				t.Fatalf("cycle %d discarded its HTTP owner", cycle)
			}
			for name, done := range map[string]<-chan struct{}{"ServeDone": httpRun.ServeDone(), "Done": httpRun.Done()} {
				select {
				case <-done:
				default:
					t.Fatalf("cycle %d returned before HTTP %s was complete", cycle, name)
				}
			}
			if !reflect.DeepEqual(trace.snapshot(), wantTrace) {
				t.Fatalf("cycle %d did not complete reverse once-only IPC cleanup", cycle)
			}
			select {
			case <-probe.listenerClosed:
			default:
				t.Fatalf("cycle %d returned before the listener's successful Close completed", cycle)
			}
			listenerCloseCalls += int(probe.listenerCloses.Load())
			if bootstrap := saved.bootstrap(); bootstrap.Available || bootstrap.Ticket != "" || bootstrap.Reason != "Local runtime is stopping." {
				t.Fatalf("cycle %d issued a bootstrap ticket after stopping", cycle)
			}
			if saved.audio().Available || saved.workspace().(resource.ResourceWorkspace).Available || saved.replay().Status != "desktop_unavailable" {
				t.Fatalf("cycle %d published available snapshots after stopping", cycle)
			}
			rebound, err := net.Listen("tcp", address)
			if err != nil {
				reboundFailed++
				if firstRebindFailure == "" {
					firstRebindFailure = err.Error()
				}
			} else {
				reboundOK++
				if err := rebound.Close(); err != nil {
					t.Fatalf("cycle %d did not close its rebound test listener: %v", cycle, err)
				}
			}
			if preferences.reads.Load() != 1 || access.reads.Load() != 1 || preferences.writes.Load()+access.writes.Load() != 0 {
				t.Fatalf("cycle %d performed unexpected profile I/O", cycle)
			}
			completed++
		}()
	}
	if completed != 1000 {
		t.Fatal("lifecycle fixture did not complete every cycle")
	}
	t.Logf("completed=%d served_loopback_requests=%d fake_IPC_stage_closers=%d listener_close_calls=%d rebind_successes=%d rebind_failures=%d first_rebind_error=%q profile_writes=0; no device/model/native media, OS-root-cause, throughput or leak-free claim", completed, completed, completed*4, listenerCloseCalls, reboundOK, reboundFailed, firstRebindFailure)
}
