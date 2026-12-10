// Package extensions hosts bundled providers and a fixed authenticated external
// simulator adapter. Manifests are
// declarations, not executable loading instructions or platform certification.
package extensions

import (
	"time"

	"nearmitra-windows-app/internal/resource"
)

const SimulatorID = "nearmitra.sample-device-simulator"
const TemperatureReadID = "simulator.sensor.temperature.read"
const SensorReadPermission = resource.ExtensionSensorReadPermission

// Aliases keep existing providers, source clients and v1 JSON/schema compatible
// while the shared saved-resource contract no longer depends on this runtime.
type Capability = resource.Capability
type Manifest = resource.ExtensionManifest

type DeviceIdentity = resource.DeviceIdentity
type Route = resource.Route
type Observation = resource.Observation

type Check struct {
	Status      string     `json:"status"`
	Reason      string     `json:"reason"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}
type State struct {
	Manifest        Manifest       `json:"manifest"`
	Installed       bool           `json:"installed"`
	Enabled         bool           `json:"enabled"`
	Connected       string         `json:"connected"`
	Availability    string         `json:"availability"`
	Device          DeviceIdentity `json:"device"`
	Route           Route          `json:"route"`
	Mode            string         `json:"mode"`
	Busy            bool           `json:"busy"`
	Revision        uint64         `json:"revision"`
	LastCheck       Check          `json:"last_check"`
	LastObservation *Observation   `json:"last_observation,omitempty"`
	// Local desktop receipt metadata; never part of provider or Workspace DTOs.
	LastObservationReceivedAt *time.Time `json:"last_observation_received_at,omitempty"`
	Stale                     bool       `json:"stale"`
	PreferenceError           string     `json:"preference_error,omitempty"`
}

// CapabilityView is the enabled-only resource projection reused by Workspace
// and its existing read-only MCP snapshot. Enumerating it never reads a sensor.
type CapabilityView = resource.CapabilityView

// ValidateManifest remains the v1 compatibility entry point.
func ValidateManifest(m Manifest) error { return resource.ValidateExtensionManifest(m) }

func simulatorManifest() Manifest {
	return Manifest{SchemaVersion: 1, ID: SimulatorID, Name: "Sample Device Simulator", Version: "1.0.0", Category: "simulator", SupportedHosts: []string{"windows"}, Capabilities: []Capability{{OperationID: TemperatureReadID, Name: "Read simulated temperature", Access: "read", ValueType: "number", Unit: "degC", Simulated: true}}, RequestedPermissions: []string{SensorReadPermission}}
}
