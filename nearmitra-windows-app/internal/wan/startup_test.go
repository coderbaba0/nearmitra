package wan

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// All configuration, defaults and environment endpoints stay in temporary
// profiles or on this loopback fixture. Never use the owner build's endpoint.
func startupFixture(t *testing.T) (*WanService, string, *atomic.Int64, <-chan struct{}) {
	t.Helper()
	profile := t.TempDir()
	for _, key := range []string{"LOCALAPPDATA", "APPDATA", "USERPROFILE"} {
		t.Setenv(key, profile)
	}
	t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", "")
	var requests atomic.Int64
	called := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		select {
		case called <- struct{}{}:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`null`))
	}))
	t.Cleanup(server.Close)
	previousDefault := DefaultFirebaseRTDBUrl
	DefaultFirebaseRTDBUrl = server.URL
	t.Cleanup(func() { DefaultFirebaseRTDBUrl = previousDefault })
	ws := startupService(server.URL)
	t.Cleanup(ws.Shutdown)
	return ws, server.URL, &requests, called
}

func startupService(endpoint string) *WanService {
	return &WanService{
		client:         NewFirebaseClient(endpoint),
		config:         WanConfig{InternetModeEnabled: true, DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint},
		trustedDevices: make(map[string]*WanDevice), publicDevices: make(map[string]*WanDevice),
		pendingRequests: make(map[string]*WanPairRequest), stopChan: make(chan struct{}),
	}
}

func saveStartupFixture(t *testing.T, ws *WanService, cfg WanConfig) (string, []byte) {
	t.Helper()
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(ws.getAppDataDir(), "wan_config.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path, data
}

func TestInitPreservesSavedWANOffWithConfiguredEndpoints(t *testing.T) {
	for _, scenario := range []string{"saved endpoint", "compiled endpoint fallback", "environment endpoint override"} {
		t.Run(scenario, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			saved := WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint}
			wantEndpoint := endpoint
			if scenario == "compiled endpoint fallback" {
				saved.FirebaseRTDBUrl = ""
			}
			if scenario == "environment endpoint override" {
				wantEndpoint = endpoint + "/environment"
				t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", wantEndpoint)
			}
			path, before := saveStartupFixture(t, ws, saved)
			ws.Init()
			ws.mu.RLock()
			running, enabled, gotEndpoint, mode := ws.running, ws.config.InternetModeEnabled, ws.client.baseURL, ws.config.DiscoveryMode
			ws.mu.RUnlock()
			if running || enabled {
				t.Error("initialization enabled WAN despite a saved OFF preference")
			}
			if gotEndpoint != wantEndpoint || mode != ModePrivateGhost {
				t.Error("saved privacy mode or endpoint precedence changed")
			}
			// The normal presence entry point also remains inert while disabled.
			if !running {
				ws.syncPresenceImmediate()
			}
			if requests.Load() != 0 && !running {
				t.Error("disabled initialization issued a backend request")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Error("initialization rewrote the saved OFF preference")
			}
		})
	}
}

func TestInitSavedWANOnAndExplicitToggleStillOperate(t *testing.T) {
	for _, scenario := range []string{"saved ON", "explicit enable after saved OFF"} {
		t.Run(scenario, func(t *testing.T) {
			ws, endpoint, _, called := startupFixture(t)
			saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: scenario == "saved ON", DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
			ws.Init()
			if scenario == "explicit enable after saved OFF" {
				ws.SetInternetMode(true)
			}
			ws.mu.RLock()
			running, enabled := ws.running, ws.config.InternetModeEnabled
			ws.mu.RUnlock()
			if !running || !enabled {
				t.Fatal("saved or explicitly enabled WAN did not start")
			}
			select {
			case <-called:
			case <-time.After(3 * time.Second):
				t.Fatal("enabled WAN did not contact the loopback backend")
			}
			ws.SetInternetMode(false)
			restarted := startupService(endpoint)
			t.Cleanup(restarted.Shutdown)
			restarted.Init()
			restarted.mu.RLock()
			running, enabled = restarted.running, restarted.config.InternetModeEnabled
			restarted.mu.RUnlock()
			if running || enabled {
				t.Error("explicit OFF did not survive the next initialization")
			}
		})
	}
}

func TestInitFreshConfiguredBackendAndEnvironmentKeepStartupCompatibility(t *testing.T) {
	for _, scenario := range []string{"configured default", "environment only", "no endpoint"} {
		t.Run(scenario, func(t *testing.T) {
			ws, endpoint, requests, called := startupFixture(t)
			if scenario != "configured default" {
				DefaultFirebaseRTDBUrl = ""
				ws.config = WanConfig{DiscoveryMode: ModePublicRadar}
			}
			if scenario == "environment only" {
				t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", endpoint)
			}
			ws.Init()
			ws.mu.RLock()
			running, enabled, gotEndpoint := ws.running, ws.config.InternetModeEnabled, ws.client.baseURL
			ws.mu.RUnlock()
			if scenario == "no endpoint" {
				if running || enabled || gotEndpoint != "" || requests.Load() != 0 {
					t.Fatal("fresh unconfigured startup activated WAN")
				}
				return
			}
			if !running || !enabled || gotEndpoint != endpoint {
				t.Fatal("fresh explicitly configured backend startup changed")
			}
			select {
			case <-called:
			case <-time.After(3 * time.Second):
				t.Fatal("fresh configured startup did not contact loopback backend")
			}
		})
	}
}

func TestInitInvalidExistingWANPreferenceFailsClosedWithoutRewrite(t *testing.T) {
	for _, input := range []string{`not JSON`, `null`, `{}`, `{"internet_mode_enabled":null}`, `{"internet_mode_enabled":"false"}`, `{"internet_mode_enabled":true} trailing`} {
		t.Run(input, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			wantEndpoint := endpoint + "/invalid-preference-context"
			t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", wantEndpoint)
			path := filepath.Join(ws.getAppDataDir(), "wan_config.json")
			if err := os.WriteFile(path, []byte(input), 0600); err != nil {
				t.Fatal(err)
			}
			ws.Init()
			ws.mu.RLock()
			running, enabled, gotEndpoint := ws.running, ws.config.InternetModeEnabled, ws.client.baseURL
			ws.mu.RUnlock()
			if running || enabled || requests.Load() != 0 {
				t.Error("invalid saved preference activated WAN")
			}
			if gotEndpoint != wantEndpoint {
				t.Error("environment endpoint precedence changed after invalid preference")
			}
			after, err := os.ReadFile(path)
			if err != nil || string(after) != input {
				t.Error("invalid saved preference was replaced")
			}
		})
	}
}

func TestInitUnreadableExistingWANConfigPathDoesNotStart(t *testing.T) {
	ws, _, requests, _ := startupFixture(t)
	path := filepath.Join(ws.getAppDataDir(), "wan_config.json")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	ws.Init()
	ws.mu.RLock()
	running, enabled := ws.running, ws.config.InternetModeEnabled
	ws.mu.RUnlock()
	if running || enabled || requests.Load() != 0 {
		t.Error("unreadable saved preference activated WAN")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Error("unreadable existing path was replaced")
	}
}

func TestShutdownPreservesEnabledPreferenceForRestart(t *testing.T) {
	ws, endpoint, _, _ := startupFixture(t)
	path, _ := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: true, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
	ws.Init()
	before := markStartupPreference(t, path)
	ws.Shutdown()
	ws.mu.RLock()
	running, enabled, online, connected := ws.running, ws.config.InternetModeEnabled, ws.isPresenceOnline, ws.isFirebaseConnected
	ws.mu.RUnlock()
	if running || !enabled || online || connected {
		t.Fatal("shutdown did not stop runtime while preserving the enabled preference")
	}
	assertStartupPreferenceUnchanged(t, path, before)
	ws.Shutdown()
	ws.syncPresenceImmediate()
	assertStartupPreferenceUnchanged(t, path, before)
	restarted := startupService(endpoint)
	t.Cleanup(restarted.Shutdown)
	restarted.Init()
	restarted.mu.RLock()
	running, enabled = restarted.running, restarted.config.InternetModeEnabled
	restarted.mu.RUnlock()
	if !running || !enabled {
		t.Fatal("saved ON was lost after process shutdown and restart")
	}
}

func TestExplicitDisableAfterShutdownPersistsOffWhileIdle(t *testing.T) {
	ws, endpoint, _, _ := startupFixture(t)
	path, _ := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: true, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
	ws.Init()
	ws.Shutdown()
	ws.SetInternetMode(false)
	var saved WanConfig
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &saved) != nil || saved.InternetModeEnabled {
		t.Fatal("explicit disable of an idle runtime did not persist OFF")
	}
	restarted := startupService(endpoint)
	t.Cleanup(restarted.Shutdown)
	restarted.Init()
	restarted.mu.RLock()
	running, enabled := restarted.running, restarted.config.InternetModeEnabled
	restarted.mu.RUnlock()
	if running || enabled {
		t.Fatal("explicit idle OFF did not survive restart")
	}
}

func TestShutdownOffAndInvalidPreferencesIsIdempotentWithoutRewrite(t *testing.T) {
	for _, input := range []string{`{"internet_mode_enabled":false}`, `invalid preference fixture`} {
		t.Run(input, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			path := filepath.Join(ws.getAppDataDir(), "wan_config.json")
			if err := os.WriteFile(path, []byte(input), 0600); err != nil {
				t.Fatal(err)
			}
			ws.Init()
			before := markStartupPreference(t, path)
			ws.Shutdown()
			ws.Shutdown()
			assertStartupPreferenceUnchanged(t, path, before)
			ws.mu.RLock()
			running, enabled := ws.running, ws.config.InternetModeEnabled
			ws.mu.RUnlock()
			if running || enabled || requests.Load() != 0 {
				t.Fatal("idle shutdown activated WAN or changed its preference")
			}
		})
	}
}

type startupPreference struct {
	data    []byte
	modTime time.Time
}

func markStartupPreference(t *testing.T, path string) startupPreference {
	t.Helper()
	// A fixed past timestamp makes even an identical-byte rewrite observable,
	// without sleeps or relying on current filesystem timestamp resolution.
	at := time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return startupPreference{data: data, modTime: info.ModTime()}
}

func assertStartupPreferenceUnchanged(t *testing.T, path string, before startupPreference) {
	t.Helper()
	data, readErr := os.ReadFile(path)
	info, statErr := os.Stat(path)
	if readErr != nil || statErr != nil || !bytes.Equal(data, before.data) || !info.ModTime().Equal(before.modTime) {
		t.Error("process shutdown rewrote the saved WAN preference")
	}
}
