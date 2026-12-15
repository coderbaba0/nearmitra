package iot

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
)

// RelayScheduleMaxBytes is the admitted encoded relay-schedules.json limit.
const RelayScheduleMaxBytes = 8 << 20

type RelayScheduleStoreFactory func(string) (localfile.Store, error)

var (
	errScheduleStorage          = errors.New("Relay schedule storage is unavailable. New timers and scheduled ON requests are blocked; already-known OFF recovery remains available. Use an ordinary writable local, single-link file without EFS encryption within 8 MiB; preserve corrupt or recovery-pending data for review.")
	errScheduleCommittedWarning = errors.New("relay schedules committed; storage review required")
)

// ConfigureRelayScheduleStore binds one production revision owner before any
// load/save. It does not inspect the filesystem or replace a used owner.
func ConfigureRelayScheduleStore(path string, factory RelayScheduleStoreFactory) error {
	scheduleState.Lock()
	defer scheduleState.Unlock()
	if scheduleState.Used || scheduleState.Repository != nil {
		return errScheduleStorage
	}
	scheduleState.Repository = &guardedRelayScheduleRepository{path: path, factory: factory}
	return nil
}

func scheduleRepositoryLocked(candidate relayScheduleRepository) relayScheduleRepository {
	if scheduleState.Repository != nil {
		return scheduleState.Repository
	}
	if candidate != nil {
		return candidate
	}
	return fileRelayScheduleRepository{}
}

// A bound path is the composition snapshot, independent of a later directory
// lookup. Legacy unbound construction retains its no-directory behavior.
func loadRelaySchedulesForManager(path string, directoryAvailable bool) {
	scheduleState.Lock()
	defer scheduleState.Unlock()
	if guarded, ok := scheduleState.Repository.(*guardedRelayScheduleRepository); ok {
		path = guarded.path
	} else if !directoryAvailable {
		return
	}
	_ = loadRelaySchedulesLocked(path, nil)
}

type guardedRelayScheduleRepository struct {
	path    string
	factory RelayScheduleStoreFactory
	store   localfile.Store
	loaded  bool
	blocked bool
}

func (r *guardedRelayScheduleRepository) ready() bool {
	return r.loaded && !r.blocked && r.store != nil
}

func (r *guardedRelayScheduleRepository) Load(path string, prior []RelaySchedule) ([]RelaySchedule, bool, error) {
	if r.loaded || r.blocked {
		return nil, false, errScheduleStorage
	}
	r.loaded = true
	if path == "" || path != r.path || r.factory == nil {
		r.blocked = true
		return nil, false, errScheduleStorage
	}
	store, err := r.factory(path)
	if err != nil || store == nil {
		r.blocked = true
		return nil, false, errScheduleStorage
	}
	r.store = store
	result, err := store.Read()
	if err != nil || len(result.Data) > RelayScheduleMaxBytes || !result.Exists && len(result.Data) != 0 {
		r.blocked = true
		return nil, false, errScheduleStorage
	}
	if !result.Exists {
		return nil, false, nil
	}
	rows, err := decodeRelaySchedules(result.Data, prior)
	if err != nil || validateRelaySchedulePlan(rows) != nil {
		r.blocked = true
		return nil, false, errScheduleStorage
	}
	return rows, true, nil
}

func (r *guardedRelayScheduleRepository) Save(path string, rows []RelaySchedule) error {
	if !r.ready() || path != r.path {
		r.blocked = true
		return errScheduleStorage
	}
	if validateRelaySchedulePlan(rows) != nil {
		return errScheduleStorage
	}
	data, err := json.MarshalIndent(rows, "", "  ")
	if err != nil || len(data) > RelayScheduleMaxBytes {
		// Invalid/oversized candidates never consume the native revision.
		return errScheduleStorage
	}
	result := r.store.Write(data)
	if result.Outcome == localfile.Committed && result.Err == nil {
		if result.Warning != nil {
			r.blocked = true
			return errScheduleCommittedWarning
		}
		return nil
	}
	r.blocked = true
	return errScheduleStorage
}

func scheduleAdmissionErrorLocked() error {
	if guarded, ok := scheduleState.Repository.(*guardedRelayScheduleRepository); ok && !guarded.ready() {
		return errScheduleStorage
	}
	return nil
}

// Only production-bound schedules add this admission check. The OFF operation
// must already exist in the known saved plan; no recovery target is guessed.
func scheduleRecoveryKnownLocked(start RelaySchedule) bool {
	if _, guarded := scheduleState.Repository.(*guardedRelayScheduleRepository); !guarded {
		return true
	}
	if start.ID == "" || start.Endpoint == "" || start.Channel < 1 || start.Channel > 4 || start.DurationSeconds < 1 || start.DurationSeconds > 86400 {
		return false
	}
	starts, offs := 0, 0
	known := false
	for _, row := range scheduleState.Items {
		if row.ID == start.ID {
			starts++
		}
		if row.ID == start.ID+"_off" {
			offs++
			known = !row.Power && row.Status == "pending" && row.Endpoint == start.Endpoint && row.Channel == start.Channel && row.At.Equal(start.At.Add(time.Duration(start.DurationSeconds)*time.Second))
		}
	}
	return starts == 1 && offs == 1 && known
}

// Executable plans need an unambiguous saved OFF obligation. Historical rows
// that cannot execute retain the legacy JSON representation. This is not a
// peer permission or gateway identity check.
func validateRelaySchedulePlan(rows []RelaySchedule) error {
	byID := make(map[string][]int, len(rows))
	for i, row := range rows {
		byID[row.ID] = append(byID[row.ID], i)
	}
	for _, row := range rows {
		if row.Status != "pending" {
			continue
		}
		if row.ID == "" || len(byID[row.ID]) != 1 || row.Channel < 1 || row.Channel > 4 || row.At.IsZero() || row.Endpoint == "" || validateGateway(GatewayConfig{Relays: [4]string{row.Endpoint}}) != nil {
			return errScheduleStorage
		}
		if row.Power {
			indexes := byID[row.ID+"_off"]
			if row.DurationSeconds < 1 || row.DurationSeconds > 86400 || len(indexes) != 1 {
				return errScheduleStorage
			}
			off := rows[indexes[0]]
			if off.Power || off.Status != "pending" || off.Endpoint != row.Endpoint || off.Channel != row.Channel || !off.At.Equal(row.At.Add(time.Duration(row.DurationSeconds)*time.Second)) {
				return errScheduleStorage
			}
			continue
		}
		if !strings.HasSuffix(row.ID, "_off") {
			return errScheduleStorage
		}
		indexes := byID[strings.TrimSuffix(row.ID, "_off")]
		if len(indexes) != 1 {
			return errScheduleStorage
		}
		start := rows[indexes[0]]
		if !start.Power || start.Endpoint != row.Endpoint || start.Channel != row.Channel || start.At.IsZero() || start.DurationSeconds < 1 || start.DurationSeconds > 86400 || row.At.Before(start.At.Add(time.Duration(start.DurationSeconds)*time.Second)) {
			return errScheduleStorage
		}
		switch start.Status {
		case "pending", "completed", "failed", "skipped":
		default:
			return errScheduleStorage
		}
	}
	return nil
}
