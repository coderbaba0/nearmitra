package iot

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// The older fixtures own the cache, paths, revisions and no-network transport.
// Preserve the new observations separately so these tests leave all owner state
// as they found it, including when a subtest fails.
func storageHealthFixture(t *testing.T) (string, string, GatewayConfig, uint64) {
	t.Helper()
	gatewayState.RLock()
	oldGatewayStorage := gatewayState.Storage
	gatewayState.RUnlock()
	scheduleState.Lock()
	oldScheduleStorage := scheduleState.Storage
	scheduleState.Unlock()
	t.Cleanup(func() {
		gatewayState.Lock()
		gatewayState.Storage = oldGatewayStorage
		gatewayState.Unlock()
		scheduleState.Lock()
		scheduleState.Storage = oldScheduleStorage
		scheduleState.Unlock()
	})
	schedulePath := scheduleStagingPath(t)
	gatewayPath, config, revision := gatewayRepositoryState(t)
	return schedulePath, gatewayPath, config, revision
}

func assertStorageHealthObservation(t *testing.T, got StorageObservation, operation, outcome, notice string, before time.Time) {
	t.Helper()
	if got.Operation != operation || got.Outcome != outcome || got.Notice != notice {
		t.Fatalf("unexpected storage observation: operation=%q outcome=%q notice=%q", got.Operation, got.Outcome, got.Notice)
	}
	if got.ObservedAt.IsZero() || got.ObservedAt.Before(before) || got.ObservedAt.After(time.Now()) || got.ObservedAt.Location() != time.UTC {
		t.Fatal("storage attempt did not record its UTC observation time")
	}
}

func TestStorageHealthUnknownAndCachedSnapshots(t *testing.T) {
	schedulePath, gatewayPath, config, revision := storageHealthFixture(t)
	rows := scheduleLoadRows(time.Now().UTC())
	setScheduleLoadRows(rows)
	gatewayState.Lock()
	gatewayState.Storage = StorageObservation{}
	gatewayState.Unlock()
	scheduleState.Lock()
	scheduleState.Storage = StorageObservation{}
	scheduleState.Unlock()
	gotConfig, gatewayObservation := GetGatewayConfigWithStorageObservation()
	gotRows, scheduleObservation := GetRelaySchedulesWithStorageObservation()
	if gotConfig != config || !reflect.DeepEqual(gotRows, rows) || GetScaleConfiguration().Revision != revision {
		t.Fatal("unknown health changed cached data or scale identity")
	}
	if gatewayObservation != (StorageObservation{Outcome: "unknown", Notice: "Hardware settings storage has not been checked; current-session data is shown."}) || scheduleObservation != (StorageObservation{Outcome: "unknown", Notice: "Relay schedules storage has not been checked; current-session data is shown."}) {
		t.Fatal("untouched storage should be unknown without inventing an attempt time")
	}
	if GatewayStorageObservation() != gatewayObservation || RelayScheduleStorageObservation() != scheduleObservation {
		t.Fatal("observation-only getters disagree with cached snapshots")
	}
	gotRows[0].ID = "caller-edited-copy"
	if !reflect.DeepEqual(GetRelaySchedules(), rows) {
		t.Fatal("snapshot caller mutated the schedule owner")
	}
	for _, path := range []string{schedulePath, gatewayPath} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("reading cached unknown health touched a selected storage file")
		}
	}
}

func TestStorageHealthGatewayLoadOutcomesAndPublication(t *testing.T) {
	for _, scenario := range []string{"missing", "read failure", "partial error", "invalid URL", "success"} {
		t.Run(scenario, func(t *testing.T) {
			_, path, prior, revision := storageHealthFixture(t)
			failure := errors.New("generated private read detail: " + path + " https://private.example/device?token=secret")
			repository := &gatewayRepositoryFixture{config: gatewayStagingConfig("health-after-load"), found: true}
			wantConfig, wantRevision, wantError := prior, revision, error(nil)
			outcome, notice := "failed", "Hardware settings could not be loaded; current-session data is shown and saved state is unconfirmed."
			switch scenario {
			case "missing":
				repository.found = false
				outcome, notice = "missing", "Hardware settings file was not found; current-session data is shown."
			case "read failure":
				repository.found, repository.loadError, wantError = false, failure, failure
			case "partial error":
				repository.loadError, wantError = failure, failure
			case "invalid URL":
				repository.config.ScaleURL = "https://private:secret@private.example/device"
			case "success":
				wantConfig, wantRevision = repository.config, revision+1
				outcome, notice = "ok", ""
			}
			selected := path + "-selected"
			before := time.Now()
			err := loadGatewayConfigWithRepository(selected, repository)
			if scenario == "invalid URL" {
				if err == nil || err.Error() != "use a valid http(s) device URL without embedded credentials" {
					t.Fatal("load changed the existing gateway validation error")
				}
			} else if err != wantError {
				t.Fatal("load changed the exact repository error")
			}
			gotConfig, observation := GetGatewayConfigWithStorageObservation()
			assertStorageHealthObservation(t, observation, "load", outcome, notice, before)
			if gotConfig != wantConfig || GetGatewayConfig() != wantConfig || GetScaleConfiguration().Revision != wantRevision || GatewayStorageObservation() != observation || repository.loads != 1 || repository.saves != 0 || repository.loadedPath != selected {
				t.Fatal("load health changed publication, revision, cached snapshot or repository calls")
			}
			gatewayState.RLock()
			gotPath := gatewayState.Path
			gatewayState.RUnlock()
			if gotPath != selected {
				t.Fatal("load health changed selected-path semantics")
			}
		})
	}
}

func TestStorageHealthGatewaySaveAndValidation(t *testing.T) {
	for _, scenario := range []string{"failure", "success", "empty path", "validation"} {
		t.Run(scenario, func(t *testing.T) {
			_, path, prior, revision := storageHealthFixture(t)
			previous := StorageObservation{Operation: "load", Outcome: "missing", ObservedAt: time.Now().UTC()}
			gatewayState.Lock()
			gatewayState.Storage = previous
			if scenario == "empty path" {
				gatewayState.Path = ""
			}
			gatewayState.Unlock()
			previous = GatewayStorageObservation()
			failure := errors.New("generated private save detail: " + path + " https://private.example/device?token=secret")
			repository := &gatewayRepositoryFixture{}
			candidate := gatewayStagingConfig("health-after-save")
			wantConfig, wantRevision, wantCalls := prior, revision, 1
			if scenario == "failure" {
				repository.saveError = failure
			} else if scenario == "success" {
				wantConfig, wantRevision = candidate, revision+1
			} else {
				wantCalls = 0
				if scenario == "validation" {
					candidate.SensorURL = "file:///generated-private-device"
				}
			}
			before := time.Now()
			err := saveGatewayConfigWithRepository(candidate, repository)
			switch scenario {
			case "failure":
				if err != failure {
					t.Fatal("save changed the exact repository error")
				}
			case "empty path":
				if err == nil || err.Error() != "hardware configuration storage is unavailable" {
					t.Fatal("save changed the unavailable-storage error")
				}
			case "validation":
				if err == nil || err.Error() != "use a valid http(s) device URL without embedded credentials" {
					t.Fatal("save changed the validation error")
				}
			default:
				if err != nil {
					t.Fatal("successful repository save failed")
				}
			}
			gotConfig, observation := GetGatewayConfigWithStorageObservation()
			if scenario == "validation" {
				if observation != previous {
					t.Fatal("validation without a storage attempt replaced its previous observation")
				}
			} else if scenario == "success" {
				assertStorageHealthObservation(t, observation, "save", "ok", "", before)
			} else {
				assertStorageHealthObservation(t, observation, "save", "failed", "Hardware settings save did not confirm saved state; current-session data may differ from disk after restart.", before)
			}
			if gotConfig != wantConfig || GetScaleConfiguration().Revision != wantRevision || GatewayStorageObservation() != observation || repository.loads != 0 || repository.saves != wantCalls {
				t.Fatal("save health changed validation, RAM publication, revision or repository calls")
			}
		})
	}
}

func TestStorageHealthGatewayValidationDoesNotWaitForOwner(t *testing.T) {
	_, _, prior, revision := storageHealthFixture(t)
	previous := observeStorage("gateway", "load", false, nil)
	invalid := gatewayStagingConfig("health-invalid-no-lock")
	invalid.ScaleURL = "https://private:secret@private.example/device"
	type result struct {
		observation StorageObservation
		err         error
	}
	done := make(chan result, 1)
	gatewayState.Lock()
	gatewayState.Storage = previous
	go func() {
		observation, err := SaveGatewayConfigWithStorageObservation(invalid)
		done <- result{observation, err}
	}()
	var got result
	blocked := false
	select {
	case got = <-done:
	case <-time.After(2 * time.Second):
		blocked = true
	}
	gatewayState.Unlock()
	if blocked {
		// Join a regressed implementation before inspecting or restoring state.
		select {
		case got = <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("invalid save did not finish after the owner lock was released")
		}
	}
	if blocked || got.err == nil || got.err.Error() != "use a valid http(s) device URL without embedded credentials" || got.observation != (StorageObservation{}) {
		t.Fatal("validation waited for the owner, changed its error or reported an unattempted storage operation")
	}
	if GetGatewayConfig() != prior || GetScaleConfiguration().Revision != revision || GatewayStorageObservation() != previous {
		t.Fatal("validation changed cached data, scale identity or the previous storage observation")
	}
}

func TestStorageHealthScheduleLoadOutcomesAndPublication(t *testing.T) {
	for _, scenario := range []string{"missing", "read failure", "partial error", "success"} {
		t.Run(scenario, func(t *testing.T) {
			path, _, _, _ := storageHealthFixture(t)
			prior := scheduleLoadRows(time.Now().UTC())
			setScheduleLoadRows(prior)
			candidate := []RelaySchedule{{ID: "generated-health-replacement", Channel: 2}}
			failure := errors.New("generated private schedule read: " + path + " https://private.example/relay?token=secret")
			found, wantError, wantRows := true, error(nil), prior
			outcome, notice := "failed", "Relay schedules could not be loaded; current-session data is shown and saved state is unconfirmed."
			switch scenario {
			case "missing":
				found = false
				outcome, notice = "missing", "Relay schedules file was not found; current-session data is shown."
			case "read failure":
				found, wantError = false, failure
			case "partial error":
				wantError = failure
			case "success":
				wantRows = candidate
				outcome, notice = "ok", ""
			}
			selected, calls := path+"-selected", 0
			repository := scheduleRepositoryFixture{load: func(gotPath string, borrowed []RelaySchedule) ([]RelaySchedule, bool, error) {
				calls++
				if gotPath != selected || !reflect.DeepEqual(borrowed, prior) {
					t.Error("health changed the repository load input")
				}
				return candidate, found, wantError
			}}
			before := time.Now()
			if err := loadRelaySchedulesWithRepository(selected, repository); err != wantError {
				t.Fatal("schedule load changed the exact repository error")
			}
			gotRows, observation := GetRelaySchedulesWithStorageObservation()
			assertStorageHealthObservation(t, observation, "load", outcome, notice, before)
			if !reflect.DeepEqual(gotRows, wantRows) || !reflect.DeepEqual(GetRelaySchedules(), wantRows) || RelayScheduleStorageObservation() != observation || calls != 1 {
				t.Fatal("schedule load health changed cache publication or repeated its repository read")
			}
			scheduleState.Lock()
			gotPath := scheduleState.Path
			scheduleState.Unlock()
			if gotPath != selected {
				t.Fatal("schedule load health changed selected-path semantics")
			}
		})
	}
}

func TestStorageHealthScheduleSaveOutcomes(t *testing.T) {
	for _, scenario := range []string{"failure", "success", "empty path"} {
		t.Run(scenario, func(t *testing.T) {
			path, _, _, _ := storageHealthFixture(t)
			rows := scheduleLoadRows(time.Now().UTC())
			setScheduleLoadRows(rows)
			failure := errors.New("generated private schedule save: " + path + " https://private.example/relay?token=secret")
			wantError, calls := error(nil), 0
			if scenario == "failure" {
				wantError = failure
			}
			repository := scheduleRepositoryFixture{save: func(gotPath string, borrowed []RelaySchedule) error {
				calls++
				if gotPath != path || !reflect.DeepEqual(borrowed, rows) {
					t.Error("health changed the repository save input")
				}
				return wantError
			}}
			before := time.Now()
			scheduleState.Lock()
			if scenario == "empty path" {
				scheduleState.Path = ""
			}
			err := persistSchedulesWithRepository(repository)
			scheduleState.Unlock()
			if scenario == "empty path" {
				if err == nil || err.Error() != "schedule storage unavailable" || calls != 0 {
					t.Fatal("unavailable schedule save changed its error or reached the repository")
				}
			} else if err != wantError || calls != 1 {
				t.Fatal("schedule save changed the exact repository error or repeated its write")
			}
			gotRows, observation := GetRelaySchedulesWithStorageObservation()
			if scenario == "success" {
				assertStorageHealthObservation(t, observation, "save", "ok", "", before)
			} else {
				assertStorageHealthObservation(t, observation, "save", "failed", "Relay schedules save did not confirm saved state; current-session data may differ from disk after restart.", before)
			}
			if !reflect.DeepEqual(gotRows, rows) || RelayScheduleStorageObservation() != observation {
				t.Fatal("schedule save health changed the owner cache or snapshot")
			}
		})
	}
}

func TestStorageHealthCachedGettersDoNotRetryStorageOrDevice(t *testing.T) {
	schedulePath, gatewayPath, _, _ := storageHealthFixture(t)
	config := gatewayStagingConfig("health-cached")
	gatewayRepository := &gatewayRepositoryFixture{config: config, found: true}
	if err := loadGatewayConfigWithRepository(gatewayPath, gatewayRepository); err != nil {
		t.Fatal("cannot seed cached gateway observation")
	}
	rows := scheduleLoadRows(time.Now().UTC())
	scheduleLoads := 0
	scheduleRepository := scheduleRepositoryFixture{load: func(string, []RelaySchedule) ([]RelaySchedule, bool, error) {
		scheduleLoads++
		return rows, true, nil
	}}
	if err := loadRelaySchedulesWithRepository(schedulePath, scheduleRepository); err != nil {
		t.Fatal("cannot seed cached schedule observation")
	}
	_, gatewayObservation := GetGatewayConfigWithStorageObservation()
	_, scheduleObservation := GetRelaySchedulesWithStorageObservation()
	// The selected files now contradict the successful cached observations.
	// Re-reading either file would fail; passive getters keep the same snapshots.
	poison := []byte("generated invalid storage; must remain unread and unchanged")
	for _, path := range []string{gatewayPath, schedulePath} {
		if err := os.WriteFile(path, poison, 0600); err != nil {
			t.Fatal("cannot prepare generated contradictory file")
		}
	}
	for i := 0; i < 3; i++ {
		gotConfig, gotGatewayObservation := GetGatewayConfigWithStorageObservation()
		gotRows, gotScheduleObservation := GetRelaySchedulesWithStorageObservation()
		if gotConfig != config || !reflect.DeepEqual(gotRows, rows) || gotGatewayObservation != gatewayObservation || gotScheduleObservation != scheduleObservation || GatewayStorageObservation() != gatewayObservation || RelayScheduleStorageObservation() != scheduleObservation || GetGatewayConfig() != config || !reflect.DeepEqual(GetRelaySchedules(), rows) {
			t.Fatal("cached getter reloaded storage, changed an observation or lost the matching value")
		}
		gotRows[0].ID = "caller-edited-snapshot"
	}
	if gatewayRepository.loads != 1 || gatewayRepository.saves != 0 || scheduleLoads != 1 {
		t.Fatal("cached getters retried a repository operation")
	}
	for _, path := range []string{gatewayPath, schedulePath} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, poison) {
			t.Fatal("cached getter rewrote generated storage")
		}
	}
}

func TestStorageHealthRunSchedulesRecordsDirtySaveFailure(t *testing.T) {
	path, _, _, _ := storageHealthFixture(t)
	now := time.Now().UTC()
	rows := []RelaySchedule{
		{ID: "expired-on", Endpoint: "http://127.0.0.1:1/forbidden-expired-relay", Channel: 1, At: now.Add(-2 * time.Minute), DurationSeconds: 30, Power: true, Status: "pending"},
		{ID: "expired-on_off", Endpoint: "http://127.0.0.1:1/forbidden-expired-relay", Channel: 1, At: now.Add(time.Hour), Power: false, Status: "pending"},
	}
	setScheduleLoadRows(rows)
	blocked := filepath.Join(filepath.Dir(path), "occupied-directory")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal("cannot prepare generated directory target")
	}
	marker := filepath.Join(blocked, "keep.txt")
	markerBytes := []byte("generated unrelated marker")
	if err := os.WriteFile(marker, markerBytes, 0600); err != nil {
		t.Fatal("cannot prepare generated target marker")
	}
	scheduleState.Lock()
	scheduleState.Path = blocked
	scheduleState.Unlock()
	before := time.Now()
	RunRelaySchedules(now)
	got, observation := GetRelaySchedulesWithStorageObservation()
	assertStorageHealthObservation(t, observation, "save", "failed", "Relay schedules save did not confirm saved state; current-session data may differ from disk after restart.", before)
	want := append([]RelaySchedule(nil), rows...)
	want[0].Status, want[0].Error = "skipped", "Start time passed while app was closed"
	if !reflect.DeepEqual(got, want) {
		t.Fatal("dirty save failure lost the skipped ON result or changed its future OFF recovery row")
	}
	RunRelaySchedules(now)
	if RelayScheduleStorageObservation() != observation || !reflect.DeepEqual(GetRelaySchedules(), want) {
		t.Fatal("a clean scheduler tick retried persistence or changed cached health")
	}
	assertScheduleStagingBytes(t, marker, markerBytes)
	if names := scheduleStagingNames(t, filepath.Dir(path)); !reflect.DeepEqual(names, []string{"occupied-directory"}) {
		t.Fatal("failed dirty save left a staged file or changed unrelated entries")
	}
}

func TestStorageHealthScheduleAddRollbackAndCancelRAMSemantics(t *testing.T) {
	path, _, _, _ := storageHealthFixture(t)
	prior := scheduleLoadRows(time.Now().UTC())
	setScheduleLoadRows(prior)
	scheduleState.Lock()
	scheduleState.Path = ""
	scheduleState.Unlock()
	addition := scheduleStagingFuture()
	addition.At = addition.At.Add(2 * time.Hour)
	before := time.Now()
	if err := AddRelaySchedule(addition); err == nil || err.Error() != "schedule storage unavailable" {
		t.Fatal("failed add changed the existing persistence error")
	}
	got, observation := GetRelaySchedulesWithStorageObservation()
	assertStorageHealthObservation(t, observation, "save", "failed", "Relay schedules save did not confirm saved state; current-session data may differ from disk after restart.", before)
	if !reflect.DeepEqual(got, prior) {
		t.Fatal("failed add did not roll back the new ON/OFF pair")
	}
	scheduleState.Lock()
	scheduleState.Path = path
	scheduleState.Unlock()
	before = time.Now()
	if err := AddRelaySchedule(addition); err != nil {
		t.Fatal("future pair could not be saved after restoring storage")
	}
	added, observation := GetRelaySchedulesWithStorageObservation()
	assertStorageHealthObservation(t, observation, "save", "ok", "", before)
	if len(added) != 4 || !reflect.DeepEqual(added[:2], prior) || !added[2].Power || added[3].Power || added[2].ID == "" || added[3].ID != added[2].ID+"_off" {
		t.Fatal("successful add did not retain the original rows and publish an ON/OFF pair")
	}
	diskBeforeCancel, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot read generated persisted schedules")
	}
	scheduleState.Lock()
	scheduleState.Path = ""
	scheduleState.Unlock()
	before = time.Now()
	if err := CancelRelaySchedule(prior[0].ID); err == nil || err.Error() != "schedule storage unavailable" {
		t.Fatal("failed cancel changed the existing persistence error")
	}
	cancelled, observation := GetRelaySchedulesWithStorageObservation()
	assertStorageHealthObservation(t, observation, "save", "failed", "Relay schedules save did not confirm saved state; current-session data may differ from disk after restart.", before)
	want := append([]RelaySchedule(nil), added...)
	want[0].Status, want[1].Status = "cancelled", "cancelled"
	if !reflect.DeepEqual(cancelled, want) {
		t.Fatal("failed cancel changed its existing current-session cancellation semantics")
	}
	assertScheduleStagingBytes(t, path, diskBeforeCancel)
	scheduleState.Lock()
	scheduleState.Path = path
	scheduleState.Unlock()
	before = time.Now()
	if err := CancelRelaySchedule(added[2].ID); err != nil {
		t.Fatal("pending pair could not be cancelled after restoring storage")
	}
	want[2].Status, want[3].Status = "cancelled", "cancelled"
	got, observation = GetRelaySchedulesWithStorageObservation()
	assertStorageHealthObservation(t, observation, "save", "ok", "", before)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("successful cancellation lost cached timer rows")
	}
	canonical, err := json.MarshalIndent(want, "", "  ")
	if err != nil {
		t.Fatal("cannot encode expected generated schedules")
	}
	assertScheduleStagingBytes(t, path, canonical)
}
