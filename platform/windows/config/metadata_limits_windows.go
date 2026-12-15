//go:build windows

package config

import (
	"errors"
	"fmt"
	"io"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/core/storage/localfile"
)

var errSettingsSizeLimit = fmt.Errorf("Settings exceed the 8 MiB metadata limit; existing saved data was kept: %w", localfile.ErrSizeLimit)
var errStartupSettingsSizeLimit = fmt.Errorf("%w: %w", errStartupConfig, errSettingsSizeLimit)

// Select a role's approved bound without changing the native publication
// algorithm or the explicit unlimited helper used by compatibility fixtures.
type metadataDiskOps struct {
	nativeDiskOps
	maxBytes int64
}

func (ops metadataDiskOps) inspect(path string) (diskTarget, error) {
	return inspectConfigFileLimited(path, windows.FILE_SHARE_READ, ops.maxBytes)
}

func newMetadataDiskStore(path string, maxBytes int64) *configDiskStore {
	store := newConfigDiskStore(path)
	store.maxBytes = maxBytes
	store.ops = metadataDiskOps{maxBytes: maxBytes}
	return store
}

func newSettingsDiskStore(path string) *configDiskStore {
	return newMetadataDiskStore(path, localfile.MaxSettingsBytes)
}

func inspectSettingsFile(path string) (diskTarget, error) {
	return inspectConfigFileLimited(path, windows.FILE_SHARE_READ, localfile.MaxSettingsBytes)
}

func readSettingsSnapshot(path string) (diskTarget, error) {
	return inspectConfigFileLimited(path, configSnapshotSharing, localfile.MaxSettingsBytes)
}

// Metadata from Stat can become outdated for some providers. Keep the actual
// byte stream bounded too; a valid JSON prefix never authorizes an extra tail.
func readMetadataPayload(input io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 || maxBytes > (1<<63)-2 {
		return nil, errConfigReadLimit
	}
	data, err := io.ReadAll(io.LimitReader(input, maxBytes+1))
	if err != nil {
		return data, err
	}
	if int64(len(data)) > maxBytes {
		return nil, errConfigReadLimit
	}
	return data, nil
}

func settingsLimitError(err error) error {
	if errors.Is(err, errConfigReadLimit) {
		return errSettingsSizeLimit
	}
	return err
}

func (cm *ConfigManager) failStartupErrorUnsafe(err error) {
	cm.failStartupUnsafe()
	if errors.Is(err, errConfigReadLimit) || errors.Is(err, errSettingsSizeLimit) {
		cm.startupErr = errStartupSettingsSizeLimit
	}
}
