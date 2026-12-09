package main

import (
	"os"
	"path/filepath"
	"strings"

	"nearmitra-windows-app/internal/config"
	"nearmitra-windows-app/internal/localfile"
	"nearmitra-windows-app/internal/wan"
)

// Configure the existing WAN owner before initialization; no alternate daemon,
// trust store or legacy-write fallback is introduced. The factory runs at load.
func configureWANPreferences(service *wan.WanService) error {
	path := ""
	if base := os.Getenv("LOCALAPPDATA"); strings.TrimSpace(base) != "" {
		path = filepath.Join(base, "NearMitra", "wan_config.json")
	}
	return service.ConfigurePreferenceStore(path, func(path string) (localfile.Store, error) {
		if err := config.PrepareLocalFileParent(path, 0755); err != nil {
			return nil, err
		}
		return config.NewBoundedLocalFileStore(path, wan.PreferenceMaxBytes), nil
	})
}
