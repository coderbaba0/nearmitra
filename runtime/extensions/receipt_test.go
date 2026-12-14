package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func receiptExternalFixture(clock *time.Time, calls *int, source time.Time) *ExternalManager {
	pin := strings.Repeat("a", 64)
	id := instanceID(pin)
	m := &ExternalManager{now: func() time.Time { return *clock }, config: externalConfig{Version: 1, Pin: pin, OperationID: ExternalTemperatureID},
		state: ExternalState{State: State{Manifest: ExternalManifest(), Installed: true, Enabled: true, Connected: "unknown", Availability: "unknown"}, Pairing: "paired", VerifiedIdentity: id}}
	m.call = simulatedVerifiedAdapterTransport(func(_ context.Context, _ externalConfig, action string, _ any) (externalReply, error) {
		*calls++
		if action == "manifest" {
			manifest := ExternalManifest()
			return externalReply{Version: 1, InstanceID: id, Manifest: &manifest, OperationID: ExternalTemperatureID}, nil
		}
		return externalReply{Version: 1, InstanceID: id, Observation: &Observation{ExtensionID: ExternalSimulatorID, OperationID: ExternalTemperatureID, DeviceID: id, SourceID: id + ".temperature", ValueType: "number", Value: 0, Unit: "degC", ObservedAt: source, Simulated: true}}, nil
	})
	return m
}

func TestExtensionReceiptAgeUsesLocalCompletionNotSourceClock(t *testing.T) {
	for _, offset := range []time.Duration{-55 * time.Second, 4 * time.Second} {
		t.Run(offset.String(), func(t *testing.T) {
			base := time.Now().UTC()
			clock, calls := base, 0
			m := receiptExternalFixture(&clock, &calls, base.Add(offset))
			provider := m.call
			m.call = func(ctx context.Context, request adapterRequest) (adapterCallResult, error) {
				reply, err := provider(ctx, request)
				clock = base.Add(5 * time.Second) // Completion, after request initiation.
				return reply, err
			}
			got, err := m.Read(context.Background())
			if err != nil || got.Stale || got.LastCheck.Status != "success" || got.LastObservation == nil || got.LastObservation.Value != 0 || !got.LastObservation.ObservedAt.Equal(base.Add(offset)) || got.LastObservationReceivedAt == nil || !got.LastObservationReceivedAt.Equal(clock) {
				t.Fatalf("source skew changed local receipt or rejected valid zero: %+v %v", got, err)
			}
			received := clock
			clock = received.Add(59999 * time.Millisecond)
			if m.Snapshot().Stale {
				t.Fatal("reading aged from the remote source or request start")
			}
			clock = received.Add(time.Minute)
			if s := m.Snapshot(); !s.Stale || s.Availability != "unknown" || !s.LastObservationReceivedAt.Equal(received) {
				t.Fatal("receipt did not expire exactly at 60 seconds", s)
			}
			for i := 0; i < 3; i++ {
				m.Snapshot()
				m.Capabilities()
			}
			if calls != 1 {
				t.Fatal("cached checks contacted provider", calls)
			}
			stateJSON, _ := json.Marshal(got)
			capsJSON, _ := json.Marshal(m.Capabilities())
			observationJSON, _ := json.Marshal(got.LastObservation)
			if !strings.Contains(string(stateJSON), `"last_observation_received_at"`) || strings.Contains(string(capsJSON), "received_at") || strings.Contains(string(observationJSON), "received_at") {
				t.Fatal("receipt field escaped the local desktop State contract")
			}
		})
	}
}

func TestExtensionReceiptAgeBundledAndMissingReceiptFailStale(t *testing.T) {
	base := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	clock, calls := base, 0
	m := newManager(filepath.Join(t.TempDir(), "extensions.json"), providerFunc(func(context.Context, string) (Observation, string, error) {
		calls++
		clock = base.Add(time.Second)
		o := sample()
		o.ObservedAt = base.Add(-55 * time.Second)
		return o, "connected", nil
	}))
	m.now = func() time.Time { return clock }
	m.SetEnabled(SimulatorID, true)
	s, err := m.Test(context.Background(), SimulatorID)
	if err != nil || s.Stale || s.LastObservationReceivedAt == nil || !s.LastObservationReceivedAt.Equal(clock) {
		t.Fatal("bundled read did not record a successful local completion", s, err)
	}
	clock = clock.Add(59999 * time.Millisecond)
	if m.Snapshot().Stale {
		t.Fatal("bundled receipt expired early")
	}
	clock = clock.Add(time.Millisecond)
	if !m.Snapshot().Stale {
		t.Fatal("bundled receipt did not expire at 60 seconds")
	}
	for _, zeroPointer := range []bool{false, true} {
		m.mu.Lock()
		m.state.LastObservationReceivedAt = nil
		if zeroPointer {
			zero := time.Time{}
			m.state.LastObservationReceivedAt = &zero
		}
		m.mu.Unlock()
		if s := m.Snapshot(); !s.Stale || s.Availability != "unknown" {
			t.Fatal("missing receipt inferred a fresh reading", s)
		}
	}
	if calls != 1 {
		t.Fatal("snapshot invoked bundled provider", calls)
	}
}

func TestExtensionReceiptFailureMetadataAndCancellationNeverRefresh(t *testing.T) {
	base := time.Now().UTC()
	clock, calls := base, 0
	m := receiptExternalFixture(&clock, &calls, base)
	m.Read(context.Background())
	received := *m.Snapshot().LastObservationReceivedAt
	provider := m.call
	clock = base.Add(10 * time.Second)
	m.call = func(ctx context.Context, request adapterRequest) (adapterCallResult, error) {
		action := request.action
		if action == "read" {
			calls++
			return adapterCallResult{}, errors.New("offline")
		}
		return provider(ctx, request)
	}
	failed, _ := m.Read(context.Background())
	if !failed.Stale || failed.LastCheck.Status != "offline" || !failed.LastObservationReceivedAt.Equal(received) {
		t.Fatal("failure refreshed/lost old receipt", failed)
	}
	clock = base.Add(20 * time.Second)
	checked, _ := m.Test(context.Background())
	if !checked.Stale || checked.LastCheck.Status != "success" || !checked.LastObservationReceivedAt.Equal(received) {
		t.Fatal("metadata check refreshed old receipt", checked)
	}
	m.call = provider
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	clock = base.Add(30 * time.Second)
	cancelled, _ := m.Read(ctx)
	if !cancelled.Stale || !cancelled.LastObservationReceivedAt.Equal(received) {
		t.Fatal("cancelled valid response refreshed receipt", cancelled)
	}
	before := calls
	for i := 0; i < 3; i++ {
		m.Capabilities()
	}
	if calls != before {
		t.Fatal("cached lookup made an adapter request")
	}
}

func TestExtensionReceiptBusyDisableAndLateResultKeepOldReceipt(t *testing.T) {
	base := time.Now().UTC()
	clock, calls := base, 0
	m := newManager(filepath.Join(t.TempDir(), "extensions.json"), providerFunc(func(context.Context, string) (Observation, string, error) {
		calls++
		return sample(), "connected", nil
	}))
	m.now = func() time.Time { return clock }
	m.SetEnabled(SimulatorID, true)
	m.Test(context.Background(), SimulatorID)
	received := *m.Snapshot().LastObservationReceivedAt
	entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan State, 1)
	m.provider = providerFunc(func(context.Context, string) (Observation, string, error) {
		calls++
		close(entered)
		<-release // Deliberately ignore cancellation to exercise epoch rejection.
		return sample(), "connected", nil
	})
	clock = base.Add(10 * time.Second)
	go func() { s, _ := m.Test(context.Background(), SimulatorID); finished <- s }()
	<-entered
	if _, err := m.Test(context.Background(), SimulatorID); !errors.Is(err, ErrBusy) {
		t.Fatal("busy request was not guarded", err)
	}
	m.SetEnabled(SimulatorID, false)
	clock = base.Add(20 * time.Second)
	close(release)
	s := <-finished
	if !s.Stale || s.Enabled || !s.LastObservationReceivedAt.Equal(received) || !s.LastObservation.ObservedAt.Equal(m.state.LastObservation.ObservedAt) || calls != 2 {
		t.Fatal("late disabled response refreshed a saved observation", s, calls)
	}
}

func TestExtensionReceiptSourceSkewValidationStillRejects(t *testing.T) {
	for _, offset := range []time.Duration{-2 * time.Minute, time.Minute} {
		clock, calls := time.Now().UTC(), 0
		m := receiptExternalFixture(&clock, &calls, clock.Add(offset))
		s, err := m.Read(context.Background())
		if err != nil || s.LastCheck.Status == "success" || s.LastObservation != nil || s.LastObservationReceivedAt != nil || calls != 1 {
			t.Fatal("source-skew rejection changed or fabricated receipt", s, err)
		}
	}
}

func TestExtensionReceiptExternalRemoveLateResultAndReplacement(t *testing.T) {
	base := time.Now().UTC()
	clock, calls := base, 0
	m := receiptExternalFixture(&clock, &calls, base)
	m.path = filepath.Join(t.TempDir(), "access.dpapi")
	m.Read(context.Background())
	received := *m.Snapshot().LastObservationReceivedAt
	provider := m.call
	entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan ExternalState, 1)
	m.call = func(ctx context.Context, request adapterRequest) (adapterCallResult, error) {
		close(entered)
		<-release
		return provider(ctx, request)
	}
	clock = base.Add(10 * time.Second)
	go func() { s, _ := m.Read(context.Background()); finished <- s }()
	<-entered
	if _, err := m.Read(context.Background()); !errors.Is(err, ErrBusy) {
		t.Fatal("external busy read was not guarded", err)
	}
	removed, err := m.Remove(context.Background())
	if err != nil || !removed.Stale || !removed.LastObservationReceivedAt.Equal(received) {
		t.Fatal("remove refreshed/lost the retained receipt", removed, err)
	}
	clock = base.Add(20 * time.Second)
	close(release)
	s := <-finished
	if s.Enabled || !s.Stale || !s.LastObservationReceivedAt.Equal(received) || calls != 2 {
		t.Fatal("late revoked response refreshed the previous receipt", s, calls)
	}
	newPin := strings.Repeat("b", 64)
	m.call = simulatedVerifiedAdapterTransport(func(context.Context, externalConfig, string, any) (externalReply, error) {
		calls++
		manifest := ExternalManifest()
		return externalReply{Version: 1, InstanceID: instanceID(newPin), OperationID: ExternalTemperatureID, Manifest: &manifest, GrantToken: strings.Repeat("d", 64)}, nil
	})
	paired, err := m.Pair(context.Background(), "127.0.0.1", 43917, newPin, strings.Repeat("c", 64))
	if err != nil || paired.Pairing != "paired" || paired.LastObservation != nil || paired.LastObservationReceivedAt != nil || calls != 3 {
		t.Fatal("replacement pairing retained another resource's reading/receipt", paired, err)
	}
}

func TestExtensionReceiptExternalSavedObservationWithoutReceiptIsStale(t *testing.T) {
	clock, calls := time.Now().UTC(), 0
	m := receiptExternalFixture(&clock, &calls, clock)
	m.Read(context.Background())
	for _, zeroPointer := range []bool{false, true} {
		m.mu.Lock()
		m.state.LastObservationReceivedAt = nil
		if zeroPointer {
			zero := time.Time{}
			m.state.LastObservationReceivedAt = &zero
		}
		m.mu.Unlock()
		if s := m.Snapshot(); !s.Stale || s.Availability != "unknown" || s.LastObservation == nil {
			t.Fatal("missing external receipt fabricated readiness or lost history", s)
		}
	}
	if calls != 1 {
		t.Fatal("external cached lookup queried provider", calls)
	}
}
