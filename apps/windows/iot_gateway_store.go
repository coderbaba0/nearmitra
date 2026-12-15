package main

import (
	"os"
	"path/filepath"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/providers/iot"
)

// Bind the existing IoT owner before initialization; no legacy load first,
// alternate registry or relay-schedule storage policy is introduced.
func configureIOTGatewayStore() error {
	path := ""
	if base, err := os.UserConfigDir(); err == nil {
		path = filepath.Join(base, "NearMitra", "hardware.json")
	}
	return iot.ConfigureGatewayStore(path, gatewayStoreForPath)
}

func gatewayStoreForPath(path string) (localfile.Store, error) {
	if err := config.PrepareLocalFileParent(path, 0700); err != nil {
		return nil, err
	}
	return config.NewBoundedLocalFileStore(path, iot.GatewayConfigMaxBytes), nil
}
