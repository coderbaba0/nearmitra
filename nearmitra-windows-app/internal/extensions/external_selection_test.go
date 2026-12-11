package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

// This fixture never opens a file, socket, provider or protected settings.
type selectionMemoryAccess struct {
	value externalConfig
	loads int
	saved []externalConfig
}

func (r *selectionMemoryAccess) Load() (externalConfig, error) {
	r.loads++
	return r.value, nil
}

func (r *selectionMemoryAccess) Save(value externalConfig) error {
	r.saved = append(r.saved, value)
	r.value = value
	return nil
}

type selectionTransportCounts struct {
	reads, pairs, revokes atomic.Int32
}

func selectionFixture(operation string) (*ExternalManager, *selectionMemoryAccess, *selectionTransportCounts) {
	store := &selectionMemoryAccess{value: externalConfig{Version: 1, Host: "127.0.0.1", Port: 43917,
		Pin: strings.Repeat("a", 64), Token: strings.Repeat("b", 64), OperationID: operation}}
	m := newExternalManagerWithAccessRepository("synthetic-selection-never-opened", store)
	counts := &selectionTransportCounts{}
	m.call = simulatedVerifiedAdapterTransport(func(_ context.Context, config externalConfig, action string, _ any) (externalReply, error) {
		operation := selectedOperation(config)
		manifest, err := adapterManifest(operation)
		if err != nil {
			return externalReply{}, err
		}
		identity := adapterInstanceID(config.Pin, operation)
		reply := externalReply{Version: 1, InstanceID: identity, OperationID: operation}
		switch action {
		case "pair":
			counts.pairs.Add(1)
			reply.Manifest = &manifest
			reply.GrantToken = strings.Repeat("d", 64)
		case "read":
			counts.reads.Add(1)
			capability := manifest.Capabilities[0]
			reply.Observation = &Observation{ExtensionID: manifest.ID, OperationID: operation,
				DeviceID: identity, SourceID: identity + adapterSourceSuffix(operation), ValueType: capability.ValueType,
				Value: 22.5, Unit: capability.Unit, Simulated: capability.Simulated, ObservedAt: time.Now()}
			if operation == LabJobReadID {
				reply.Observation.SourceKind = "operator_status_file"
				reply.Observation.Job = &JobStatus{JobID: "synthetic-job", Status: "running", SourceTimestamp: time.Now()}
			}
		case "revoke":
			counts.revokes.Add(1)
		default:
			return externalReply{}, errors.New("unexpected synthetic action")
		}
		return reply, nil
	})
	return m, store, counts
}

func selectionMustGet(t *testing.T, m *ExternalManager) ExternalSelection {
	t.Helper()
	selection, err := m.Selection()
	if err != nil {
		t.Fatal("cannot select generated current pairing", err)
	}
	return selection
}

func TestExternalSelectionCachedMetadataAndJSON(t *testing.T) {
	m, store, counts := selectionFixture(ExternalTemperatureID)
	before := m.state
	selection := selectionMustGet(t, m)
	want := resource.OperationRef{ExtensionID: ExternalSimulatorID, OperationID: ExternalTemperatureID,
		DeviceID: instanceID(store.value.Pin), SourceID: instanceID(store.value.Pin) + ".temperature"}
	if selection.Operation != want || len(selection.Incarnation) != 64 || selection.PairingGeneration != m.epoch || selectionMustGet(t, m) != selection {
		t.Fatal("selection lost its complete stable reference or owner generation")
	}
	encoded, err := json.Marshal(selection)
	var decoded ExternalSelection
	if err != nil || json.Unmarshal(encoded, &decoded) != nil || decoded != selection ||
		!bytes.Contains(encoded, []byte(`"operation"`)) || !bytes.Contains(encoded, []byte(`"incarnation"`)) ||
		!bytes.Contains(encoded, []byte(`"pairing_generation"`)) || bytes.Contains(encoded, []byte(store.value.Token)) ||
		bytes.Contains(encoded, []byte(store.value.Host)) || bytes.Contains(encoded, []byte("43917")) {
		t.Fatal("selection JSON lost its tuple or exposed an endpoint/grant")
	}
	if !reflect.DeepEqual(before, m.state) || store.loads != 1 || len(store.saved) != 0 || counts.reads.Load()+counts.pairs.Load()+counts.revokes.Load() != 0 {
		t.Fatal("cached selection changed state or contacted storage/transport")
	}
	if _, err := m.RemoveSelected(context.Background(), selection); err != nil {
		t.Fatal(err)
	}
	if got, err := m.Selection(); err != ErrSelectionChanged || got != (ExternalSelection{}) {
		t.Fatal("unpaired owner issued a selection", err)
	}
}

func TestExternalSelectionRejectsEveryChangedFieldBeforeEffects(t *testing.T) {
	changes := []struct {
		name string
		edit func(*ExternalSelection)
	}{
		{"zero", func(s *ExternalSelection) { *s = ExternalSelection{} }},
		{"extension", func(s *ExternalSelection) { s.Operation.ExtensionID += ".other" }},
		{"operation", func(s *ExternalSelection) { s.Operation.OperationID += ".other" }},
		{"device", func(s *ExternalSelection) { s.Operation.DeviceID += ".other" }},
		{"source", func(s *ExternalSelection) { s.Operation.SourceID += ".other" }},
		{"missing-source", func(s *ExternalSelection) { s.Operation.SourceID = "" }},
		{"incarnation", func(s *ExternalSelection) { s.Incarnation += "0" }},
		{"generation", func(s *ExternalSelection) { s.PairingGeneration++ }},
	}
	for _, change := range changes {
		t.Run(change.name, func(t *testing.T) {
			m, store, counts := selectionFixture(ExternalTemperatureID)
			selection := selectionMustGet(t, m)
			change.edit(&selection)
			m.state.Busy = true // Stale selection must win even over admission checks.
			approval := &JobReadApproval{ID: "retained-synthetic-approval"}
			m.approval = approval
			cancelled := 0
			m.cancel = func() { cancelled++ }
			before, config, epoch := m.state, m.config, m.epoch
			for _, action := range []func(context.Context, ExternalSelection) (ExternalState, error){m.ReadSelected, m.RemoveSelected} {
				if _, err := action(context.Background(), selection); err != ErrSelectionChanged {
					t.Fatal("changed selection reached an action/admission check", err)
				}
			}
			if !reflect.DeepEqual(before, m.state) || config != m.config || epoch != m.epoch || m.approval != approval || cancelled != 0 ||
				len(store.saved) != 0 || counts.reads.Load()+counts.pairs.Load()+counts.revokes.Load() != 0 {
				t.Fatal("rejected selection cancelled, admitted, saved, contacted or changed the current owner")
			}
		})
	}
}

func TestExternalSelectionCancelledActionsHaveNoEffects(t *testing.T) {
	m, store, counts := selectionFixture(ExternalTemperatureID)
	selection := selectionMustGet(t, m)
	before := m.state
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, action := range []func(context.Context, ExternalSelection) (ExternalState, error){m.ReadSelected, m.RemoveSelected} {
		if _, err := action(ctx, selection); err != context.Canceled {
			t.Fatal("cancelled selected action was admitted", err)
		}
	}
	if !reflect.DeepEqual(before, m.state) || len(store.saved) != 0 || counts.reads.Load()+counts.revokes.Load() != 0 || selectionMustGet(t, m) != selection {
		t.Fatal("cancelled action changed the current pairing")
	}
}

func TestExternalSelectionReplacementAndSameKeyABA(t *testing.T) {
	for _, sameKey := range []bool{false, true} {
		name := "different-identity"
		if sameKey {
			name = "same-key-ABA"
		}
		t.Run(name, func(t *testing.T) {
			m, store, counts := selectionFixture(ExternalTemperatureID)
			old := selectionMustGet(t, m)
			config := m.config
			if _, err := m.RemoveSelected(context.Background(), old); err != nil {
				t.Fatal(err)
			}
			if !sameKey {
				config.Pin = strings.Repeat("c", 64)
			}
			state, err := m.PairForOperation(context.Background(), config.Host, config.Port, config.Pin, strings.Repeat("e", 64), config.OperationID)
			if err != nil || !state.Enabled || state.Pairing != "paired" {
				t.Fatal("cannot pair synthetic replacement", err)
			}
			current := selectionMustGet(t, m)
			if old.Incarnation != current.Incarnation || old.PairingGeneration >= current.PairingGeneration || (old.Operation == current.Operation) != sameKey {
				t.Fatal("replacement did not produce the expected tuple/generation")
			}
			before, saved := m.config, len(store.saved)
			for _, action := range []func(context.Context, ExternalSelection) (ExternalState, error){m.ReadSelected, m.RemoveSelected} {
				if _, err := action(context.Background(), old); err != ErrSelectionChanged {
					t.Fatal("old selection reached the replacement", err)
				}
			}
			if m.config != before || len(store.saved) != saved || counts.reads.Load() != 0 || counts.revokes.Load() != 1 || counts.pairs.Load() != 1 {
				t.Fatal("old selection affected the replacement pairing")
			}
			if state, err := m.ReadSelected(context.Background(), current); err != nil || state.LastObservation == nil || state.LastObservation.DeviceID != current.Operation.DeviceID {
				t.Fatal("current replacement selection could not read", err)
			}
		})
	}
}

func TestExternalSelectionRejectsReconstructedOwner(t *testing.T) {
	m, store, counts := selectionFixture(ExternalTemperatureID)
	old := selectionMustGet(t, m)
	restarted := newExternalManagerWithAccessRepository("synthetic-selection-never-opened", store)
	restarted.call = m.call
	for _, issueCurrent := range []bool{false, true} {
		if issueCurrent {
			current := selectionMustGet(t, restarted)
			if current.Incarnation == old.Incarnation || current.Operation != old.Operation || current.PairingGeneration != old.PairingGeneration {
				t.Fatal("reconstructed owner did not retain scope and replace its incarnation")
			}
		}
		for _, action := range []func(context.Context, ExternalSelection) (ExternalState, error){restarted.ReadSelected, restarted.RemoveSelected} {
			if _, err := action(context.Background(), old); err != ErrSelectionChanged {
				t.Fatal("prior owner selection survived reconstruction", err)
			}
		}
	}
	if !restarted.state.Enabled || len(store.saved) != 0 || counts.reads.Load()+counts.revokes.Load() != 0 {
		t.Fatal("prior incarnation affected the reconstructed owner's grant")
	}
}

func TestExternalSelectionValidReadAndRemoval(t *testing.T) {
	m, store, counts := selectionFixture(ExternalTemperatureID)
	selection := selectionMustGet(t, m)
	state, err := m.ReadSelected(context.Background(), selection)
	if err != nil || state.LastObservation == nil || state.LastObservation.Value != 22.5 || state.Stale || state.LastCheck.Status != "success" || counts.reads.Load() != 1 {
		t.Fatal("selected numeric read failed", err)
	}
	if selectionMustGet(t, m) != selection {
		t.Fatal("read revision invalidated pairing selection")
	}
	m.approval = &JobReadApproval{ID: "retire-on-valid-removal"}
	state, err = m.RemoveSelected(context.Background(), selection)
	if err != nil || state.Enabled || state.Pairing != "unpaired" || !state.Stale || state.LastObservation == nil ||
		m.approval != nil || counts.revokes.Load() != 1 || len(store.saved) != 1 || store.saved[0] != (externalConfig{Version: 1}) || m.config != (externalConfig{}) {
		t.Fatal("selected removal did not use existing local/remote revocation", err)
	}
	if _, err := m.RemoveSelected(context.Background(), selection); err != ErrSelectionChanged || len(store.saved) != 1 || counts.revokes.Load() != 1 {
		t.Fatal("removed selection was accepted again", err)
	}
}

func TestExternalSelectionLabJobRequiresExistingApproval(t *testing.T) {
	m, store, counts := selectionFixture(LabJobReadID)
	selection := selectionMustGet(t, m)
	approval, err := m.PrepareJobRead(selection.Operation.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	retained, before := m.approval, m.state
	if _, err := m.ReadSelected(context.Background(), selection); err != ErrReadApprovalRequired {
		t.Fatal("selected read bypassed Lab Job review", err)
	}
	if m.approval != retained || !reflect.DeepEqual(before, m.state) || len(store.saved) != 0 || counts.reads.Load() != 0 {
		t.Fatal("denied selected read consumed approval or changed state")
	}
	if state, err := m.ReadApprovedJob(context.Background(), approval.ID); err != nil || state.LastObservation == nil || state.LastObservation.Job == nil || counts.reads.Load() != 1 || m.approval != nil {
		t.Fatal("selected-read denial broke legacy approved job behavior", err)
	}
}

func TestExternalSelectionRemovalRetiresAdmittedLateRead(t *testing.T) {
	m, store, counts := selectionFixture(ExternalTemperatureID)
	selection := selectionMustGet(t, m)
	entered, release := make(chan context.Context, 1), make(chan struct{})
	original := m.call
	m.call = func(ctx context.Context, request adapterRequest) (adapterCallResult, error) {
		if request.action == "read" {
			entered <- ctx
			<-release // Deliberately ignore cancellation and return a late value.
		}
		return original(ctx, request)
	}
	done := make(chan error, 1)
	go func() { _, err := m.ReadSelected(context.Background(), selection); done <- err }()
	var readContext context.Context
	select {
	case readContext = <-entered:
	case <-time.After(time.Second):
		t.Fatal("selected read never entered synthetic transport")
	}
	bad := selection
	bad.PairingGeneration++
	if _, err := m.RemoveSelected(context.Background(), bad); err != ErrSelectionChanged || readContext.Err() != nil || len(store.saved) != 0 {
		close(release)
		t.Fatal("wrong selection cancelled an admitted read", err)
	}
	if state, err := m.RemoveSelected(context.Background(), selection); err != nil || state.Enabled || readContext.Err() != context.Canceled || len(store.saved) != 1 {
		close(release)
		t.Fatal("valid selection did not retire the admitted read", err)
	}
	close(release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal("legacy late-result outcome changed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("late synthetic transport did not complete")
	}
	state := m.Snapshot()
	if state.Enabled || state.Pairing != "unpaired" || state.LastObservation != nil || state.Busy || counts.reads.Load() != 1 || counts.revokes.Load() != 1 {
		t.Fatal("late selected read restored access or published its observation")
	}
}
