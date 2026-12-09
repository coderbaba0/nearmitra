package extensions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func referenceBindingChanges() map[string]func(*Observation) {
	return map[string]func(*Observation){
		"extension": func(o *Observation) { o.ExtensionID = "other.extension" },
		"operation": func(o *Observation) { o.OperationID = "other.operation.read" },
		"device":    func(o *Observation) { o.DeviceID = "other.device" },
		"source":    func(o *Observation) { o.SourceID = "other.source" },
	}
}

func TestReferenceBindingExternalMismatchRetainsSavedZeroAndPairing(t *testing.T) {
	for field, change := range referenceBindingChanges() {
		t.Run(field, func(t *testing.T) {
			base := time.Now().UTC()
			clock, calls := base, 0
			manager := receiptExternalFixture(&clock, &calls, base)
			validProvider := manager.call
			success, err := manager.Read(context.Background())
			if err != nil || success.LastCheck.Status != "success" || success.Stale || success.Pairing != "paired" || success.LastObservation == nil || success.LastObservation.Value != 0 || success.LastObservationReceivedAt == nil || calls != 1 {
				t.Fatal("fixture did not save the valid zero observation and local receipt", success, err)
			}
			observation, receipt := *success.LastObservation, *success.LastObservationReceivedAt
			clock = base.Add(10 * time.Second)
			manager.call = func(ctx context.Context, request adapterRequest) (adapterCallResult, error) {
				reply, err := validProvider(ctx, request)
				if err == nil && reply.reply.Observation != nil {
					change(reply.reply.Observation)
					reply.reply.Observation.Value = 999 // Rejected data must not become a reading.
				}
				return reply, err
			}
			failed, err := manager.Read(context.Background())
			if err != nil || failed.LastCheck.Status != "failed" || !failed.Stale || failed.Pairing != "paired" || !failed.Enabled || failed.LastObservation == nil || !reflect.DeepEqual(*failed.LastObservation, observation) || failed.LastObservationReceivedAt == nil || !failed.LastObservationReceivedAt.Equal(receipt) || calls != 2 {
				t.Fatal("observation binding failure changed pairing, prior success or receipt", failed, err)
			}
			if failed.LastCheck.CompletedAt == nil || !failed.LastCheck.CompletedAt.Equal(clock) || strings.Contains(failed.LastCheck.Reason, "other.") {
				t.Fatal("latest failed attempt lost its local completion or exposed foreign reference values")
			}
			caps := manager.Capabilities()
			if len(caps) != 1 || caps[0].LastObservation == nil || caps[0].LastObservation.Value != 0 || !caps[0].Stale || caps[0].Readiness == "available" || calls != 2 {
				t.Fatal("cached capability lookup lost historical zero, promoted readiness or queried provider")
			}
			manager.call = validProvider
			clock = base.Add(20 * time.Second)
			recovered, err := manager.Read(context.Background())
			if err != nil || recovered.LastCheck.Status != "success" || recovered.Stale || recovered.Pairing != "paired" || recovered.LastObservation == nil || recovered.LastObservation.Value != 0 || !recovered.LastObservation.ObservedAt.Equal(observation.ObservedAt) || recovered.LastObservationReceivedAt == nil || !recovered.LastObservationReceivedAt.Equal(clock) || calls != 3 {
				t.Fatal("valid observation could not recover after an invalid reference without repairing", recovered, err)
			}
		})
	}
}

func TestReferenceBindingBundledMismatchRetainsSavedZeroAndReceipt(t *testing.T) {
	for field, change := range referenceBindingChanges() {
		t.Run(field, func(t *testing.T) {
			base := time.Now().UTC()
			clock, calls := base, 0
			validProvider := providerFunc(func(context.Context, string) (Observation, string, error) {
				calls++
				o := sample()
				o.Value, o.ObservedAt = 0, base
				return o, "connected", nil
			})
			manager := newManager(filepath.Join(t.TempDir(), "extensions.json"), validProvider)
			manager.now = func() time.Time { return clock }
			if _, err := manager.SetEnabled(SimulatorID, true); err != nil {
				t.Fatal(err)
			}
			success, err := manager.Test(context.Background(), SimulatorID)
			if err != nil || success.Stale || success.LastObservation == nil || success.LastObservation.Value != 0 || success.LastObservationReceivedAt == nil || calls != 1 {
				t.Fatal("fixture did not save valid bundled zero and receipt", success, err)
			}
			observation, receipt := *success.LastObservation, *success.LastObservationReceivedAt
			clock = base.Add(10 * time.Second)
			manager.provider = providerFunc(func(ctx context.Context, mode string) (Observation, string, error) {
				o, connected, err := validProvider.Read(ctx, mode)
				change(&o)
				o.Value = 999
				return o, connected, err
			})
			failed, err := manager.Test(context.Background(), SimulatorID)
			if err != nil || failed.LastCheck.Status != "read_error" || !failed.Stale || !failed.Enabled || failed.LastObservation == nil || !reflect.DeepEqual(*failed.LastObservation, observation) || failed.LastObservationReceivedAt == nil || !failed.LastObservationReceivedAt.Equal(receipt) || calls != 2 {
				t.Fatal("bundled binding rejection replaced prior success/receipt", failed, err)
			}
			caps := manager.Capabilities()
			if len(caps) != 1 || !caps[0].Stale || caps[0].LastObservation == nil || caps[0].LastObservation.Value != 0 || calls != 2 {
				t.Fatal("bundled cached lookup lost history or invoked provider")
			}
			clock = base.Add(20 * time.Second)
			manager.provider = validProvider
			recovered, err := manager.Test(context.Background(), SimulatorID)
			if err != nil || recovered.LastCheck.Status != "success" || recovered.Stale || recovered.LastObservation == nil || recovered.LastObservation.Value != 0 || recovered.LastObservationReceivedAt == nil || !recovered.LastObservationReceivedAt.Equal(clock) || calls != 3 {
				t.Fatal("bundled valid read did not recover independently of prior mismatch", recovered, err)
			}
		})
	}
}

func TestReferenceBindingValidationRetainsTypedCauseAndLegacyCategory(t *testing.T) {
	base := time.Now().UTC()
	clock, calls := base, 0
	manager := receiptExternalFixture(&clock, &calls, base)
	transportResult, err := manager.call(context.Background(), newAdapterRequest(manager.config, "read", nil))
	reply := transportResult.reply
	if err != nil {
		t.Fatal(err)
	}
	identity := manager.state.VerifiedIdentity
	manifest := ExternalManifest()
	if err := validateAdapterObservation(manifest, reply.Observation, identity); err != nil {
		t.Fatal("valid bound zero observation was rejected", err)
	}
	fields := map[string]resource.ReferenceField{"extension": resource.ReferenceFieldExtensionID, "operation": resource.ReferenceFieldOperationID, "device": resource.ReferenceFieldDeviceID, "source": resource.ReferenceFieldSourceID}
	for field, change := range referenceBindingChanges() {
		t.Run(field, func(t *testing.T) {
			observation := *reply.Observation
			change(&observation)
			err := validateAdapterObservation(manifest, &observation, identity)
			if err == nil || err.Error() != "invalid_observation" || !errors.Is(err, errInvalidObservation) {
				t.Fatal("binding failure changed the existing adapter failure category", err)
			}
			var reference *resource.ReferenceError
			if !errors.As(err, &reference) || reference.Kind != resource.ReferenceMismatch || reference.Field != fields[field] || errors.Unwrap(err) != reference {
				t.Fatal("adapter wrapper lost the typed portable binding cause", err)
			}
			wrapped := fmt.Errorf("adapter validation: %w", err)
			var throughWrapper *resource.ReferenceError
			if !errors.Is(wrapped, errInvalidObservation) || !errors.As(wrapped, &throughWrapper) || throughWrapper != reference {
				t.Fatal("ordinary Go error wrapping lost category or typed cause")
			}
			if strings.Contains(err.Error(), identity) || strings.Contains(reference.Error(), identity) || strings.Contains(reference.Error(), "other.") {
				t.Fatal("binding diagnostic disclosed expected or received reference values")
			}
		})
	}
}

func TestReferenceBindingValidationMissingObservationAndIncompleteExpected(t *testing.T) {
	base := time.Now().UTC()
	clock, calls := base, 0
	manager := receiptExternalFixture(&clock, &calls, base)
	transportResult, err := manager.call(context.Background(), newAdapterRequest(manager.config, "read", nil))
	reply := transportResult.reply
	if err != nil {
		t.Fatal(err)
	}
	manifest := ExternalManifest()
	identity := manager.state.VerifiedIdentity
	for _, scenario := range []struct {
		name   string
		change func(*Manifest, **Observation, *string)
		kind   resource.ReferenceErrorKind
		field  resource.ReferenceField
	}{
		{"missing_observation", func(_ *Manifest, o **Observation, _ *string) { *o = nil }, resource.ReferenceMissingObservation, resource.ReferenceFieldNone},
		{"missing_extension", func(m *Manifest, _ **Observation, _ *string) { m.ID = "" }, resource.ReferenceIncompleteExpected, resource.ReferenceFieldExtensionID},
		{"missing_operation", func(m *Manifest, _ **Observation, _ *string) { m.Capabilities[0].OperationID = "" }, resource.ReferenceIncompleteExpected, resource.ReferenceFieldOperationID},
		{"missing_device", func(_ *Manifest, _ **Observation, identity *string) { *identity = "" }, resource.ReferenceIncompleteExpected, resource.ReferenceFieldDeviceID},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			m, o, id := manifest, reply.Observation, identity
			m.Capabilities = append([]Capability(nil), manifest.Capabilities...)
			scenario.change(&m, &o, &id)
			err := validateAdapterObservation(m, o, id)
			var reference *resource.ReferenceError
			if err == nil || err.Error() != "invalid_observation" || !errors.Is(err, errInvalidObservation) || !errors.As(err, &reference) || reference.Kind != scenario.kind || reference.Field != scenario.field {
				t.Fatal("invalid binding prerequisites were not typed while retaining the legacy category", err)
			}
		})
	}
	manifest.Capabilities = nil
	if err := validateAdapterObservation(manifest, reply.Observation, identity); !errors.Is(err, errInvalidObservation) {
		t.Fatal("invalid manifest was accepted or panicked instead of rejecting metadata", err)
	}
}

func TestReferenceBindingKeepsPayloadSourceTimeAndProvenanceValidationSeparate(t *testing.T) {
	base := time.Now().UTC()
	clock, calls := base, 0
	manager := receiptExternalFixture(&clock, &calls, base)
	transportResult, err := manager.call(context.Background(), newAdapterRequest(manager.config, "read", nil))
	reply := transportResult.reply
	if err != nil {
		t.Fatal(err)
	}
	manifest, identity := ExternalManifest(), manager.state.VerifiedIdentity
	for name, change := range map[string]func(*Observation){
		"type":           func(o *Observation) { o.ValueType = "job_status" },
		"unit":           func(o *Observation) { o.Unit = "kg" },
		"simulated":      func(o *Observation) { o.Simulated = false },
		"missing_time":   func(o *Observation) { o.ObservedAt = time.Time{} },
		"old_source":     func(o *Observation) { o.ObservedAt = base.Add(-2 * time.Minute) },
		"future_source":  func(o *Observation) { o.ObservedAt = base.Add(time.Minute) },
		"nan":            func(o *Observation) { o.Value = math.NaN() },
		"infinite":       func(o *Observation) { o.Value = math.Inf(1) },
		"unexpected_job": func(o *Observation) { o.Job = &JobStatus{JobID: "job", Status: "completed", SourceTimestamp: base} },
	} {
		t.Run(name, func(t *testing.T) {
			o := *reply.Observation
			change(&o)
			err := validateAdapterObservation(manifest, &o, identity)
			var reference *resource.ReferenceError
			if !errors.Is(err, errInvalidObservation) || errors.As(err, &reference) || err.Error() != "invalid_observation" {
				t.Fatal("payload/source validation changed or became an identity/reference decision", err)
			}
		})
	}
	for _, offset := range []time.Duration{-55 * time.Second, 4 * time.Second} {
		o := *reply.Observation
		o.ObservedAt = base.Add(offset)
		if err := validateAdapterObservation(manifest, &o, identity); err != nil {
			t.Fatal("previously valid source skew was rejected by reference validation", offset, err)
		}
	}
	job := &Observation{ExtensionID: LabJobID, OperationID: LabJobReadID, DeviceID: "adapter.fixture", SourceID: "adapter.fixture.lab-job-status", ValueType: "job_status", Unit: "status", ObservedAt: base, Job: &JobStatus{JobID: "job-001", Status: "completed", SourceTimestamp: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)}, SourceKind: "operator_status_file"}
	if err := validateAdapterObservation(LabJobManifest(), job, "adapter.fixture"); err != nil {
		t.Fatal("valid reported job declaration was rejected or treated as recent execution evidence", err)
	}
	job.SourceKind = "independent_execution"
	if err := validateAdapterObservation(LabJobManifest(), job, "adapter.fixture"); !errors.Is(err, errInvalidObservation) {
		t.Fatal("operator-file provenance requirement was relaxed", err)
	}
}
