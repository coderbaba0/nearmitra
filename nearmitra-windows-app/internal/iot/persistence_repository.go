package iot

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Repositories supply typed persisted data, not another runtime or cache. The
// existing state owners select paths, serialize access and publish successful
// results. These adapters retain the current file policy and staged writer;
// they do not add recovery, revision checks or automatic repair.
type gatewayConfigRepository interface {
	Load(path string) (GatewayConfig, bool, error)
	Save(path string, config GatewayConfig) error
}

type relayScheduleRepository interface {
	// prior is borrowed read-only for this synchronous call, including its
	// backing capacity. Implementations must neither mutate nor retain it.
	Load(path string, prior []RelaySchedule) ([]RelaySchedule, bool, error)
	// rows is also borrowed read-only while the caller holds its existing lock.
	Save(path string, rows []RelaySchedule) error
}

type fileGatewayConfigRepository struct{}

func (fileGatewayConfigRepository) Load(path string) (GatewayConfig, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return GatewayConfig{}, false, nil
	}
	if err != nil {
		return GatewayConfig{}, false, err
	}
	config, err := decodeGatewayConfig(data)
	if err != nil {
		return GatewayConfig{}, false, err
	}
	return config, true, nil
}

// Both gateway adapters retain the exact permissive legacy JSON conventions.
// URL validation remains the caller's responsibility in the legacy adapter.
func decodeGatewayConfig(data []byte) (GatewayConfig, error) {
	var value GatewayConfig
	if err := json.Unmarshal(data, &value); err != nil {
		return GatewayConfig{}, err
	}
	return value, nil
}

func (fileGatewayConfigRepository) Save(path string, config GatewayConfig) error {
	// Preserve gateway's existing directory-before-encoding order.
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(config, "", "  ")
	return writeStagedFile(path, data)
}

type fileRelayScheduleRepository struct{}

func (fileRelayScheduleRepository) Load(path string, prior []RelaySchedule) ([]RelaySchedule, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	loaded, err := decodeRelaySchedules(data, prior)
	if err != nil {
		return nil, false, err
	}
	return loaded, true, nil
}

// Both adapters retain legacy null/empty, duplicate/unknown fields and warm
// omitted-field inheritance without mutating borrowed backing storage.
func decodeRelaySchedules(data []byte, prior []RelaySchedule) ([]RelaySchedule, error) {
	// Unmarshal can mutate earlier rows before a later type error. Copy the
	// full backing capacity only after a successful read, preserving successful
	// warm-load omitted fields even if decoding extends the visible slice.
	var loaded []RelaySchedule
	if prior != nil {
		loaded = make([]RelaySchedule, cap(prior))
		copy(loaded, prior[:cap(prior)])
		loaded = loaded[:len(prior)]
	}
	if err := json.Unmarshal(data, &loaded); err != nil {
		return nil, err
	}
	return loaded, nil
}

func (fileRelayScheduleRepository) Save(path string, rows []RelaySchedule) error {
	// Unlike gateway settings, schedule encoding can fail (for example an
	// invalid timestamp); preserve encoding-before-directory-creation order.
	data, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return writeStagedFile(path, data)
}
