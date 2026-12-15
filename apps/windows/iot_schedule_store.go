package main

import (
	"os"
	"path/filepath"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/providers/iot"
)

// Bind before Manager's first load. The existing scheduler remains the sole
// owner of rows, OFF obligations and provider calls.
func configureIOTScheduleStore() error {
	path := ""
	if base, err := os.UserConfigDir(); err == nil {
		path = filepath.Join(base, "NearMitra", "relay-schedules.json")
	}
	return iot.ConfigureRelayScheduleStore(path, scheduleStoreForPath)
}

func scheduleStoreForPath(path string) (localfile.Store, error) {
	if err := config.PrepareLocalFileParent(path, 0700); err != nil {
		return nil, err
	}
	return config.NewBoundedLocalFileStore(path, iot.RelayScheduleMaxBytes), nil
}
