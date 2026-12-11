package iot

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"
)

type RelaySchedule struct {
	ID              string    `json:"id"`
	Endpoint        string    `json:"endpoint"`
	Channel         int       `json:"channel"`
	At              time.Time `json:"at"`
	DurationSeconds int       `json:"duration_seconds"`
	Power           bool      `json:"power"`
	Status          string    `json:"status"`
	Error           string    `json:"error,omitempty"`
}

var scheduleState = struct {
	sync.Mutex
	Path       string
	Items      []RelaySchedule
	Storage    StorageObservation
	Repository relayScheduleRepository
	Used       bool
}{}

func LoadRelaySchedules(path string) error {
	return loadRelaySchedulesWithRepository(path, fileRelayScheduleRepository{})
}

func loadRelaySchedulesWithRepository(path string, repository relayScheduleRepository) error {
	scheduleState.Lock()
	defer scheduleState.Unlock()
	return loadRelaySchedulesLocked(path, repository)
}

func loadRelaySchedulesLocked(path string, candidate relayScheduleRepository) error {
	repository := scheduleRepositoryLocked(candidate)
	if guarded, ok := repository.(*guardedRelayScheduleRepository); ok && (guarded.loaded || path != guarded.path) {
		return errScheduleStorage
	}
	scheduleState.Used = true
	scheduleState.Path = path
	loaded, found, err := repository.Load(path, scheduleState.Items)
	scheduleState.Storage = observeStorage("schedules", "load", found, err)
	if err != nil || !found {
		return err
	}
	scheduleState.Items = loaded
	return nil
}
func persistSchedules() error {
	return persistSchedulesWithRepository(fileRelayScheduleRepository{})
}

// The existing callers hold scheduleState's lock for this synchronous save.
func persistSchedulesWithRepository(repository relayScheduleRepository) error {
	scheduleState.Used = true
	repository = scheduleRepositoryLocked(repository)
	if scheduleState.Path == "" {
		err := fmt.Errorf("schedule storage unavailable")
		scheduleState.Storage = observeStorage("schedules", "save", false, err)
		return err
	}
	err := repository.Save(scheduleState.Path, scheduleState.Items)
	scheduleState.Storage = observeStorage("schedules", "save", false, err)
	if _, guarded := repository.(*guardedRelayScheduleRepository); guarded && err == errScheduleCommittedWarning {
		scheduleState.Storage.Outcome = "warning"
		scheduleState.Storage = storageNotice("schedules", scheduleState.Storage)
		return nil
	}
	return err
}
func GetRelaySchedules() []RelaySchedule {
	items, _ := GetRelaySchedulesWithStorageObservation()
	return items
}

func GetRelaySchedulesWithStorageObservation() ([]RelaySchedule, StorageObservation) {
	scheduleState.Lock()
	defer scheduleState.Unlock()
	return append([]RelaySchedule{}, scheduleState.Items...), storageNotice("schedules", scheduleState.Storage)
}
func AddRelaySchedule(s RelaySchedule) error {
	_, err := AddRelayScheduleWithStorageObservation(s)
	return err
}

func AddRelayScheduleWithStorageObservation(s RelaySchedule) (StorageObservation, error) {
	if s.Channel < 1 || s.Channel > 4 || GetGatewayConfig().Relays[s.Channel-1] == "" {
		return StorageObservation{}, fmt.Errorf("configure a relay channel first")
	}
	if !s.At.After(time.Now()) || s.At.After(time.Now().Add(365*24*time.Hour)) || s.DurationSeconds < 1 || s.DurationSeconds > 86400 {
		return StorageObservation{}, fmt.Errorf("choose a future time within one year and duration of 1–86400 seconds")
	}
	s.Endpoint = GetGatewayConfig().Relays[s.Channel-1]
	s.ID = strconv.FormatInt(time.Now().UnixNano(), 10)
	s.Status = "pending"
	s.Power = true
	s.Error = ""
	// Persist the OFF operation before any ON request can run, including after restart.
	off := RelaySchedule{ID: s.ID + "_off", Endpoint: s.Endpoint, Channel: s.Channel, At: s.At.Add(time.Duration(s.DurationSeconds) * time.Second), Power: false, Status: "pending"}
	scheduleState.Lock()
	defer scheduleState.Unlock()
	if err := scheduleAdmissionErrorLocked(); err != nil {
		return storageNotice("schedules", scheduleState.Storage), err
	}
	pendingOff := map[string]bool{}
	for _, entry := range scheduleState.Items {
		if !entry.Power && entry.Status == "pending" {
			pendingOff[entry.ID] = true
		}
	}
	for _, existing := range scheduleState.Items {
		if existing.Power && existing.Endpoint == s.Endpoint && pendingOff[existing.ID+"_off"] && existing.Status != "cancelled" && existing.Status != "skipped" && s.At.Before(existing.At.Add(time.Duration(existing.DurationSeconds)*time.Second)) && existing.At.Before(off.At) {
			return StorageObservation{}, fmt.Errorf("this relay already has an overlapping timer")
		}
	}
	old := scheduleState.Items
	scheduleState.Items = append(append([]RelaySchedule{}, old...), s, off)
	if err := persistSchedules(); err != nil {
		scheduleState.Items = old
		return scheduleState.Storage, err
	}
	return scheduleState.Storage, nil
}
func RunRelaySchedules(now time.Time) {
	runRelaySchedulesContext(context.Background(), now)
}

// The worker context controls admission, not an already admitted relay command.
// Its real outcome and existing recovery record must still be persisted. Stop
// never sends cleanup commands or removes pending OFF operations.
func runRelaySchedulesContext(ctx context.Context, now time.Time) {
	if ctx == nil || ctx.Err() != nil {
		return
	}
	scheduleState.Lock()
	defer scheduleState.Unlock()
	if ctx.Err() != nil {
		return
	}
	dirty := false
	defer func() {
		if dirty {
			_ = persistSchedules()
		}
	}()
	for i := range scheduleState.Items {
		if ctx.Err() != nil {
			break
		}
		s := &scheduleState.Items[i]
		if s.Status != "pending" || now.Before(s.At) {
			continue
		}
		if s.Power && (scheduleAdmissionErrorLocked() != nil || !scheduleRecoveryKnownLocked(*s)) {
			// Preserve pending OFF rows and their retries even after persistence
			// becomes uncertain. A blocked ON is never sent to the provider.
			continue
		}
		if s.Power && (now.Sub(s.At) > time.Minute || !now.Before(s.At.Add(time.Duration(s.DurationSeconds)*time.Second))) {
			dirty = true
			s.Status = "skipped"
			s.Error = "Start time passed while app was closed"
			continue
		}
		if s.Power {
			if _, bound := scheduleState.Repository.(*guardedRelayScheduleRepository); bound {
				// Revalidate the retained native revision before the side effect.
				// A cached successful load cannot establish that the file is still
				// writable/current or that recovery evidence has not appeared.
				if persistSchedules() != nil || scheduleAdmissionErrorLocked() != nil {
					continue
				}
			}
		}
		if ctx.Err() != nil {
			break
		}
		relayOperations.Lock()
		if ctx.Err() != nil {
			relayOperations.Unlock()
			break
		}
		dirty = true
		_, err := func() (result map[string]interface{}, err error) {
			defer relayOperations.Unlock()
			// A provider panic is an uncertain result, not permission to retry ON
			// after restart. Preserve the existing OFF recovery row. The worker
			// contains the fault after the retained plan save below has run.
			defer func() {
				if fault := recover(); fault != nil {
					s.Error = "Relay result could not be established"
					if s.Power {
						s.Status = "failed"
					} else {
						s.At = now.Add(10 * time.Second)
					}
					panic(fault)
				}
			}()
			return setRelayEndpoint(context.Background(), s.Endpoint, s.Power)
		}()
		if err != nil {
			s.Error = err.Error()
			if s.Power {
				s.Status = "failed"
			} else {
				s.At = now.Add(10 * time.Second)
			}
		} else {
			s.Status = "completed"
			s.Error = ""
		}
	}
}

// CancelRelaySchedule cancels a timer pair. If its ON was acknowledged, OFF must
// be acknowledged before the recovery operation can be removed.
func CancelRelaySchedule(id string) error {
	_, err := CancelRelayScheduleWithStorageObservation(id)
	return err
}

func CancelRelayScheduleWithStorageObservation(id string) (StorageObservation, error) {
	scheduleState.Lock()
	defer scheduleState.Unlock()
	index := -1
	for i, s := range scheduleState.Items {
		if s.ID == id && s.Power {
			index = i
			break
		}
	}
	if index < 0 {
		return StorageObservation{}, fmt.Errorf("timer not found")
	}
	start := scheduleState.Items[index]
	if start.Status == "completed" || start.Status == "failed" {
		relayOperations.Lock()
		_, err := setRelayEndpoint(context.Background(), start.Endpoint, false)
		relayOperations.Unlock()
		if err != nil {
			return StorageObservation{}, fmt.Errorf("could not confirm OFF; recovery timer retained: %w", err)
		}
	}
	for i := range scheduleState.Items {
		if scheduleState.Items[i].ID == id || scheduleState.Items[i].ID == id+"_off" {
			scheduleState.Items[i].Status = "cancelled"
		}
	}
	err := persistSchedules()
	return scheduleState.Storage, err
}
