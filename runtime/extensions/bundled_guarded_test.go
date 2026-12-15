package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
)

type guardedPreferenceFixture struct {
	read    localfile.ReadResult
	readErr error
	result  localfile.WriteResult
	reads   int
	writes  [][]byte
}

func (s *guardedPreferenceFixture) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.read, s.readErr
}
func (s *guardedPreferenceFixture) Write(value []byte) localfile.WriteResult {
	s.writes = append(s.writes, bytes.Clone(value))
	return s.result
}
func guardedPreferenceManager(t *testing.T, store *guardedPreferenceFixture, provider Provider) (*Manager, *int) {
	t.Helper()
	calls := new(int)
	repository := &guardedBundledPreferences{path: "generated-test-preference", factory: func(string) localfile.Store {
		*calls = *calls + 1
		return store
	}}
	return newManagerWithPreferenceStore(repository.path, provider, repository), calls
}
func guardedPreferenceBody(enabled bool) []byte {
	value, _ := json.MarshalIndent(preferences{Version: 1, Enabled: map[string]bool{SimulatorID: enabled}}, "", "  ")
	return value
}

func TestGuardedBundledPreferenceLoadAndExplicitRepair(t *testing.T) {
	for _, scenario := range []string{"absent", "enabled", "invalid JSON", "invalid version", "exact bound", "oversized", "failed partial read", "invalid absent result"} {
		t.Run(scenario, func(t *testing.T) {
			store := &guardedPreferenceFixture{result: localfile.WriteResult{Outcome: localfile.Committed}}
			wantEnabled, wantError, wantBlocked := false, false, false
			switch scenario {
			case "enabled", "exact bound":
				store.read = localfile.ReadResult{Exists: true, Data: guardedPreferenceBody(true)}
				wantEnabled = true
				if scenario == "exact bound" {
					store.read.Data = append(store.read.Data, bytes.Repeat([]byte(" "), 8192-len(store.read.Data))...)
				}
			case "invalid JSON":
				store.read = localfile.ReadResult{Exists: true, Data: []byte("invalid generated v1")}
				wantError = true
			case "invalid version":
				store.read = localfile.ReadResult{Exists: true, Data: []byte(`{"version":2}`)}
				wantError = true
			case "oversized":
				store.read = localfile.ReadResult{Exists: true, Data: bytes.Repeat([]byte(" "), 8193)}
				wantError, wantBlocked = true, true
			case "failed partial read":
				store.read = localfile.ReadResult{Exists: true, Data: guardedPreferenceBody(true)}
				store.readErr = errors.New("private fixture path/body")
				wantError, wantBlocked = true, true
			case "invalid absent result":
				store.read.Data = guardedPreferenceBody(true)
				wantError, wantBlocked = true, true
			}
			provider := providerFunc(func(context.Context, string) (Observation, string, error) {
				t.Error("preference operations invoked provider")
				return sample(), "connected", nil
			})
			manager, factories := guardedPreferenceManager(t, store, provider)
			state := manager.Snapshot()
			if state.Enabled != wantEnabled || (state.PreferenceError != "") != wantError || store.reads != 1 || len(store.writes) != 0 || *factories != 1 {
				t.Fatal("load authority/validation or no-write boundary changed")
			}
			for i := 0; i < 3; i++ {
				manager.Snapshot()
				manager.Capabilities()
			}
			state, err := manager.SetEnabled(SimulatorID, true)
			if wantBlocked {
				if err != ErrPreference || state.Enabled || len(store.writes) != 0 {
					t.Fatal("failed load admitted a save or enabled access")
				}
			} else if err != nil || !state.Enabled || len(store.writes) != 1 || !bytes.Equal(store.writes[0], guardedPreferenceBody(true)) {
				t.Fatal("explicit repair/enable changed canonical v1 or known commit")
			}
			if store.reads != 1 || *factories != 1 || strings.Contains(state.PreferenceError, "private") {
				t.Fatal("save recreated/reloaded storage or leaked a failure")
			}
		})
	}
}

func TestGuardedBundledPreferencePublicationOutcomes(t *testing.T) {
	fault := errors.New("private native fixture details")
	for _, scenario := range []struct {
		name                   string
		result                 localfile.WriteResult
		commit, warning, retry bool
	}{
		{"commit", localfile.WriteResult{Outcome: localfile.Committed}, true, false, true},
		{"commit warning", localfile.WriteResult{Outcome: localfile.Committed, Warning: fault}, true, true, false},
		{"known failure", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: fault}, false, false, true},
		{"unknown", localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: fault}, false, false, false},
		{"commit with error", localfile.WriteResult{Outcome: localfile.Committed, Err: fault}, false, false, false},
		{"noncommit without error", localfile.WriteResult{Outcome: localfile.NotCommitted}, false, false, false},
		{"noncommit warning", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: fault, Warning: fault}, false, false, false},
		{"invalid outcome", localfile.WriteResult{Outcome: localfile.Outcome(255)}, false, false, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			store := &guardedPreferenceFixture{result: scenario.result}
			manager, factories := guardedPreferenceManager(t, store, Simulator{})
			state, err := manager.SetEnabled(SimulatorID, true)
			if (err == nil) != scenario.commit || state.Enabled != scenario.commit || (state.PreferenceError != "") != (!scenario.commit || scenario.warning) || len(store.writes) != 1 {
				t.Fatal("publication result was confused with permission state")
			}
			store.result = localfile.WriteResult{Outcome: localfile.Committed}
			state, err = manager.SetEnabled(SimulatorID, false)
			wantWrites := 1
			if scenario.retry {
				wantWrites++
			}
			if state.Enabled || (err == nil) != scenario.retry || len(store.writes) != wantWrites || store.reads != 1 || *factories != 1 {
				t.Fatal("disable, explicit retry or uncertainty barrier changed")
			}
		})
	}
}

func TestGuardedBundledPreferenceAbsentFactoryNeverFallsBack(t *testing.T) {
	for _, nilFactory := range []bool{true, false} {
		t.Run(map[bool]string{true: "nil factory", false: "nil store"}[nilFactory], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "extensions.json")
			before := guardedPreferenceBody(true)
			if os.WriteFile(path, before, 0600) != nil {
				t.Fatal("cannot prepare generated preference")
			}
			var factory localfile.Factory
			if !nilFactory {
				factory = func(string) localfile.Store { return nil }
			}
			manager := NewWithPreferenceStore(path, factory)
			if manager.Snapshot().Enabled || manager.Snapshot().PreferenceError == "" {
				t.Fatal("missing store fell back to legacy enabled preference")
			}
			if _, err := manager.SetEnabled(SimulatorID, true); err != ErrPreference {
				t.Fatal("nil store admitted a save")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("nil store changed original bytes")
			}
		})
	}
}

func TestGuardedBundledPreferenceUncertainDisableCancelsLateRead(t *testing.T) {
	store := &guardedPreferenceFixture{read: localfile.ReadResult{Exists: true, Data: guardedPreferenceBody(true)}, result: localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: errors.New("generated publication uncertainty")}}
	entered, release := make(chan context.Context, 1), make(chan struct{})
	var releaseOnce sync.Once
	releaseProvider := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseProvider()
	manager, _ := guardedPreferenceManager(t, store, providerFunc(func(ctx context.Context, _ string) (Observation, string, error) {
		entered <- ctx
		<-release
		return sample(), "connected", nil
	}))
	done := make(chan State, 1)
	go func() { state, _ := manager.Test(context.Background(), SimulatorID); done <- state }()
	var readContext context.Context
	select {
	case readContext = <-entered:
	case <-time.After(time.Second):
		t.Fatal("read did not enter provider")
	}
	state, err := manager.SetEnabled(SimulatorID, false)
	if err != ErrPreference || state.Enabled || readContext.Err() == nil || len(manager.Capabilities()) != 0 {
		t.Fatal("uncertain save prevented immediate RAM disable/cancellation")
	}
	// The provider deliberately ignores cancellation. A late result may not publish.
	releaseProvider()
	select {
	case state = <-done:
		if state.LastObservation != nil || state.Enabled || state.Busy {
			t.Fatal("late read resurrected disabled state")
		}
	case <-time.After(time.Second):
		t.Fatal("late provider did not finish")
	}
	if _, err = manager.SetEnabled(SimulatorID, true); err != ErrPreference || len(store.writes) != 1 {
		t.Fatal("uncertain store retried or reenabled")
	}
}
