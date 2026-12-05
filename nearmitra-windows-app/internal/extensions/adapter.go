package extensions

import (
	"context"
	"errors"
	"math"
	"time"
)

const LabJobID = "nearmitra.lab-job-status"
const LabJobReadID = "software.lab-job.status.read"
const JobReadPermission = "software.status.read"

type JobStatus struct {
	JobID           string    `json:"job_id"`
	Status          string    `json:"status"`
	SourceTimestamp time.Time `json:"source_timestamp"`
}
type AdapterValue struct {
	Number *float64
	Job    *JobStatus
}

// Providers run only for an explicit authenticated GET read. They receive no
// remote path, command or arguments. Return only the supported typed payload.
type AdapterProvider interface {
	Read(context.Context) (AdapterValue, error)
}
type AdapterDefinition struct {
	Manifest Manifest
	Provider AdapterProvider
}
type AdapterProviderFunc func(context.Context) (AdapterValue, error)

func (f AdapterProviderFunc) Read(ctx context.Context) (AdapterValue, error) { return f(ctx) }

func LabJobManifest() Manifest {
	return Manifest{SchemaVersion: 1, ID: LabJobID, Name: "Lab Job Status", Version: "1.0.0", Category: "software_adapter", SupportedHosts: []string{"windows"}, Capabilities: []Capability{{OperationID: LabJobReadID, Name: "Read saved lab job status", Access: "read", ValueType: "job_status", Unit: "status", Simulated: false}}, RequestedPermissions: []string{JobReadPermission}}
}
func SupportedAdapterManifests() []Manifest { return []Manifest{ExternalManifest(), LabJobManifest()} }
func adapterManifest(operation string) (Manifest, error) {
	for _, m := range SupportedAdapterManifests() {
		if m.Capabilities[0].OperationID == operation {
			return m, nil
		}
	}
	return Manifest{}, errors.New("Unsupported read-only adapter operation")
}
func selectedOperation(c externalConfig) string {
	if c.OperationID == "" {
		return ExternalTemperatureID
	}
	return c.OperationID
}
func adapterInstanceID(pin, operation string) string {
	if operation == LabJobReadID {
		return "adapter." + pin
	}
	return instanceID(pin)
}
func adapterSourceSuffix(operation string) string {
	if operation == LabJobReadID {
		return ".lab-job-status"
	}
	return ".temperature"
}
func TemperatureAdapter(mode string) (AdapterDefinition, error) {
	if mode != "online" && mode != "offline" && mode != "read_error" {
		return AdapterDefinition{}, errors.New("mode must be online, offline or read_error")
	}
	return AdapterDefinition{Manifest: ExternalManifest(), Provider: AdapterProviderFunc(func(ctx context.Context) (AdapterValue, error) {
		if err := ctx.Err(); err != nil {
			return AdapterValue{}, err
		}
		if mode == "offline" {
			return AdapterValue{}, errors.New("simulated_offline")
		}
		if mode == "read_error" {
			return AdapterValue{}, errors.New("simulated_read_error")
		}
		value := 22.5
		return AdapterValue{Number: &value}, nil
	})}, nil
}
func validateAdapterValue(m Manifest, v AdapterValue) bool {
	if len(m.Capabilities) != 1 {
		return false
	}
	switch m.Capabilities[0].ValueType {
	case "number":
		return v.Number != nil && v.Job == nil && !math.IsNaN(*v.Number) && !math.IsInf(*v.Number, 0)
	case "job_status":
		return v.Number == nil && validJob(v.Job)
	}
	return false
}
func validateAdapterObservation(m Manifest, o *Observation, identity string) bool {
	if o == nil {
		return false
	}
	c := m.Capabilities[0]
	if o.ExtensionID != m.ID || o.OperationID != c.OperationID || o.DeviceID != identity || o.SourceID != identity+adapterSourceSuffix(c.OperationID) || o.ValueType != c.ValueType || o.Unit != c.Unit || o.Simulated != c.Simulated || o.ObservedAt.IsZero() || time.Since(o.ObservedAt) > time.Minute || time.Until(o.ObservedAt) > 5*time.Second {
		return false
	}
	if c.ValueType == "job_status" {
		return o.SourceKind == "operator_status_file" && validJob(o.Job)
	}
	return o.Job == nil && !math.IsNaN(o.Value) && !math.IsInf(o.Value, 0)
}
