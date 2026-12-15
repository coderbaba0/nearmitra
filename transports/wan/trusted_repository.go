package wan

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// trustedRepository is the saved-list boundary, not authentication or a grant
// authority. The service validates complete loads and normalizes its own cache.
// Errors do not establish rollback or durable revocation. In particular, the
// legacy service facade ignores errors; guarded production storage additionally
// exposes local persistence health without changing RAM/backend trust policy.
type trustedRepository interface {
	Load() ([]*WanDevice, error)
	Save([]*WanDevice) error
}

var errTrustedStorage = errors.New("saved trusted devices could not be loaded or saved")

func (ws *WanService) trustedRepositoryLocked() trustedRepository {
	if ws.trusted != nil {
		return ws.trusted
	}
	return fileTrustedRepository{path: filepath.Join(ws.getAppDataDir(), "wan_trusted.json")}
}

// This adapter retains the old file/JSON behavior. It adds no limit, path
// restriction, recovery/CAS protocol, permission change or automatic repair.
type fileTrustedRepository struct{ path string }

func (r fileTrustedRepository) Load() ([]*WanDevice, error) {
	data, err := os.ReadFile(r.path)
	if err != nil {
		return nil, errTrustedStorage
	}
	return decodeTrustedDocument(data)
}

// Keep the legacy JSON codec shared; the guarded role separately rejects nil
// entries before the service publishes any part of a newly loaded list.
func decodeTrustedDocument(data []byte) ([]*WanDevice, error) {
	var list []*WanDevice
	if json.Unmarshal(data, &list) != nil {
		return nil, errTrustedStorage
	}
	return list, nil
}

func (r fileTrustedRepository) Save(list []*WanDevice) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err == nil {
		err = os.WriteFile(r.path, data, 0644)
	}
	if err != nil {
		return errTrustedStorage
	}
	return nil
}
