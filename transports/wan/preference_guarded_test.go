package wan

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
)

type guardedPreferenceStore struct {
	read       localfile.ReadResult
	readErr    error
	result     localfile.WriteResult
	reads      int
	writes     [][]byte
	beforeSave func()
}

func (s *guardedPreferenceStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.read, s.readErr
}

func (s *guardedPreferenceStore) Write(data []byte) localfile.WriteResult {
	if s.beforeSave != nil {
		s.beforeSave()
	}
	s.writes = append(s.writes, bytes.Clone(data))
	return s.result
}

func bindGuardedPreference(t *testing.T, ws *WanService, store localfile.Store) *int {
	t.Helper()
	path := filepath.Join(t.TempDir(), "not-created", "wan_config.json")
	calls := new(int)
	if err := ws.ConfigurePreferenceStore(path, func(got string) (localfile.Store, error) {
		(*calls)++
		if got != path {
			t.Error("configured preference factory received another path")
		}
		return store, nil
	}); err != nil {
		t.Fatal("cannot bind generated guarded preference store")
	}
	if *calls != 0 {
		t.Fatal("binding performed storage I/O before the owner loaded or saved")
	}
	if _, err := os.Lstat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatal("binding created a preference directory")
	}
	return calls
}

func TestGuardedPreferenceReadCompatibilityAndStickyFailure(t *testing.T) {
	if PreferenceMaxBytes != 8<<20 {
		t.Fatal("WAN preference byte ceiling differs from the approved 8 MiB")
	}
	for _, tc := range []struct {
		name, body string
		absent     bool
		readErr    bool
		valid      bool
	}{
		{name: "first use", absent: true, valid: true},
		{name: "minimal off", body: `{"internet_mode_enabled":false}`, valid: true},
		{name: "saved on", body: `{"internet_mode_enabled":true,"discovery_mode":"pinOnly","firebase_rtdb_url":"https://saved.invalid"}`, valid: true},
		{name: "unknown and duplicate fields", body: `{"internet_mode_enabled":true,"internet_mode_enabled":false,"discovery_mode":"future-mode","future":{"v":1}}`, valid: true},
		{name: "exact limit", body: `{"internet_mode_enabled":false}` + strings.Repeat(" ", int(PreferenceMaxBytes)-len(`{"internet_mode_enabled":false}`)), valid: true},
		{name: "over limit", body: `{"internet_mode_enabled":false}` + strings.Repeat(" ", int(PreferenceMaxBytes)+1-len(`{"internet_mode_enabled":false}`))},
		{name: "empty"}, {name: "malformed", body: `{"internet_mode_enabled":false`},
		{name: "null", body: `null`}, {name: "missing required", body: `{}`},
		{name: "null required", body: `{"internet_mode_enabled":null}`},
		{name: "wrong boolean type", body: `{"internet_mode_enabled":"false"}`},
		{name: "later field type error", body: `{"internet_mode_enabled":true,"discovery_mode":42}`},
		{name: "trailing value", body: `{"internet_mode_enabled":false} {}`},
		{name: "partial value with read error", body: `{"internet_mode_enabled":true}`, readErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			store := &guardedPreferenceStore{read: localfile.ReadResult{Data: []byte(tc.body), Exists: !tc.absent}, result: localfile.WriteResult{Outcome: localfile.Committed}}
			if tc.readErr {
				store.readErr = errors.New("private generated read detail")
			}
			calls := bindGuardedPreference(t, ws, store)
			before := ws.config
			loaded, err := ws.loadConfig()
			if tc.valid {
				if err != nil || loaded == tc.absent || store.reads != 1 || *calls != 1 || len(store.writes) != 0 {
					t.Fatal("guarded owner changed valid read or first-use semantics")
				}
				want := before
				if !tc.absent {
					// Decode into a zero value, as the existing file adapter does.
					want = WanConfig{}
					if json.Unmarshal([]byte(tc.body), &want) != nil {
						t.Fatal("invalid test oracle")
					}
					if want.DiscoveryMode == "" {
						want.DiscoveryMode = ModePublicRadar
					}
					if want.FirebaseRTDBUrl == "" {
						want.FirebaseRTDBUrl = DefaultFirebaseRTDBUrl
					}
				}
				if ws.config != want || ws.running || requests.Load() != 0 {
					t.Fatal("read published different preferences or started a WAN worker")
				}
				return
			}
			if err != ErrPreference || loaded || ws.config != before || ws.running || requests.Load() != 0 {
				t.Fatal("failed guarded read published a partial value or started WAN")
			}
			store.readErr, store.read = nil, localfile.ReadResult{}
			if _, err := ws.loadConfig(); err != ErrPreference || ws.Start() != ErrPreference || ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference || ws.Stop() != ErrPreference {
				t.Fatal("failed preference owner did not retain its fail-closed state")
			}
			ws.Shutdown()
			if store.reads != 1 || len(store.writes) != 0 || *calls != 1 || ws.running || ws.config.InternetModeEnabled || ws.config.DiscoveryMode != ModePrivateGhost || requests.Load() != 0 {
				t.Fatal("failure retried storage, reset privacy, or opened WAN")
			}
		})
	}
}

func TestGuardedPreferenceExactWriteAndPublicationOutcomes(t *testing.T) {
	private := errors.New("private generated native failure with saved content")
	for _, tc := range []struct {
		name    string
		result  localfile.WriteResult
		accept  bool
		warning bool
	}{
		{name: "committed", result: localfile.WriteResult{Outcome: localfile.Committed}, accept: true},
		{name: "committed cleanup warning", result: localfile.WriteResult{Outcome: localfile.Committed, Warning: private}, accept: true, warning: true},
		{name: "not committed", result: localfile.WriteResult{Outcome: localfile.NotCommitted, Err: private}},
		{name: "empty not committed", result: localfile.WriteResult{Outcome: localfile.NotCommitted}},
		{name: "recovery required", result: localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: private}},
		{name: "contradictory commit", result: localfile.WriteResult{Outcome: localfile.Committed, Err: private}},
		{name: "unknown outcome", result: localfile.WriteResult{Outcome: localfile.Outcome(255)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			cfg := WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint}
			body, _ := json.Marshal(cfg)
			store := &guardedPreferenceStore{read: localfile.ReadResult{Data: body, Exists: true}, result: tc.result}
			bindGuardedPreference(t, ws, store)
			if _, err := ws.loadConfig(); err != nil {
				t.Fatal("cannot load generated OFF preference")
			}
			store.beforeSave = func() {
				if ws.running || requests.Load() != 0 {
					t.Error("WAN workers started before storage established publication")
				}
			}
			err := ws.SetDiscoveryMode(ModePrivateGhost)
			if (err == nil) != tc.accept || err != nil && err != ErrPreference || ws.config.DiscoveryMode != ModePrivateGhost || ws.running || requests.Load() != 0 || len(store.writes) != 1 {
				t.Fatal("service confused publication outcome with runtime privacy")
			}
			cfg.DiscoveryMode = ModePrivateGhost
			want, _ := json.MarshalIndent(cfg, "", "  ")
			if !bytes.Equal(store.writes[0], want) {
				t.Fatal("guarded writer changed the existing three-field JSON bytes")
			}
			state := ws.GetState()
			if (state.PreferenceWarning != "") != tc.warning {
				t.Fatal("committed cleanup warning was hidden or fabricated")
			}
			visible, _ := json.Marshal(state)
			if bytes.Contains(visible, []byte("private generated")) || bytes.Contains(visible, []byte("saved content")) {
				t.Fatal("state exposed raw store error details")
			}
			if tc.accept && !tc.warning {
				if ws.Stop() != nil || len(store.writes) != 2 {
					t.Fatal("healthy committed owner was incorrectly blocked")
				}
			} else {
				store.result = localfile.WriteResult{Outcome: localfile.Committed}
				if ws.Stop() != ErrPreference || ws.Start() != ErrPreference || ws.SetDiscoveryMode(ModePinOnly) != ErrPreference || len(store.writes) != 1 || ws.config.InternetModeEnabled || ws.config.DiscoveryMode != ModePinOnly {
					t.Fatal("uncertain or warning owner retried publication or reverted OFF/privacy")
				}
			}
			ws.Shutdown()
		})
	}
}

func TestGuardedPreferenceFailedOnAndOffPreserveRuntimeSafety(t *testing.T) {
	for _, action := range []string{"ON", "OFF", "privacy"} {
		t.Run(action, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			cfg := WanConfig{InternetModeEnabled: action != "ON", DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint}
			body, _ := json.Marshal(cfg)
			store := &guardedPreferenceStore{read: localfile.ReadResult{Data: body, Exists: true}, result: localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: errors.New("private uncertain fixture")}}
			bindGuardedPreference(t, ws, store)
			if _, err := ws.loadConfig(); err != nil {
				t.Fatal("cannot load generated preferences")
			}
			var err error
			switch action {
			case "ON":
				store.beforeSave = func() {
					if ws.running || requests.Load() != 0 {
						t.Error("ON started workers before its write result")
					}
				}
				err = ws.Start()
			case "OFF":
				err = ws.Stop()
			case "privacy":
				err = ws.SetDiscoveryMode(ModePrivateGhost)
			}
			if err != ErrPreference || len(store.writes) != 1 || ws.running || requests.Load() != 0 || action != "privacy" && ws.config.InternetModeEnabled || action == "privacy" && ws.config.DiscoveryMode != ModePrivateGhost {
				t.Fatal("failed publication activated workers or undid the runtime safety choice")
			}
			var saved WanConfig
			if json.Unmarshal(store.writes[0], &saved) != nil || saved.InternetModeEnabled != (action != "OFF") {
				t.Fatal("operation saved a different ON/OFF candidate")
			}
			if ws.Start() != ErrPreference || ws.Stop() != ErrPreference || len(store.writes) != 1 || requests.Load() != 0 {
				t.Fatal("failed publication was retried through another operation")
			}
		})
	}
}

func TestGuardedPreferenceCommittedWarningStartsOnlyAfterPublicationAndCanStop(t *testing.T) {
	ws, endpoint, requests, called := startupFixture(t)
	body, _ := json.Marshal(WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
	store := &guardedPreferenceStore{
		read:   localfile.ReadResult{Data: body, Exists: true},
		result: localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("private generated cleanup details")},
	}
	bindGuardedPreference(t, ws, store)
	if _, err := ws.loadConfig(); err != nil {
		t.Fatal("cannot load generated OFF preference")
	}
	store.beforeSave = func() {
		if ws.running || requests.Load() != 0 {
			t.Error("WAN workers started before confirmed publication")
		}
	}
	if err := ws.Start(); err != nil {
		t.Fatal("confirmed publication with cleanup warning was reported as noncommit")
	}
	ws.mu.RLock()
	running, enabled, stop := ws.running, ws.config.InternetModeEnabled, ws.stopChan
	ws.mu.RUnlock()
	state := ws.GetState()
	if !running || !enabled || len(store.writes) != 1 || state.PreferenceWarning != preferenceCleanupWarning || state.PreferenceError != "" {
		t.Fatal("confirmed ON publication did not preserve runtime choice and static warning")
	}
	select {
	case <-called:
	case <-time.After(3 * time.Second):
		t.Fatal("confirmed ON publication did not start the loopback-only WAN fixture")
	}
	if err := ws.Stop(); err != ErrPreference {
		t.Fatal("blocked cleanup owner reported a durable OFF publication")
	}
	ws.mu.RLock()
	running, enabled = ws.running, ws.config.InternetModeEnabled
	ws.mu.RUnlock()
	select {
	case <-stop:
	default:
		t.Fatal("failed durable OFF did not terminate the runtime workers")
	}
	if running || enabled || len(store.writes) != 1 || ws.Start() != ErrPreference || ws.SetDiscoveryMode(ModePinOnly) != ErrPreference {
		t.Fatal("cleanup warning retried storage, kept WAN running, or reset runtime safety")
	}
	visible, _ := json.Marshal(ws.GetState())
	if bytes.Contains(visible, []byte("private generated cleanup")) {
		t.Fatal("WAN state exposed private cleanup details")
	}
}

func TestGuardedPreferenceBindingIsOneShotAndCannotResetUsedOwner(t *testing.T) {
	for _, used := range []string{"bound", "loaded", "saved", "initialized"} {
		t.Run(used, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			if used == "bound" {
				bindGuardedPreference(t, ws, &guardedPreferenceStore{})
			} else if used == "loaded" {
				_, _ = ws.loadConfig()
			} else if used == "saved" {
				_ = ws.Stop()
			} else {
				saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, FirebaseRTDBUrl: endpoint})
				ws.Init()
			}
			called := 0
			if err := ws.ConfigurePreferenceStore(filepath.Join(t.TempDir(), "other.json"), func(string) (localfile.Store, error) {
				called++
				return &guardedPreferenceStore{}, nil
			}); err == nil || called != 0 || ws.running || requests.Load() != 0 {
				t.Fatal("late or repeated binding reset the repository owner")
			}
		})
	}
}

func TestGuardedPreferenceInvalidFactoryFailsClosedWithoutLegacyFallback(t *testing.T) {
	for _, scenario := range []string{"empty path", "nil factory", "factory error", "nil store"} {
		t.Run(scenario, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			legacy, before := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: true, FirebaseRTDBUrl: endpoint})
			path := filepath.Join(t.TempDir(), "guarded.json")
			calls := 0
			factory := func(string) (localfile.Store, error) {
				calls++
				if scenario == "factory error" {
					return nil, errors.New("private factory path and credentials")
				}
				return nil, nil
			}
			if scenario == "empty path" {
				path = ""
			}
			if scenario == "nil factory" {
				factory = nil
			}
			_ = ws.ConfigurePreferenceStore(path, factory)
			ws.Init()
			if ws.running || ws.config.InternetModeEnabled || requests.Load() != 0 || ws.Start() != ErrPreference || ws.Stop() != ErrPreference || ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference {
				t.Fatal("invalid binding fell back to legacy saved ON or enabled WAN")
			}
			if _, err := ws.loadConfig(); err != ErrPreference || calls > 1 {
				t.Fatal("invalid factory was retried or the failure cleared")
			}
			after, err := os.ReadFile(legacy)
			if err != nil || !bytes.Equal(after, before) {
				t.Fatal("guarded factory failure changed the unrelated legacy preference")
			}
		})
	}
}
