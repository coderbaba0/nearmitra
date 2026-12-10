package extensions

import (
	"context"
	"errors"
	"math"
	"time"

	"nearmitra-windows-app/internal/resource"
)

const LabJobID = "nearmitra.lab-job-status"
const LabJobReadID = "software.lab-job.status.read"
const JobReadPermission = resource.ExtensionJobReadPermission

type JobStatus = resource.JobStatus
type AdapterValue = resource.ProviderValue

// Providers run only for an explicit authenticated GET read. They receive no
// remote path, command or arguments. Return only the supported typed payload.
type AdapterProvider = resource.ReadOnlyProvider
type AdapterDefinition struct {
	Manifest     Manifest
	Provider     AdapterProvider
	registration *adapterRegistration // Set only by an installed, validated local factory.
}

// SourceDescription is static provenance for the existing local host console.
func (d AdapterDefinition) SourceDescription() string {
	if d.registration != nil && d.registration.sourceKind == "configured_http_report" {
		if len(d.Manifest.Capabilities) == 1 && d.Manifest.Capabilities[0].Simulated {
			return "CONFIGURED HTTP report (SIMULATED declaration)"
		}
		return "CONFIGURED HTTP report; upstream identity and measurement time unverified"
	}
	if len(d.Manifest.Capabilities) == 1 && d.Manifest.Capabilities[0].Simulated {
		return "SIMULATED generated data"
	}
	return "SOFTWARE STATUS from an operator-configured file"
}

type AdapterProviderFunc = resource.ReadOnlyProviderFunc

// Retain the existing callers and wall-clock policy while the reported-value
// rule is usable independently of Windows file I/O. This is not freshness or
// proof that the reported job was independently executed.
func validJob(job *JobStatus) bool { return resource.ValidJobStatus(job, time.Now()) }

func LabJobManifest() Manifest {
	return Manifest{SchemaVersion: 1, ID: LabJobID, Name: "Lab Job Status", Version: "1.0.0", Category: "software_adapter", SupportedHosts: []string{"windows"}, Capabilities: []Capability{{OperationID: LabJobReadID, Name: "Read saved lab job status", Access: "read", ValueType: "job_status", Unit: "status", Simulated: false}}, RequestedPermissions: []string{JobReadPermission}}
}
func SupportedAdapterManifests() []Manifest { return defaultAdapterCatalog.manifests() }
func adapterManifest(operation string) (Manifest, error) {
	entry, ok := defaultAdapterCatalog.lookup(operation)
	if !ok {
		return Manifest{}, errors.New("Unsupported read-only adapter operation")
	}
	return entry.manifest, nil
}

func selectedOperation(c externalConfig) string {
	if c.OperationID == "" {
		return ExternalTemperatureID
	}
	return c.OperationID
}
func adapterInstanceID(pin, operation string) string {
	prefix, _, ok := defaultAdapterCatalog.recipe(operation)
	if !ok {
		return ""
	}
	return prefix + pin
}
func adapterSourceSuffix(operation string) string {
	_, suffix, ok := defaultAdapterCatalog.recipe(operation)
	if !ok {
		return ""
	}
	return suffix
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

var errInvalidObservation = errors.New("invalid_observation")

// Keep the public check category while retaining the portable typed cause for
// internal callers. Payload scope mismatch is not a TLS identity mismatch and
// must not change the existing pairing/grant state.
type invalidObservationBindingError struct{ cause error }

func (e *invalidObservationBindingError) Error() string { return errInvalidObservation.Error() }
func (e *invalidObservationBindingError) Unwrap() error { return e.cause }
func (e *invalidObservationBindingError) Is(target error) bool {
	return target == errInvalidObservation
}

func validateAdapterObservation(m Manifest, o *Observation, identity string) error {
	if len(m.Capabilities) != 1 {
		return errInvalidObservation
	}
	c := m.Capabilities[0]
	expected := resource.OperationRef{ExtensionID: m.ID, OperationID: c.OperationID, DeviceID: identity, SourceID: identity + adapterSourceSuffix(c.OperationID)}
	if err := resource.ValidateObservationReference(expected, o); err != nil {
		return &invalidObservationBindingError{cause: err}
	}
	if o.ValueType != c.ValueType || o.Unit != c.Unit || o.Simulated != c.Simulated || o.ObservedAt.IsZero() || time.Since(o.ObservedAt) > time.Minute || time.Until(o.ObservedAt) > 5*time.Second {
		return errInvalidObservation
	}
	if c.ValueType == "job_status" {
		if o.SourceKind != "operator_status_file" || !validJob(o.Job) {
			return errInvalidObservation
		}
		return nil
	}
	if o.Job != nil || math.IsNaN(o.Value) || math.IsInf(o.Value, 0) {
		return errInvalidObservation
	}
	return nil
}
