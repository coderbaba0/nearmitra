// Package extensionhost binds the existing extension owners to the approved
// per-user Windows stores. Construction loads settings, never a remote reading.
package extensionhost

import (
	"os"
	"path/filepath"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/runtime/extensions"
)

func New(catalog *extensions.LocalAdapterCatalog) (*extensions.Manager, error) {
	if err := catalog.Validate(); err != nil {
		return nil, err
	}
	path := ""
	if dir, err := os.UserConfigDir(); err == nil {
		path = filepath.Join(dir, "NearMitra", "extensions.json")
	}
	return extensions.NewWithStoresAndCatalog(path, func(path string) localfile.Store {
		if err := config.PrepareLocalFileParent(path, 0700); err != nil {
			return nil
		}
		return config.NewBoundedLocalFileStore(path, extensions.BundledPreferenceMaxBytes)
	}, func(path string) (localfile.Store, error) {
		if err := config.PrepareLocalFileParent(path, 0700); err != nil {
			return nil, err
		}
		return config.NewBoundedLocalFileStore(path, extensions.AccessMaxBytes), nil
	}, catalog)
}
