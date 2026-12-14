//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
)

type accessGuardedStore struct {
	read        localfile.ReadResult
	readErr     error
	result      localfile.WriteResult
	reads       int
	writes      [][]byte
	beforeWrite func([]byte)
}

func (s *accessGuardedStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.read, s.readErr
}

func (s *accessGuardedStore) Write(data []byte) localfile.WriteResult {
	if s.beforeWrite != nil {
		s.beforeWrite(data)
	}
	s.writes = append(s.writes, bytes.Clone(data))
	return s.result
}

func accessGuardedCipher(t *testing.T, value any) []byte {
	t.Helper()
	plain, err := json.Marshal(value)
	if err != nil {
		t.Fatal("cannot encode generated access fixture")
	}
	defer clear(plain)
	return legacyProtectedBytes(t, plain)
}

func accessGuardedManager(t *testing.T, store *accessGuardedStore) (*ExternalManager, *guardedExternalAccess, *int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "not-created", "external-extension.dpapi")
	factories := new(int)
	repository := &guardedExternalAccess{path: path, factory: func(got string) (localfile.Store, error) {
		*factories++
		if got != path {
			t.Error("access factory received another path")
		}
		return store, nil
	}}
	manager := newExternalManagerWithAccessRepository(path, repository)
	if _, err := os.Lstat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatal("injected access storage created a directory")
	}
	return manager, repository, factories
}

func accessGuardedDecode(t *testing.T, data []byte) externalConfig {
	t.Helper()
	plain := legacyUnprotectedBytes(t, data)
	defer clear(plain)
	var value externalConfig
	if json.Unmarshal(plain, &value) != nil {
		t.Fatal("saved generated access did not use the existing DPAPI/JSON format")
	}
	return value
}

func accessGuardedNoSensitiveState(t *testing.T, state ExternalState, token string) {
	t.Helper()
	data, err := json.Marshal(state)
	if err != nil || bytes.Contains(data, []byte("private-native-access-detail")) || token != "" && bytes.Contains(data, []byte(token)) {
		t.Fatal("access state exposed stored credentials or a raw storage error")
	}
}

func TestAccessGuardedLoadRetainsLegacyFormatAndRejectsUnknownStorage(t *testing.T) {
	for _, name := range []string{"absence", "clear", "temperature", "legacy operation", "job", "read error with bytes", "absent with bytes", "ciphertext above limit", "malformed ciphertext", "invalid JSON", "null", "invalid version", "invalid endpoint", "invalid pin", "invalid token", "unsupported operation", "partial clear"} {
		t.Run(name, func(t *testing.T) {
			config := protectedAccessFixture()
			store := &accessGuardedStore{result: localfile.WriteResult{Outcome: localfile.Committed}}
			wantEnabled, wantError := false, false
			switch name {
			case "absence":
			case "clear":
				store.read = localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, externalConfig{Version: 1})}
			case "temperature", "legacy operation", "job":
				if name == "legacy operation" {
					config.OperationID = ""
				} else if name == "job" {
					config.OperationID = LabJobReadID
				}
				store.read = localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, config)}
				wantEnabled = true
			case "read error with bytes":
				store.read = localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, config)}
				store.readErr = errors.New("private-native-access-detail")
				wantError = true
			case "absent with bytes":
				store.read.Data = accessGuardedCipher(t, config)
				wantError = true
			case "ciphertext above limit":
				store.read = localfile.ReadResult{Exists: true, Data: bytes.Repeat([]byte{'x'}, 65537)}
				wantError = true
			case "malformed ciphertext":
				store.read = localfile.ReadResult{Exists: true, Data: []byte("generated invalid DPAPI")}
				wantError = true
			case "invalid JSON":
				store.read = localfile.ReadResult{Exists: true, Data: legacyProtectedBytes(t, []byte("{"))}
				wantError = true
			default:
				wantError = true
				switch name {
				case "null":
					store.read = localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, nil)}
				case "invalid version":
					config.Version = 2
				case "invalid endpoint":
					config.Host = "not-a-local-literal.invalid"
				case "invalid pin":
					config.Pin = "not-a-pin"
				case "invalid token":
					config.Token = "not-a-token"
				case "unsupported operation":
					config.OperationID = "not.an.approved.operation"
				case "partial clear":
					config = externalConfig{Version: 1, Host: "127.0.0.1"}
				}
				if name != "null" {
					store.read = localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, config)}
				}
			}
			manager, repository, factories := accessGuardedManager(t, store)
			state := manager.Snapshot()
			if state.Enabled != wantEnabled || (state.PreferenceError != "") != wantError || store.reads != 1 || len(store.writes) != 0 || *factories != 1 {
				t.Fatal("guarded load changed format/absence/validation or issued a write")
			}
			if wantEnabled && manager.config != config {
				t.Fatal("guarded load changed the legacy selected grant")
			}
			if name == "job" && state.Manifest.Capabilities[0].OperationID != LabJobReadID {
				t.Fatal("saved job access was relabeled as temperature")
			}
			for i := 0; i < 3; i++ {
				manager.Snapshot()
				manager.Capabilities()
			}
			accessGuardedNoSensitiveState(t, state, protectedAccessFixture().Token)
			if wantError {
				store.readErr = nil
				store.read = localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, protectedAccessFixture())}
				if _, err := repository.Load(); err == nil || repository.Save(protectedAccessFixture()) == nil {
					t.Fatal("failed access owner silently repaired or retried storage")
				}
			}
			if store.reads != 1 || len(store.writes) != 0 || *factories != 1 {
				t.Fatal("cached/failed access observation reopened storage")
			}
		})
	}
}

func TestAccessGuardedMissingFactoryNeverFallsBack(t *testing.T) {
	for _, name := range []string{"nil factory", "nil store", "factory error", "empty path"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "external-extension.dpapi")
			before := accessGuardedCipher(t, protectedAccessFixture())
			if os.WriteFile(path, before, 0600) != nil {
				t.Fatal("cannot prepare generated fallback sentinel")
			}
			factories := 0
			var factory AccessStoreFactory
			if name != "nil factory" {
				factory = func(string) (localfile.Store, error) {
					factories++
					if name == "factory error" {
						return nil, errors.New("private-native-access-detail")
					}
					return nil, nil
				}
			}
			configuredPath := path
			if name == "empty path" {
				configuredPath = ""
			}
			repository := &guardedExternalAccess{path: configuredPath, factory: factory}
			manager := newExternalManagerWithAccessRepository(configuredPath, repository)
			if state := manager.Snapshot(); state.Enabled || state.PreferenceError == "" {
				t.Fatal("unavailable access factory loaded a legacy saved grant")
			}
			if repository.Save(protectedAccessFixture()) == nil {
				t.Fatal("unavailable access factory accepted a save")
			}
			if _, err := repository.Load(); err == nil {
				t.Fatal("unavailable access factory was retried")
			}
			wantFactories := 1
			if name == "nil factory" || name == "empty path" {
				wantFactories = 0
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, before) || factories != wantFactories {
				t.Fatal("factory failure used a fallback or changed original bytes")
			}
		})
	}
}

func TestAccessGuardedPairPublicationOutcomes(t *testing.T) {
	fault := errors.New("private-native-access-detail")
	for _, test := range []struct {
		name    string
		result  localfile.WriteResult
		commit  bool
		warning bool
	}{
		{"commit", localfile.WriteResult{Outcome: localfile.Committed}, true, false},
		{"commit cleanup warning", localfile.WriteResult{Outcome: localfile.Committed, Warning: fault}, true, true},
		{"not committed", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: fault}, false, false},
		{"unknown", localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: fault}, false, false},
		{"contradictory commit", localfile.WriteResult{Outcome: localfile.Committed, Err: fault}, false, false},
		{"empty noncommit", localfile.WriteResult{Outcome: localfile.NotCommitted}, false, false},
		{"unknown outcome", localfile.WriteResult{Outcome: localfile.Outcome(255)}, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &accessGuardedStore{result: test.result}
			manager, _, factories := accessGuardedManager(t, store)
			var events []string
			const grant = "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
			store.beforeWrite = func(ciphertext []byte) {
				events = append(events, "save")
				value := accessGuardedDecode(t, ciphertext)
				if value.Token != grant || manager.state.Enabled || manager.config != (externalConfig{}) || len(ciphertext) > 65536 || bytes.Contains(ciphertext, []byte(grant)) {
					t.Error("pair saved another grant, exposed plaintext or enabled before publication")
				}
			}
			manager.call = simulatedVerifiedAdapterTransport(func(_ context.Context, config externalConfig, action string, _ any) (externalReply, error) {
				events = append(events, "remote "+action)
				manifest := ExternalManifest()
				return externalReply{Version: 1, InstanceID: adapterInstanceID(config.Pin, selectedOperation(config)), OperationID: selectedOperation(config), Manifest: &manifest, GrantToken: grant}, nil
			})
			config := protectedAccessFixture()
			state, err := manager.Pair(context.Background(), config.Host, config.Port, config.Pin, strings.Repeat("c", 64))
			if (err == nil) != test.commit || err != nil && err != ErrPreference || state.Enabled != test.commit || (state.PreferenceError != "") != (!test.commit || test.warning) || len(store.writes) != 1 || !reflect.DeepEqual(events, []string{"remote pair", "save"}) {
				t.Fatal("pair confused publication outcome, file health or remote-before-save ordering")
			}
			if test.warning && state.PreferenceError != accessCleanupWarning {
				t.Fatal("known committed warning lost its persistent static diagnostic")
			}
			if test.commit && (manager.config.Token != grant || state.Pairing != "paired" || state.LastCheck.Status != "success") {
				t.Fatal("proven publication did not apply the approved local access")
			}
			accessGuardedNoSensitiveState(t, state, grant)
			if !test.commit {
				if _, err := manager.Read(context.Background()); err != ErrDisabled || len(events) != 2 {
					t.Fatal("failed pair save enabled a provider read")
				}
			}
			if test.warning || !test.commit {
				store.result = localfile.WriteResult{Outcome: localfile.Committed}
				state, err = manager.Remove(context.Background())
				if err == nil || state.Enabled || len(store.writes) != 1 {
					t.Fatal("blocked storage prevented RAM removal or retried publication")
				}
				wantEvents := []string{"remote pair", "save"}
				if test.commit {
					wantEvents = append(wantEvents, "remote revoke")
				}
				if !reflect.DeepEqual(events, wantEvents) {
					t.Fatal("blocked local save changed the existing remote revoke attempt")
				}
			}
			if store.reads != 1 || *factories != 1 {
				t.Fatal("pair/remove recreated or reread storage")
			}
		})
	}
}

func TestAccessGuardedRemovePublicationOutcomes(t *testing.T) {
	fault := errors.New("private-native-access-detail")
	for _, test := range []struct {
		name    string
		result  localfile.WriteResult
		commit  bool
		warning bool
	}{
		{"commit", localfile.WriteResult{Outcome: localfile.Committed}, true, false},
		{"commit cleanup warning", localfile.WriteResult{Outcome: localfile.Committed, Warning: fault}, true, true},
		{"not committed", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: fault}, false, false},
		{"unknown", localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: fault}, false, false},
		{"contradictory commit", localfile.WriteResult{Outcome: localfile.Committed, Err: fault}, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := protectedAccessFixture()
			store := &accessGuardedStore{read: localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, config)}, result: test.result}
			manager, _, factories := accessGuardedManager(t, store)
			beforeEpoch := manager.epoch
			var events []string
			store.beforeWrite = func(ciphertext []byte) {
				events = append(events, "save")
				if accessGuardedDecode(t, ciphertext) != (externalConfig{Version: 1}) || manager.state.Enabled || manager.config != (externalConfig{}) || manager.epoch <= beforeEpoch {
					t.Error("removal saved another value or delayed its RAM/epoch revocation")
				}
			}
			manager.call = simulatedVerifiedAdapterTransport(func(_ context.Context, selected externalConfig, action string, _ any) (externalReply, error) {
				events = append(events, "remote "+action)
				if action != "revoke" || selected != config {
					t.Error("removal changed the existing remote revoke identity or grant")
				}
				return externalReply{Version: 1, InstanceID: adapterInstanceID(selected.Pin, selectedOperation(selected))}, nil
			})
			state, err := manager.Remove(context.Background())
			if (err == nil) != test.commit || state.Enabled || state.Pairing != "unpaired" || (state.PreferenceError != "") != (!test.commit || test.warning) || len(store.writes) != 1 || !reflect.DeepEqual(events, []string{"save", "remote revoke"}) {
				t.Fatal("removal changed save/revoke ordering, publication status or RAM disable")
			}
			if test.warning && state.PreferenceError != accessCleanupWarning {
				t.Fatal("committed removal warning was presented as uncommitted")
			}
			if _, err := manager.Read(context.Background()); err != ErrDisabled || len(events) != 2 || len(manager.Capabilities()) != 0 {
				t.Fatal("removed local access invoked a provider")
			}
			for i := 0; i < 3; i++ {
				manager.Snapshot()
				manager.Capabilities()
			}
			if store.reads != 1 || *factories != 1 || len(store.writes) != 1 {
				t.Fatal("cached removed state reopened or rewrote storage")
			}
			accessGuardedNoSensitiveState(t, state, config.Token)
		})
	}
}

func TestAccessGuardedInvalidSaveCandidatesNeverReachStore(t *testing.T) {
	for _, name := range []string{"version", "endpoint", "pin", "token", "operation", "partial clear"} {
		t.Run(name, func(t *testing.T) {
			store := &accessGuardedStore{result: localfile.WriteResult{Outcome: localfile.Committed}}
			_, repository, factories := accessGuardedManager(t, store)
			value := protectedAccessFixture()
			switch name {
			case "version":
				value.Version = 2
			case "endpoint":
				value.Host = "outside-a-local-literal.invalid"
			case "pin":
				value.Pin = "invalid"
			case "token":
				value.Token = "invalid"
			case "operation":
				value.OperationID = "not.approved"
			case "partial clear":
				value = externalConfig{Version: 1, Token: protectedAccessFixture().Token}
			}
			if repository.Save(value) == nil || repository.Save(protectedAccessFixture()) == nil || len(store.writes) != 0 || store.reads != 1 || *factories != 1 {
				t.Fatal("invalid credential candidate was published or silently repaired")
			}
		})
	}
}

func TestAccessGuardedRemovalFailureCancelsAndDiscardsLateRead(t *testing.T) {
	config := protectedAccessFixture()
	store := &accessGuardedStore{read: localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, config)}, result: localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: errors.New("private-native-access-detail")}}
	manager, _, factories := accessGuardedManager(t, store)
	identity := adapterInstanceID(config.Pin, selectedOperation(config))
	observation := Observation{ExtensionID: ExternalSimulatorID, OperationID: ExternalTemperatureID, DeviceID: identity, SourceID: identity + ".temperature", ValueType: "number", Value: 0, Unit: "degC", ObservedAt: time.Now(), Simulated: true}
	entered, release := make(chan context.Context, 1), make(chan struct{})
	var releaseOnce sync.Once
	releaseRead := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseRead()
	reads, revokes := 0, 0
	manager.call = simulatedVerifiedAdapterTransport(func(ctx context.Context, selected externalConfig, action string, _ any) (externalReply, error) {
		if action == "read" {
			reads++
			if reads == 2 {
				entered <- ctx
				<-release
			}
		} else if action == "revoke" {
			revokes++
			if len(store.writes) != 1 || manager.state.Enabled || manager.config != (externalConfig{}) {
				t.Error("remote revoke ran before the failed local save/RAM removal")
			}
		}
		return externalReply{Version: 1, InstanceID: adapterInstanceID(selected.Pin, selectedOperation(selected)), Observation: &observation}, nil
	})
	if state, err := manager.Read(context.Background()); err != nil || state.LastObservation == nil || state.Stale {
		t.Fatal("cannot establish the prior generated saved observation")
	}
	done := make(chan ExternalState, 1)
	go func() { state, _ := manager.Read(context.Background()); done <- state }()
	var readContext context.Context
	select {
	case readContext = <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("generated read did not enter the mock provider")
	}
	if _, err := manager.Read(context.Background()); err != ErrBusy {
		t.Fatal("concurrent read bypassed the existing busy guard")
	}
	state, err := manager.Remove(context.Background())
	if err == nil || state.Enabled || state.Pairing != "unpaired" || !state.Stale || state.PreferenceError == "" || readContext.Err() == nil || revokes != 1 {
		t.Fatal("failed local removal prevented immediate cancellation or remote revoke")
	}
	releaseRead()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled generated read did not complete")
	}
	state = manager.Snapshot()
	if state.Enabled || !state.Stale || state.LastObservation == nil || state.LastObservation.Value != 0 || !state.LastObservation.ObservedAt.Equal(observation.ObservedAt) || state.LastCheck.Status != "removed" || len(manager.Capabilities()) != 0 || reads != 2 || revokes != 1 || store.reads != 1 || len(store.writes) != 1 || *factories != 1 {
		t.Fatal("late read restored access, changed saved data or repeated a provider/file operation")
	}
}
