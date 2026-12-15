//go:build windows

package extensions

import (
	"errors"
	"os"

	"nearmitra-windows-app/core/storage/localfile"
)

// AccessMaxBytes is the existing DPAPI ciphertext format limit, not the bundled
// preference limit or a bound on plaintext allocation before encryption.
const AccessMaxBytes = protectedFileMaxBytes

type AccessStoreFactory func(string) (localfile.Store, error)

var errAccessCommittedWarning = errors.New("protected access committed; storage review required")

const accessCleanupWarning = "Protected external access was saved locally, but storage cleanup requires review; further file saves are unavailable. Remote revocation is separate."
const guardedAccessFailure = "Protected external-access storage is unavailable. Use an ordinary writable local, single-link file without EFS encryption, within 64 KiB; DPAPI protection is unchanged. Review recovery evidence or external changes. Session-only removal is not proof of saved or remote revocation."

// ExternalManager serializes one repository. This store owns only encrypted
// file revisions; grants, epochs, sessions and remote policy remain in the
// existing manager. It never retries, replaces its store or selects a fallback.
type guardedExternalAccess struct {
	path    string
	factory AccessStoreFactory
	store   localfile.Store
	loaded  bool
	blocked bool
	catalog *adapterCatalog // Same immutable declarations as its owning manager.
}

func (r *guardedExternalAccess) approvedCatalog() *adapterCatalog {
	if r.catalog != nil {
		return r.catalog
	}
	return defaultAdapterCatalog
}

func (r *guardedExternalAccess) Load() (externalConfig, error) {
	if r.loaded || r.blocked || r.path == "" || r.factory == nil {
		r.blocked = true
		return externalConfig{}, ErrPreference
	}
	r.loaded = true
	store, err := r.factory(r.path)
	if err != nil || store == nil {
		r.blocked = true
		return externalConfig{}, ErrPreference
	}
	r.store = store
	result, err := store.Read()
	if err != nil || len(result.Data) > AccessMaxBytes || !result.Exists && len(result.Data) != 0 {
		r.blocked = true
		return externalConfig{}, ErrPreference
	}
	if !result.Exists {
		return externalConfig{}, os.ErrNotExist
	}
	var value externalConfig
	if decodeProtectedValue(result.Data, &value) != nil || !validExternalAccessWithCatalog(value, r.approvedCatalog()) {
		r.blocked = true
		return externalConfig{}, ErrPreference
	}
	return value, nil
}

// Preserve the existing valid grant and explicit cleared-record forms; valid
// ciphertext alone never establishes a grant or authenticates a remote device.
func validExternalAccess(value externalConfig) bool {
	return validExternalAccessWithCatalog(value, defaultAdapterCatalog)
}

func validExternalAccessWithCatalog(value externalConfig, catalog *adapterCatalog) bool {
	if value == (externalConfig{Version: 1}) {
		return true
	}
	if value.Version != 1 || catalog.validateEndpoint(value.Host, value.Port, selectedOperation(value)) != nil || !validPin(value.Pin) || !validSecret(value.Token) {
		return false
	}
	_, err := catalog.manifest(selectedOperation(value))
	return err == nil
}

func (r *guardedExternalAccess) Save(value externalConfig) error {
	if !r.loaded || r.blocked || r.store == nil {
		r.blocked = true
		return ErrPreference
	}
	if !validExternalAccessWithCatalog(value, r.approvedCatalog()) {
		r.blocked = true
		return ErrPreference
	}
	data, err := encodeProtectedValue(value)
	if err != nil || len(data) > AccessMaxBytes {
		r.blocked = true
		return ErrPreference
	}
	result := r.store.Write(data)
	if result.Outcome == localfile.Committed && result.Err == nil {
		if result.Warning != nil {
			r.blocked = true
			return errAccessCommittedWarning
		}
		return nil
	}
	r.blocked = true
	return ErrPreference
}
