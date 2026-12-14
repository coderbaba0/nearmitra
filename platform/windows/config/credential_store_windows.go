//go:build windows

package config

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/platform/windows/usersecret"
	"nearmitra-windows-app/runtime/credentials"
)

type aiCredentialRecord struct {
	Version   int                   `json:"version"`
	Reference credentials.Reference `json:"reference"`
	Binding   string                `json:"binding"`
	Provider  string                `json:"provider"`
	Key       string                `json:"key"`
}

// These private seams are configured before use by temporary fault fixtures.
// Production always generates a fresh reference and uses bounded native ops.
type aiCredentialStore struct {
	directory string
	newID     func() (string, error)
	ops       diskOps
}

type credentialDiskOps struct{ nativeDiskOps }

func (credentialDiskOps) inspect(path string) (diskTarget, error) {
	return inspectConfigFileLimited(path, windows.FILE_SHARE_READ, credentials.MaxRecordBytes)
}

func newAICredentialStore(configPath string) credentials.Store {
	path, err := filepath.Abs(configPath)
	if err != nil {
		return &aiCredentialStore{}
	}
	return &aiCredentialStore{directory: filepath.Join(filepath.Dir(path), "ai-credentials-v1")}
}

func validAICredentialKey(key string) bool {
	return key != "" && len(key) <= credentials.MaxKeyBytes && utf8.ValidString(key)
}

func newAICredentialID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}

func (s *aiCredentialStore) recordPath(ref credentials.Reference) string {
	return filepath.Join(s.directory, ref.ID+".dpapi")
}

func (s *aiCredentialStore) Stage(binding, provider, key string) (credentials.Reference, error) {
	if s == nil || s.directory == "" || !credentials.ValidHex(binding, 64) || !credentials.ValidProvider(provider) || !validAICredentialKey(key) {
		return credentials.Reference{}, credentials.ErrSave
	}
	generate := s.newID
	if generate == nil {
		generate = newAICredentialID
	}
	id, err := generate()
	ref := credentials.Reference{Version: credentials.Version, ID: id}
	if err != nil || !credentials.ValidReference(ref) {
		return credentials.Reference{}, credentials.ErrSave
	}
	path := s.recordPath(ref)
	ops := s.ops
	if ops == nil {
		ops = credentialDiskOps{}
	}
	// Inspect before creating a parent, including unsupported ancestors. A
	// collision never selects an existing record for replacement.
	initial, err := ops.inspect(path)
	if err != nil || initial.exists {
		return credentials.Reference{}, credentials.ErrSave
	}
	plain, err := json.Marshal(aiCredentialRecord{Version: credentials.Version, Reference: ref, Binding: binding, Provider: provider, Key: key})
	if err != nil {
		return credentials.Reference{}, credentials.ErrSave
	}
	defer clear(plain)
	ciphertext, err := usersecret.Protect(plain)
	if err != nil {
		return credentials.Reference{}, credentials.ErrSave
	}
	defer clear(ciphertext)
	if len(ciphertext) == 0 || len(ciphertext) > credentials.MaxRecordBytes || os.MkdirAll(s.directory, 0700) != nil {
		return credentials.Reference{}, credentials.ErrSave
	}
	disk := &configDiskStore{path: path, ops: ops, maxBytes: credentials.MaxRecordBytes}
	loaded, err := disk.read()
	if err != nil || loaded.exists {
		return credentials.Reference{}, credentials.ErrSave
	}
	result := disk.write(ciphertext)
	if result.outcome != committed || result.err != nil || result.warning != nil {
		// Keep orphan/recovery evidence after uncertain publication. The
		// caller receives no reference, and no deletion or retry is attempted.
		return credentials.Reference{}, credentials.ErrSave
	}
	if resolved, err := s.Resolve(binding, provider, ref); err != nil || resolved != key {
		// A reference is usable only after the actual bounded read path has
		// verified its protected schema and bindings. Keep any orphan intact.
		return credentials.Reference{}, credentials.ErrSave
	}
	return ref, nil
}

func (s *aiCredentialStore) Resolve(binding, provider string, ref credentials.Reference) (string, error) {
	if s == nil || s.directory == "" || !credentials.ValidHex(binding, 64) || !credentials.ValidProvider(provider) || !credentials.ValidReference(ref) {
		return "", credentials.ErrUnavailable
	}
	path := s.recordPath(ref)
	// Validate the local path before even inspecting a marker. A read-only
	// observer creates no parent, lock, canonical file or repair artifacts.
	if localConfigPath(path) != nil || checkConfigPending(path) != nil {
		return "", credentials.ErrUnavailable
	}
	target, err := inspectConfigFileLimited(path, configSnapshotSharing, credentials.MaxRecordBytes)
	if checkConfigPending(path) != nil || err != nil || !target.exists || len(target.data) == 0 {
		return "", credentials.ErrUnavailable
	}
	plain, err := usersecret.Unprotect(target.data)
	if err != nil {
		return "", credentials.ErrUnavailable
	}
	defer clear(plain)
	if len(plain) == 0 || len(plain) > credentials.MaxRecordBytes || !utf8.Valid(plain) {
		return "", credentials.ErrUnavailable
	}
	decoder := json.NewDecoder(bytes.NewReader(plain))
	decoder.DisallowUnknownFields()
	var record aiCredentialRecord
	if decoder.Decode(&record) != nil {
		return "", credentials.ErrUnavailable
	}
	var extra interface{}
	if decoder.Decode(&extra) != io.EOF || record.Version != credentials.Version || record.Reference != ref || record.Binding != binding || record.Provider != provider || !validAICredentialKey(record.Key) {
		return "", credentials.ErrUnavailable
	}
	return record.Key, nil
}
