package capabilities

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/runtime/extensions"
)

// Handwritten before moving the saved Workspace contracts. This is a DTO
// characterization, not a live reading or a declaration of provider readiness.
const savedWorkspaceContractGolden = `{
  "version":1,"available":true,"observed_at":"2026-12-06T12:00:00Z",
  "reason":"Saved observations; identity remains an application observation.",
  "selected_peer":{"discovery_id":"phone-discovery","identity_id":"phone-declared","identity_scope":"declared_device_id","discovery_session":3,"name":"Fixture phone","route_ip":"192.0.2.44","reachable":false},
  "battery":{"operation_id":"phone.battery.snapshot","owner":"phone","consumer":"windows","support":"supported","readiness":"unknown","last_success":{"percent":73,"charging":false,"observed_at":"2026-12-06T11:59:00Z","target_ip":"192.0.2.44"},"latest_attempt":{"status":"disconnected","permission":"unknown","reason":"The selected phone disconnected.","started_at":"2026-12-06T11:59:50Z","completed_at":"2026-12-06T12:00:00Z","target_ip":"192.0.2.44"},"stale":true},
  "scale":{"operation_id":"gateway.scale.read_weight","owner":"gateway","consumer":"windows","provider":"http_gateway","configured":true,"readiness":"unknown","pending":false,"revision":4,"fresh_for_seconds":60,"last_success":{"weight_kg":0,"received_at":"2026-12-06T11:59:00Z"},"stale":true,"latest_attempt":{"status":"timeout","reason":"The gateway read timed out.","started_at":"2026-12-06T11:59:50Z","completed_at":"2026-12-06T12:00:00Z"}},
  "audio":{"version":1,"available":true,"active":true,"session":{"endpoint_id":"fixture-endpoint","started_at":"2026-12-06T11:59:00Z","activity":"quiet","latest_transition_at":"2026-12-06T11:59:50Z"},"observed_at":"2026-12-06T12:00:00Z"},
  "ollama":{"operation_id":"windows.ollama.inference","owner":"windows","provider":"ollama","model":"fixture:latest","observed_at":"2026-12-06T12:00:00Z","status":"available","reason":"Model metadata found; inference was not tested.","local_endpoint":true,"runtime_answered":true,"model_found":true},
  "pending":false,
  "workflow":{"id":7,"checked_peer":{"discovery_id":"phone-discovery","identity_id":"phone-declared","identity_scope":"declared_device_id","discovery_session":3,"name":"Fixture phone","route_ip":"192.0.2.44","reachable":false},"started_at":"2026-12-06T11:59:50Z","completed_at":"2026-12-06T12:00:00Z","status":"complete","reason":"Independent resource checks completed.","ollama":{"operation_id":"windows.ollama.inference","owner":"windows","provider":"ollama","model":"fixture:latest","observed_at":"2026-12-06T12:00:00Z","status":"available","reason":"Model metadata found; inference was not tested.","local_endpoint":true,"runtime_answered":true,"model_found":true},"battery":{"operation_id":"phone.battery.snapshot","owner":"phone","consumer":"windows","support":"supported","readiness":"unknown","last_success":{"percent":73,"charging":false,"observed_at":"2026-12-06T11:59:00Z","target_ip":"192.0.2.44"},"latest_attempt":{"status":"disconnected","permission":"unknown","reason":"The selected phone disconnected.","started_at":"2026-12-06T11:59:50Z","completed_at":"2026-12-06T12:00:00Z","target_ip":"192.0.2.44"},"stale":true}},
  "extension_capabilities":[
    {"operation_id":"simulator.sensor.temperature.read","name":"Read simulated temperature","access":"read","value_type":"number","unit":"degC","simulated":true,"extension_id":"nearmitra.sample-device-simulator","owner":"simulator","consumer":"windows","device":{"id":"sim-device","name":"Simulated fixture","simulated":true},"route":{"kind":"in_process","id":"builtin:sample-device"},"connected":"connected","readiness":"available","granted_permission":"sensor.read","last_observation":{"extension_id":"nearmitra.sample-device-simulator","operation_id":"simulator.sensor.temperature.read","device_id":"sim-device","source_id":"sim-source","value_type":"number","value":0,"unit":"degC","observed_at":"2026-12-06T12:00:00Z","simulated":true},"stale":false},
    {"operation_id":"software.lab-job.status.read","name":"Read saved lab job status","access":"read","value_type":"job_status","unit":"status","simulated":false,"extension_id":"nearmitra.lab-job-status","owner":"external_adapter","consumer":"windows","device":{"id":"adapter-fixture","name":"Lab Job Status","simulated":false},"route":{"kind":"authenticated_https","id":"paired:adapter-fixture"},"connected":"connected","readiness":"available","granted_permission":"software.status.read","last_observation":{"extension_id":"nearmitra.lab-job-status","operation_id":"software.lab-job.status.read","device_id":"adapter-fixture","source_id":"adapter-fixture.lab-job-status","value_type":"job_status","unit":"status","observed_at":"2026-12-06T12:00:00Z","simulated":false,"job":{"job_id":"lab-001","status":"completed","source_timestamp":"2026-12-06T11:59:00Z"},"source_kind":"operator_status_file"},"stale":false}
  ]
}`

func savedWorkspaceContractFixture() ResourceWorkspace {
	at := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	before, started := at.Add(-time.Minute), at.Add(-10*time.Second)
	peer := WorkspacePeer{DiscoveryID: "phone-discovery", IdentityID: "phone-declared", IdentityScope: "declared_device_id", DiscoverySession: 3, Name: "Fixture phone", RouteIP: "192.0.2.44", Reachable: false}
	battery := PhoneBatteryResource{OperationID: PhoneBatterySnapshotID, Owner: "phone", Consumer: "windows", Support: "supported", Readiness: "unknown", LastSuccess: &BatteryReading{Percent: 73, ObservedAt: before, TargetIP: peer.RouteIP}, LatestAttempt: BatteryAttempt{Status: "disconnected", Permission: "unknown", Reason: "The selected phone disconnected.", StartedAt: started, CompletedAt: &at, TargetIP: peer.RouteIP}, Stale: true}
	ollama := ai.LocalOllamaObservation{OperationID: ai.LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Model: "fixture:latest", ObservedAt: at, Status: "available", Reason: "Model metadata found; inference was not tested.", LocalEndpoint: true, RuntimeAnswered: true, ModelFound: true}
	return ResourceWorkspace{Version: 1, Available: true, ObservedAt: at, Reason: "Saved observations; identity remains an application observation.", SelectedPeer: &peer,
		Battery: battery,
		Scale:   ScaleResource{OperationID: ScaleReadWeightID, Owner: "gateway", Consumer: "windows", Provider: "http_gateway", Configured: true, Readiness: "unknown", Revision: 4, FreshForSeconds: 60, LastSuccess: &ScaleReading{WeightKG: 0, ReceivedAt: before}, Stale: true, LatestAttempt: ScaleAttempt{Status: "timeout", Reason: "The gateway read timed out.", StartedAt: &started, CompletedAt: &at}},
		Audio:   audioipc.Snapshot{Version: 1, Available: true, Active: true, Session: &audioipc.Session{EndpointID: "fixture-endpoint", StartedAt: before, Activity: audioipc.Quiet, LatestTransitionAt: &started}, ObservedAt: at}, Ollama: ollama,
		Workflow: &DeviceCheckResult{ID: 7, CheckedPeer: peer, StartedAt: started, CompletedAt: &at, Status: "complete", Reason: "Independent resource checks completed.", Ollama: ollama, Battery: battery},
		ExtensionCapabilities: []extensions.CapabilityView{
			{Capability: extensions.Capability{OperationID: extensions.TemperatureReadID, Name: "Read simulated temperature", Access: "read", ValueType: "number", Unit: "degC", Simulated: true}, ExtensionID: extensions.SimulatorID, Owner: "simulator", Consumer: "windows", Device: extensions.DeviceIdentity{ID: "sim-device", Name: "Simulated fixture", Simulated: true}, Route: extensions.Route{Kind: "in_process", ID: "builtin:sample-device"}, Connected: "connected", Readiness: "available", GrantedPermission: extensions.SensorReadPermission, LastObservation: &extensions.Observation{ExtensionID: extensions.SimulatorID, OperationID: extensions.TemperatureReadID, DeviceID: "sim-device", SourceID: "sim-source", ValueType: "number", Value: 0, Unit: "degC", ObservedAt: at, Simulated: true}},
			{Capability: extensions.LabJobManifest().Capabilities[0], ExtensionID: extensions.LabJobID, Owner: "external_adapter", Consumer: "windows", Device: extensions.DeviceIdentity{ID: "adapter-fixture", Name: "Lab Job Status"}, Route: extensions.Route{Kind: "authenticated_https", ID: "paired:adapter-fixture"}, Connected: "connected", Readiness: "available", GrantedPermission: extensions.JobReadPermission, LastObservation: &extensions.Observation{ExtensionID: extensions.LabJobID, OperationID: extensions.LabJobReadID, DeviceID: "adapter-fixture", SourceID: "adapter-fixture.lab-job-status", ValueType: "job_status", Unit: "status", ObservedAt: at, Job: &extensions.JobStatus{JobID: "lab-001", Status: "completed", SourceTimestamp: before}, SourceKind: "operator_status_file"}},
		}}
}

func assertSavedContractJSON(t *testing.T, value any, expected string) {
	t.Helper()
	actual, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if json.Unmarshal(actual, &got) != nil || json.Unmarshal([]byte(expected), &want) != nil {
		t.Fatal("invalid characterization JSON")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("saved Workspace contract changed\ngot: %s\nwant: %s", actual, expected)
	}
}

func TestSavedWorkspaceFullPreExtractionContract(t *testing.T) {
	view := savedWorkspaceContractFixture()
	assertSavedContractJSON(t, view, savedWorkspaceContractGolden)
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ResourceWorkspace
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	assertSavedContractJSON(t, decoded, savedWorkspaceContractGolden)
}

func TestSavedWorkspaceAudioSessionAndUnavailableStates(t *testing.T) {
	at := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	for _, signal := range []audioipc.Signal{audioipc.Unknown, audioipc.Active, audioipc.Quiet} {
		t.Run(string(signal), func(t *testing.T) {
			audio := audioipc.Snapshot{Version: 1, Available: true, Active: true, ObservedAt: at, Session: &audioipc.Session{EndpointID: "same-endpoint", StartedAt: at, Activity: signal}}
			transition := ""
			if signal != audioipc.Unknown {
				audio.Session.LatestTransitionAt = &at
				transition = `,"latest_transition_at":"2026-12-06T12:00:00Z"`
			}
			assertSavedContractJSON(t, audio, `{"version":1,"available":true,"active":true,"session":{"endpoint_id":"same-endpoint","started_at":"2026-12-06T12:00:00Z","activity":"`+string(signal)+`"`+transition+`},"observed_at":"2026-12-06T12:00:00Z"}`)
		})
	}
	assertSavedContractJSON(t, audioipc.Snapshot{Version: 1, Available: true, ObservedAt: at}, `{"version":1,"available":true,"active":false,"observed_at":"2026-12-06T12:00:00Z"}`)
	assertSavedContractJSON(t, audioipc.Snapshot{Version: 1, ObservedAt: at, Reason: "Desktop unavailable."}, `{"version":1,"available":false,"active":false,"observed_at":"2026-12-06T12:00:00Z","reason":"Desktop unavailable."}`)
}

func TestSavedWorkspaceNilAndPendingContract(t *testing.T) {
	view := ResourceWorkspace{Version: 1, ObservedAt: time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC), Reason: "Desktop unavailable."}
	const empty = `{"version":1,"available":false,"observed_at":"2026-12-06T12:00:00Z","reason":"Desktop unavailable.","battery":{"operation_id":"","owner":"","consumer":"","support":"","readiness":"","latest_attempt":{"status":"","permission":"","reason":"","started_at":"0001-01-01T00:00:00Z","target_ip":""},"stale":false},"scale":{"operation_id":"","owner":"","consumer":"","provider":"","configured":false,"readiness":"","pending":false,"revision":0,"fresh_for_seconds":0,"stale":false,"latest_attempt":{"status":"","reason":""}},"audio":{"version":0,"available":false,"active":false,"observed_at":"0001-01-01T00:00:00Z"},"ollama":{"operation_id":"","owner":"","provider":"","model":"","observed_at":"0001-01-01T00:00:00Z","status":"","reason":"","local_endpoint":false,"runtime_answered":false,"model_found":false},"pending":false}`
	assertSavedContractJSON(t, view, empty)
	view.ExtensionCapabilities = []extensions.CapabilityView{}
	assertSavedContractJSON(t, view, empty)
	view = savedWorkspaceContractFixture()
	view.Pending, view.Scale.Pending = true, true
	view.Workflow.CompletedAt, view.Battery.LatestAttempt.CompletedAt = nil, nil
	view.Scale.LatestAttempt.StartedAt, view.Scale.LatestAttempt.CompletedAt = nil, nil
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if json.Unmarshal(data, &fields) != nil {
		t.Fatal("invalid pending snapshot")
	}
	if fields["pending"] != true || fields["scale"].(map[string]any)["pending"] != true {
		t.Fatal("pending flags disappeared")
	}
	for name, child := range map[string]map[string]any{"workflow": fields["workflow"].(map[string]any), "battery_attempt": fields["battery"].(map[string]any)["latest_attempt"].(map[string]any), "scale_attempt": fields["scale"].(map[string]any)["latest_attempt"].(map[string]any)} {
		if _, exists := child["completed_at"]; exists {
			t.Fatal("nil completion was exported instead of omitted", name)
		}
	}
}
