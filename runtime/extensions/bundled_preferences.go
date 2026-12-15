package extensions

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// The port stores only the bundled simulator's desired enabled preference.
// Manager remains the owner of admission, epochs, cancellation and readings.
type bundledPreferenceRepository interface {
	Load() (enabled bool, err error)
	Save(enabled bool) error
}

type preferences struct {
	Version int             `json:"version"`
	Enabled map[string]bool `json:"enabled"`
}

// This adapter preserves the existing v1 JSON and staged-file behavior. It is
// not a revision-aware store, permission migration or power-loss guarantee.
type bundledPreferencesFile struct{ path string }

func (s bundledPreferencesFile) Load() (bool, error) {
	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer file.Close() // The existing reader ignores close errors.
	data, err := io.ReadAll(io.LimitReader(file, BundledPreferenceMaxBytes+1))
	if err != nil {
		return false, err
	}
	var prefs preferences
	if len(data) > BundledPreferenceMaxBytes || json.Unmarshal(data, &prefs) != nil || prefs.Version != 1 {
		return false, errors.New("invalid preferences")
	}
	return prefs.Enabled[SimulatorID], nil
}

func (s bundledPreferencesFile) Save(enabled bool) error {
	if s.path == "" {
		return ErrPreference
	}
	if os.MkdirAll(filepath.Dir(s.path), 0700) != nil {
		return ErrPreference
	}
	data, _ := json.MarshalIndent(preferences{Version: 1, Enabled: map[string]bool{SimulatorID: enabled}}, "", "  ")
	// Reserve a new same-directory stage; never truncate or remove a path
	// merely because it has the old predictable .tmp name.
	temp, err := os.CreateTemp(filepath.Dir(s.path), ".extension-preference-*")
	if err != nil {
		return ErrPreference
	}
	name := temp.Name()
	defer os.Remove(name) // Only this call's exclusively created stage.
	n, err := temp.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = temp.Sync()
	}
	closeErr := temp.Close()
	if err != nil || closeErr != nil || os.Rename(name, s.path) != nil {
		return ErrPreference
	}
	return nil
}
