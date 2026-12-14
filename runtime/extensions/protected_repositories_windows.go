//go:build windows

package extensions

import "bytes"

// Typed storage boundaries keep access preferences and adapter identity separate.
// Errors retain the existing protected-file semantics: in particular, a failed
// Save does not prove that previously saved access was durably revoked.
type externalAccessRepository interface {
	Load() (externalConfig, error)
	Save(externalConfig) error
}

type adapterIdentityRepository interface {
	Load() (simulatorIdentity, error)
	Save(simulatorIdentity) error
}

type protectedExternalAccessFile struct{ path string }

func (f protectedExternalAccessFile) Load() (value externalConfig, err error) {
	err = protectedLoad(f.path, &value)
	return value, err
}

func (f protectedExternalAccessFile) Save(value externalConfig) error {
	return protectedSave(f.path, value)
}

type protectedAdapterIdentityFile struct{ path string }

func (f protectedAdapterIdentityFile) Load() (value simulatorIdentity, err error) {
	err = protectedLoad(f.path, &value)
	return value, err
}

func (f protectedAdapterIdentityFile) Save(value simulatorIdentity) error {
	return protectedSave(f.path, value)
}

func cloneRepositoryIdentity(value simulatorIdentity) simulatorIdentity {
	value.Key = bytes.Clone(value.Key)
	value.Certificate = bytes.Clone(value.Certificate)
	return value
}

func (m *ExternalManager) accessRepository() externalAccessRepository {
	if m.accessStore != nil {
		return m.accessStore
	}
	// Resolve the current path per operation, preserving the existing local
	// owner's path behavior rather than binding a second cached file owner.
	return protectedExternalAccessFile{path: m.path}
}

func (s *AdapterServer) identityRepository() adapterIdentityRepository {
	if s.identityStore != nil {
		return s.identityStore
	}
	return protectedAdapterIdentityFile{path: s.path}
}

func (s *AdapterServer) saveIdentity(value simulatorIdentity) error {
	// A repository may retain or mutate its argument. Never give it the live
	// TLS key/certificate slices, including when persisting a failed revoke.
	err := s.identityRepository().Save(cloneRepositoryIdentity(value))
	if err == errIdentityCommittedWarning {
		s.identityStorageWarning = identityCleanupWarning
		return nil
	}
	return err
}
