//go:build windows

package config

import (
	"errors"
	"nearmitra-windows-app/core/storage/localfile"
)

// localFileStore adapts the existing guarded native writer without exposing
// native handles, security descriptors, paths or private publication state.
// Each repository owner gets its own revision; its caller serializes access.
type localFileStore struct{ disk *configDiskStore }

var _ localfile.Store = (*localFileStore)(nil)

// NewLocalFileStore supplies ordinary writable local, single-link, unencrypted storage
// at runtime composition. It performs no I/O until Read or Write and never
// creates a parent directory or automatically repairs recovery artifacts.
func NewLocalFileStore(path string) localfile.Store {
	return NewBoundedLocalFileStore(path, localfile.MaxHistoryBytes)
}

// NewBoundedLocalFileStore selects the consuming repository's explicit byte
// ceiling. It retains the same ordinary-local native guards and publication
// outcomes. Invalid ceilings fail closed without inspecting the path.
func NewBoundedLocalFileStore(path string, maxBytes int64) localfile.Store {
	if maxBytes <= 0 || maxBytes > (1<<63)-2 {
		return &localFileStore{}
	}
	return &localFileStore{disk: newMetadataDiskStore(path, maxBytes)}
}

func (s *localFileStore) Read() (localfile.ReadResult, error) {
	if s == nil || s.disk == nil {
		return localfile.ReadResult{}, errConfigStorage
	}
	target, err := s.disk.read()
	if err != nil {
		if errors.Is(err, errConfigReadLimit) {
			return localfile.ReadResult{}, localfile.ErrSizeLimit
		}
		return localfile.ReadResult{}, err
	}
	return localfile.ReadResult{Data: target.data, Exists: target.exists}, nil
}

func (s *localFileStore) Write(payload []byte) localfile.WriteResult {
	if s == nil || s.disk == nil {
		return localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errConfigStorage}
	}
	result := s.disk.write(payload)
	if errors.Is(result.err, errConfigReadLimit) {
		result.err = localfile.ErrSizeLimit
	}
	outcome := localfile.RecoveryRequired
	switch result.outcome {
	case notCommitted:
		outcome = localfile.NotCommitted
	case committed:
		outcome = localfile.Committed
	case recoveryRequired:
		outcome = localfile.RecoveryRequired
	default:
		return localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: errConfigRecovery}
	}
	return localfile.WriteResult{Outcome: outcome, Err: result.err, Warning: result.warning}
}
