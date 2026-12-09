package resource

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestCloneObservationKeepsCanonicalJSONAndDetachedTimesAndJob(t *testing.T) {
	if CloneObservation(nil) != nil {
		t.Fatal("missing observation became a reading")
	}
	at := time.Now()
	for _, source := range []*Observation{
		{ValueType: "number", Value: 0, ObservedAt: at, Simulated: true},
		{ValueType: "number", Value: 22.5, ObservedAt: at, Simulated: true},
		{ValueType: "job_status", Value: 99, ObservedAt: at, Job: &JobStatus{JobID: "lab-1", Status: "completed", SourceTimestamp: at.Add(-time.Second)}, SourceKind: "operator_status_file"},
	} {
		copy := CloneObservation(source)
		got, err := json.Marshal(copy)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := json.Marshal(source)
		if !bytes.Equal(got, want) || copy == source || !copy.ObservedAt.Equal(source.ObservedAt) {
			t.Fatalf("copy changed canonical JSON or timestamp: %s vs %s", got, want)
		}
		if copy.ValueType != "number" && copy.Value != 0 {
			t.Fatal("structured observation retained an omitted numeric field")
		}
		copy.ObservedAt = time.Time{}
		if !source.ObservedAt.Equal(at) {
			t.Fatal("copy's observation time aliased source")
		}
		if copy.Job != nil {
			if copy.Job == source.Job || !copy.Job.SourceTimestamp.Equal(source.Job.SourceTimestamp) {
				t.Fatal("job was not a detached equivalent value")
			}
			copy.Job.JobID = "modified"
			copy.Job.SourceTimestamp = time.Time{}
			if source.Job.JobID != "lab-1" || !source.Job.SourceTimestamp.Equal(at.Add(-time.Second)) || source.Value != 99 {
				t.Fatal("copy mutated the source job or numeric field")
			}
		}
	}
}

func TestCloneObservationDoesNotTurnInvalidNumberIntoValidReading(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := json.Marshal(CloneObservation(&Observation{ValueType: "number", Value: value})); err == nil {
			t.Fatal("copy silently normalized an invalid number")
		}
	}
}
