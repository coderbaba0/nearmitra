package resource

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
	"time"
)

func portableWorkspaceFixture() ResourceWorkspace {
	at := time.Now()
	battery := PhoneBatteryResource{OperationID: PhoneBatterySnapshotID, Owner: "phone", LastSuccess: &BatteryReading{Percent: 0, ObservedAt: at}, LatestAttempt: BatteryAttempt{Status: "failed", StartedAt: at, CompletedAt: &at}, Stale: true}
	job := &Observation{ValueType: "job_status", Value: 99, ObservedAt: at, Job: &JobStatus{JobID: "lab-1", Status: "running", SourceTimestamp: at}}
	return ResourceWorkspace{
		Version: 1, Available: true, ObservedAt: at, Reason: "saved only",
		SelectedPeer: &WorkspacePeer{Name: "claimed peer", DiscoverySession: math.MaxUint64}, Battery: battery,
		Scale:    ScaleResource{Revision: math.MaxUint64, LastSuccess: &ScaleReading{WeightKG: 0, ReceivedAt: at}, LatestAttempt: ScaleAttempt{Status: "failed", StartedAt: &at, CompletedAt: &at}, Stale: true},
		Audio:    AudioSnapshot{Available: true, Active: true, ObservedAt: at, Session: &AudioSession{EndpointID: "resolved-id", StartedAt: at, Activity: AudioUnknown, LatestTransitionAt: &at}},
		Ollama:   LocalOllamaObservation{ObservedAt: at, Status: "unknown"},
		Workflow: &DeviceCheckResult{ID: math.MaxUint64, StartedAt: at, CompletedAt: &at, Battery: battery, Ollama: LocalOllamaObservation{ObservedAt: at}},
		ExtensionCapabilities: []CapabilityView{
			{LastObservation: &Observation{ValueType: "number", Value: 0, ObservedAt: at}},
			{LastObservation: job}, {LastObservation: job},
		},
	}
}

func TestCloneWorkspacePreservesValidLegacyJSONAndIntegerWidths(t *testing.T) {
	source := portableWorkspaceFixture()
	want, err := json.Marshal(source)
	if err != nil {
		t.Fatal(err)
	}
	var legacy ResourceWorkspace
	if err := json.Unmarshal(want, &legacy); err != nil {
		t.Fatal(err)
	}
	copy := CloneWorkspace(source)
	got, err := json.Marshal(copy)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("valid JSON changed: %s / %v", got, err)
	}
	legacyJSON, err := json.Marshal(legacy)
	if err != nil || !bytes.Equal(got, legacyJSON) {
		t.Fatal("copy differs from legacy saved response")
	}
	if copy.SelectedPeer.DiscoverySession != math.MaxUint64 || copy.Scale.Revision != math.MaxUint64 || copy.Workflow.ID != math.MaxUint64 {
		t.Fatal("integer identity or revision narrowed")
	}
	if !copy.ObservedAt.Equal(source.ObservedAt) || copy.ObservedAt != source.ObservedAt.Round(0) {
		t.Fatal("copy did not preserve the instant while removing monotonic data")
	}
	if copy.ExtensionCapabilities[1].LastObservation.Value != 0 {
		t.Fatal("structured observation retained a number absent from its wire contract")
	}
	// A caller can mutate one branch without changing the saved owner or another
	// occurrence of deliberately shared input pointers.
	copy.Battery.LastSuccess.Percent = 40
	*copy.Battery.LatestAttempt.CompletedAt = time.Time{}
	copy.Scale.LastSuccess.WeightKG = 5
	*copy.Scale.LatestAttempt.StartedAt = time.Time{}
	copy.Audio.Session.EndpointID = "other"
	*copy.Audio.Session.LatestTransitionAt = time.Time{}
	copy.Workflow.Battery.LastSuccess.Percent = 50
	copy.ExtensionCapabilities[1].LastObservation.Job.Status = "completed"
	copy.SelectedPeer.Name = "changed"
	if source.Battery.LastSuccess.Percent != 0 || source.Battery.LatestAttempt.CompletedAt.IsZero() || source.Scale.LastSuccess.WeightKG != 0 || source.Scale.LatestAttempt.StartedAt.IsZero() || source.Audio.Session.EndpointID != "resolved-id" || source.Audio.Session.LatestTransitionAt.IsZero() || source.SelectedPeer.Name != "claimed peer" {
		t.Fatal("caller mutation changed saved source")
	}
	if copy.Workflow.Battery.LastSuccess.Percent != 50 || copy.Scale.LatestAttempt.CompletedAt.IsZero() || copy.Workflow.CompletedAt.IsZero() || copy.ExtensionCapabilities[2].LastObservation.Job.Status != "running" || source.ExtensionCapabilities[1].LastObservation.Job.Status != "running" {
		t.Fatal("separate copied branches retained shared mutable pointers")
	}
}

func TestCloneWorkspacePreservesOptionalAndZeroValuedData(t *testing.T) {
	for _, capabilities := range [][]CapabilityView{nil, {}} {
		copy := CloneWorkspace(ResourceWorkspace{ExtensionCapabilities: capabilities})
		if copy.ExtensionCapabilities != nil || copy.SelectedPeer != nil || copy.Workflow != nil || copy.Audio.Session != nil || copy.Scale.LastSuccess != nil || copy.Battery.LastSuccess != nil {
			t.Fatal("absent data became a reading or empty optional slice remained present")
		}
	}
	zero := time.Time{}
	source := ResourceWorkspace{SelectedPeer: &WorkspacePeer{}, Battery: PhoneBatteryResource{LastSuccess: &BatteryReading{}, LatestAttempt: BatteryAttempt{CompletedAt: &zero}}, Scale: ScaleResource{LastSuccess: &ScaleReading{}, LatestAttempt: ScaleAttempt{StartedAt: &zero, CompletedAt: &zero}}, Audio: AudioSnapshot{Session: &AudioSession{LatestTransitionAt: &zero}}, Workflow: &DeviceCheckResult{CompletedAt: &zero}, ExtensionCapabilities: []CapabilityView{{LastObservation: &Observation{ValueType: "number", Value: 0}}}}
	copy := CloneWorkspace(source)
	if copy.SelectedPeer == nil || copy.Battery.LastSuccess == nil || copy.Battery.LatestAttempt.CompletedAt == nil || copy.Scale.LastSuccess == nil || copy.Scale.LatestAttempt.StartedAt == nil || copy.Scale.LatestAttempt.CompletedAt == nil || copy.Audio.Session == nil || copy.Audio.Session.LatestTransitionAt == nil || copy.Workflow == nil || copy.Workflow.CompletedAt == nil || copy.ExtensionCapabilities[0].LastObservation == nil {
		t.Fatal("present zero-valued data disappeared")
	}
	data, err := json.Marshal(copy)
	if err != nil || !bytes.Contains(data, []byte(`"value":0`)) || !bytes.Contains(data, []byte(`"weight_kg":0`)) {
		t.Fatalf("numeric zero became absent: %s / %v", data, err)
	}
}

func TestCloneWorkspaceInvalidInternalDataDoesNotEraseSavedState(t *testing.T) {
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		for _, field := range []string{"scale", "extension"} {
			t.Run(field, func(t *testing.T) {
				source := portableWorkspaceFixture()
				if field == "scale" {
					source.Scale.LastSuccess.WeightKG = invalid
				} else {
					source.ExtensionCapabilities[0].LastObservation.Value = invalid
				}
				copy := CloneWorkspace(source)
				if !copy.Available || copy.SelectedPeer == nil || copy.SelectedPeer.Name != source.SelectedPeer.Name || copy.Battery.LastSuccess == nil || !copy.Battery.Stale {
					t.Fatal("invalid internal reading erased unrelated saved state")
				}
				if _, err := json.Marshal(copy); err == nil {
					t.Fatal("invalid numeric reading was silently converted to valid JSON")
				}
			})
		}
	}
	source := portableWorkspaceFixture()
	source.ObservedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	copy := CloneWorkspace(source)
	if _, err := json.Marshal(copy); err == nil || !copy.Available || copy.SelectedPeer == nil {
		t.Fatal("invalid timestamp was hidden or erased the saved view")
	}
}
