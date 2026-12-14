package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Fixed source and receipt time plus an injected clock keep cached projection
// fixtures deterministic. They do not bypass actual provider source validation.
var snapshotContractTime = time.Date(2050, 1, 2, 3, 4, 5, 0, time.UTC)

const snapshotBundledGolden = `[{"operation_id":"simulator.sensor.temperature.read","name":"Read simulated temperature","access":"read","value_type":"number","unit":"degC","simulated":true,"extension_id":"nearmitra.sample-device-simulator","owner":"simulator","consumer":"windows","device":{"id":"simulator.device-001","name":"Generated sample device","simulated":true},"route":{"kind":"in_process","id":"builtin:sample-device"},"connected":"connected","readiness":"available","granted_permission":"sensor.read","last_observation":{"extension_id":"nearmitra.sample-device-simulator","operation_id":"simulator.sensor.temperature.read","device_id":"simulator.device-001","source_id":"simulator.temperature.sensor-001","value_type":"number","value":22.5,"unit":"degC","observed_at":"2050-01-02T03:04:05Z","simulated":true},"stale":false}]`
const snapshotNoObservationGolden = `[{"operation_id":"simulator.sensor.temperature.read","name":"Read simulated temperature","access":"read","value_type":"number","unit":"degC","simulated":true,"extension_id":"nearmitra.sample-device-simulator","owner":"simulator","consumer":"windows","device":{"id":"simulator.device-001","name":"Generated sample device","simulated":true},"route":{"kind":"in_process","id":"builtin:sample-device"},"connected":"unknown","readiness":"unknown","granted_permission":"sensor.read","stale":false}]`
const snapshotJobGolden = `[{"operation_id":"software.lab-job.status.read","name":"Read saved lab job status","access":"read","value_type":"job_status","unit":"status","simulated":false,"extension_id":"nearmitra.lab-job-status","owner":"external_adapter","consumer":"windows","device":{"id":"adapter.fixture","name":"Lab Job Status","simulated":false},"route":{"kind":"authenticated_https","id":"paired:adapter.fixture"},"connected":"connected","readiness":"available","granted_permission":"software.status.read","last_observation":{"extension_id":"nearmitra.lab-job-status","operation_id":"software.lab-job.status.read","device_id":"adapter.fixture","source_id":"adapter.fixture.lab-job-status","value_type":"job_status","unit":"status","observed_at":"2050-01-02T03:04:05Z","simulated":false,"job":{"job_id":"lab-job-001","status":"completed","source_timestamp":"2050-01-02T03:04:00Z"},"source_kind":"operator_status_file"},"stale":false}]`

func snapshotContractJSON(t *testing.T, value any, golden string) {
	t.Helper()
	actual, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if err := json.Unmarshal(actual, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(golden), &want); err != nil {
		t.Fatalf("invalid handwritten golden: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("saved JSON contract changed\ngot:  %s\nwant: %s", actual, golden)
	}
}

func snapshotContractBundled(calls *int) *Manager {
	received := snapshotContractTime
	o := Observation{ExtensionID: SimulatorID, OperationID: TemperatureReadID, DeviceID: deviceID, SourceID: sourceID, ValueType: "number", Value: 22.5, Unit: "degC", ObservedAt: snapshotContractTime, Simulated: true}
	return &Manager{now: func() time.Time { return snapshotContractTime }, provider: providerFunc(func(context.Context, string) (Observation, string, error) {
		*calls++
		return Observation{}, "unknown", errors.New("cached queries must never call the provider")
	}), state: State{Manifest: simulatorManifest(), Installed: true, Enabled: true, Connected: "connected", Availability: "available", Device: DeviceIdentity{ID: deviceID, Name: "Generated sample device", Simulated: true}, Route: Route{Kind: "in_process", ID: "builtin:sample-device"}, Mode: "online", Revision: 1, LastCheck: Check{Status: "success"}, LastObservation: &o, LastObservationReceivedAt: &received}}
}

func snapshotContractExternal(calls *int) *ExternalManager {
	received := snapshotContractTime
	manifest := LabJobManifest()
	o := Observation{ExtensionID: LabJobID, OperationID: LabJobReadID, DeviceID: "adapter.fixture", SourceID: "adapter.fixture.lab-job-status", ValueType: "job_status", Unit: "status", ObservedAt: snapshotContractTime, Job: &JobStatus{JobID: "lab-job-001", Status: "completed", SourceTimestamp: snapshotContractTime.Add(-5 * time.Second)}, SourceKind: "operator_status_file"}
	return &ExternalManager{now: func() time.Time { return snapshotContractTime }, config: externalConfig{Version: 1, Host: "192.0.2.90", Port: 8443, Pin: "PRIVATE-PIN", Token: "PRIVATE-GRANT", OperationID: LabJobReadID}, readValid: true,
		state: ExternalState{State: State{Manifest: manifest, Installed: true, Enabled: true, Connected: "connected", Availability: "available", LastCheck: Check{Status: "success"}, LastObservation: &o, LastObservationReceivedAt: &received}, Pairing: "paired", VerifiedIdentity: "adapter.fixture", Host: "192.0.2.90", Port: 8443},
		call: func(context.Context, adapterRequest) (adapterCallResult, error) {
			*calls++
			return adapterCallResult{}, errors.New("cached queries must never call the adapter")
		}}
}

func TestSnapshotContractBundledNumberZeroMissingAndStale(t *testing.T) {
	for _, scenario := range []string{"number", "zero", "missing", "stale"} {
		t.Run(scenario, func(t *testing.T) {
			calls := 0
			m := snapshotContractBundled(&calls)
			want := snapshotBundledGolden
			m.mu.Lock()
			switch scenario {
			case "zero":
				m.state.LastObservation.Value = 0
				want = strings.Replace(want, `"value":22.5`, `"value":0`, 1)
			case "missing":
				m.state.LastObservation = nil
				m.state.Connected, m.state.Availability = "unknown", "unknown"
				want = snapshotNoObservationGolden
			case "stale":
				m.state.LastCheck = Check{Status: "read_error", Reason: "Fixture failure after a saved success"}
				want = strings.Replace(strings.Replace(want, `"readiness":"available"`, `"readiness":"unavailable"`, 1), `"stale":false`, `"stale":true`, 1)
			}
			m.mu.Unlock()
			for i := 0; i < 3; i++ {
				m.Snapshot()
				snapshotContractJSON(t, m.Capabilities(), want)
			}
			if calls != 0 {
				t.Fatal("cached lookup called provider", calls)
			}
		})
	}
}

func TestSnapshotContractExternalJobAndMetadataCannotRefreshFailedRead(t *testing.T) {
	calls := 0
	m := snapshotContractExternal(&calls)
	snapshotContractJSON(t, m.Capabilities(), snapshotJobGolden)
	// Invoke the real explicit-read state path through a non-network fake seam.
	// The live metadata reply uses this simulated request's expected wire ID.
	// The saved adapter.fixture observation and golden projection stay unchanged.
	m.call = simulatedVerifiedAdapterTransport(func(_ context.Context, c externalConfig, action string, _ any) (externalReply, error) {
		calls++
		if action == "read" {
			return externalReply{}, errors.New("offline")
		}
		if action != "manifest" {
			t.Fatalf("unexpected adapter operation %q", action)
		}
		manifest := LabJobManifest()
		return externalReply{Version: 1, OperationID: LabJobReadID, InstanceID: adapterInstanceID(c.Pin, selectedOperation(c)), Manifest: &manifest}, nil
	})
	failed, err := m.Read(context.Background())
	if err != nil || !failed.Stale || failed.LastCheck.Status != "offline" || failed.LastObservation.Job.Status != "completed" {
		t.Fatalf("read failure refreshed/lost saved job: %+v %v", failed, err)
	}
	wantFailed := strings.Replace(strings.Replace(strings.Replace(snapshotJobGolden, `"connected":"connected"`, `"connected":"offline"`, 1), `"readiness":"available"`, `"readiness":"unavailable"`, 1), `"stale":false`, `"stale":true`, 1)
	snapshotContractJSON(t, m.Capabilities(), wantFailed)
	checked, err := m.Test(context.Background())
	if err != nil || !checked.Stale || checked.LastCheck.Status != "success" || checked.LastObservation.ObservedAt != snapshotContractTime {
		t.Fatalf("metadata check refreshed failed reading: %+v %v", checked, err)
	}
	wantMetadata := strings.Replace(wantFailed, `"connected":"offline"`, `"connected":"connected"`, 1)
	for i := 0; i < 3; i++ {
		m.Snapshot()
		snapshotContractJSON(t, m.Capabilities(), wantMetadata)
	}
	if calls != 2 {
		t.Fatal("saved queries caused additional adapter requests", calls)
	}
	data, _ := json.Marshal(m.Capabilities())
	for _, private := range []string{"192.0.2.90", "8443", "PRIVATE-PIN", "PRIVATE-GRANT", "pairing_code", "grant_token", `"host"`} {
		if strings.Contains(string(data), private) {
			t.Fatalf("saved projection exposed private endpoint/access field %q", private)
		}
	}
}

func TestSnapshotContractDisabledUnpairedAndReplacementAreOmitted(t *testing.T) {
	calls := 0
	bundled := snapshotContractBundled(&calls)
	bundled.mu.Lock()
	bundled.state.Enabled = false
	bundled.mu.Unlock()
	snapshotContractJSON(t, bundled.Capabilities(), `null`)
	for _, scenario := range []string{"disabled", "unpaired", "identity_mismatch", "access_rejected"} {
		t.Run(scenario, func(t *testing.T) {
			external := snapshotContractExternal(&calls)
			external.mu.Lock()
			if scenario == "disabled" {
				external.state.Enabled = false
			} else {
				external.state.Pairing = scenario
			}
			external.mu.Unlock()
			snapshotContractJSON(t, external.Capabilities(), `null`)
		})
	}
	if calls != 0 {
		t.Fatal("omission lookup called provider", calls)
	}
}

func TestSnapshotContractReturnedCopiesCannotMutateOwner(t *testing.T) {
	calls := 0
	bundled := snapshotContractBundled(&calls)
	copy := bundled.Capabilities()
	copy[0].LastObservation.Value = 999
	copy[0].Device.ID = "replacement"
	copy[0].Route.ID = "different-route"
	state := bundled.Snapshot()
	state.Manifest.Capabilities[0].Unit = "wrong"
	state.Manifest.RequestedPermissions[0] = "broad"
	snapshotContractJSON(t, bundled.Capabilities(), snapshotBundledGolden)
	external := snapshotContractExternal(&calls)
	job := external.Capabilities()
	job[0].LastObservation.Job.Status = "running"
	job[0].LastObservation.SourceID = "wrong"
	externalState := external.Snapshot()
	externalState.Manifest.Capabilities[0].Unit = "wrong"
	externalState.LastObservation.Job.JobID = "replacement"
	snapshotContractJSON(t, external.Capabilities(), snapshotJobGolden)
	if calls != 0 {
		t.Fatal("copy lookup called provider", calls)
	}
}

// This measures the existing detached saved projection of one bundled sensor
// plus one external job. It is not provider latency or a resource-capacity test.
func BenchmarkSnapshotContractCapabilities(b *testing.B) {
	calls := 0
	m := snapshotContractBundled(&calls)
	m.external = snapshotContractExternal(&calls)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := m.Capabilities(); len(got) != 2 {
			b.Fatalf("saved projection returned %d capabilities", len(got))
		}
	}
	b.StopTimer()
	if calls != 0 {
		b.Fatalf("saved projection called providers %d times", calls)
	}
}
