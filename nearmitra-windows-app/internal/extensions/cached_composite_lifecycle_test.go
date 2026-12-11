//go:build windows

package extensions

import (
	"context"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func compositeLifecycleProfile(kind string) resource.CompositeProfile {
	return resource.CompositeProfile{SchemaVersion: 1, ID: "saved-lab-temperature", Name: "Saved temperature processor", Enabled: true, Output: "converted", Nodes: []resource.CompositeNode{{ID: "saved", Kind: "saved_temperature", Inputs: []string{}}, {ID: "converted", Kind: kind, Inputs: []string{"saved"}}}}
}

type compositeLifecycleSource struct {
	calls atomic.Int32
	value float64
}

func (s *compositeLifecycleSource) Read(ctx context.Context, mode string) (Observation, string, error) {
	s.calls.Add(1)
	return Observation{ExtensionID: SimulatorID, OperationID: TemperatureReadID, DeviceID: deviceID, SourceID: sourceID, ValueType: "number", Value: s.value, Unit: "degC", ObservedAt: time.Now().UTC().Add(-20 * time.Second), Simulated: true}, "connected", nil
}

func compositeLifecycleManager(t *testing.T, profile resource.CompositeProfile, value float64) (*Manager, *compositeLifecycleSource) {
	t.Helper()
	catalog, err := NewLocalAdapterCatalog(nil, []resource.CompositeProfile{profile})
	if err != nil {
		t.Fatal(err)
	}
	m := localProfileManager(t, catalog, &localProfileStore{})
	source := &compositeLifecycleSource{value: value}
	m.provider = source
	return m, source
}

func compositeLifecycleHost(t *testing.T, m *Manager, profile resource.CompositeProfile, reader CachedCapabilityReader) (*AdapterServer, externalConfig) {
	t.Helper()
	definition, err := NewCachedCompositeAdapter(profile, reader)
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewAdapterServer(filepath.Join(t.TempDir(), "composite.dpapi"), definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	host := httptest.NewUnstartedServer(server)
	host.TLS = server.TLSConfig()
	host.StartTLS()
	t.Cleanup(host.Close)
	ip, portText, _ := net.SplitHostPort(host.Listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	c := externalConfig{Version: 1, Host: ip, Port: port, Pin: server.Fingerprint(), OperationID: definition.Manifest.Capabilities[0].OperationID}
	localProfilePair(t, m, server, c)
	return server, c
}

func compositeLifecycleEnableSource(t *testing.T, m *Manager) *Observation {
	t.Helper()
	if _, err := m.SetEnabled(SimulatorID, true); err != nil {
		t.Fatal(err)
	}
	state, err := m.Test(context.Background(), SimulatorID)
	if err != nil || state.LastObservation == nil || state.Stale {
		t.Fatal("explicit source fixture read failed", err)
	}
	return state.LastObservation
}

func TestCachedCompositeActualManagerPreservesAgeAndDependencyPermission(t *testing.T) {
	profile := compositeLifecycleProfile("celsius_to_fahrenheit")
	m, source := compositeLifecycleManager(t, profile, 22.5)
	var queries atomic.Int32
	server, _ := compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) { queries.Add(1); return m.Capabilities(), nil })
	if len(m.External().SupportedManifests()) != 3 || queries.Load() != 0 || source.calls.Load() != 0 {
		t.Fatal("construction or pairing touched a source")
	}
	if _, err := m.External().Test(context.Background()); err != nil || queries.Load() != 0 {
		t.Fatal("metadata performed a source query")
	}
	state, err := m.External().Read(context.Background())
	if err != nil || state.LastCheck.Status != "read_error" || server.Counts().Reads != 0 || queries.Load() != 0 || source.calls.Load() != 0 {
		t.Fatal("disabled/unapproved source reached a composite provider", err)
	}
	input := compositeLifecycleEnableSource(t, m)
	state, err = m.External().Read(context.Background())
	if err != nil || state.LastObservation == nil || state.LastObservation.Value != 72.5 || state.LastObservation.Unit != "degF" || state.LastObservation.SourceKind != "derived_cached_report" || !state.LastObservation.Simulated || state.Stale || !state.LastObservation.ObservedAt.Equal(input.ObservedAt) {
		t.Fatal("derived observation lost value, original time or simulated provenance", err)
	}
	if queries.Load() != 2 || source.calls.Load() != 1 || server.Counts().Reads != 1 {
		t.Fatal("derived read invoked a fresh source or duplicated work")
	}
	for n := 0; n < 20; n++ {
		m.Capabilities()
		m.External().Snapshot()
	}
	if queries.Load() != 2 || source.calls.Load() != 1 {
		t.Fatal("saved reads invoked the composite or original source")
	}
	if _, err = m.SetEnabled(SimulatorID, false); err != nil {
		t.Fatal(err)
	}
	state = m.External().Snapshot()
	if !state.Stale || state.LastObservation == nil || state.Availability != "unavailable" || state.Pairing != "paired" {
		t.Fatal("source Disable did not immediately invalidate saved derived readiness")
	}
	if caps := m.Capabilities(); len(caps) != 1 || !caps[0].Stale || caps[0].LastObservation.Value != 72.5 {
		t.Fatal("disabled dependency leaked a current derived Workspace value")
	}
	_, _ = m.External().Read(context.Background())
	if server.Counts().Reads != 1 || queries.Load() != 2 || source.calls.Load() != 1 {
		t.Fatal("disabled dependency opened a new transport/source request")
	}
	newInput := compositeLifecycleEnableSource(t, m)
	if !m.External().Snapshot().Stale {
		t.Fatal("new source observation revived an old derived result")
	}
	state, err = m.External().Read(context.Background())
	if err != nil || state.Stale || state.LastObservation == nil || !state.LastObservation.ObservedAt.Equal(newInput.ObservedAt) || queries.Load() != 4 || source.calls.Load() != 2 {
		t.Fatal("explicit new derivation did not bind to the new source observation", err)
	}
	// Its receipt is recent, but the preserved source time expires first.
	clock := time.Now().Add(41 * time.Second)
	m.now = func() time.Time { return clock }
	m.External().now = m.now
	if !m.External().Snapshot().Stale || queries.Load() != 4 {
		t.Fatal("processing reset source freshness or expiry polled a provider")
	}
}

func TestCachedCompositeLateReplyCannotCrossSourceGeneration(t *testing.T) {
	profile := compositeLifecycleProfile("celsius_to_fahrenheit")
	m, source := compositeLifecycleManager(t, profile, 22.5)
	compositeLifecycleEnableSource(t, m)
	captured := m.Capabilities()
	entered, release := make(chan struct{}), make(chan struct{})
	var queries atomic.Int32
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	_, _ = compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) {
		if queries.Add(1) == 1 {
			close(entered)
			<-release
		}
		return captured, nil
	})
	done := make(chan ExternalState, 1)
	go func() { state, _ := m.External().Read(context.Background()); done <- state }()
	adapterRuntimeWait(t, entered)
	if _, err := m.SetEnabled(SimulatorID, false); err != nil {
		t.Fatal(err)
	}
	// Even a renewed same-ID/source/value is a new owner revision. A provider
	// that returns two internally consistent old snapshots cannot renew it.
	compositeLifecycleEnableSource(t, m)
	unblock()
	select {
	case state := <-done:
		if state.LastObservation != nil || state.LastCheck.Status != "read_error" || state.Availability != "unavailable" {
			t.Fatal("late old-source result became the new generation's observation")
		}
	case <-time.After(time.Second):
		t.Fatal("late reply fixture did not finish")
	}
	if source.calls.Load() != 2 || queries.Load() != 2 {
		t.Fatal("fixture did not exercise the two snapshots and independent source reads")
	}
}

func TestCachedCompositeZeroAndRevokedAccess(t *testing.T) {
	profile := compositeLifecycleProfile("identity")
	m, source := compositeLifecycleManager(t, profile, 0)
	input := compositeLifecycleEnableSource(t, m)
	var queries atomic.Int32
	server, _ := compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) { queries.Add(1); return m.Capabilities(), nil })
	state, err := m.External().Read(context.Background())
	if err != nil || state.LastObservation == nil || state.LastObservation.Value != 0 || state.LastObservation.Unit != "degC" || state.Stale || !state.LastObservation.ObservedAt.Equal(input.ObservedAt) {
		t.Fatal("zero was absent, stale or falsely retimestamped", err)
	}
	if _, err = m.External().Remove(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = m.External().Read(context.Background()); err == nil || queries.Load() != 2 || source.calls.Load() != 1 || server.Counts().Reads != 1 {
		t.Fatal("removed composite access reached a provider")
	}
	if len(m.Capabilities()) != 1 || m.Capabilities()[0].ExtensionID != SimulatorID {
		t.Fatal("revoke removed an independent source or left a current derived capability")
	}
}
