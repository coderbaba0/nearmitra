package wan

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// preferenceRepository supplies typed persisted preferences, independently of
// runtime ON/OFF state. Load distinguishes true first use from invalid storage.
// Save errors do not establish whether bytes changed: the legacy adapter can
// fail after a partial write. The service owns the sticky error and RAM policy.
type preferenceRepository interface {
	Load() (WanConfig, bool, error)
	Save(WanConfig) error
}

// Select the adapter under the existing service mutex. Recreate the default
// adapter so current path resolution and late-configured write fixtures retain
// their legacy behavior; there is no second cache, revision or lifecycle owner.
func (ws *WanService) preferenceRepositoryLocked() preferenceRepository {
	if ws.preferences != nil {
		return ws.preferences
	}
	return filePreferenceRepository{
		path:      filepath.Join(ws.getAppDataDir(), "wan_config.json"),
		writeFile: ws.writeConfigFile,
	}
}

// This is the existing file behavior, not a recoverable or atomic writer. No
// new size/location/permission policy is applied to wan_config.json here.
type filePreferenceRepository struct {
	path      string
	writeFile func(string, []byte, os.FileMode) error
}

func (r filePreferenceRepository) Load() (WanConfig, bool, error) {
	data, err := os.ReadFile(r.path)
	if os.IsNotExist(err) {
		if _, statErr := os.Lstat(r.path); os.IsNotExist(statErr) {
			return WanConfig{}, false, nil
		}
	}
	if err != nil {
		return WanConfig{}, false, ErrPreference
	}
	config, err := decodePreferenceDocument(data)
	return config, err == nil, err
}

// Both adapters consume the same legacy JSON contract, including the required
// boolean and compatible unknown fields. Runtime defaults remain in the service.
func decodePreferenceDocument(data []byte) (WanConfig, error) {
	var saved struct {
		InternetModeEnabled *bool            `json:"internet_mode_enabled"`
		DiscoveryMode       WanDiscoveryMode `json:"discovery_mode"`
		FirebaseRTDBUrl     string           `json:"firebase_rtdb_url"`
	}
	if json.Unmarshal(data, &saved) != nil || saved.InternetModeEnabled == nil {
		return WanConfig{}, ErrPreference
	}
	return WanConfig{
		InternetModeEnabled: *saved.InternetModeEnabled,
		DiscoveryMode:       saved.DiscoveryMode,
		FirebaseRTDBUrl:     saved.FirebaseRTDBUrl,
	}, nil
}

func (r filePreferenceRepository) Save(config WanConfig) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err == nil {
		write := r.writeFile
		if write == nil {
			write = os.WriteFile
		}
		err = write(r.path, data, 0644)
	}
	if err != nil {
		return ErrPreference
	}
	return nil
}
