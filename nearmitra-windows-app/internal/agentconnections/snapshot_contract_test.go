package agentconnections

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/extensions"
)

const snapshotAgentGolden = `{"source":"same_user_desktop_resource_workspace","enabled_extensions":[{"value_type":"number","extension_id":"nearmitra.sample-device-simulator","device_id":"simulator.device-001","source_id":"simulator.temperature.sensor-001","readiness":"available","value":22.5,"unit":"degC","observed_at":"2050-01-02T03:04:05Z","simulated":true,"stale":false},{"value_type":"number","extension_id":"nearmitra.sample-device-simulator","device_id":"zero-device","source_id":"zero-source","readiness":"available","value":0,"unit":"degC","observed_at":"2050-01-02T03:04:05Z","simulated":true,"stale":false},{"job":{"job_id":"lab-job-001","status":"completed","source_timestamp":"2050-01-02T03:04:00Z"},"value_type":"job_status","source_kind":"operator_status_file","extension_id":"nearmitra.lab-job-status","device_id":"adapter.fixture","source_id":"adapter.fixture.lab-job-status","readiness":"available","unit":"status","observed_at":"2050-01-02T03:04:05Z","simulated":false,"stale":false}]}`
const snapshotAgentStaleGolden = `{"source":"same_user_desktop_resource_workspace","enabled_extensions":[{"value_type":"job_status","source_kind":"operator_status_file","extension_id":"nearmitra.lab-job-status","device_id":"adapter.fixture","source_id":"adapter.fixture.lab-job-status","readiness":"unknown","unit":"status","observed_at":"2050-01-02T03:04:05Z","simulated":false,"stale":true},{"extension_id":"nearmitra.sample-device-simulator","device_id":"unread-device","readiness":"unknown","simulated":true,"stale":false}]}`

func snapshotAgentJSON(t *testing.T, value any, golden string) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if json.Unmarshal(data, &got) != nil || json.Unmarshal([]byte(golden), &want) != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Agent saved JSON contract changed\ngot:  %s\nwant: %s", data, golden)
	}
}

func TestSnapshotContractAgentTypedSavedProjectionAndIsolation(t *testing.T) {
	at := time.Date(2050, 1, 2, 3, 4, 5, 0, time.UTC)
	temperature := func(value float64, device, source string) extensions.CapabilityView {
		return extensions.CapabilityView{Capability: extensions.Capability{ValueType: "number", Simulated: true}, ExtensionID: extensions.SimulatorID, Device: extensions.DeviceIdentity{ID: device}, Readiness: "available", LastObservation: &extensions.Observation{ValueType: "number", Value: value, SourceID: source, Unit: "degC", ObservedAt: at, Simulated: true}}
	}
	job := extensions.CapabilityView{Capability: extensions.LabJobManifest().Capabilities[0], ExtensionID: extensions.LabJobID, Device: extensions.DeviceIdentity{ID: "adapter.fixture"}, Readiness: "available", LastObservation: &extensions.Observation{ValueType: "job_status", SourceID: "adapter.fixture.lab-job-status", SourceKind: "operator_status_file", Unit: "status", ObservedAt: at, Job: &extensions.JobStatus{JobID: "lab-job-001", Status: "completed", SourceTimestamp: at.Add(-5 * time.Second)}}}
	view := capabilities.ResourceWorkspace{ExtensionCapabilities: []extensions.CapabilityView{temperature(22.5, "simulator.device-001", "simulator.temperature.sensor-001"), temperature(0, "zero-device", "zero-source"), job}}
	projected := Project(view, Selection{Extensions: true})
	snapshotAgentJSON(t, projected, snapshotAgentGolden)
	projected.Extensions[2].Job.Status = "running"
	*projected.Extensions[0].Value = 123
	snapshotAgentJSON(t, Project(view, Selection{Extensions: true}), snapshotAgentGolden)
	job.Stale, job.Readiness = true, "unknown"
	view.ExtensionCapabilities = []extensions.CapabilityView{job, {Capability: extensions.Capability{Simulated: true}, ExtensionID: extensions.SimulatorID, Device: extensions.DeviceIdentity{ID: "unread-device"}, Readiness: "unknown"}}
	snapshotAgentJSON(t, Project(view, Selection{Extensions: true}), snapshotAgentStaleGolden)
	snapshotAgentJSON(t, Project(view, Selection{}), `{"source":"same_user_desktop_resource_workspace"}`)
}
