package main

import (
	"os"
	"path/filepath"
	"strings"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/transports/wan"
)

func configureWANTrusted(service *wan.WanService) error {
	path := ""
	if base := os.Getenv("LOCALAPPDATA"); strings.TrimSpace(base) != "" {
		path = filepath.Join(base, "NearMitra", "wan_trusted.json")
	}
	return service.ConfigureTrustedStore(path, func(path string) (localfile.Store, error) {
		if err := config.PrepareLocalFileParent(path, 0755); err != nil {
			return nil, err
		}
		return config.NewBoundedLocalFileStore(path, wan.TrustedMaxBytes), nil
	})
}
