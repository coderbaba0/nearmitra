package resource

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func referenceFixture() Observation {
	return Observation{
		ExtensionID: "nearmitra.fixture",
		OperationID: "fixture.status.read",
		DeviceID:    "adapter.instance-a",
		SourceID:    "adapter.instance-a.status",
		ValueType:   "job_status",
		Unit:        "status",
		ObservedAt:  time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
		Job: &JobStatus{
			JobID:           "fixture-job",
			Status:          "running",
			SourceTimestamp: time.Date(2026, 12, 6, 11, 59, 0, 0, time.UTC),
		},
		SourceKind: "operator_status_file",
	}
}

func requireReferenceError(t *testing.T, err error, kind ReferenceErrorKind, field ReferenceField) {
	t.Helper()
	var detail *ReferenceError
	if !errors.As(err, &detail) || detail == nil || detail.Kind != kind || detail.Field != field {
		t.Fatalf("reference validation error: got=%v detail=%#v want kind=%d field=%d", err, detail, kind, field)
	}
	if err.Error() != "invalid observation reference" {
		t.Fatal("reference error text changed or exposed detailed identifiers")
	}
}

func TestObservationOperationRefPreservesIndependentOpaqueFields(t *testing.T) {
	observation := referenceFixture()
	want := OperationRef{
		ExtensionID: "nearmitra.fixture",
		OperationID: "fixture.status.read",
		DeviceID:    "adapter.instance-a",
		SourceID:    "adapter.instance-a.status",
	}
	got := observation.OperationRef()
	if got != want {
		t.Fatal("operation reference changed namespace, operation, instance or source")
	}
	got.SourceID = "different-source"
	if observation.SourceID != want.SourceID {
		t.Fatal("changing a returned reference mutated its observation")
	}
	if err := ValidateObservationReference(want, &observation); err != nil {
		t.Fatal("complete matching reference was rejected", err)
	}
	// Reference binding does not impose an identifier syntax or normalize values.
	opaque := Observation{ExtensionID: " Namespace.Case ", OperationID: "read://Op", DeviceID: "instance\x00id", SourceID: "source/with:separators"}
	if err := ValidateObservationReference(opaque.OperationRef(), &opaque); err != nil {
		t.Fatal("opaque matching values were parsed or normalized", err)
	}
}

func TestValidateObservationReferenceFailsClosedForMissingInputs(t *testing.T) {
	observation := referenceFixture()
	expected := observation.OperationRef()
	requireReferenceError(t, ValidateObservationReference(expected, nil), ReferenceMissingObservation, ReferenceFieldNone)
	requireReferenceError(t, ValidateObservationReference(OperationRef{}, nil), ReferenceMissingObservation, ReferenceFieldNone)
	requireReferenceError(t, ValidateObservationReference(OperationRef{}, &Observation{}), ReferenceIncompleteExpected, ReferenceFieldExtensionID)
	requireReferenceError(t, ValidateObservationReference(expected, &Observation{}), ReferenceMismatch, ReferenceFieldExtensionID)

	for _, test := range []struct {
		name  string
		field ReferenceField
		clear func(*OperationRef, *Observation)
	}{
		{"extension", ReferenceFieldExtensionID, func(ref *OperationRef, o *Observation) { ref.ExtensionID, o.ExtensionID = "", "" }},
		{"operation", ReferenceFieldOperationID, func(ref *OperationRef, o *Observation) { ref.OperationID, o.OperationID = "", "" }},
		{"device", ReferenceFieldDeviceID, func(ref *OperationRef, o *Observation) { ref.DeviceID, o.DeviceID = "", "" }},
		{"source", ReferenceFieldSourceID, func(ref *OperationRef, o *Observation) { ref.SourceID, o.SourceID = "", "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate, incomplete := referenceFixture(), expected
			test.clear(&incomplete, &candidate)
			requireReferenceError(t, ValidateObservationReference(incomplete, &candidate), ReferenceIncompleteExpected, test.field)
		})
	}
	// An incomplete expectation must fail even if an earlier supplied field differs.
	incomplete := expected
	incomplete.SourceID = ""
	observation.ExtensionID = "another-namespace"
	requireReferenceError(t, ValidateObservationReference(incomplete, &observation), ReferenceIncompleteExpected, ReferenceFieldSourceID)
}

func TestValidateObservationReferenceRejectsEveryIndependentMismatch(t *testing.T) {
	expected := referenceFixture().OperationRef()
	for _, test := range []struct {
		name   string
		field  ReferenceField
		change func(*Observation)
	}{
		{"other_namespace", ReferenceFieldExtensionID, func(o *Observation) { o.ExtensionID = "nearmitra.other" }},
		{"other_operation", ReferenceFieldOperationID, func(o *Observation) { o.OperationID = "fixture.other.read" }},
		{"same_operation_other_instance", ReferenceFieldDeviceID, func(o *Observation) { o.DeviceID = "adapter.instance-b" }},
		{"other_source", ReferenceFieldSourceID, func(o *Observation) { o.SourceID = "adapter.instance-a.other" }},
		{"other_instance_and_source", ReferenceFieldDeviceID, func(o *Observation) {
			o.DeviceID, o.SourceID = "adapter.instance-b", "adapter.instance-b.status"
		}},
		{"missing_extension", ReferenceFieldExtensionID, func(o *Observation) { o.ExtensionID = "" }},
		{"missing_operation", ReferenceFieldOperationID, func(o *Observation) { o.OperationID = "" }},
		{"missing_device", ReferenceFieldDeviceID, func(o *Observation) { o.DeviceID = "" }},
		{"missing_source", ReferenceFieldSourceID, func(o *Observation) { o.SourceID = "" }},
		{"extension_case", ReferenceFieldExtensionID, func(o *Observation) { o.ExtensionID = strings.ToUpper(o.ExtensionID) }},
		{"operation_case", ReferenceFieldOperationID, func(o *Observation) { o.OperationID = strings.ToUpper(o.OperationID) }},
		{"device_case", ReferenceFieldDeviceID, func(o *Observation) { o.DeviceID = strings.ToUpper(o.DeviceID) }},
		{"source_case", ReferenceFieldSourceID, func(o *Observation) { o.SourceID = strings.ToUpper(o.SourceID) }},
		{"source_whitespace", ReferenceFieldSourceID, func(o *Observation) { o.SourceID += " " }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := referenceFixture()
			test.change(&candidate)
			requireReferenceError(t, ValidateObservationReference(expected, &candidate), ReferenceMismatch, test.field)
		})
	}
}

func TestOperationReferenceTupleDoesNotCollapseDelimiterCollisions(t *testing.T) {
	left := OperationRef{ExtensionID: "a.b", OperationID: "c", DeviceID: "d", SourceID: "e"}
	right := OperationRef{ExtensionID: "a", OperationID: "b.c", DeviceID: "d", SourceID: "e"}
	flatten := func(ref OperationRef) string {
		return strings.Join([]string{ref.ExtensionID, ref.OperationID, ref.DeviceID, ref.SourceID}, ".")
	}
	if flatten(left) != flatten(right) {
		t.Fatal("fixture does not demonstrate a delimited-string collision")
	}
	keys := map[OperationRef]bool{left: true, right: true}
	if left == right || len(keys) != 2 {
		t.Fatal("independent namespace components collapsed into a single reference")
	}
	observation := Observation{ExtensionID: right.ExtensionID, OperationID: right.OperationID, DeviceID: right.DeviceID, SourceID: right.SourceID}
	requireReferenceError(t, ValidateObservationReference(left, &observation), ReferenceMismatch, ReferenceFieldExtensionID)
}

func TestReferenceErrorsAreTypedAndContainNoReferenceOrPayloadData(t *testing.T) {
	observation := referenceFixture()
	observation.ExtensionID = "PRIVATE-OBSERVATION-NAMESPACE"
	observation.DeviceID = "PRIVATE-OBSERVATION-INSTANCE"
	observation.SourceID = "PRIVATE-OBSERVATION-SOURCE"
	observation.Job.JobID = "PRIVATE-PAYLOAD-JOB"
	expected := observation.OperationRef()
	expected.ExtensionID = "PRIVATE-EXPECTED-NAMESPACE"
	for _, err := range []error{
		ValidateObservationReference(expected, nil),
		ValidateObservationReference(OperationRef{}, &observation),
		ValidateObservationReference(expected, &observation),
	} {
		var detail *ReferenceError
		if !errors.As(err, &detail) || detail == nil {
			t.Fatal("reference rejection lost its typed kind and field")
		}
		rendered := fmt.Sprintf("%v %+v %#v", err, err, err)
		if strings.Contains(rendered, "PRIVATE-") || strings.Contains(rendered, "identity_mismatch") || err.Error() != "invalid observation reference" {
			t.Fatal("reference error exposed identifiers, payloads or a transport error token")
		}
	}
	fields := reflect.TypeOf(ReferenceError{})
	if fields.NumField() != 2 || fields.Field(0).Type.Kind() != reflect.Uint8 || fields.Field(1).Type.Kind() != reflect.Uint8 {
		t.Fatal("reference error acquired data fields outside its fixed kind/field enums")
	}
}

func TestValidateObservationReferenceDoesNotInspectOrMutatePayload(t *testing.T) {
	observation := referenceFixture()
	// Payload acceptance belongs to the existing caller, not reference binding.
	observation.ValueType, observation.Unit, observation.SourceKind = "unvalidated-payload", "", ""
	observation.Value, observation.ObservedAt, observation.Simulated = -12.5, time.Time{}, true
	before := observation
	jobCopy := *observation.Job
	before.Job = &jobCopy
	jobPointer := observation.Job
	expected := observation.OperationRef()
	if err := ValidateObservationReference(expected, &observation); err != nil {
		t.Fatal("reference validator imposed payload, timestamp or provenance rules", err)
	}
	expected.OperationID = "different-operation"
	requireReferenceError(t, ValidateObservationReference(expected, &observation), ReferenceMismatch, ReferenceFieldOperationID)
	ValidateObservationReference(OperationRef{}, &observation)
	if observation.Job != jobPointer || !reflect.DeepEqual(observation, before) {
		t.Fatal("reference validation changed observation metadata or nested payload")
	}
}
