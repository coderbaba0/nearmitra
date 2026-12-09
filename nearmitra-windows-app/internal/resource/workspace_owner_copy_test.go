package resource

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

// This fixture characterizes cloneWorkspace before replacing its JSON roundtrip.
// Deliberately shared source pointers must become independent saved-view values.
func workspaceCopyFixture() ResourceWorkspace {
	at := time.Now()
	source := at.Add(-55 * time.Second)
	peer := WorkspacePeer{DiscoveryID: "phone-a", IdentityID: "phone-declared", IdentityScope: "app_identity_unverified", DiscoverySession: 1, Name: "Saved phone", RouteIP: "192.0.2.4", Reachable: true}
	battery := PhoneBatteryResource{OperationID: PhoneBatterySnapshotID, Owner: "phone", Consumer: "windows", Support: "supported", Readiness: "available_at_observation", LastSuccess: &BatteryReading{Percent: 73, Charging: true, ObservedAt: at, TargetIP: peer.RouteIP}, LatestAttempt: BatteryAttempt{Status: "success", Permission: "shared_response", Reason: "Owner-approved saved response.", StartedAt: source, CompletedAt: &at, TargetIP: peer.RouteIP}}
	ollama := LocalOllamaObservation{OperationID: LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Model: "fixture:latest", ObservedAt: at, Status: "available", Reason: "Metadata passed; inference was not tested.", LocalEndpoint: true, RuntimeAnswered: true, ModelFound: true}
	number := CapabilityView{Capability: Capability{OperationID: "simulator.sensor.temperature.read", Name: "Simulated temperature", Access: "read", ValueType: "number", Unit: "degC", Simulated: true}, ExtensionID: "fixture.simulator", Owner: "simulator", Consumer: "windows", Device: DeviceIdentity{ID: "sim-device", Name: "Simulated source", Simulated: true}, Route: Route{Kind: "in_process", ID: "builtin:fixture"}, Connected: "connected", Readiness: "available", GrantedPermission: "sensor.read", LastObservation: &Observation{ExtensionID: "fixture.simulator", OperationID: "simulator.sensor.temperature.read", DeviceID: "sim-device", SourceID: "sim-source", ValueType: "number", Value: 0, Unit: "degC", ObservedAt: source, Simulated: true}}
	job := CapabilityView{Capability: Capability{OperationID: "software.lab-job.status.read", Name: "Reported job status", Access: "read", ValueType: "job_status", Unit: "status"}, ExtensionID: "fixture.job", Owner: "external_adapter", Consumer: "windows", Device: DeviceIdentity{ID: "job-device", Name: "Lab Job Status"}, Route: Route{Kind: "authenticated_https", ID: "paired:fixture"}, Connected: "connected", Readiness: "available", GrantedPermission: "software.status.read", LastObservation: &Observation{ExtensionID: "fixture.job", OperationID: "software.lab-job.status.read", DeviceID: "job-device", SourceID: "job-source", ValueType: "job_status", Value: 123, Unit: "status", ObservedAt: source, Job: &JobStatus{JobID: "lab-001", Status: "completed", SourceTimestamp: source.Add(-time.Hour)}, SourceKind: "operator_status_file"}}
	return ResourceWorkspace{
		Version: 1, Available: true, ObservedAt: at, Reason: "Saved observations; no independent identity or job verification.", SelectedPeer: &peer,
		Battery: battery,
		Scale:   ScaleResource{OperationID: ScaleReadWeightID, Owner: "gateway", Consumer: "windows", Provider: "http_gateway", Configured: true, Readiness: "available_at_observation", Revision: 4, FreshForSeconds: 60, LastSuccess: &ScaleReading{WeightKG: 0, ReceivedAt: at}, LatestAttempt: ScaleAttempt{Status: "success", Reason: "Windows receipt; stability is unknown.", StartedAt: &at, CompletedAt: &at}},
		Audio:   AudioSnapshot{Version: 1, Available: true, Active: true, Session: &AudioSession{EndpointID: "resolved-endpoint", StartedAt: source, Activity: AudioQuiet, LatestTransitionAt: &at}, ObservedAt: at}, Ollama: ollama,
		Workflow:              &DeviceCheckResult{ID: 7, CheckedPeer: peer, StartedAt: source, CompletedAt: &at, Status: "complete", Reason: "Independent resource checks completed.", Ollama: ollama, Battery: battery},
		ExtensionCapabilities: []CapabilityView{number, job, job},
	}
}

func workspaceCopyJSON(t *testing.T, value ResourceWorkspace) any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func workspaceCopyPointers(value ResourceWorkspace) map[string]any {
	return map[string]any{
		"selected peer":               value.SelectedPeer,
		"battery reading":             value.Battery.LastSuccess,
		"battery completion":          value.Battery.LatestAttempt.CompletedAt,
		"scale reading":               value.Scale.LastSuccess,
		"scale start":                 value.Scale.LatestAttempt.StartedAt,
		"scale completion":            value.Scale.LatestAttempt.CompletedAt,
		"audio session":               value.Audio.Session,
		"audio transition":            value.Audio.Session.LatestTransitionAt,
		"workflow":                    value.Workflow,
		"workflow completion":         value.Workflow.CompletedAt,
		"workflow battery reading":    value.Workflow.Battery.LastSuccess,
		"workflow battery completion": value.Workflow.Battery.LatestAttempt.CompletedAt,
		"numeric observation":         value.ExtensionCapabilities[0].LastObservation,
		"job observation":             value.ExtensionCapabilities[1].LastObservation,
		"job payload":                 value.ExtensionCapabilities[1].LastObservation.Job,
		"shared job observation":      value.ExtensionCapabilities[2].LastObservation,
		"shared job payload":          value.ExtensionCapabilities[2].LastObservation.Job,
	}
}

func TestWorkspaceCopyPreservesSavedContractAndBreaksAliases(t *testing.T) {
	source := workspaceCopyFixture()
	copy := CloneWorkspace(source)
	if !reflect.DeepEqual(workspaceCopyJSON(t, copy), workspaceCopyJSON(t, source)) {
		t.Fatal("saved Workspace JSON changed during copy")
	}
	sourcePointers := workspaceCopyPointers(source)
	seen := map[uintptr]string{}
	for name, pointer := range workspaceCopyPointers(copy) {
		address := reflect.ValueOf(pointer).Pointer()
		if address == 0 {
			t.Fatalf("%s unexpectedly absent", name)
		}
		for sourceName, sourcePointer := range sourcePointers {
			if address == reflect.ValueOf(sourcePointer).Pointer() {
				t.Fatalf("copied %s aliases source %s", name, sourceName)
			}
		}
		if previous, ok := seen[address]; ok {
			t.Fatalf("copied %s still aliases copied %s", name, previous)
		}
		seen[address] = name
	}
	if &copy.ExtensionCapabilities[0] == &source.ExtensionCapabilities[0] {
		t.Fatal("extension capability backing slice was shared")
	}
	if copy.Scale.LastSuccess.WeightKG != 0 || copy.ExtensionCapabilities[0].LastObservation.Value != 0 {
		t.Fatal("valid zero reading changed")
	}
	if copy.ExtensionCapabilities[1].LastObservation.Value != 0 {
		t.Fatal("job status acquired a numeric reading omitted by its JSON contract")
	}
	for name, pair := range map[string][2]time.Time{
		"workspace receipt":           {source.ObservedAt, copy.ObservedAt},
		"battery receipt":             {source.Battery.LastSuccess.ObservedAt, copy.Battery.LastSuccess.ObservedAt},
		"battery completion":          {*source.Battery.LatestAttempt.CompletedAt, *copy.Battery.LatestAttempt.CompletedAt},
		"scale receipt":               {source.Scale.LastSuccess.ReceivedAt, copy.Scale.LastSuccess.ReceivedAt},
		"scale start":                 {*source.Scale.LatestAttempt.StartedAt, *copy.Scale.LatestAttempt.StartedAt},
		"scale completion":            {*source.Scale.LatestAttempt.CompletedAt, *copy.Scale.LatestAttempt.CompletedAt},
		"audio receipt":               {source.Audio.ObservedAt, copy.Audio.ObservedAt},
		"capture start":               {source.Audio.Session.StartedAt, copy.Audio.Session.StartedAt},
		"audio transition":            {*source.Audio.Session.LatestTransitionAt, *copy.Audio.Session.LatestTransitionAt},
		"Ollama observation":          {source.Ollama.ObservedAt, copy.Ollama.ObservedAt},
		"workflow start":              {source.Workflow.StartedAt, copy.Workflow.StartedAt},
		"workflow completion":         {*source.Workflow.CompletedAt, *copy.Workflow.CompletedAt},
		"workflow battery receipt":    {source.Workflow.Battery.LastSuccess.ObservedAt, copy.Workflow.Battery.LastSuccess.ObservedAt},
		"workflow battery completion": {*source.Workflow.Battery.LatestAttempt.CompletedAt, *copy.Workflow.Battery.LatestAttempt.CompletedAt},
		"workflow Ollama observation": {source.Workflow.Ollama.ObservedAt, copy.Workflow.Ollama.ObservedAt},
		"numeric source":              {source.ExtensionCapabilities[0].LastObservation.ObservedAt, copy.ExtensionCapabilities[0].LastObservation.ObservedAt},
		"adapter source":              {source.ExtensionCapabilities[1].LastObservation.ObservedAt, copy.ExtensionCapabilities[1].LastObservation.ObservedAt},
		"job declaration":             {source.ExtensionCapabilities[1].LastObservation.Job.SourceTimestamp, copy.ExtensionCapabilities[1].LastObservation.Job.SourceTimestamp},
	} {
		if !pair[0].Equal(pair[1]) {
			t.Errorf("%s instant changed: %v != %v", name, pair[0], pair[1])
		}
	}
}

func TestWorkspaceCopyMutationIsolation(t *testing.T) {
	for name, mutate := range map[string]func(*ResourceWorkspace){
		"selected peer":               func(v *ResourceWorkspace) { v.SelectedPeer.Name = "changed" },
		"battery reading":             func(v *ResourceWorkspace) { v.Battery.LastSuccess.Percent = 1 },
		"battery completion":          func(v *ResourceWorkspace) { *v.Battery.LatestAttempt.CompletedAt = time.Time{} },
		"scale reading":               func(v *ResourceWorkspace) { v.Scale.LastSuccess.WeightKG = 1 },
		"scale start":                 func(v *ResourceWorkspace) { *v.Scale.LatestAttempt.StartedAt = time.Time{} },
		"scale completion":            func(v *ResourceWorkspace) { *v.Scale.LatestAttempt.CompletedAt = time.Time{} },
		"audio session":               func(v *ResourceWorkspace) { v.Audio.Session.EndpointID = "changed" },
		"audio transition":            func(v *ResourceWorkspace) { *v.Audio.Session.LatestTransitionAt = time.Time{} },
		"workflow":                    func(v *ResourceWorkspace) { v.Workflow.Reason = "changed" },
		"workflow completion":         func(v *ResourceWorkspace) { *v.Workflow.CompletedAt = time.Time{} },
		"workflow battery reading":    func(v *ResourceWorkspace) { v.Workflow.Battery.LastSuccess.Percent = 1 },
		"workflow battery completion": func(v *ResourceWorkspace) { *v.Workflow.Battery.LatestAttempt.CompletedAt = time.Time{} },
		"extension slice element":     func(v *ResourceWorkspace) { v.ExtensionCapabilities[0].Device.Name = "changed" },
		"numeric observation":         func(v *ResourceWorkspace) { v.ExtensionCapabilities[0].LastObservation.Value = 1 },
		"job observation": func(v *ResourceWorkspace) {
			v.ExtensionCapabilities[1].LastObservation.SourceID = "changed"
		},
		"job payload": func(v *ResourceWorkspace) {
			v.ExtensionCapabilities[1].LastObservation.Job.Status = "running"
		},
		"shared job observation": func(v *ResourceWorkspace) {
			v.ExtensionCapabilities[2].LastObservation.SourceID = "changed"
		},
		"shared job payload": func(v *ResourceWorkspace) {
			v.ExtensionCapabilities[2].LastObservation.Job.Status = "running"
		},
		"extension append": func(v *ResourceWorkspace) {
			v.ExtensionCapabilities = append(v.ExtensionCapabilities, CapabilityView{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			source := workspaceCopyFixture()
			copy := CloneWorkspace(source)
			beforeSource := workspaceCopyJSON(t, source)
			mutate(&copy)
			if !reflect.DeepEqual(beforeSource, workspaceCopyJSON(t, source)) {
				t.Fatal("mutating copied saved state changed its owner")
			}
			beforeCopy := workspaceCopyJSON(t, copy)
			mutate(&source)
			if !reflect.DeepEqual(beforeCopy, workspaceCopyJSON(t, copy)) {
				t.Fatal("later owner mutation changed an already returned snapshot")
			}
		})
	}
}

func TestWorkspaceCopyCanonicalNilAndMissingPointers(t *testing.T) {
	for _, empty := range [][]CapabilityView{nil, {}} {
		source := ResourceWorkspace{Version: 1, ExtensionCapabilities: empty}
		copy := CloneWorkspace(source)
		if copy.ExtensionCapabilities != nil || copy.SelectedPeer != nil || copy.Workflow != nil || copy.Battery.LastSuccess != nil || copy.Battery.LatestAttempt.CompletedAt != nil || copy.Scale.LastSuccess != nil || copy.Scale.LatestAttempt.StartedAt != nil || copy.Scale.LatestAttempt.CompletedAt != nil || copy.Audio.Session != nil {
			t.Fatal("absent saved state acquired pointers or a noncanonical empty slice")
		}
		if !reflect.DeepEqual(workspaceCopyJSON(t, source), workspaceCopyJSON(t, copy)) {
			t.Fatal("empty saved state JSON changed")
		}
	}
	for _, activity := range []AudioSignal{AudioUnknown, AudioActive, AudioQuiet} {
		source := workspaceCopyFixture()
		source.Audio.Session.Activity = activity
		source.Audio.Session.LatestTransitionAt = nil
		source.ExtensionCapabilities[0].LastObservation = nil
		source.ExtensionCapabilities[1].LastObservation.Job = nil
		copy := CloneWorkspace(source)
		if copy.Audio.Session.Activity != activity || copy.Audio.Session.LatestTransitionAt != nil || copy.ExtensionCapabilities[0].LastObservation != nil || copy.ExtensionCapabilities[1].LastObservation.Job != nil {
			t.Fatal("optional state or unclassified signal changed")
		}
		if !reflect.DeepEqual(workspaceCopyJSON(t, source), workspaceCopyJSON(t, copy)) {
			t.Fatal("optional saved state JSON changed")
		}
	}
}

type workspaceCopySavedExtensions struct {
	values  []CapabilityView
	queries int
	reads   int
}

func (s *workspaceCopySavedExtensions) Capabilities() []CapabilityView {
	s.queries++
	return s.values
}

// A fresh-read trap is deliberately separate from the saved SnapshotQuery port.
func (s *workspaceCopySavedExtensions) Read(context.Context, string) (Observation, error) {
	s.reads++
	return Observation{}, nil
}

func TestWorkspaceCopyCachedSnapshotsDoNotReadProviders(t *testing.T) {
	w, _ := workspaceFixture()
	if err := w.SelectPeer("phone-a"); err != nil {
		t.Fatal(err)
	}
	fixture := workspaceCopyFixture()
	phoneReads, localReads, scaleReads := 0, 0, 0
	bindWorkspacePhoneSource(w, func(context.Context, string) PhoneBatteryCompletion { phoneReads++; return nil })
	w.local = func(context.Context) LocalOllamaObservation {
		localReads++
		return LocalOllamaObservation{}
	}
	w.audio = func() AudioSnapshot { return fixture.Audio }
	w.battery, w.ollama, w.workflow = fixture.Battery, fixture.Ollama, fixture.Workflow
	scale := &workspaceOwnerSavedScale{value: fixture.Scale, onRead: func() { scaleReads++ }}
	w.scaleSnapshot = scale.Snapshot
	extensions := &workspaceCopySavedExtensions{values: fixture.ExtensionCapabilities}
	w.extensions = extensions
	for i := 0; i < 3; i++ {
		view := w.Snapshot()
		if view.Battery.LastSuccess.Percent != 73 || view.Scale.LastSuccess.WeightKG != 0 || view.ExtensionCapabilities[0].LastObservation.Value != 0 || view.ExtensionCapabilities[1].LastObservation.Job.Status != "completed" {
			t.Fatal("saved provider observations were not returned")
		}
		view.Battery.LastSuccess.Percent = 1
		view.Scale.LastSuccess.WeightKG = 1
		view.Audio.Session.EndpointID = "changed"
		view.Workflow.Battery.LastSuccess.Percent = 1
		view.ExtensionCapabilities[1].LastObservation.Job.Status = "changed"
	}
	if phoneReads != 0 || localReads != 0 || scaleReads != 0 || extensions.reads != 0 || extensions.queries != 3 {
		t.Fatalf("cached snapshot initiated work: phone=%d local=%d scale=%d extension=%d cached_queries=%d", phoneReads, localReads, scaleReads, extensions.reads, extensions.queries)
	}
}

var workspaceCopyBenchmarkSink ResourceWorkspace

func BenchmarkWorkspaceCopy(b *testing.B) {
	fixture := workspaceCopyFixture()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		workspaceCopyBenchmarkSink = CloneWorkspace(fixture)
	}
}
