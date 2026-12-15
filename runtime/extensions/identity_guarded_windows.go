//go:build windows

package extensions

import (
	"errors"
	"os"

	"nearmitra-windows-app/core/storage/localfile"
)

// IdentityMaxBytes is the existing encrypted identity format ceiling.
const IdentityMaxBytes = protectedFileMaxBytes

type IdentityStoreFactory func(string) (localfile.Store, error)

var (
	errIdentityStorage          = errors.New("Protected adapter identity storage is unavailable; preserve recovery evidence and use an ordinary writable local, single-link file without EFS encryption within 64 KiB. DPAPI protection is unchanged.")
	errIdentityCommittedWarning = errors.New("adapter identity committed; storage review required")
)

const identityCleanupWarning = "Adapter identity/access was saved locally, but storage cleanup requires review; further identity-file saves are unavailable. No remote acknowledgment is implied."

// NewAdapterServerWithIdentityStore binds the standalone host's file owner
// once, before loading identity. Legacy constructors retain their adapter.
func NewAdapterServerWithIdentityStore(path string, definition AdapterDefinition, onCount func(SimulatorCounts), factory IdentityStoreFactory) (*AdapterServer, error) {
	return newAdapterServerWithIdentityRepository(path, definition, onCount, &guardedAdapterIdentity{path: path, factory: factory})
}

// AdapterServer serializes this repository. It owns only ciphertext revisions,
// not TLS/grant policy, provider dispatch or a second identity cache.
type guardedAdapterIdentity struct {
	path    string
	factory IdentityStoreFactory
	store   localfile.Store
	loaded  bool
	blocked bool
}

func (r *guardedAdapterIdentity) Load() (simulatorIdentity, error) {
	if r.loaded || r.blocked || r.path == "" || r.factory == nil {
		r.blocked = true
		return simulatorIdentity{}, errIdentityStorage
	}
	r.loaded = true
	store, err := r.factory(r.path)
	if err != nil || store == nil {
		r.blocked = true
		return simulatorIdentity{}, errIdentityStorage
	}
	r.store = store
	result, err := store.Read()
	if err != nil || len(result.Data) > IdentityMaxBytes || !result.Exists && len(result.Data) != 0 {
		r.blocked = true
		return simulatorIdentity{}, errIdentityStorage
	}
	if !result.Exists {
		return simulatorIdentity{}, os.ErrNotExist
	}
	var value simulatorIdentity
	if decodeProtectedValue(result.Data, &value) != nil {
		r.blocked = true
		return simulatorIdentity{}, errIdentityStorage
	}
	if _, err := validateAdapterIdentity(value); err != nil {
		r.blocked = true
		return simulatorIdentity{}, errIdentityStorage
	}
	return value, nil
}

func (r *guardedAdapterIdentity) Save(value simulatorIdentity) error {
	if !r.loaded || r.blocked || r.store == nil {
		r.blocked = true
		return errIdentityStorage
	}
	if _, err := validateAdapterIdentity(value); err != nil {
		r.blocked = true
		return errIdentityStorage
	}
	data, err := encodeProtectedValue(value)
	if err != nil || len(data) > IdentityMaxBytes {
		r.blocked = true
		return errIdentityStorage
	}
	result := r.store.Write(data)
	if result.Outcome == localfile.Committed && result.Err == nil {
		if result.Warning != nil {
			r.blocked = true
			return errIdentityCommittedWarning
		}
		return nil
	}
	r.blocked = true
	return errIdentityStorage
}
