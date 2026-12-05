package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type providerFunc func(context.Context, string) (Observation, string, error)

func (f providerFunc) Read(c context.Context, m string) (Observation, string, error) { return f(c, m) }
func sample() Observation {
	return Observation{ExtensionID: SimulatorID, OperationID: TemperatureReadID, DeviceID: deviceID, SourceID: sourceID, ValueType: "number", Value: 22.5, Unit: "degC", ObservedAt: time.Now(), Simulated: true}
}
func TestManifestValidation(t *testing.T) {
	if err := ValidateManifest(simulatorManifest()); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Manifest){func(m *Manifest) { m.SchemaVersion = 2 }, func(m *Manifest) { m.ID = "../plugin" }, func(m *Manifest) { m.Name = "" }, func(m *Manifest) { m.Version = "latest" }, func(m *Manifest) { m.SupportedHosts = []string{"android"} }, func(m *Manifest) { m.Capabilities[0].Access = "write" }, func(m *Manifest) { m.Capabilities = append(m.Capabilities, m.Capabilities[0]) }, func(m *Manifest) { m.RequestedPermissions = []string{"camera"} }} {
		m := simulatorManifest()
		change(&m)
		if ValidateManifest(m) == nil {
			t.Fatal("invalid manifest accepted")
		}
	}
}
func TestEnabledPersistenceAndDiscoveryNeverReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "extensions.json")
	calls := 0
	m := newManager(path, providerFunc(func(context.Context, string) (Observation, string, error) { calls++; return sample(), "connected", nil }))
	if !m.Snapshot().Installed || m.Snapshot().Enabled || len(m.Capabilities()) != 0 {
		t.Fatal("bad initial state")
	}
	if _, err := m.Test(context.Background(), SimulatorID); !errors.Is(err, ErrDisabled) {
		t.Fatal("disabled read allowed")
	}
	if _, err := m.SetEnabled(SimulatorID, true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		s := m.Snapshot()
		caps := m.Capabilities()
		if s.Connected != "unknown" || s.Availability != "unknown" || len(caps) != 1 || !caps[0].Simulated || caps[0].GrantedPermission != SensorReadPermission {
			t.Fatal("enable implied readiness or omitted provenance")
		}
	}
	if calls != 0 {
		t.Fatal("discovery read provider")
	}
	s, err := m.Test(context.Background(), SimulatorID)
	if err != nil || s.LastObservation == nil || s.LastObservation.Value != 22.5 || !s.LastObservation.Simulated || s.LastObservation.SourceID == s.Manifest.ID || s.Device.ID == s.Route.ID || s.Availability != "available" {
		t.Fatalf("bad typed result %+v", s)
	}
	restarted := New(path)
	if !restarted.Snapshot().Enabled || restarted.Snapshot().Connected != "unknown" || restarted.Snapshot().LastObservation != nil {
		t.Fatal("restart invented connection or lost preference")
	}
	restarted.SetEnabled(SimulatorID, false)
	if New(path).Snapshot().Enabled {
		t.Fatal("disable preference did not persist")
	}
}
func TestSimulatorOfflineReadErrorAndFailureAfterSuccess(t *testing.T) {
	m := New(filepath.Join(t.TempDir(), "extensions.json"))
	m.SetEnabled(SimulatorID, true)
	success, _ := m.Test(context.Background(), SimulatorID)
	for _, mode := range []string{"offline", "read_error"} {
		m.SetMode(SimulatorID, mode)
		s, err := m.Test(context.Background(), SimulatorID)
		if err != nil || s.LastCheck.Status != mode || s.Availability != "unavailable" || !s.Stale || s.LastObservation.ObservedAt != success.LastObservation.ObservedAt {
			t.Fatalf("failure refreshed value %+v", s)
		}
		if mode == "read_error" && s.Connected != "connected" {
			t.Fatal("read readiness conflated with reachability")
		}
	}
	restarted := New(m.path)
	if restarted.Snapshot().Mode != "online" {
		t.Fatal("test mode unexpectedly persisted")
	}
}
func TestDisableDiscardsInFlightEvenAfterReenableAndBusyRequest(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	m := newManager(filepath.Join(t.TempDir(), "extensions.json"), providerFunc(func(context.Context, string) (Observation, string, error) {
		close(entered)
		<-release
		return sample(), "connected", nil
	}))
	m.SetEnabled(SimulatorID, true)
	done := make(chan State, 1)
	go func() { s, _ := m.Test(context.Background(), SimulatorID); done <- s }()
	<-entered
	if _, err := m.Test(context.Background(), SimulatorID); !errors.Is(err, ErrBusy) {
		t.Fatal("duplicate read")
	}
	m.SetEnabled(SimulatorID, false)
	if len(m.Capabilities()) != 0 {
		t.Fatal("disabled capability discoverable")
	}
	if _, err := m.Test(context.Background(), SimulatorID); !errors.Is(err, ErrDisabled) {
		t.Fatal("disabled read allowed")
	}
	m.SetEnabled(SimulatorID, true)
	close(release)
	s := <-done
	if s.LastObservation != nil || s.LastCheck.Status == "success" || s.Busy || s.Availability != "unknown" {
		t.Fatal("late result accepted into reenabled session")
	}
}
func TestCancelledAndInvalidProvenanceNeverBecomeObservation(t *testing.T) {
	m := New(filepath.Join(t.TempDir(), "extensions.json"))
	m.SetEnabled(SimulatorID, true)
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	s, _ := m.Test(ctx, SimulatorID)
	if s.LastCheck.Status != "timeout" || s.LastObservation != nil {
		t.Fatal("timeout invented value")
	}
	m.provider = providerFunc(func(context.Context, string) (Observation, string, error) {
		o := sample()
		o.Simulated = false
		return o, "connected", nil
	})
	s, _ = m.Test(context.Background(), SimulatorID)
	if s.LastCheck.Status != "read_error" || s.LastObservation != nil {
		t.Fatal("unmarked simulation accepted")
	}
}
func TestPreferenceErrorsFailClosedAndDisableStillRevokes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "extensions.json")
	os.WriteFile(path, []byte(`{"version":99}`), 0600)
	m := New(path)
	if m.Snapshot().Enabled || m.Snapshot().PreferenceError == "" {
		t.Fatal("bad preferences granted access")
	}
	m.SetEnabled(SimulatorID, true)
	m.path = filepath.Dir(path) // destination is a directory: atomic replace fails.
	s, err := m.SetEnabled(SimulatorID, false)
	if !errors.Is(err, ErrPreference) || s.Enabled || len(m.Capabilities()) != 0 {
		t.Fatal("save error prevented revocation")
	}
	data, _ := json.Marshal(s)
	if len(data) > 8192 {
		t.Fatal("unbounded snapshot")
	}
}
