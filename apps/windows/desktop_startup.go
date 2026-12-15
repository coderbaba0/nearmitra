package main

import (
	"context"
	"errors"
	"fmt"

	"nearmitra-windows-app/core/storage/localfile"
)

type configurationStartupStatus interface {
	StartupError() error
}

var errDesktopConfiguration = errors.New("settings storage is invalid, unsupported, busy or requires recovery review; desktop startup was refused without automatic repair")
var errDesktopMetadataLimit = fmt.Errorf("Settings exceed the 8 MiB metadata limit. The original file was kept; %w", errDesktopConfiguration)

// The root calls this before the rest of desktop initialization, even when
// control is disabled. A failed config owner cannot acquire a listener, read a
// control identity or allow normal runtime startup. Raw config errors stay out
// of stderr/logs; explicit maintenance remains separate in main.
func startConfiguredControlRuntime(ctx context.Context, configuration configurationStartupStatus, options *nearbyControlOptions, deps nearbyControlDependencies) (controlRuntime, error) {
	if configuration == nil {
		return nil, errDesktopConfiguration
	}
	if err := configuration.StartupError(); err != nil {
		if errors.Is(err, localfile.ErrSizeLimit) {
			return nil, errDesktopMetadataLimit
		}
		return nil, errDesktopConfiguration
	}
	return startControlRuntime(ctx, options, deps)
}
