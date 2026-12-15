package config

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

type writeOutcome uint8

const (
	notCommitted writeOutcome = iota
	committed
	recoveryRequired
)

var (
	errConfigStorage  = errors.New("settings storage is unavailable or unsupported; changes could not be saved safely")
	errConfigBusy     = errors.New("settings storage is busy; changes are in memory only, retry saving")
	errConfigConflict = errors.New("saved settings changed in another owner; restart before saving again")
	errConfigRecovery = errors.New("settings storage requires review after an incomplete save; no automatic repair was attempted")
)

// Outcomes describe publication, not permission state. No filesystem paths,
// settings, credentials or native error bodies cross the owner boundary.
type writeResult struct {
	outcome writeOutcome
	err     error
	warning error
}

type diskOps interface {
	inspect(string) (diskTarget, error)
	lock(string, *windows.SECURITY_DESCRIPTOR) (io.Closer, error)
	create(string, *windows.SECURITY_DESCRIPTOR) (stagingFile, error)
	replace(string, string, string) error
	publishNew(string, string) error
	remove(string) error
}

type diskRevision struct {
	exists   bool
	identity diskIdentity
	hash     [32]byte
}

func revisionOf(target diskTarget) diskRevision {
	return diskRevision{target.exists, target.identity, sha256.Sum256(target.data)}
}

// The existing ConfigManager mutex serializes this store. The stable sidecar
// lock additionally excludes cooperating processes; the revision rejects a
// stale owner's later update. This is not hostile-directory isolation.
type configDiskStore struct {
	path    string
	ops     diskOps
	ready   bool
	prior   diskRevision
	blocked error
	// Zero preserves the explicit legacy/native fixture path. Production
	// metadata owners select their own read AND write ceiling.
	maxBytes int64
}

func newConfigDiskStore(path string) *configDiskStore {
	return &configDiskStore{path: path, ops: nativeDiskOps{}}
}

func configPendingPath(path string) string { return path + ".pending-v1" }

// Any marker, including empty/malformed/reparse or an inspection error, is a
// recovery barrier. Marker contents never authorize automatic restoration.
func checkConfigPending(path string) error {
	_, err := os.Lstat(configPendingPath(path))
	if os.IsNotExist(err) {
		return nil
	}
	return errConfigRecovery
}

func storageError(err error) error {
	if errors.Is(err, errConfigReadLimit) {
		return errConfigReadLimit
	}
	if errors.Is(err, syscall.Errno(32)) || errors.Is(err, syscall.Errno(33)) {
		return errConfigBusy
	}
	return errConfigStorage
}

func (s *configDiskStore) absolutePath() error {
	path, err := filepath.Abs(s.path)
	if err != nil {
		return errConfigStorage
	}
	s.path = path
	return nil
}

func (s *configDiskStore) read() (target diskTarget, resultErr error) {
	if s.blocked != nil {
		return target, s.blocked
	}
	if err := s.absolutePath(); err != nil {
		return target, err
	}
	if err := checkConfigPending(s.path); err != nil {
		return target, err
	}
	initial, err := s.ops.inspect(s.path)
	if err != nil {
		return target, storageError(err)
	}
	lock, err := s.ops.lock(s.path+".lock-v1", initial.security)
	if err != nil {
		return target, storageError(err)
	}
	defer func() {
		if lock.Close() != nil {
			target, resultErr = diskTarget{}, errConfigStorage
		}
	}()
	if err := checkConfigPending(s.path); err != nil {
		return target, err
	}
	target, err = s.ops.inspect(s.path)
	if err != nil {
		return diskTarget{}, storageError(err)
	}
	s.prior, s.ready = revisionOf(target), true
	return target, nil
}

func configArtifact(path, suffix string) (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), ".nearmitra-config-"+hex.EncodeToString(value[:])+suffix), nil
}

func writeStaging(file stagingFile, data []byte) (writeErr, closeErr error) {
	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	return writeErr, file.Close()
}

func (s *configDiskStore) uncertain() writeResult {
	s.blocked = errConfigRecovery
	return writeResult{outcome: recoveryRequired, err: errConfigRecovery}
}

func (s *configDiskStore) write(payload []byte) (result writeResult) {
	if s.blocked != nil {
		return writeResult{err: s.blocked, outcome: recoveryRequired}
	}
	if s.maxBytes < 0 || s.maxBytes > 0 && int64(len(payload)) > s.maxBytes {
		return writeResult{err: errConfigReadLimit}
	}
	if !s.ready {
		if _, err := s.read(); err != nil {
			return writeResult{err: err}
		}
	}
	if err := checkConfigPending(s.path); err != nil {
		return s.uncertain()
	}
	initial, err := s.ops.inspect(s.path)
	if err != nil {
		return writeResult{err: storageError(err)}
	}
	lock, err := s.ops.lock(s.path+".lock-v1", initial.security)
	if err != nil {
		return writeResult{err: storageError(err)}
	}
	defer func() {
		if lock.Close() != nil {
			s.blocked = errConfigRecovery
			if result.outcome == committed {
				result.warning = errConfigRecovery
			} else {
				result = s.uncertain()
			}
		}
	}()
	if checkConfigPending(s.path) != nil {
		return s.uncertain()
	}
	target, err := s.ops.inspect(s.path)
	if err != nil {
		return writeResult{err: storageError(err)}
	}
	if revisionOf(target) != s.prior {
		s.blocked = errConfigConflict
		return writeResult{err: errConfigConflict}
	}
	if target.exists && bytes.Equal(target.data, payload) {
		return writeResult{outcome: committed}
	}
	stage, err := configArtifact(s.path, ".tmp")
	if err != nil {
		return writeResult{err: errConfigStorage}
	}
	backup, err := configArtifact(s.path, ".bak")
	if err != nil {
		return writeResult{err: errConfigStorage}
	}
	markerPath := configPendingPath(s.path)
	markerBytes, _ := json.Marshal(struct {
		Version int    `json:"version"`
		Stage   string `json:"stage"`
		Backup  string `json:"backup"`
	}{1, filepath.Base(stage), filepath.Base(backup)})
	marker, err := s.ops.create(markerPath, target.security)
	if err != nil {
		// A native create failure can leave an empty file. It is deliberately
		// never deleted as though we had established exclusive ownership.
		if checkConfigPending(s.path) != nil {
			return s.uncertain()
		}
		return writeResult{err: storageError(err)}
	}
	if writeErr, closeErr := writeStaging(marker, markerBytes); writeErr != nil || closeErr != nil {
		return s.uncertain()
	}
	// Marker sync and successful close precede even staging payload creation.
	file, err := s.ops.create(stage, target.security)
	if err != nil {
		return s.uncertain()
	}
	writeErr, closeErr := writeStaging(file, payload)
	if closeErr != nil {
		return s.uncertain()
	}
	cleanUncommitted := func() writeResult {
		if s.ops.remove(stage) != nil || s.ops.remove(markerPath) != nil {
			return s.uncertain()
		}
		return writeResult{err: errConfigStorage}
	}
	if writeErr != nil {
		return cleanUncommitted()
	}
	if target.exists {
		err = s.ops.replace(s.path, stage, backup)
	} else {
		err = s.ops.publishNew(stage, s.path)
	}
	if err != nil {
		knownUncommitted := target.exists && (errors.Is(err, syscall.Errno(1175)) || errors.Is(err, syscall.Errno(1176)))
		if !target.exists {
			knownUncommitted = errors.Is(err, windows.ERROR_FILE_EXISTS) || errors.Is(err, windows.ERROR_ALREADY_EXISTS)
		}
		if !knownUncommitted {
			return s.uncertain()
		}
		return cleanUncommitted()
	}
	// The native publication succeeded. Later verification/cleanup failures
	// are committed warnings; they cannot turn this into an uncommitted save.
	result = writeResult{outcome: committed}
	current, err := s.ops.inspect(s.path)
	if err != nil || !current.exists || !bytes.Equal(current.data, payload) {
		s.blocked, result.warning = errConfigRecovery, errConfigRecovery
		return result
	}
	s.prior = revisionOf(current)
	if target.exists && s.ops.remove(backup) != nil {
		s.blocked, result.warning = errConfigRecovery, errConfigRecovery
		return result
	}
	if s.ops.remove(markerPath) != nil {
		s.blocked, result.warning = errConfigRecovery, errConfigRecovery
	}
	return result
}
