package iot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
)

type guardedGatewaySnapshot struct {
	config     GatewayConfig
	path       string
	revision   uint64
	storage    StorageObservation
	repository gatewayConfigRepository
	used       bool
}

func snapshotGuardedGateway() guardedGatewaySnapshot {
	gatewayState.RLock()
	defer gatewayState.RUnlock()
	return guardedGatewaySnapshot{gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision, gatewayState.Storage, gatewayState.Repository, gatewayState.Used}
}

// These tests own all gateway fields, including the composition lifecycle, and
// restore them independently of the older fixtures. They never touch schedules.
func guardedGatewayFixture(t *testing.T) (string, GatewayConfig, uint64) {
	t.Helper()
	previous := snapshotGuardedGateway()
	previousHTTP := hardwareHTTP
	var requests atomic.Int32
	hardwareHTTP = &http.Client{Transport: scheduleStagingNoNetwork{calls: &requests}}
	prior := gatewayStagingConfig("guarded-before")
	const revision = 141
	gatewayState.Lock()
	gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision = prior, "", revision
	gatewayState.Storage, gatewayState.Repository, gatewayState.Used = StorageObservation{}, nil, false
	gatewayState.Unlock()
	t.Cleanup(func() {
		hardwareHTTP = previousHTTP
		gatewayState.Lock()
		gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision = previous.config, previous.path, previous.revision
		gatewayState.Storage, gatewayState.Repository, gatewayState.Used = previous.storage, previous.repository, previous.used
		gatewayState.Unlock()
		if requests.Load() != 0 {
			t.Error("guarded storage operation made a device request")
		}
	})
	return filepath.Join(t.TempDir(), "hardware.json"), prior, revision
}

type guardedGatewayStoreFixture struct {
	result      localfile.ReadResult
	readError   error
	writeResult localfile.WriteResult
	reads       int
	writes      int
	written     []byte
	beforeWrite func([]byte)
}

func (s *guardedGatewayStoreFixture) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.result, s.readError
}

func (s *guardedGatewayStoreFixture) Write(data []byte) localfile.WriteResult {
	s.writes++
	s.written = append([]byte(nil), data...)
	if s.beforeWrite != nil {
		s.beforeWrite(data)
	}
	return s.writeResult
}

func guardedGatewayJSON(t *testing.T, config GatewayConfig) []byte {
	t.Helper()
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		t.Fatal("cannot encode generated gateway configuration")
	}
	return data
}

func bindGuardedGateway(t *testing.T, path string, store *guardedGatewayStoreFixture) *int {
	t.Helper()
	calls := new(int)
	if err := ConfigureGatewayStore(path, func(got string) (localfile.Store, error) {
		*calls++
		if got != path {
			t.Error("factory received another selected path")
		}
		return store, nil
	}); err != nil {
		t.Fatal("cannot bind generated gateway store")
	}
	return calls
}

func TestGatewayGuardedConfigureBindsOnceWithoutIO(t *testing.T) {
	path, _, _ := guardedGatewayFixture(t)
	store := &guardedGatewayStoreFixture{}
	before := snapshotGuardedGateway()
	calls := bindGuardedGateway(t, path, store)
	bound := snapshotGuardedGateway()
	want := before
	want.repository = bound.repository
	if bound.repository == nil || bound != want || *calls != 0 || store.reads != 0 || store.writes != 0 {
		t.Fatal("binding performed I/O or changed cached owner state")
	}
	if err := ConfigureGatewayStore(path+"-other", func(string) (localfile.Store, error) {
		t.Error("rejected replacement called its factory")
		return nil, nil
	}); err != errGatewayStorage || snapshotGuardedGateway() != bound {
		t.Fatal("second binding replaced or changed the original owner")
	}
	if err := LoadGatewayConfig(path + "-other"); err != errGatewayStorage || snapshotGuardedGateway() != bound || *calls != 0 {
		t.Fatal("mismatched load changed the bound owner or reached its factory")
	}
}

func TestGatewayGuardedConfigureRejectsLegacyPriorUse(t *testing.T) {
	for _, name := range []string{"empty public load", "private load", "empty public save", "private save"} {
		t.Run(name, func(t *testing.T) {
			path, prior, _ := guardedGatewayFixture(t)
			repository := &gatewayRepositoryFixture{config: prior, found: true}
			switch name {
			case "empty public load":
				if err := LoadGatewayConfig(""); err != nil {
					t.Fatal("legacy empty-path missing read changed its result")
				}
			case "private load":
				if err := loadGatewayConfigWithRepository(path, repository); err != nil {
					t.Fatal("cannot exercise legacy private load")
				}
			case "empty public save":
				if err := SaveGatewayConfig(prior); err == nil {
					t.Fatal("legacy empty-path save unexpectedly succeeded")
				}
			case "private save":
				gatewayState.Lock()
				gatewayState.Path = path
				gatewayState.Unlock()
				if err := saveGatewayConfigWithRepository(prior, repository); err != nil {
					t.Fatal("cannot exercise legacy private save")
				}
			}
			before := snapshotGuardedGateway()
			if !before.used {
				t.Fatal("legacy operation did not consume production composition")
			}
			if err := ConfigureGatewayStore(path, func(string) (localfile.Store, error) {
				t.Error("late binding called its factory")
				return nil, nil
			}); err != errGatewayStorage || snapshotGuardedGateway() != before {
				t.Fatal("late binding replaced or changed an already used legacy owner")
			}
		})
	}
}

func TestGatewayGuardedLoadCannotBypassOrReloadBoundOwner(t *testing.T) {
	for _, private := range []bool{false, true} {
		t.Run(fmt.Sprintf("private=%t", private), func(t *testing.T) {
			path, _, revision := guardedGatewayFixture(t)
			loaded := gatewayStagingConfig("guarded-loaded")
			store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Exists: true, Data: guardedGatewayJSON(t, loaded)}}
			calls := bindGuardedGateway(t, path, store)
			fake := &gatewayRepositoryFixture{config: gatewayStagingConfig("bypass"), found: true}
			var err error
			if private {
				err = loadGatewayConfigWithRepository(path, fake)
			} else {
				err = LoadGatewayConfig(path)
			}
			if err != nil || GetGatewayConfig() != loaded || GetScaleConfiguration().Revision != revision+1 || *calls != 1 || store.reads != 1 || fake.loads != 0 {
				t.Fatal("load bypassed the bound store or lost successful publication")
			}
			active := snapshotGuardedGateway()
			for _, attempt := range []func() error{
				func() error { return LoadGatewayConfig(path) },
				func() error { return LoadGatewayConfig(path + "-other") },
				func() error { return loadGatewayConfigWithRepository(path, fake) },
				func() error { return loadGatewayConfigWithRepository(path+"-other", fake) },
				func() error { return ConfigureGatewayStore(path+"-other", nil) },
			} {
				if err := attempt(); err != errGatewayStorage || snapshotGuardedGateway() != active {
					t.Fatal("late operation changed an active owner, path, revision or observation")
				}
			}
			if *calls != 1 || store.reads != 1 || store.writes != 0 || fake.loads != 0 || fake.saves != 0 {
				t.Fatal("rejected late operation performed I/O or reached a bypass repository")
			}
		})
	}
}

func TestGatewayGuardedManagerInitializationUsesCompositionPath(t *testing.T) {
	for _, directoryAvailable := range []bool{true, false} {
		t.Run(fmt.Sprintf("directory available=%t", directoryAvailable), func(t *testing.T) {
			path, _, revision := guardedGatewayFixture(t)
			loaded := gatewayStagingConfig("guarded-manager")
			store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Exists: true, Data: guardedGatewayJSON(t, loaded)}}
			calls := bindGuardedGateway(t, path, store)
			loadGatewayConfigForManager(path+"-different-user-config-directory", directoryAvailable)
			active := snapshotGuardedGateway()
			if active.path != path || active.config != loaded || active.revision != revision+1 || !active.used || active.storage.Outcome != "ok" || *calls != 1 || store.reads != 1 || store.writes != 0 {
				t.Fatal("manager initialization changed the composition path or failed to load its one bound store")
			}
			loadGatewayConfigForManager("", false)
			loadGatewayConfigForManager(path+"-another-directory", true)
			if snapshotGuardedGateway() != active || *calls != 1 || store.reads != 1 || store.writes != 0 {
				t.Fatal("later manager initialization changed or reread its active owner")
			}
		})
	}
	t.Run("unbound missing directory", func(t *testing.T) {
		path, _, _ := guardedGatewayFixture(t)
		before := snapshotGuardedGateway()
		loadGatewayConfigForManager(path, false)
		if snapshotGuardedGateway() != before {
			t.Fatal("legacy initialization without a directory changed owner state")
		}
	})
}

func TestGatewayGuardedPreparationFailureBlocksIO(t *testing.T) {
	for _, name := range []string{"nil factory", "nil store", "prepare error", "store and prepare error", "empty bound path"} {
		t.Run(name, func(t *testing.T) {
			path, prior, revision := guardedGatewayFixture(t)
			if name == "empty bound path" {
				path = ""
			}
			store := &guardedGatewayStoreFixture{}
			calls := 0
			var factory GatewayStoreFactory
			if name != "nil factory" {
				factory = func(string) (localfile.Store, error) {
					calls++
					switch name {
					case "nil store":
						return nil, nil
					case "prepare error":
						return nil, errors.New("generated private preparation detail")
					case "store and prepare error":
						return store, errors.New("generated private preparation detail")
					}
					return store, nil
				}
			}
			if err := ConfigureGatewayStore(path, factory); err != nil || calls != 0 {
				t.Fatal("binding prepared the store eagerly")
			}
			before := time.Now()
			if err := LoadGatewayConfig(path); err != errGatewayStorage {
				t.Fatal("preparation failure did not return the private storage error")
			}
			assertStorageHealthObservation(t, GatewayStorageObservation(), "load", "failed", "Hardware settings could not be loaded; current-session data is shown and saved state is unconfirmed.", before)
			if err := SaveGatewayConfig(gatewayStagingConfig("not-prepared")); err != errGatewayStorage {
				t.Fatal("failed preparation accepted a later save")
			}
			active := snapshotGuardedGateway()
			if err := LoadGatewayConfig(path); err != errGatewayStorage || snapshotGuardedGateway() != active {
				t.Fatal("failed owner reread or changed its last observation")
			}
			wantCalls := 1
			if name == "nil factory" || name == "empty bound path" {
				wantCalls = 0
			}
			if calls != wantCalls || store.reads != 0 || store.writes != 0 || GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision {
				t.Fatal("failed preparation retried I/O or published candidate data")
			}
		})
	}
}

func TestGatewayGuardedSaveBeforeLoadCannotPrepareOrWrite(t *testing.T) {
	path, prior, revision := guardedGatewayFixture(t)
	store := &guardedGatewayStoreFixture{writeResult: localfile.WriteResult{Outcome: localfile.Committed}}
	calls := bindGuardedGateway(t, path, store)
	if SaveGatewayConfig(prior) != errGatewayStorage || LoadGatewayConfig(path) != errGatewayStorage || SaveGatewayConfig(prior) != errGatewayStorage {
		t.Fatal("save before load accepted or revived an unloaded owner")
	}
	if *calls != 0 || store.reads != 0 || store.writes != 0 || GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision {
		t.Fatal("unloaded owner prepared storage, performed native I/O or changed cached configuration")
	}
}

func TestGatewayGuardedReadValidationAndLegacyJSONConventions(t *testing.T) {
	for _, test := range []struct {
		name, body string
		exists     bool
		readError  bool
		invalid    bool
		config     GatewayConfig
	}{
		{name: "missing"},
		{name: "partial error", body: `{"scale_url":"http://127.0.0.1:1/partial"}`, exists: true, readError: true, invalid: true},
		{name: "absent with bytes", body: `{}`, invalid: true},
		{name: "empty existing file", exists: true, invalid: true},
		{name: "malformed", body: `{`, exists: true, invalid: true},
		{name: "partial type error", body: `{"scale_url":"http://127.0.0.1:1/partial","sensor_url":42}`, exists: true, invalid: true},
		{name: "trailing value", body: `{} {}`, exists: true, invalid: true},
		{name: "invalid URL", body: `{"scale_url":"ftp://invalid.example/scale"}`, exists: true, invalid: true},
		{name: "credential URL", body: `{"scale_url":"https://user:secret@invalid.example/scale"}`, exists: true, invalid: true},
		{name: "over limit", body: strings.Repeat(" ", GatewayConfigMaxBytes+1), exists: true, invalid: true},
		{name: "null", body: `null`, exists: true},
		{name: "empty object", body: `{}`, exists: true},
		{name: "unknown and duplicate fields", body: `{"scale_url":"http://127.0.0.1:1/old","future":true,"scale_url":"http://127.0.0.1:1/new"}`, exists: true, config: GatewayConfig{ScaleURL: "http://127.0.0.1:1/new"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path, prior, revision := guardedGatewayFixture(t)
			store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Data: []byte(test.body), Exists: test.exists}, writeResult: localfile.WriteResult{Outcome: localfile.Committed}}
			if test.readError {
				store.readError = errors.New("generated private read detail")
			}
			calls := bindGuardedGateway(t, path, store)
			before := time.Now()
			err := LoadGatewayConfig(path)
			wantConfig, wantRevision := prior, revision
			outcome, notice := "missing", "Hardware settings file was not found; current-session data is shown."
			if test.invalid {
				if err != errGatewayStorage {
					t.Fatal("invalid read exposed another error or accepted partial bytes")
				}
				outcome, notice = "failed", "Hardware settings could not be loaded; current-session data is shown and saved state is unconfirmed."
			} else if err != nil {
				t.Fatal("legacy-compatible read was refused")
			} else if test.exists {
				wantConfig, wantRevision = test.config, revision+1
				outcome, notice = "ok", ""
			}
			assertStorageHealthObservation(t, GatewayStorageObservation(), "load", outcome, notice, before)
			if GetGatewayConfig() != wantConfig || GetScaleConfiguration().Revision != wantRevision || *calls != 1 || store.reads != 1 || store.writes != 0 {
				t.Fatal("read changed cache/revision conventions or repeated I/O")
			}
			if test.invalid {
				if err := SaveGatewayConfig(gatewayStagingConfig("after-bad-read")); err != errGatewayStorage {
					t.Fatal("invalid read did not block later writes")
				}
				active := snapshotGuardedGateway()
				if err := LoadGatewayConfig(path); err != errGatewayStorage || snapshotGuardedGateway() != active || *calls != 1 || store.reads != 1 || store.writes != 0 || GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision {
					t.Fatal("invalid read retried storage or lost the prior cache")
				}
			}
		})
	}
}

func TestGatewayGuardedSaveWrappersUseBoundOwnerAndPublishAfterCommit(t *testing.T) {
	for _, name := range []string{"public", "public observation", "private", "private observation", "missing first use"} {
		t.Run(name, func(t *testing.T) {
			path, prior, revision := guardedGatewayFixture(t)
			store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Exists: true, Data: guardedGatewayJSON(t, prior)}, writeResult: localfile.WriteResult{Outcome: localfile.Committed}}
			if name == "missing first use" {
				store.result = localfile.ReadResult{}
			}
			calls := bindGuardedGateway(t, path, store)
			if err := LoadGatewayConfig(path); err != nil {
				t.Fatal("cannot load generated store")
			}
			candidate := gatewayStagingConfig("guarded-saved")
			fake := &gatewayRepositoryFixture{}
			store.beforeWrite = func(data []byte) {
				if gatewayState.Config != prior || gatewayState.ScaleRevision != revision || !bytes.Equal(data, guardedGatewayJSON(t, candidate)) {
					t.Error("native write saw early cache publication or different encoded data")
				}
			}
			before := time.Now()
			var err error
			var observation StorageObservation
			switch name {
			case "public", "missing first use":
				err = SaveGatewayConfig(candidate)
				observation = GatewayStorageObservation()
			case "public observation":
				observation, err = SaveGatewayConfigWithStorageObservation(candidate)
			case "private":
				err = saveGatewayConfigWithRepository(candidate, fake)
				observation = GatewayStorageObservation()
			case "private observation":
				observation, err = saveGatewayConfigWithObservation(candidate, fake)
			}
			if err != nil || GetGatewayConfig() != candidate || GetScaleConfiguration().Revision != revision+1 || fake.loads != 0 || fake.saves != 0 || *calls != 1 || store.reads != 1 || store.writes != 1 {
				t.Fatal("save bypassed bound storage, repeated I/O or lost committed publication")
			}
			assertStorageHealthObservation(t, observation, "save", "ok", "", before)
			if GatewayStorageObservation() != observation {
				t.Fatal("save observation differs from the cached snapshot")
			}
			store.beforeWrite = nil
			candidate.SensorURL += "-changed"
			if err := SaveGatewayConfig(candidate); err != nil || GetGatewayConfig() != candidate || GetScaleConfiguration().Revision != revision+1 || *calls != 1 || store.reads != 1 || store.writes != 2 {
				t.Fatal("same-scale save advanced its identity or reloaded the retained revision")
			}
		})
	}
}

func TestGatewayGuardedCommittedWarningPublishesAndBlocksFurtherIO(t *testing.T) {
	path, prior, revision := guardedGatewayFixture(t)
	store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Exists: true, Data: guardedGatewayJSON(t, prior)}, writeResult: localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("generated private cleanup detail")}}
	calls := bindGuardedGateway(t, path, store)
	if err := LoadGatewayConfig(path); err != nil {
		t.Fatal("cannot load generated warning store")
	}
	candidate := gatewayStagingConfig("committed-with-warning")
	before := time.Now()
	observation, err := SaveGatewayConfigWithStorageObservation(candidate)
	if err != nil || GetGatewayConfig() != candidate || GetScaleConfiguration().Revision != revision+1 {
		t.Fatal("exact guarded commit warning failed to publish committed configuration")
	}
	assertStorageHealthObservation(t, observation, "save", "warning", "Hardware settings were saved locally, but storage cleanup requires review; further file saves are unavailable. Hardware state is separate.", before)
	active := snapshotGuardedGateway()
	if GatewayStorageObservation() != observation || LoadGatewayConfig(path) != errGatewayStorage || snapshotGuardedGateway() != active {
		t.Fatal("cached warning changed or was replaced by a forbidden reread")
	}
	if err := SaveGatewayConfig(gatewayStagingConfig("after-warning")); err != errGatewayStorage || GetGatewayConfig() != candidate || GetScaleConfiguration().Revision != revision+1 || *calls != 1 || store.reads != 1 || store.writes != 1 {
		t.Fatal("warning allowed more I/O or lost the committed cache and revision")
	}
}

func TestGatewayGuardedUnconfirmedWritesRetainCacheAndBlockIO(t *testing.T) {
	failure := errors.New("generated private write detail")
	for _, test := range []struct {
		name   string
		result localfile.WriteResult
	}{
		{"not committed", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: failure}},
		{"not committed without error", localfile.WriteResult{Outcome: localfile.NotCommitted}},
		{"not committed with warning", localfile.WriteResult{Outcome: localfile.NotCommitted, Warning: failure}},
		{"recovery required", localfile.WriteResult{Outcome: localfile.RecoveryRequired}},
		{"recovery required with error", localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: failure}},
		{"unknown", localfile.WriteResult{Outcome: localfile.Outcome(255)}},
		{"committed and error", localfile.WriteResult{Outcome: localfile.Committed, Err: failure}},
		{"committed error and warning", localfile.WriteResult{Outcome: localfile.Committed, Err: failure, Warning: failure}},
		{"private sentinel in native error", localfile.WriteResult{Outcome: localfile.Committed, Err: errGatewayCommittedWarning}},
		{"wrapped private sentinel in native error", localfile.WriteResult{Outcome: localfile.Committed, Err: fmt.Errorf("generated wrapper: %w", errGatewayCommittedWarning)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path, prior, revision := guardedGatewayFixture(t)
			store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Exists: true, Data: guardedGatewayJSON(t, prior)}, writeResult: test.result}
			calls := bindGuardedGateway(t, path, store)
			if err := LoadGatewayConfig(path); err != nil {
				t.Fatal("cannot load generated failing store")
			}
			before := time.Now()
			observation, err := SaveGatewayConfigWithStorageObservation(gatewayStagingConfig("unconfirmed"))
			if err != errGatewayStorage || GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision {
				t.Fatal("unconfirmed native result exposed private detail or published candidate state")
			}
			assertStorageHealthObservation(t, observation, "save", "failed", "Hardware settings save did not confirm saved state; current-session data may differ from disk after restart.", before)
			active := snapshotGuardedGateway()
			if LoadGatewayConfig(path) != errGatewayStorage || snapshotGuardedGateway() != active {
				t.Fatal("failed save permitted a reread or changed active state on rejection")
			}
			if SaveGatewayConfig(gatewayStagingConfig("retry-unconfirmed")) != errGatewayStorage || GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision || *calls != 1 || store.reads != 1 || store.writes != 1 {
				t.Fatal("failed save retried native I/O or changed the prior cache")
			}
		})
	}
}

type guardedGatewayRepositoryWrapper struct{ gatewayConfigRepository }

func TestGatewayGuardedWarningCannotBeForgedByLegacyOrWrappedRepository(t *testing.T) {
	for _, name := range []string{"legacy exact sentinel", "legacy wrapped sentinel", "wrapped guarded repository"} {
		t.Run(name, func(t *testing.T) {
			path, prior, revision := guardedGatewayFixture(t)
			wantError := errGatewayCommittedWarning
			var repository gatewayConfigRepository
			if name == "wrapped guarded repository" {
				store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Exists: true, Data: guardedGatewayJSON(t, prior)}, writeResult: localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("generated cleanup warning")}}
				repository = guardedGatewayRepositoryWrapper{&guardedGatewayRepository{path: path, factory: func(string) (localfile.Store, error) { return store, nil }}}
			} else {
				if name == "legacy wrapped sentinel" {
					wantError = fmt.Errorf("generated wrapper: %w", errGatewayCommittedWarning)
				}
				repository = &gatewayRepositoryFixture{config: prior, found: true, saveError: wantError}
			}
			if err := loadGatewayConfigWithRepository(path, repository); err != nil {
				t.Fatal("cannot select generated non-bound repository")
			}
			observation, err := saveGatewayConfigWithObservation(gatewayStagingConfig("forged-warning"), repository)
			if err != wantError || observation.Outcome != "failed" || GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision {
				t.Fatal("legacy or wrapped repository warning was converted into committed publication")
			}
		})
	}
}

func TestGatewayGuardedOversizedCandidateCanBeCorrectedWithoutReload(t *testing.T) {
	path, prior, revision := guardedGatewayFixture(t)
	store := &guardedGatewayStoreFixture{result: localfile.ReadResult{Exists: true, Data: guardedGatewayJSON(t, prior)}, writeResult: localfile.WriteResult{Outcome: localfile.Committed}}
	calls := bindGuardedGateway(t, path, store)
	if err := LoadGatewayConfig(path); err != nil {
		t.Fatal("cannot load generated bounded store")
	}
	oversized := prior
	oversized.ScaleURL = "http://127.0.0.1:1/" + strings.Repeat("x", GatewayConfigMaxBytes)
	if err := SaveGatewayConfig(oversized); err != errGatewayStorage || store.writes != 0 || GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision {
		t.Fatal("oversized candidate reached native write or changed cached scale identity")
	}
	corrected := gatewayStagingConfig("corrected-size")
	store.beforeWrite = func([]byte) {
		if gatewayState.Config != prior || gatewayState.ScaleRevision != revision {
			t.Error("corrected write did not use the original loaded scale revision")
		}
	}
	if err := SaveGatewayConfig(corrected); err != nil || GetGatewayConfig() != corrected || GetScaleConfiguration().Revision != revision+1 || *calls != 1 || store.reads != 1 || store.writes != 1 || !bytes.Equal(store.written, guardedGatewayJSON(t, corrected)) {
		t.Fatal("oversized candidate blocked correction or caused a new store/read/revision")
	}
}
