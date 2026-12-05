// Package extensions hosts bundled providers and a fixed authenticated external
// simulator adapter. Manifests are
// declarations, not executable loading instructions or platform certification.
package extensions

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const SimulatorID = "nearmitra.sample-device-simulator"
const TemperatureReadID = "simulator.sensor.temperature.read"
const SensorReadPermission = "sensor.read"

type Capability struct {
	OperationID string `json:"operation_id"`
	Name        string `json:"name"`
	Access      string `json:"access"`
	ValueType   string `json:"value_type"`
	Unit        string `json:"unit"`
	Simulated   bool   `json:"simulated"`
}
type Manifest struct {
	SchemaVersion        int          `json:"schema_version"`
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	Version              string       `json:"version"`
	Category             string       `json:"category"`
	SupportedHosts       []string     `json:"supported_hosts"`
	Capabilities         []Capability `json:"capabilities"`
	RequestedPermissions []string     `json:"requested_permissions"`
}
type DeviceIdentity struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Simulated bool   `json:"simulated"`
}
type Route struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}
type Observation struct {
	ExtensionID string     `json:"extension_id"`
	OperationID string     `json:"operation_id"`
	DeviceID    string     `json:"device_id"`
	SourceID    string     `json:"source_id"`
	ValueType   string     `json:"value_type"`
	Value       float64    `json:"value,omitempty" jsonschema:"Present for number observations including zero; absent for structured job_status observations."`
	Unit        string     `json:"unit"`
	ObservedAt  time.Time  `json:"observed_at"`
	Simulated   bool       `json:"simulated"`
	Job         *JobStatus `json:"job,omitempty"`
	SourceKind  string     `json:"source_kind,omitempty"`
}

// Keep numeric v1 observations (including zero) unchanged. Structured software
// observations omit the numeric field rather than fabricating a zero reading.
func (o Observation) MarshalJSON() ([]byte, error) {
	type plain Observation
	var number *float64
	if o.ValueType == "number" {
		number = &o.Value
	}
	return json.Marshal(struct {
		plain
		Value *float64 `json:"value,omitempty"`
	}{plain(o), number})
}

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
	Stale           bool           `json:"stale"`
	PreferenceError string         `json:"preference_error,omitempty"`
}

// CapabilityView is the enabled-only resource projection reused by Workspace
// and its existing read-only MCP snapshot. Enumerating it never reads a sensor.
type CapabilityView struct {
	Capability
	ExtensionID       string         `json:"extension_id"`
	Owner             string         `json:"owner"`
	Consumer          string         `json:"consumer"`
	Device            DeviceIdentity `json:"device"`
	Route             Route          `json:"route"`
	Connected         string         `json:"connected"`
	Readiness         string         `json:"readiness"`
	GrantedPermission string         `json:"granted_permission"`
	LastObservation   *Observation   `json:"last_observation,omitempty"`
	Stale             bool           `json:"stale"`
}

var identifier = regexp.MustCompile(`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`)
var releaseVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

func validID(s string) bool { return len(s) > 0 && len(s) <= 128 && identifier.MatchString(s) }
func ValidateManifest(m Manifest) error {
	if m.SchemaVersion != 1 {
		return fmt.Errorf("unsupported extension schema version; use 1")
	}
	if !validID(m.ID) {
		return fmt.Errorf("extension ID must be a stable lowercase identifier, maximum 128 characters")
	}
	if strings.TrimSpace(m.Name) == "" || len(m.Name) > 128 || !releaseVersion.MatchString(m.Version) {
		return fmt.Errorf("extension requires a name and release version major.minor.patch")
	}
	if m.Category != "simulator" && m.Category != "device_adapter" && m.Category != "software_adapter" {
		return fmt.Errorf("unsupported extension category")
	}
	if len(m.SupportedHosts) != 1 || m.SupportedHosts[0] != "windows" {
		return fmt.Errorf("v1 host must be windows; other platforms are not implemented")
	}
	if len(m.Capabilities) == 0 || len(m.Capabilities) > 8 {
		return fmt.Errorf("declare 1 to 8 read-only capabilities")
	}
	seen := map[string]bool{}
	for _, c := range m.Capabilities {
		if !validID(c.OperationID) || seen[c.OperationID] || strings.TrimSpace(c.Name) == "" || len(c.Name) > 128 || c.Access != "read" || (c.ValueType != "number" && c.ValueType != "job_status") || strings.TrimSpace(c.Unit) == "" || len(c.Unit) > 32 {
			return fmt.Errorf("invalid or duplicate typed read-only capability")
		}
		seen[c.OperationID] = true
	}
	permission := SensorReadPermission
	if len(m.Capabilities) == 1 && m.Capabilities[0].ValueType == "job_status" {
		permission = JobReadPermission
	}
	if len(m.RequestedPermissions) != 1 || m.RequestedPermissions[0] != permission {
		return fmt.Errorf("v1 requires only the scoped %s permission", permission)
	}
	return nil
}
func simulatorManifest() Manifest {
	return Manifest{SchemaVersion: 1, ID: SimulatorID, Name: "Sample Device Simulator", Version: "1.0.0", Category: "simulator", SupportedHosts: []string{"windows"}, Capabilities: []Capability{{OperationID: TemperatureReadID, Name: "Read simulated temperature", Access: "read", ValueType: "number", Unit: "degC", Simulated: true}}, RequestedPermissions: []string{SensorReadPermission}}
}
