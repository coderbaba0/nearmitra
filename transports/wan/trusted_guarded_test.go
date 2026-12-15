package wan

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
)

type guardedTrustedFixtureStore struct {
	read       localfile.ReadResult
	readErr    error
	result     localfile.WriteResult
	reads      int
	writes     [][]byte
	beforeSave func()
}

func (s *guardedTrustedFixtureStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.read, s.readErr
}

func (s *guardedTrustedFixtureStore) Write(data []byte) localfile.WriteResult {
	if s.beforeSave != nil {
		s.beforeSave()
	}
	s.writes = append(s.writes, bytes.Clone(data))
	return s.result
}

func bindGuardedTrustedFixture(t *testing.T, ws *WanService, store localfile.Store) *int {
	t.Helper()
	path := filepath.Join(t.TempDir(), "not-created", "wan_trusted.json")
	calls := new(int)
	if err := ws.ConfigureTrustedStore(path, func(got string) (localfile.Store, error) {
		(*calls)++
		if got != path {
			t.Error("trusted factory received a different configured path")
		}
		return store, nil
	}); err != nil {
		t.Fatal("cannot bind generated trusted store")
	}
	if *calls != 0 {
		t.Fatal("trusted-store binding performed I/O")
	}
	if _, err := os.Lstat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatal("trusted-store binding created a directory")
	}
	return calls
}

func assertTrustedFixtureHealthPrivate(t *testing.T, ws *WanService, wantError, wantWarning bool) {
	t.Helper()
	errText, warning := ws.TrustedStorageHealth()
	if (errText != "") != wantError || (warning != "") != wantWarning {
		t.Fatal("trusted storage health confused a failure, warning or healthy result")
	}
	for _, text := range []string{errText, warning} {
		if strings.Contains(text, "secret-store-fixture") || strings.Contains(text, "C:/private/generated") || strings.ContainsAny(text, "\r\n") {
			t.Fatal("trusted storage health exposed raw provider data")
		}
	}
	state := ws.GetState()
	if state.TrustedStorageError != errText || state.TrustedStorageWarning != warning || state.PreferenceError != "" || state.PreferenceWarning != "" {
		t.Fatal("trusted health was omitted or confused with preference storage health")
	}
	encoded, err := json.Marshal(state)
	var fields map[string]json.RawMessage
	if err != nil || json.Unmarshal(encoded, &fields) != nil || (fields["trusted_storage_error"] != nil) != wantError || (fields["trusted_storage_warning"] != nil) != wantWarning {
		t.Fatal("healthy state added diagnostics or unhealthy state omitted them")
	}
}

func TestGuardedTrustedReadCompatibilityAndStickyFailure(t *testing.T) {
	if TrustedMaxBytes != 8<<20 {
		t.Fatal("trusted store ceiling differs from the approved 8 MiB")
	}
	for _, fixture := range []struct {
		name, body string
		absent     bool
		readErr    bool
		valid      bool
	}{
		{name: "first use", absent: true, valid: true},
		{name: "top level null", body: "null", valid: true},
		{name: "empty array", body: "[]", valid: true},
		{name: "last duplicate and unknown fields", body: `[{"id":"same","name":"first","is_online":true},{"id":"new","future":7},{"id":"same","name":"last","is_trusted":false}]`, valid: true},
		{name: "exact limit", body: "[]" + strings.Repeat(" ", int(TrustedMaxBytes)-2), valid: true},
		{name: "over limit", body: "[]" + strings.Repeat(" ", int(TrustedMaxBytes)-1)},
		{name: "empty"},
		{name: "malformed", body: "["},
		{name: "wrong top level", body: "{}"},
		{name: "null first", body: `[null,{"id":"prefix"}]`},
		{name: "null after prefix", body: `[{"id":"prefix"},null]`},
		{name: "type error after prefix", body: `[{"id":"prefix"},{"id":42}]`},
		{name: "trailing value", body: "[]{}"},
		{name: "partial read error", body: `[{"id":"prefix"}]`, readErr: true},
		{name: "data claims absence", body: "[]", absent: true},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			store := &guardedTrustedFixtureStore{read: localfile.ReadResult{Data: []byte(fixture.body), Exists: !fixture.absent}, result: localfile.WriteResult{Outcome: localfile.Committed}}
			if fixture.readErr {
				store.readErr = errors.New("secret-store-fixture C:/private/generated read fault")
			}
			calls := bindGuardedTrustedFixture(t, ws, store)
			cached := trustedRepositoryDevice("cached", "retain cached flags")
			before := *cached
			ws.trustedDevices[cached.ID] = cached
			beforeConfig := ws.config
			ws.loadTrustedDevices()
			if store.reads != 1 || *calls != 1 || len(store.writes) != 0 || ws.preferenceErr != nil || ws.running || requests.Load() != 0 || ws.config != beforeConfig {
				t.Fatal("trusted load repeated I/O, changed preference/runtime state, or started WAN")
			}
			if ws.trustedDevices[cached.ID] != cached || *cached != before {
				t.Fatal("trusted load cleared or normalized an unrelated cached peer")
			}
			for range 3 {
				assertTrustedFixtureHealthPrivate(t, ws, !fixture.valid, false)
			}
			if store.reads != 1 || *calls != 1 || len(store.writes) != 0 || requests.Load() != 0 {
				t.Fatal("read-only trusted health queries performed file or backend I/O")
			}
			if fixture.valid {
				want := map[string]WanDevice{cached.ID: before}
				if !fixture.absent {
					var rows []*WanDevice
					if json.Unmarshal([]byte(fixture.body), &rows) != nil {
						t.Fatal("invalid valid-load oracle")
					}
					for _, row := range rows {
						copy := *row
						copy.IsTrusted, copy.IsOnline = true, false
						want[row.ID] = copy
					}
				}
				if len(ws.trustedDevices) != len(want) {
					t.Fatal("valid trusted load changed merge or duplicate behavior")
				}
				for id, row := range want {
					if got := ws.trustedDevices[id]; got == nil || !reflect.DeepEqual(*got, row) {
						t.Fatal("valid trusted load changed saved fields or normalization")
					}
				}
				store.read = localfile.ReadResult{Exists: true, Data: []byte(`[{"id":"later"}]`)}
				ws.loadTrustedDevices()
				if store.reads != 2 || *calls != 1 || ws.trustedDevices["later"] == nil {
					t.Fatal("healthy explicit reread recreated the store or changed merge semantics")
				}
				return
			}
			if len(ws.trustedDevices) != 1 || ws.trustedDevices["prefix"] != nil {
				t.Fatal("failed trusted load published a usable prefix")
			}
			store.readErr, store.read = nil, localfile.ReadResult{}
			ws.loadTrustedDevices()
			added := trustedRepositoryDevice("runtime-only", "current session choice")
			ws.AddTrustedDevice(added)
			if store.reads != 1 || *calls != 1 || len(store.writes) != 0 || ws.trustedDevices[added.ID] != added || !added.IsTrusted || requests.Load() != 0 {
				t.Fatal("blocked trusted owner retried storage or changed RAM-first admission")
			}
		})
	}
}

func TestGuardedTrustedPublicationOutcomesAndRAMRemoval(t *testing.T) {
	private := errors.New("secret-store-fixture C:/private/generated native outcome")
	for _, fixture := range []struct {
		name    string
		result  localfile.WriteResult
		accept  bool
		warning bool
	}{
		{name: "committed", result: localfile.WriteResult{Outcome: localfile.Committed}, accept: true},
		{name: "committed warning", result: localfile.WriteResult{Outcome: localfile.Committed, Warning: private}, accept: true, warning: true},
		{name: "not committed", result: localfile.WriteResult{Outcome: localfile.NotCommitted, Err: private}},
		{name: "empty failure", result: localfile.WriteResult{Outcome: localfile.NotCommitted}},
		{name: "recovery required", result: localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: private}},
		{name: "contradictory commit", result: localfile.WriteResult{Outcome: localfile.Committed, Err: private}},
		{name: "unknown outcome", result: localfile.WriteResult{Outcome: localfile.Outcome(255)}},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			store := &guardedTrustedFixtureStore{read: localfile.ReadResult{Exists: true, Data: []byte("[]")}, result: fixture.result}
			bindGuardedTrustedFixture(t, ws, store)
			ws.loadTrustedDevices()
			incoming := trustedRepositoryDevice("added", "reported peer")
			ws.publicDevices[incoming.ID] = incoming
			store.beforeSave = func() {
				if ws.trustedDevices[incoming.ID] != incoming || !incoming.IsTrusted || ws.publicDevices[incoming.ID] != nil || ws.running || requests.Load() != 0 {
					t.Error("trusted save changed RAM-first admission or started a worker")
				}
			}
			ws.AddTrustedDevice(incoming)
			if len(store.writes) != 1 {
				t.Fatal("one admission did not make exactly one saved-list attempt")
			}
			want, _ := json.MarshalIndent([]*WanDevice{incoming}, "", "  ")
			if !bytes.Equal(store.writes[0], want) {
				t.Fatal("guarded trusted save changed existing JSON fields or indentation")
			}
			assertTrustedFixtureHealthPrivate(t, ws, !fixture.accept, fixture.warning)
			store.beforeSave = nil
			store.result = localfile.WriteResult{Outcome: localfile.Committed}
			ws.RemoveTrustedDevice(incoming.ID)
			if ws.trustedDevices[incoming.ID] != nil || requests.Load() != 2 {
				t.Fatal("trusted removal changed immediate RAM removal or the two remote deletion attempts")
			}
			wantWrites := 1
			if fixture.accept && !fixture.warning {
				wantWrites = 2
			}
			if len(store.writes) != wantWrites || ws.preferenceErr != nil || ws.running {
				t.Fatal("blocked trusted owner retried publication or poisoned independent WAN preferences")
			}
			if fixture.accept && !fixture.warning {
				if string(store.writes[1]) != "[]" {
					t.Fatal("empty trusted map no longer persists an empty array")
				}
				assertTrustedFixtureHealthPrivate(t, ws, false, false)
			} else {
				assertTrustedFixtureHealthPrivate(t, ws, true, fixture.warning)
			}
		})
	}
}

func TestGuardedTrustedInvalidCandidatesStopBeforeWrite(t *testing.T) {
	for _, kind := range []string{"nil row", "invalid timestamp", "encoded expansion"} {
		t.Run(kind, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			store := &guardedTrustedFixtureStore{read: localfile.ReadResult{Exists: true, Data: []byte("[]")}, result: localfile.WriteResult{Outcome: localfile.Committed}}
			bindGuardedTrustedFixture(t, ws, store)
			ws.loadTrustedDevices()
			row := trustedRepositoryDevice("candidate", "candidate")
			switch kind {
			case "nil row":
				ws.trustedDevices["legacy-null"] = nil
			case "invalid timestamp":
				row.LastSeen = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
			case "encoded expansion":
				row.Name = strings.Repeat("<", int(TrustedMaxBytes)/6+1)
			}
			ws.AddTrustedDevice(row)
			errText, _ := ws.TrustedStorageHealth()
			if errText == "" || len(store.writes) != 0 || store.reads != 1 || ws.trustedDevices[row.ID] != row || ws.preferenceErr != nil || requests.Load() != 0 {
				t.Fatal("invalid or oversized candidate reached publication or lost the current-session choice")
			}
			delete(ws.trustedDevices, "legacy-null")
			row.Name, row.LastSeen = "now serializable", time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
			ws.AddTrustedDevice(row)
			if len(store.writes) != 0 || store.reads != 1 {
				t.Fatal("failed trusted owner automatically retried a repaired candidate")
			}
		})
	}
}

func TestGuardedTrustedBindingCannotReplaceUsedOwner(t *testing.T) {
	for _, used := range []string{"bound", "loaded", "saved", "initialized"} {
		t.Run(used, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			switch used {
			case "bound":
				bindGuardedTrustedFixture(t, ws, &guardedTrustedFixtureStore{})
			case "loaded":
				ws.loadTrustedDevices()
			case "saved":
				ws.AddTrustedDevice(trustedRepositoryDevice("legacy", "saved before binding"))
			case "initialized":
				saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, FirebaseRTDBUrl: endpoint})
				ws.Init()
			}
			called := 0
			if err := ws.ConfigureTrustedStore(filepath.Join(t.TempDir(), "other.json"), func(string) (localfile.Store, error) {
				called++
				return &guardedTrustedFixtureStore{}, nil
			}); err == nil || called != 0 || ws.running || requests.Load() != 0 {
				t.Fatal("late or repeated trusted-store binding reset the owner")
			}
		})
	}
}

func TestGuardedTrustedPrematureSaveLatchesWithoutInitializingStorage(t *testing.T) {
	ws, _, requests, _ := startupFixture(t)
	store := &guardedTrustedFixtureStore{result: localfile.WriteResult{Outcome: localfile.Committed}}
	calls := bindGuardedTrustedFixture(t, ws, store)
	beforeConfig := ws.config
	peer := trustedRepositoryDevice("before-init", "current-session peer")
	ws.AddTrustedDevice(peer) // A save before the initial read cannot establish a revision.
	for range 3 {
		assertTrustedFixtureHealthPrivate(t, ws, true, false)
	}
	ws.loadTrustedDevices()
	if *calls != 0 || store.reads != 0 || len(store.writes) != 0 || ws.trustedDevices[peer.ID] != peer || !peer.IsTrusted || ws.config != beforeConfig || ws.preferenceErr != nil || ws.running || requests.Load() != 0 {
		t.Fatal("a failed premature save was retried by a later load/health query or changed RAM/backend policy")
	}
}

func TestGuardedTrustedInvalidFactoryNeverFallsBack(t *testing.T) {
	for _, kind := range []string{"empty path", "nil factory", "factory error", "nil store"} {
		t.Run(kind, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			legacy := filepath.Join(ws.getAppDataDir(), "wan_trusted.json")
			before := []byte(`[{"id":"legacy-file","name":"must remain unchanged"}]`)
			if err := os.WriteFile(legacy, before, 0600); err != nil {
				t.Fatal("cannot prepare generated legacy fallback sentinel")
			}
			path := filepath.Join(t.TempDir(), "guarded.json")
			calls := 0
			factory := func(string) (localfile.Store, error) {
				calls++
				if kind == "factory error" {
					return nil, errors.New("secret-store-fixture C:/private/generated factory error")
				}
				return nil, nil
			}
			if kind == "empty path" {
				path = ""
			}
			if kind == "nil factory" {
				factory = nil
			}
			if ws.ConfigureTrustedStore(path, factory) != nil {
				t.Fatal("cannot bind invalid generated configuration for fail-closed load")
			}
			ws.loadTrustedDevices()
			assertTrustedFixtureHealthPrivate(t, ws, true, false)
			ws.loadTrustedDevices()
			added := trustedRepositoryDevice("ram-only", "current-session peer")
			ws.AddTrustedDevice(added)
			if ws.trustedDevices[added.ID] != added || ws.trustedDevices["legacy-file"] != nil || calls > 1 || ws.preferenceErr != nil || ws.running || requests.Load() != 0 {
				t.Fatal("invalid binding selected legacy trust, retried initialization or changed RAM-first behavior")
			}
			after, err := os.ReadFile(legacy)
			if err != nil || !bytes.Equal(after, before) {
				t.Fatal("guarded trust failure changed unrelated legacy bytes")
			}
			if err := ws.SetDiscoveryMode(ModePrivateGhost); err != nil || ws.preferenceErr != nil {
				t.Fatal("trusted failure blocked an independent WAN preference save")
			}
		})
	}
}

func TestGuardedTrustedFailureDoesNotDisableConfiguredWAN(t *testing.T) {
	ws, endpoint, _, called := startupFixture(t)
	saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: true, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
	store := &guardedTrustedFixtureStore{read: localfile.ReadResult{Exists: true, Data: []byte("[null]")}, result: localfile.WriteResult{Outcome: localfile.Committed}}
	bindGuardedTrustedFixture(t, ws, store)
	ws.Init()
	ws.mu.RLock()
	running, enabled := ws.running, ws.config.InternetModeEnabled
	ws.mu.RUnlock()
	if !running || !enabled || ws.preferenceErr != nil || store.reads != 1 || len(store.writes) != 0 {
		t.Fatal("local trust-file failure changed the independently configured WAN startup policy")
	}
	assertTrustedFixtureHealthPrivate(t, ws, true, false)
	select {
	case <-called:
	case <-time.After(3 * time.Second):
		t.Fatal("configured WAN did not reach the loopback-only fixture")
	}
}

// This deliberately records a preserved limitation: local storage containment
// does not make a failed remote deletion into durable peer revocation.
func TestGuardedTrustedFailedDeleteCanStillBeReimportedFromBackend(t *testing.T) {
	profile := t.TempDir()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE"} {
		t.Setenv(key, profile)
	}
	t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", "")
	localID := config.Get().GetConfig().DeviceID
	const peerID = "retained-backend-peer"
	var deletes, gets, unexpected atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodDelete && (r.URL.Path == "/trustedDevices/"+localID+"/"+peerID+".json" || r.URL.Path == "/trustedDevices/"+peerID+"/"+localID+".json"):
			deletes.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"generated remote deletion failure"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/trustedDevices/"+localID+".json":
			gets.Add(1)
			_, _ = w.Write([]byte(`{"retained-backend-peer":{"deviceName":"backend retained peer","platform":"android","avatarEmoji":"fixture"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/presence.json":
			gets.Add(1)
			_, _ = w.Write([]byte(`{"retained-backend-peer":{"deviceName":"backend retained peer","platform":"android","online":false}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/public_presence.json":
			gets.Add(1)
			_, _ = w.Write([]byte(`{}`))
		default:
			unexpected.Add(1)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	ws := startupService(server.URL)
	t.Cleanup(ws.Shutdown)
	body, _ := json.Marshal([]*WanDevice{trustedRepositoryDevice(peerID, "previous saved peer")})
	store := &guardedTrustedFixtureStore{read: localfile.ReadResult{Exists: true, Data: body}, result: localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("secret-store-fixture local save failed")}}
	calls := bindGuardedTrustedFixture(t, ws, store)
	ws.loadTrustedDevices()
	ws.RemoveTrustedDevice(peerID)
	if ws.trustedDevices[peerID] != nil || deletes.Load() != 2 || gets.Load() != 0 || len(store.writes) != 1 || string(store.writes[0]) != "[]" {
		t.Fatal("failed removal changed RAM-first or remote deletion ordering")
	}
	assertTrustedFixtureHealthPrivate(t, ws, true, false)
	ws.syncTrustedDevices()
	peer := ws.trustedDevices[peerID]
	if peer == nil || !peer.IsTrusted || peer.Name != "backend retained peer" || peer.IsOnline || deletes.Load() != 2 || gets.Load() != 3 || unexpected.Load() != 0 || len(store.writes) != 1 || store.reads != 1 || *calls != 1 || ws.running || !ws.config.InternetModeEnabled || ws.preferenceErr != nil {
		t.Fatal("local writer changed the documented backend re-import limitation or retried blocked publication")
	}
	assertTrustedFixtureHealthPrivate(t, ws, true, false)
}
