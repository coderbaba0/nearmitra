package wan

import (
	"encoding/json"
	"errors"

	"nearmitra-windows-app/core/storage/localfile"
)

// PreferenceMaxBytes is the approved encoded wan_config.json read/write limit.
// It is independent of trust files, credential records and file transfers.
const PreferenceMaxBytes = 8 << 20

// PreferenceStoreFactory prepares the supported parent and supplies one store
// at first load. The service serializes it; the factory must not reenter it.
type PreferenceStoreFactory func(path string) (localfile.Store, error)

var errPreferenceCommittedWarning = errors.New("WAN preference committed; storage review required")

const preferenceCleanupWarning = "WAN settings were saved, but storage cleanup requires review; further saves are unavailable until recovery is reviewed."
const guardedPreferenceFailure = "WAN settings are unavailable. Use an ordinary writable local, single-link, unencrypted file within the 8 MiB limit. Review recovery evidence or external changes before restarting; OFF/privacy may be effective only in this desktop session."

// ConfigurePreferenceStore binds production storage before Init or any load/save.
// It performs no I/O and never replaces an already used/bound owner. A missing
// path/factory fails closed at load rather than selecting the legacy adapter.
func (ws *WanService) ConfigurePreferenceStore(path string, factory PreferenceStoreFactory) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.preferenceUsed || ws.preferences != nil || ws.running {
		return ErrPreference
	}
	ws.preferences = &guardedPreferenceRepository{path: path, factory: factory}
	return nil
}

type guardedPreferenceRepository struct {
	path        string
	factory     PreferenceStoreFactory
	store       localfile.Store
	initialized bool
	read        bool
	blocked     bool
}

func (r *guardedPreferenceRepository) Load() (WanConfig, bool, error) {
	if r.blocked {
		return WanConfig{}, false, ErrPreference
	}
	if !r.initialized {
		r.initialized = true
		if r.path == "" || r.factory == nil {
			r.blocked = true
			return WanConfig{}, false, ErrPreference
		}
		store, err := r.factory(r.path)
		if err != nil || store == nil {
			r.blocked = true
			return WanConfig{}, false, ErrPreference
		}
		r.store = store
	}
	result, err := r.store.Read()
	if err != nil || len(result.Data) > PreferenceMaxBytes || !result.Exists && len(result.Data) != 0 {
		r.blocked = true
		return WanConfig{}, false, ErrPreference
	}
	r.read = true
	if !result.Exists {
		return WanConfig{}, false, nil
	}
	config, err := decodePreferenceDocument(result.Data)
	if err != nil {
		r.blocked = true
		return WanConfig{}, false, ErrPreference
	}
	return config, true, nil
}

func (r *guardedPreferenceRepository) Save(config WanConfig) error {
	if !r.read || r.blocked || r.store == nil {
		return ErrPreference
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil || len(data) > PreferenceMaxBytes {
		r.blocked = true
		return ErrPreference
	}
	result := r.store.Write(data)
	if result.Outcome == localfile.Committed && result.Err == nil {
		if result.Warning != nil {
			r.blocked = true
			return errPreferenceCommittedWarning
		}
		return nil
	}
	r.blocked = true // The owner never repairs/retries an uncertain or failed save.
	return ErrPreference
}
