package iot

import "time"

// StorageObservation describes the last file-operation attempt, not hardware
// readiness, a remote acknowledgment or proof of power-loss durability.
// Each existing state owner records and snapshots it under its own lock.
type StorageObservation struct {
	Operation  string
	Outcome    string
	ObservedAt time.Time
	Notice     string
}

func observeStorage(kind, operation string, found bool, err error) StorageObservation {
	value := StorageObservation{Operation: operation, Outcome: "ok", ObservedAt: time.Now().UTC()}
	if err != nil {
		value.Outcome = "failed"
	} else if operation == "load" && !found {
		value.Outcome = "missing"
	}
	return storageNotice(kind, value)
}

func storageNotice(kind string, value StorageObservation) StorageObservation {
	if value.Outcome == "" {
		value.Outcome = "unknown"
	}
	noun := "Hardware settings"
	if kind == "schedules" {
		noun = "Relay schedules"
	}
	switch value.Outcome {
	case "unknown":
		value.Notice = noun + " storage has not been checked; current-session data is shown."
	case "missing":
		value.Notice = noun + " file was not found; current-session data is shown."
	case "failed":
		if value.Operation == "load" {
			value.Notice = noun + " could not be loaded; current-session data is shown and saved state is unconfirmed."
		} else {
			value.Notice = noun + " save did not confirm saved state; current-session data may differ from disk after restart."
		}
	case "warning":
		value.Notice = noun + " were saved locally, but storage cleanup requires review; further file saves are unavailable. Hardware state is separate."
	default:
		value.Notice = ""
	}
	return value
}

func GatewayStorageObservation() StorageObservation {
	gatewayState.RLock()
	defer gatewayState.RUnlock()
	return storageNotice("gateway", gatewayState.Storage)
}

func RelayScheduleStorageObservation() StorageObservation {
	scheduleState.Lock()
	defer scheduleState.Unlock()
	return storageNotice("schedules", scheduleState.Storage)
}
