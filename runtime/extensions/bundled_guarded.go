package extensions

import (
	"encoding/json"
	"errors"

	"nearmitra-windows-app/core/storage/localfile"
)

// BundledPreferenceMaxBytes is the existing v1 preference-file ceiling. Runtime
// composition uses the same limit for native reads and writes.
const BundledPreferenceMaxBytes = 8192

// Exact private sentinel: an arbitrary repository error is never proof of a
// commit. The existing preference_error field can carry the static warning.
var errPreferenceCommittedWarning = errors.New("bundled preference committed; storage review required")

const guardedPreferenceFailure = "Preference storage is unavailable. Use an existing writable local folder and a single-link, unencrypted file; network or linked locations are unsupported. Review recovery evidence or external changes before restarting. Disable still takes effect for this desktop session."

// Calls are serialized by Manager. This repository retains a single native
// revision, never runtime permission/session state. It does not create parents,
// change external grants, retry failures, repair markers or choose a fallback.
type guardedBundledPreferences struct {
	path    string
	factory localfile.Factory
	store   localfile.Store
	loaded  bool
	blocked bool
}

func (r *guardedBundledPreferences) Load() (bool, error) {
	if r.loaded || r.blocked || r.path == "" || r.factory == nil {
		r.blocked = true
		return false, ErrPreference
	}
	r.loaded = true
	r.store = r.factory(r.path)
	if r.store == nil {
		r.blocked = true
		return false, ErrPreference
	}
	result, err := r.store.Read()
	if err != nil || (!result.Exists && len(result.Data) != 0) {
		r.blocked = true
		return false, ErrPreference
	}
	if !result.Exists {
		return false, nil
	}
	if len(result.Data) > BundledPreferenceMaxBytes {
		r.blocked = true // A store violating its ceiling cannot establish a revision.
		return false, ErrPreference
	}
	var value preferences
	if json.Unmarshal(result.Data, &value) != nil || value.Version != 1 {
		// A successful raw read establishes a revision. As before, invalid v1
		// input is disabled until an explicit enabled-preference save replaces it.
		return false, ErrPreference
	}
	return value.Enabled[SimulatorID], nil
}

func (r *guardedBundledPreferences) Save(enabled bool) error {
	if !r.loaded || r.blocked || r.store == nil {
		return ErrPreference
	}
	data, err := json.MarshalIndent(preferences{Version: 1, Enabled: map[string]bool{SimulatorID: enabled}}, "", "  ")
	if err != nil || len(data) > BundledPreferenceMaxBytes {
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
	if result.Outcome != localfile.NotCommitted || result.Err == nil || result.Warning != nil {
		r.blocked = true // Unknown or contradictory outcomes cannot authorize access.
	}
	return ErrPreference
}
