// Package resource contains portable resource contracts and query rules. It
// owns no mutable provider registry, permission store, session or platform
// handle. Existing adapters retain authoritative state during extraction.
package resource

import (
	"encoding/json"
	"time"
)

type Capability struct {
	OperationID string `json:"operation_id"`
	Name        string `json:"name"`
	Access      string `json:"access"`
	ValueType   string `json:"value_type"`
	Unit        string `json:"unit"`
	Simulated   bool   `json:"simulated"`
}

// DeviceIdentity is the existing projection, not proof of authenticated identity.
// Route, device and extension identifiers remain separate compatibility fields.
type DeviceIdentity struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Simulated bool   `json:"simulated"`
}

type Route struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type JobStatus struct {
	JobID           string    `json:"job_id"`
	Status          string    `json:"status"`
	SourceTimestamp time.Time `json:"source_timestamp"`
}

// ObservedAt retains the existing provider-supplied timestamp semantics. It is
// not a newly inferred local receipt time or evidence of a live read now.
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

// Preserve numeric v1 observations including zero, and omit the number field
// for structured job status rather than inventing a zero measurement.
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

// CapabilityView is the existing enabled-only saved projection. Presence,
// readiness, permission text and stale history remain distinct. The legacy
// GrantedPermission string is not a new grant or independent policy decision.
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

// SnapshotQuery is a cached-only port. Implementations return detached saved
// views, never contact providers or activate hardware. The existing extension
// Manager implements it; this package creates no second mutable authority.
type SnapshotQuery interface {
	Capabilities() []CapabilityView
}
