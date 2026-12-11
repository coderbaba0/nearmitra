package wan

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func wanWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("WAN fixture timed out")
		var zero T
		return zero
	}
}
func wanStop(t *testing.T, h *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); err != nil {
		t.Fatal("WAN fixture cleanup", err)
	}
}
func wanPending(t *testing.T, h *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if !errors.Is(h.Shutdown(ctx), context.DeadlineExceeded) {
		t.Fatal("pending WAN work falsely completed")
	}
}
func wanResponse(body string) *http.Response {
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func wanFixture(t *testing.T, enabled bool, transport presenceAuditTransport) (*WanService, *preferenceRepositoryFixture, *trustedRepositoryFixture) {
	t.Helper()
	profile := t.TempDir()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE"} {
		t.Setenv(key, profile)
	}
	t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", "")
	ws := startupService("https://fixture.invalid")
	prefs := &preferenceRepositoryFixture{config: WanConfig{InternetModeEnabled: enabled, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: "https://fixture.invalid"}, exists: true}
	trust := &trustedRepositoryFixture{}
	ws.preferences = prefs
	ws.trusted = trust
	ws.runtimePorts = &wanRuntimePorts{client: func(endpoint string) *FirebaseClient {
		return &FirebaseClient{baseURL: endpoint, httpClient: &http.Client{Transport: transport, Timeout: 10 * time.Second}}
	}, ticks: func(time.Duration) (<-chan time.Time, func()) { return make(chan time.Time), func() {} }, deviceID: func() string { return "fixture-pc" }}
	return ws, prefs, trust
}

func TestWANRuntimeCancelledAndDuplicateInitDoNotAdopt(t *testing.T) {
	var requests atomic.Int32
	ws, prefs, trust := wanFixture(t, false, func(*http.Request) (*http.Response, error) { requests.Add(1); return wanResponse("null"), nil })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, ctx := range []context.Context{nil, ctx} {
		if h, err := ws.InitContext(ctx); h != nil || err == nil {
			t.Fatal("invalid init accepted")
		}
	}
	if prefs.loads != 0 || trust.loads != 0 || requests.Load() != 0 {
		t.Fatal("cancelled initialization performed I/O")
	}
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	if duplicate, err := ws.InitContext(context.Background()); duplicate != nil || err != errWANBusy {
		t.Fatal("duplicate adopted root")
	}
	if err := h.Shutdown(nil); err == nil || h.ctx.Err() != nil {
		t.Fatal("invalid shutdown stopped owner")
	}
}

func TestWANRuntimeSavedOFFAndRootShutdownDoNotWriteOrProbe(t *testing.T) {
	var requests atomic.Int32
	ws, prefs, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) { requests.Add(1); return wanResponse("null"), nil })
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ws.syncPresenceImmediate()
	ws.pollIncomingRequests()
	ws.sweepPublicPresence()
	ws.syncTrustedDevices()
	if requests.Load() != 0 || len(prefs.saved) != 0 {
		t.Fatal("saved OFF probed or rewrote preference")
	}
	wanStop(t, h)
	wanStop(t, h)
	if ws.Start() != errWANStopped {
		t.Fatal("root shutdown allowed resurrection")
	}
	ws.Init()
	if requests.Load() != 0 || len(prefs.saved) != 0 || prefs.loads != 1 {
		t.Fatal("closed root initialized/probed/saved again")
	}
}

func TestWANRuntimeOnlineThenOfflineOrderingAndSavedONPreserved(t *testing.T) {
	var mu sync.Mutex
	var methods []string
	online := make(chan struct{}, 1)
	ws, prefs, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "/presence/fixture-pc.") || strings.Contains(r.URL.Path, "/public_presence/fixture-pc.") {
			mu.Lock()
			methods = append(methods, r.Method+" "+r.URL.Path)
			mu.Unlock()
			if r.Method == http.MethodPut {
				select {
				case online <- struct{}{}:
				default:
				}
			}
		}
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	wanWait(t, online)
	wanStop(t, h)
	mu.Lock()
	got := append([]string(nil), methods...)
	mu.Unlock()
	if len(got) < 3 || got[0] != "PUT /presence/fixture-pc.json" || got[len(got)-2] != "PATCH /presence/fixture-pc.json" || got[len(got)-1] != "DELETE /public_presence/fixture-pc.json" {
		t.Fatal("offline ordering/identity changed", got)
	}
	if len(prefs.saved) != 1 || !prefs.saved[0].InternetModeEnabled {
		t.Fatal("shutdown wrote durable OFF", prefs.saved)
	}
}

func TestWANRuntimeLateIncomingResultCannotPublishAndBlocksRestart(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "/pairRequests/") {
			close(entered)
			<-release
			return wanResponse(`{"old":{"status":"pending","fromDeviceId":"old-peer"}}`), nil
		}
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); wanStop(t, h) }()
	done := make(chan struct{})
	go func() { defer close(done); ws.pollIncomingRequests() }()
	wanWait(t, entered)
	wanPending(t, h)
	if err := ws.Start(); err != errWANStopped {
		t.Fatal("closed root allowed restart", err)
	}
	unblock()
	wanWait(t, done)
	wanStop(t, h)
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if len(ws.pendingRequests) != 0 {
		t.Fatal("old request published after stop")
	}
}

func TestWANRuntimeCooperativeRequestSeesCancellation(t *testing.T) {
	entered, cancelled := make(chan struct{}), make(chan struct{})
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPut {
			close(entered)
			<-r.Context().Done()
			close(cancelled)
			return nil, r.Context().Err()
		}
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	wanWait(t, entered)
	wanStop(t, h)
	wanWait(t, cancelled)
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if ws.isPresenceOnline || ws.running {
		t.Fatal("cancelled presence shown active")
	}
}

func TestWANRuntimeModeRefreshCoalescesWithoutExtraWorkers(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	var online atomic.Int32
	var ticks atomic.Int32
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/presence/") {
			if online.Add(1) == 1 {
				close(entered)
				<-release
			}
		}
		return wanResponse("null"), nil
	})
	ws.runtimePorts.ticks = func(time.Duration) (<-chan time.Time, func()) { ticks.Add(1); return make(chan time.Time), func() {} }
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); wanStop(t, h) }()
	wanWait(t, entered)
	for i := 0; i < 100; i++ {
		if err := ws.SetDiscoveryMode(ModePrivateGhost); err != nil {
			t.Fatal(err)
		}
	}
	r := ws.activeRun.Load()
	if len(r.mode) != 1 {
		t.Fatal("unbounded or missing coalesced mode work")
	}
	unblock()
	deadline := time.Now().Add(time.Second)
	for online.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	wanStop(t, h)
	if online.Load() != 2 || ticks.Load() != 4 {
		t.Fatal("mode refresh duplicated workers/requests", online.Load(), ticks.Load())
	}
}

func TestWANRuntimeEnabledChildRestartKeepsOldCleanupBeforeNewPresence(t *testing.T) {
	var mu sync.Mutex
	var events []string
	online := make(chan struct{}, 2)
	ws, prefs, _ := wanFixture(t, false, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPut || r.Method == http.MethodPatch {
			mu.Lock()
			events = append(events, r.Method)
			mu.Unlock()
			if r.Method == http.MethodPut {
				online <- struct{}{}
			}
		}
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	if err := ws.Start(); err != nil {
		t.Fatal(err)
	}
	wanWait(t, online)
	old := ws.activeRun.Load()
	if err := ws.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := ws.Start(); err != nil {
		t.Fatal(err)
	}
	wanWait(t, online)
	current := ws.activeRun.Load()
	old.cancel()
	if current == old || current.ctx.Err() != nil {
		t.Fatal("old child replaced/cancelled successor")
	}
	wanStop(t, h)
	mu.Lock()
	defer mu.Unlock()
	if !reflect.DeepEqual(events, []string{"PUT", "PATCH", "PUT", "PATCH"}) {
		t.Fatal("cleanup overlapped successor", events)
	}
	if len(prefs.saved) != 3 || !prefs.saved[0].InternetModeEnabled || prefs.saved[1].InternetModeEnabled || !prefs.saved[2].InternetModeEnabled {
		t.Fatal("durable ON/OFF policy", prefs.saved)
	}
}

func TestWANRuntimeCapturedClientAndDeviceIDSurviveConfigurationEdits(t *testing.T) {
	var got []string
	var mu sync.Mutex
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		got = append(got, r.URL.Host+" "+r.URL.Path)
		mu.Unlock()
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	ws.mu.Lock()
	ws.client = &FirebaseClient{baseURL: "https://replacement.invalid", httpClient: &http.Client{Transport: presenceAuditTransport(func(*http.Request) (*http.Response, error) {
		t.Error("run used replacement client")
		return wanResponse("null"), nil
	})}}
	ws.mu.Unlock()
	ws.runtimePorts.deviceID = func() string { return "replacement" } // No new run can be admitted during root shutdown.
	wanStop(t, h)
	mu.Lock()
	defer mu.Unlock()
	for _, request := range got {
		if strings.Contains(request, "replacement") {
			t.Fatal("old cleanup used new identity/client")
		}
	}
}

func TestWANRuntimeThousandSavedOFFLifecycles(t *testing.T) {
	for i := 0; i < 1000; i++ {
		ws, _, _ := wanFixtureNoProfile()
		h, err := ws.InitContext(context.Background())
		if err != nil {
			t.Fatal(i, err)
		}
		wanStop(t, h)
	}
	t.Log("1000 saved-OFF service cycles; zero backend or native provider calls")
}
func wanFixtureNoProfile() (*WanService, *preferenceRepositoryFixture, *trustedRepositoryFixture) {
	ws := startupService("https://fixture.invalid")
	p := &preferenceRepositoryFixture{exists: true, config: WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: "https://fixture.invalid"}}
	tr := &trustedRepositoryFixture{}
	ws.preferences = p
	ws.trusted = tr
	ws.runtimePorts = &wanRuntimePorts{client: func(s string) *FirebaseClient {
		return &FirebaseClient{baseURL: s, httpClient: &http.Client{Transport: presenceAuditTransport(func(*http.Request) (*http.Response, error) { return nil, errors.New("unexpected fixture request") })}}
	}}
	return ws, p, tr
}

func TestWANRuntimePublicResultAfterPrivacyChangeIsDiscarded(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	var block atomic.Bool
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet && r.URL.Path == "/public_presence.json" && block.Load() {
			close(entered)
			<-release
			data, _ := json.Marshal(map[string]any{"peer": map[string]any{"online": true, "platform": "android", "deviceName": "fixture"}})
			return wanResponse(string(data)), nil
		}
		return wanResponse("null"), nil
	})
	ready := make(chan struct{}, 4)
	ws.runtimePorts.ticks = func(time.Duration) (<-chan time.Time, func()) {
		ready <- struct{}{}
		return make(chan time.Time), func() {}
	}
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); wanStop(t, h) }()
	for i := 0; i < 4; i++ {
		wanWait(t, ready)
	}
	// Wait for the initial trust job before installing the one-shot response.
	ws.mu.Lock()
	ws.config.DiscoveryMode = ModePublicRadar
	ws.mu.Unlock()
	block.Store(true)
	done := make(chan struct{})
	go func() { defer close(done); ws.sweepPublicPresence() }()
	wanWait(t, entered)
	ws.mu.Lock()
	ws.config.DiscoveryMode = ModePrivateGhost
	ws.mu.Unlock()
	unblock()
	wanWait(t, done)
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if len(ws.publicDevices) != 0 {
		t.Fatal("privacy changed while fetch still published public peers")
	}
}

func TestWANRuntimeManagedLoopbackHTTPShutdown(t *testing.T) {
	var calls atomic.Int32
	online := make(chan struct{}, 1)
	var offline atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/presence/") {
			select {
			case online <- struct{}{}:
			default:
			}
		}
		if r.Method == http.MethodPatch && strings.Contains(r.URL.Path, "/presence/") {
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["online"] != false {
				t.Error("offline payload changed")
			}
			offline.Store(true)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, "null")
	}))
	defer server.Close()
	ws, prefs, _ := wanFixture(t, true, func(*http.Request) (*http.Response, error) {
		t.Error("unused fixture transport")
		return wanResponse("null"), nil
	})
	prefs.config.FirebaseRTDBUrl = server.URL
	ws.runtimePorts.client = NewFirebaseClient // Actual Windows net/http -> ephemeral loopback server.
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	wanWait(t, online)
	wanStop(t, h)
	before := calls.Load()
	wanStop(t, h)
	if !offline.Load() || before < 3 || calls.Load() != before || len(prefs.saved) != 1 || !prefs.saved[0].InternetModeEnabled {
		t.Fatal("managed HTTP cleanup/preference changed")
	}
	ws.syncTrustedDevices()
	ws.syncPresenceImmediate()
	if calls.Load() != before {
		t.Fatal("closed managed facade contacted backend")
	}
}
