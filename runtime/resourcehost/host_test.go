//go:build windows

package resourcehost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/protocols/runtimeapi"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/localauthority"
	"nearmitra-windows-app/runtime/localserver"
	"nearmitra-windows-app/runtime/runtimehost"
)

type memoryStore struct{ reads, writes atomic.Int32 }

func (m *memoryStore) Read() (localfile.ReadResult, error) {
	m.reads.Add(1)
	return localfile.ReadResult{}, nil
}
func (m *memoryStore) Write([]byte) localfile.WriteResult {
	m.writes.Add(1)
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func fixture(t *testing.T) (*Host, *memoryStore, *memoryStore) {
	t.Helper()
	preferences, access := &memoryStore{}, &memoryStore{}
	manager, err := extensions.NewWithStoresAndCatalog(filepath.Join(t.TempDir(), "extensions.json"),
		func(string) localfile.Store { return preferences },
		func(string) (localfile.Store, error) { return access, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	return newHost(manager, localPort), preferences, access
}

func wait(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("fixture owner did not settle")
	}
}

func stop(t *testing.T, run interface{ Shutdown(context.Context) error }) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := run.Shutdown(ctx); err != nil {
		t.Error("fixture cleanup", err)
	}
}

// Reserve before constructing the authority; its exact Host must match the
// actual fixture listener. This is ephemeral loopback, never a discovery scan.
func reserveHTTP(t *testing.T, h *Host) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	h.port = listener.Addr().(*net.TCPAddr).Port
	h.bindings.listen = func() (net.Listener, error) { return listener, nil }
	return listener.Addr().String()
}

type lifecycleTrace struct {
	mu     sync.Mutex
	events []string
}

func (l *lifecycleTrace) add(event string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}
func (l *lifecycleTrace) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.events...)
}

type observedCloser struct {
	ctx   context.Context
	name  string
	trace *lifecycleTrace
	t     *testing.T
}

func (c *observedCloser) Close() error {
	if c.ctx.Err() == nil {
		c.t.Error("cleanup began before root cancellation")
	}
	c.trace.add("close:" + c.name)
	return nil
}

type snapshots struct {
	bootstrap func() audioipc.UIBootstrap
	audio     func() audioipc.Snapshot
	workspace func() any
	replay    func() audioipc.ReplaySnapshot
}

func fakeIPC(t *testing.T, h *Host, trace *lifecycleTrace, fail string, ready chan struct{}) *snapshots {
	t.Helper()
	saved := &snapshots{}
	start := func(ctx context.Context, name string) (io.Closer, error) {
		trace.add("start:" + name)
		c := &observedCloser{ctx: ctx, name: name, trace: trace, t: t}
		if name == fail {
			return c, errors.New("private fixture startup detail")
		}
		return c, nil
	}
	h.bindings.bootstrap = func(ctx context.Context, read func() audioipc.UIBootstrap) (io.Closer, error) {
		saved.bootstrap = read
		return start(ctx, "bootstrap")
	}
	h.bindings.audio = func(ctx context.Context, read func() audioipc.Snapshot) (io.Closer, error) {
		saved.audio = read
		return start(ctx, "audio")
	}
	h.bindings.workspace = func(ctx context.Context, read func() any) (io.Closer, error) {
		saved.workspace = read
		return start(ctx, "workspace")
	}
	h.bindings.replay = func(ctx context.Context, read func() audioipc.ReplaySnapshot) (io.Closer, error) {
		saved.replay = read
		c, err := start(ctx, "replay")
		if ready != nil {
			close(ready)
		}
		return c, err
	}
	return saved
}

func assertUnhosted(t *testing.T, view resource.ResourceWorkspace) {
	t.Helper()
	if !view.Available || view.Pending || view.SelectedPeer != nil || view.Battery.LatestAttempt.Status != "not_requested" ||
		view.Scale.Readiness != "unknown" || view.Scale.LatestAttempt.Status != "unavailable" || view.Audio.Available || view.Audio.Active || view.Audio.Session != nil ||
		view.Ollama.Status != "unknown" || len(view.ExtensionCapabilities) != 0 {
		t.Fatal("resource-only snapshot claimed an unhosted provider, permission or active session")
	}
}

func TestConstructorAndSavedReadsDoNotActivateProviders(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("APPDATA", profile)
	if host, err := New(&extensions.LocalAdapterCatalog{}); host != nil || err == nil {
		t.Fatal("invalid catalog constructed a resource host")
	}
	entries, err := os.ReadDir(profile)
	if err != nil || len(entries) != 0 {
		t.Fatal("invalid catalog touched the settings directory", err)
	}
	h, preferences, access := fixture(t)
	if h.manager == nil || h.workspace == nil || h.authority != nil || h.commands != nil || h.httpRun != nil {
		t.Fatal("constructor initialized a listener/authority/command state or omitted saved owners")
	}
	for i := 0; i < 4; i++ {
		assertUnhosted(t, h.workspace.Snapshot())
	}
	ports := WorkspacePorts(h.manager)
	if ports.Peers() != nil || ports.Phone(context.Background(), "synthetic-peer") != nil || ports.Local(context.Background()).Status != "unknown" || ports.Extensions != h.manager || ports.Audio().Available {
		t.Fatal("unhosted composition selected a substitute provider")
	}
	if h.authority != nil || h.commands != nil || h.httpRun != nil || preferences.reads.Load() != 1 || access.reads.Load() != 1 || preferences.writes.Load()+access.writes.Load() != 0 {
		t.Fatal("saved reads changed storage or initialized an active owner")
	}
}

func TestNilAndCancelledRootsStartNoListener(t *testing.T) {
	h, _, _ := fixture(t)
	var calls atomic.Int32
	h.bindings.listen = func() (net.Listener, error) { calls.Add(1); return nil, errors.New("must not bind") }
	if err := h.Run(nil); err == nil {
		t.Fatal("nil root accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := h.Run(ctx); err != context.Canceled || calls.Load() != 0 || h.httpRun != nil || h.authority != nil {
		t.Fatal("cancelled root constructed a listener or authority", err)
	}
}

func TestBusyRunCannotAdoptOrStopExistingHTTP(t *testing.T) {
	h, _, _ := fixture(t)
	address := reserveHTTP(t, h)
	first, err := h.startHTTP(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stop(t, first) })
	var extraBinds atomic.Int32
	h.bindings.listen = func() (net.Listener, error) { extraBinds.Add(1); return nil, errors.New("must not bind") }
	if err := h.Run(context.Background()); !errors.Is(err, runtimehost.ErrStart) {
		t.Fatal("busy Run did not fail before IPC startup", err)
	}
	if h.httpRun != first || first.Context().Err() != nil || extraBinds.Load() != 0 {
		t.Fatal("busy attempt replaced, cancelled or rebound existing HTTP")
	}
	client := &http.Client{Timeout: 2 * time.Second}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + address + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatal("original headless fallback changed", response.StatusCode)
	}
}

func TestRequiredBootstrapFailureRetainsPartialCloserAndClosesHTTP(t *testing.T) {
	h, _, _ := fixture(t)
	address := reserveHTTP(t, h)
	trace := &lifecycleTrace{}
	fakeIPC(t, h, trace, "bootstrap", nil)
	run, err := h.startServices(context.Background())
	if run == nil || err != runtimehost.ErrStart {
		t.Fatal("required failure did not retain rollback owner", err)
	}
	stop(t, run)
	if want := []string{"start:bootstrap", "close:bootstrap"}; !reflect.DeepEqual(trace.snapshot(), want) {
		t.Fatal("partial closer lost or later IPC started", trace.snapshot())
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("failed composition leaked HTTP listener", err)
	}
	listener.Close()
	if h.httpRun == nil {
		t.Fatal("failed composition discarded HTTP ownership")
	}
	wait(t, h.httpRun.Done())
}

func TestOptionalFailureKeepsOtherSnapshotsAndDrainsReverseOnce(t *testing.T) {
	h, _, _ := fixture(t)
	reserveHTTP(t, h)
	trace := &lifecycleTrace{}
	saved := fakeIPC(t, h, trace, "audio", nil)
	run, err := h.startServices(context.Background())
	if err != nil || run == nil {
		t.Fatal("optional failure stopped remaining local services", err)
	}
	t.Cleanup(func() { stop(t, run) })
	if b := saved.bootstrap(); !b.Available || b.Version != 1 || b.Ticket == "" {
		t.Fatal("bootstrap did not use the host's actual authority")
	}
	if a := saved.audio(); a.Available || a.Active || a.Session != nil || a.Reason != "WASAPI capture is not hosted by the resource-only runtime." {
		t.Fatal("headless audio fabricated capture state")
	}
	view, ok := saved.workspace().(resource.ResourceWorkspace)
	if !ok {
		t.Fatal("workspace IPC changed its concrete snapshot type")
	}
	assertUnhosted(t, view)
	if replay := saved.replay(); !replay.Available || replay.Status != "no_completed_replay" || replay.Result != nil {
		t.Fatal("headless idle replay was mislabeled unavailable")
	}
	stop(t, run)
	stop(t, run)
	want := []string{"start:bootstrap", "start:audio", "start:workspace", "start:replay", "close:replay", "close:workspace", "close:audio", "close:bootstrap"}
	if !reflect.DeepEqual(trace.snapshot(), want) {
		t.Fatal("stage order/reverse partial cleanup/once ownership changed", trace.snapshot())
	}
	if b := saved.bootstrap(); b.Available || b.Ticket != "" || b.Reason != "Local runtime is stopping." {
		t.Fatal("stopping bootstrap issued another attachment ticket")
	}
	if saved.audio().Available || saved.workspace().(resource.ResourceWorkspace).Available || saved.replay().Status != "desktop_unavailable" {
		t.Fatal("stopping snapshots retained an available observation")
	}
}

func TestRunRootCancellationWaitsForItsServices(t *testing.T) {
	h, _, _ := fixture(t)
	address := reserveHTTP(t, h)
	trace, ready := &lifecycleTrace{}, make(chan struct{})
	fakeIPC(t, h, trace, "", ready)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	var runErr error
	go func() { defer close(done); runErr = h.Run(ctx) }()
	wait(t, ready)
	cancel()
	wait(t, done)
	if runErr != context.Canceled {
		t.Fatal("normal root cancellation changed its public error identity", runErr)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("Run returned before HTTP drain", err)
	}
	listener.Close()
	if got := trace.snapshot(); len(got) != 8 || got[len(got)-1] != "close:bootstrap" {
		t.Fatal("Run returned before actual local service cleanup", got)
	}
}

func session(t *testing.T, h *Host, purpose string) string {
	t.Helper()
	a := h.localAuthority()
	ticket, ok := a.IssueTicket()
	if !ok {
		t.Fatal("fixture could not issue attachment ticket")
	}
	s, err := a.ExchangeForPurpose(ticket.Value, ticket.Origin, purpose)
	if err != nil {
		t.Fatal(err)
	}
	return s.Value
}

func request(h *Host, method, path, token string, body io.Reader) *http.Request {
	r := httptest.NewRequest(method, path, body)
	r.Host = fmt.Sprintf("127.0.0.1:%d", h.port)
	r.RemoteAddr = "127.0.0.1:55000"
	r.Header.Set(localauthority.SessionHeader, token)
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-NearMitra-Workspace", "user-action")
	}
	return r
}

func TestHeadlessRealRouterRetainsScopeAndDesktopDenial(t *testing.T) {
	h, preferences, access := fixture(t)
	browser, command := session(t, h, ""), session(t, h, localauthority.CommandPurpose)
	handler := h.localHTTPServer().Handler
	for _, path := range []string{"/api/extensions", "/api/extensions/external", "/api/resources/workspace"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, request(h, http.MethodGet, path, command, nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatal("command-purpose token escaped its single route", path, w.Code)
		}
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/extensions/external/read"}, {http.MethodPost, "/api/extensions/external/remove"}, {http.MethodPost, "/api/extensions/external/test"},
		{http.MethodGet, "/api/audio/devices"}, {http.MethodPost, "/api/audio/loopback"}, {http.MethodPost, "/api/resources/check"},
		{http.MethodPost, "/api/resources/scale/read"}, {http.MethodPost, "/api/discovery/rescan"}, {http.MethodPost, "/api/chat/send"},
		{http.MethodPost, "/api/call/invite"}, {http.MethodPost, "/api/iot/toggle"}, {http.MethodPost, "/api/ai/query"}, {http.MethodPost, "/api/wan/toggle"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, request(h, route.method, route.path, browser, strings.NewReader(`{}`)))
		if w.Code != http.StatusServiceUnavailable && w.Code != http.StatusMethodNotAllowed {
			t.Fatal("resource-only route reached desktop/unbound dispatch", route.path, w.Code)
		}
	}
	if preferences.writes.Load()+access.writes.Load() != 0 || h.commands != nil || h.httpRun != nil {
		t.Fatal("denied routes wrote settings or initialized runtime work")
	}
}

func TestHostCommandCompositionSharesCacheFenceAndCallerDetach(t *testing.T) {
	h, preferences, access := fixture(t)
	token := session(t, h, localauthority.CommandPurpose)
	handler := h.localHTTPServer().Handler
	call := func(id int, operation string) (int, runtimeapi.Response) {
		data, err := json.Marshal(runtimeapi.Request{Version: 1, RequestID: fmt.Sprintf("%064x", id), Operation: operation})
		if err != nil {
			t.Error(err)
			return 0, runtimeapi.Response{}
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, request(h, http.MethodPost, runtimeapi.CommandPath, token, bytes.NewReader(data)))
		var reply runtimeapi.Response
		// The real ingress rejects a detached credential before command dispatch.
		// Its existing 401 is plain text, not a runtimeapi response envelope.
		if w.Code == http.StatusUnauthorized {
			if w.Header().Get("Content-Type") != "text/plain; charset=utf-8" || strings.Contains(w.Body.String(), token) {
				t.Error("unauthorized ingress content type or credential boundary changed")
			}
			return w.Code, reply
		}
		if json.Unmarshal(w.Body.Bytes(), &reply) != nil {
			t.Error("command response envelope changed")
		}
		return w.Code, reply
	}
	for i := 0; i < 3; i++ {
		code, reply := call(i+1, "read_cached")
		if code != http.StatusOK || reply.Mode != "headless" || reply.Status != "ok" || reply.Workspace == nil || reply.Selection != nil {
			t.Fatal("saved command did not use actual workspace", code, reply.Status)
		}
		assertUnhosted(t, *reply.Workspace)
	}
	if h.commands != nil || preferences.reads.Load() != 1 || access.reads.Load() != 1 || preferences.writes.Load()+access.writes.Load() != 0 {
		t.Fatal("cached commands performed source/storage mutations")
	}
	var stops atomic.Int32
	h.SetShutdownRequest(func() { stops.Add(1) })
	var callers sync.WaitGroup
	outcomes := make(chan int, 16)
	for i := 0; i < cap(outcomes); i++ {
		callers.Add(1)
		go func() { defer callers.Done(); code, _ := call(300, "shutdown"); outcomes <- code }()
	}
	callers.Wait()
	close(outcomes)
	var successes, duplicates int
	for code := range outcomes {
		switch code {
		case http.StatusOK:
			successes++
		case http.StatusConflict:
			duplicates++
		default:
			t.Fatal("unexpected concurrent command status", code)
		}
	}
	if successes != 1 || duplicates != 15 || stops.Load() != 1 {
		t.Fatal("host wiring created competing fences or duplicate dispatch", successes, duplicates, stops.Load())
	}
	if code, reply := call(301, "detach"); code != http.StatusOK || reply.Status != "detached" {
		t.Fatal("caller could not detach its command session", code, reply.Status)
	}
	if code, _ := call(302, "read_cached"); code != http.StatusUnauthorized {
		t.Fatal("detached caller retained command access")
	}
}

func TestUnexpectedHTTPFailureReturnsStaticErrorAndDrainsServices(t *testing.T) {
	h, _, _ := fixture(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	h.port = listener.Addr().(*net.TCPAddr).Port
	h.bindings.listen = func() (net.Listener, error) { return listener, nil }
	trace, ready := &lifecycleTrace{}, make(chan struct{})
	fakeIPC(t, h, trace, "", ready)
	done := make(chan struct{})
	var runErr error
	go func() { defer close(done); runErr = h.Run(context.Background()) }()
	wait(t, ready)
	_ = listener.Close()
	wait(t, done)
	if !errors.Is(runErr, localserver.ErrStopped) || strings.Contains(runErr.Error(), "127.0.0.1") {
		t.Fatal("native Serve detail leaked or stopped state lost", runErr)
	}
	if got := trace.snapshot(); len(got) != 8 || got[len(got)-1] != "close:bootstrap" {
		t.Fatal("unexpected HTTP failure abandoned local IPC cleanup", got)
	}
}
