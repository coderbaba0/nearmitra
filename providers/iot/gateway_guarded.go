package iot

import (
	"encoding/json"
	"errors"

	"nearmitra-windows-app/core/storage/localfile"
)

// GatewayConfigMaxBytes is the approved hardware.json encoded read/write limit.
// It is independent of relay schedules, media and transfer quotas.
const GatewayConfigMaxBytes = 8 << 20

type GatewayStoreFactory func(string) (localfile.Store, error)

var (
	errGatewayStorage          = errors.New("Hardware settings storage is unavailable. Use an ordinary writable local, single-link file without EFS encryption within 8 MiB; preserve corrupt or recovery-pending data for review.")
	errGatewayCommittedWarning = errors.New("hardware settings committed; storage review required")
)

// ConfigureGatewayStore is production composition, before NewManager or any
// load/save. Binding performs no I/O and cannot replace a used/bound owner.
func ConfigureGatewayStore(path string, factory GatewayStoreFactory) error {
	gatewayState.Lock()
	defer gatewayState.Unlock()
	if gatewayState.Used || gatewayState.Repository != nil {
		return errGatewayStorage
	}
	gatewayState.Repository = &guardedGatewayRepository{path: path, factory: factory}
	return nil
}

func gatewayRepositoryLocked(candidate gatewayConfigRepository) gatewayConfigRepository {
	if gatewayState.Repository != nil {
		return gatewayState.Repository
	}
	if candidate != nil {
		return candidate
	}
	return fileGatewayConfigRepository{}
}

// The bound path is the configuration snapshot chosen at composition. Manager
// initialization cannot relabel it if UserConfigDir changes between calls.
// Missing directories keep the legacy unbound no-I/O behavior.
func loadGatewayConfigForManager(path string, directoryAvailable bool) {
	gatewayState.Lock()
	defer gatewayState.Unlock()
	if guarded, ok := gatewayState.Repository.(*guardedGatewayRepository); ok {
		path = guarded.path
	} else if !directoryAvailable {
		return
	}
	_ = loadGatewayConfigLocked(path, nil)
}

// gatewayState serializes this one file/revision owner. It never recreates its
// store, falls back, repairs data, changes path or rereads a consumed revision.
type guardedGatewayRepository struct {
	path    string
	factory GatewayStoreFactory
	store   localfile.Store
	loaded  bool
	blocked bool
}

func (r *guardedGatewayRepository) Load(path string) (GatewayConfig, bool, error) {
	if r.loaded || r.blocked {
		return GatewayConfig{}, false, errGatewayStorage
	}
	r.loaded = true
	if path == "" || path != r.path || r.factory == nil {
		r.blocked = true
		return GatewayConfig{}, false, errGatewayStorage
	}
	store, err := r.factory(path)
	if err != nil || store == nil {
		r.blocked = true
		return GatewayConfig{}, false, errGatewayStorage
	}
	r.store = store
	result, err := store.Read()
	if err != nil || len(result.Data) > GatewayConfigMaxBytes || !result.Exists && len(result.Data) != 0 {
		r.blocked = true
		return GatewayConfig{}, false, errGatewayStorage
	}
	if !result.Exists {
		return GatewayConfig{}, false, nil
	}
	value, err := decodeGatewayConfig(result.Data)
	if err != nil || validateGateway(value) != nil {
		r.blocked = true
		return GatewayConfig{}, false, errGatewayStorage
	}
	return value, true, nil
}

func (r *guardedGatewayRepository) Save(path string, value GatewayConfig) error {
	if !r.loaded || r.blocked || r.store == nil || path != r.path {
		r.blocked = true
		return errGatewayStorage
	}
	if validateGateway(value) != nil {
		return errGatewayStorage
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil || len(data) > GatewayConfigMaxBytes {
		// No native write occurred; correcting an oversized candidate does not
		// lose the already loaded revision or block a subsequent valid save.
		return errGatewayStorage
	}
	result := r.store.Write(data)
	if result.Outcome == localfile.Committed && result.Err == nil {
		if result.Warning != nil {
			r.blocked = true
			return errGatewayCommittedWarning
		}
		return nil
	}
	r.blocked = true
	return errGatewayStorage
}
