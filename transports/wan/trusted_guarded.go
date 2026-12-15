package wan

import (
	"encoding/json"
	"errors"

	"nearmitra-windows-app/core/storage/localfile"
)

// TrustedMaxBytes applies only to the approved wan_trusted.json role.
const TrustedMaxBytes = 8 << 20

type TrustedStoreFactory func(string) (localfile.Store, error)

var errTrustedCommittedWarning = errors.New("WAN trusted list committed; storage review required")

const trustedCleanupWarning = "The WAN trusted-device list was saved locally, but storage cleanup requires review; further local saves are unavailable. Backend trust is separate."
const guardedTrustedFailure = "WAN trusted-device storage is unavailable. Current-session trust may differ from saved data, and backend synchronization may restore peers. Use an ordinary writable local, single-link, unencrypted file within the 8 MiB limit; review recovery evidence or external changes."

// ConfigureTrustedStore selects one local file owner before any trust load/save.
// Binding does no I/O, cannot reset a used owner and never selects a fallback.
func (ws *WanService) ConfigureTrustedStore(path string, factory TrustedStoreFactory) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.trustedUsed || ws.trusted != nil || ws.running {
		return errTrustedStorage
	}
	ws.trusted = &guardedTrustedRepository{path: path, factory: factory}
	return nil
}

type guardedTrustedRepository struct {
	path        string
	factory     TrustedStoreFactory
	store       localfile.Store
	initialized bool
	read        bool
	blocked     bool
}

func (r *guardedTrustedRepository) Load() ([]*WanDevice, error) {
	if r.blocked {
		return nil, errTrustedStorage
	}
	if !r.initialized {
		r.initialized = true
		if r.path == "" || r.factory == nil {
			r.blocked = true
			return nil, errTrustedStorage
		}
		store, err := r.factory(r.path)
		if err != nil || store == nil {
			r.blocked = true
			return nil, errTrustedStorage
		}
		r.store = store
	}
	result, err := r.store.Read()
	if err != nil || len(result.Data) > TrustedMaxBytes || !result.Exists && len(result.Data) != 0 {
		r.blocked = true
		return nil, errTrustedStorage
	}
	r.read = true
	if !result.Exists {
		return nil, nil
	}
	list, err := decodeTrustedDocument(result.Data)
	if err != nil || !validTrustedRows(list) {
		r.blocked = true
		return nil, errTrustedStorage
	}
	return list, nil
}

func validTrustedRows(list []*WanDevice) bool {
	for _, device := range list {
		if device == nil {
			return false
		}
	}
	return true
}

func (r *guardedTrustedRepository) Save(list []*WanDevice) error {
	if !r.read || r.blocked || r.store == nil {
		return errTrustedStorage
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil || len(data) > TrustedMaxBytes || !validTrustedRows(list) {
		r.blocked = true
		return errTrustedStorage
	}
	result := r.store.Write(data)
	if result.Outcome == localfile.Committed && result.Err == nil {
		if result.Warning != nil {
			r.blocked = true
			return errTrustedCommittedWarning
		}
		return nil
	}
	r.blocked = true
	return errTrustedStorage
}

// TrustedStorageHealth observes local persistence only. It grants no trust and
// makes no statement about remote deletion, authentication or future re-import.
func (ws *WanService) TrustedStorageHealth() (string, string) {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.trustedStorageErrorLocked(), ws.trustedWarning
}

func (ws *WanService) trustedStorageErrorLocked() string {
	if ws.trustedErr != nil {
		return guardedTrustedFailure
	}
	return ""
}
