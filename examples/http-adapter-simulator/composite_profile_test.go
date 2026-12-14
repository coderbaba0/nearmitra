//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/providers/adapterhost"
	"nearmitra-windows-app/runtime/extensions"
)

func compositeFactoryProfile(t *testing.T, enabled bool) string {
	t.Helper()
	profile := resource.CompositeProfile{SchemaVersion: 1, ID: "saved-temperature", Name: "Saved simulated conversion", Enabled: enabled, Output: "fahrenheit", Nodes: []resource.CompositeNode{
		{ID: "saved", Kind: "saved_temperature", Inputs: []string{}},
		{ID: "fahrenheit", Kind: "celsius_to_fahrenheit", Inputs: []string{"saved"}},
	}}
	data, _ := json.Marshal(profile)
	path := filepath.Join(t.TempDir(), "composite.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSimulatorFactoryCachedCompositeReadsOnlyEstablishedSavedIPCOnDemand(t *testing.T) {
	var reads atomic.Int32
	observed := time.Now().Add(-10 * time.Second).UTC()
	capability := resource.CapabilityView{Capability: resource.Capability{OperationID: extensions.TemperatureReadID, Access: "read", ValueType: "number", Unit: "degC", Simulated: true}, ExtensionID: extensions.SimulatorID, Owner: "simulator", Consumer: "windows", Device: resource.DeviceIdentity{ID: "simulator.device-001", Simulated: true}, Route: resource.Route{Kind: "in_process", ID: "builtin:sample-device"}, Readiness: "available", GrantedPermission: extensions.SensorReadPermission, LastObservation: &resource.Observation{ExtensionID: extensions.SimulatorID, OperationID: extensions.TemperatureReadID, DeviceID: "simulator.device-001", SourceID: "simulator.temperature.sensor-001", ValueType: "number", Value: 22.5, Unit: "degC", ObservedAt: observed, Simulated: true}}
	pipe, err := audioipc.ListenResourceWorkspace(func() any {
		reads.Add(1)
		return resource.ResourceWorkspace{Version: 1, Available: true, ObservedAt: time.Now(), ExtensionCapabilities: []resource.CapabilityView{capability}}
	})
	if err != nil {
		t.Skip("same-user snapshot test pipe unavailable; no unowned desktop endpoint was queried")
	}
	defer pipe.Close()
	definition, err := simulatorDefinition(adapterhost.Options{Mode: "online", CompositeProfile: compositeFactoryProfile(t, true)})
	if err != nil || reads.Load() != 0 || definition.Manifest.Capabilities[0].Unit != "degF" || !definition.Manifest.Capabilities[0].Simulated {
		t.Fatal("factory read saved state during startup or lost typed simulated metadata", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	value, err := definition.Provider.Read(ctx)
	if err != nil || value.Number == nil || *value.Number != 72.5 || reads.Load() != 2 {
		t.Fatal("actual factory did not use the existing saved IPC read and recheck", err)
	}
}

func TestSimulatorFactoryCachedCompositeRejectsConflictsAndDisabledProfiles(t *testing.T) {
	for _, options := range []adapterhost.Options{
		{Mode: "offline", CompositeProfile: "PRIVATE_PROFILE"},
		{Mode: "online", CompositeProfile: "PRIVATE_PROFILE", HTTPProfile: "PRIVATE_HTTP"},
		{Mode: "online", CompositeProfile: "PRIVATE_PROFILE", StatusFile: "PRIVATE_FILE"},
	} {
		if _, err := simulatorDefinition(options); err == nil || strings.Contains(err.Error(), "PRIVATE_") {
			t.Fatal("conflicting factory options reached profile loading or exposed a path")
		}
	}
	if _, err := simulatorDefinition(adapterhost.Options{Mode: "online", CompositeProfile: compositeFactoryProfile(t, false)}); !errors.Is(err, extensions.ErrCachedCompositeDisabled) {
		t.Fatal("disabled composite became a runnable provider", err)
	}
}
