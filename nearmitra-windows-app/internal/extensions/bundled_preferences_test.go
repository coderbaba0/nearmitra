package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type bundledPreferenceStub struct {
	enabled          bool
	loadErr, saveErr error
	loads            int
	saves            []bool
}

func (s *bundledPreferenceStub) Load() (bool, error) {
	s.loads++
	return s.enabled, s.loadErr
}

func (s *bundledPreferenceStub) Save(enabled bool) error {
	s.saves = append(s.saves, enabled)
	if s.saveErr != nil {
		return s.saveErr
	}
	s.enabled = enabled
	return nil
}

func TestBundledPreferencesInjectedLoadKeepsManagerAuthority(t *testing.T) {
	for _, scenario := range []struct {
		name    string
		enabled bool
		err     error
	}{
		{"disabled", false, nil},
		{"enabled", true, nil},
		{"unavailable", true, errors.New("private-preference-provider-error")},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			store := &bundledPreferenceStub{enabled: scenario.enabled, loadErr: scenario.err}
			var calls atomic.Int32
			provider := providerFunc(func(context.Context, string) (Observation, string, error) {
				calls.Add(1)
				return sample(), "connected", nil
			})
			// The injected port must be used without opening this nonexistent path.
			path := filepath.Join(t.TempDir(), "no-file-created", "extensions.json")
			manager := newManagerWithPreferenceStore(path, provider, store)
			wantEnabled := scenario.enabled && scenario.err == nil
			for i := 0; i < 3; i++ {
				state := manager.Snapshot()
				capabilities := manager.Capabilities()
				if state.Enabled != wantEnabled || !state.Installed || state.Connected != "unknown" || (state.PreferenceError != "") != (scenario.err != nil) || len(capabilities) != map[bool]int{false: 0, true: 1}[wantEnabled] {
					t.Fatal("preference loading changed lifecycle or discoverability")
				}
				body, _ := json.Marshal(state)
				if bytes.Contains(body, []byte("private-preference-provider-error")) || state.LastObservation != nil {
					t.Fatal("preference failure leaked its provider detail or invented a reading")
				}
				if wantEnabled && (state.Availability != "unknown" || !capabilities[0].Simulated) {
					t.Fatal("loaded enabled preference established readiness or lost provenance")
				}
			}
			store.enabled = !wantEnabled
			if manager.Snapshot().Enabled != wantEnabled || store.loads != 1 || len(store.saves) != 0 || calls.Load() != 0 {
				t.Fatal("repository became a second runtime owner or polling performed I/O")
			}
			if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
				t.Fatal("injected construction created local storage")
			}
			if !wantEnabled {
				if _, err := manager.Test(context.Background(), SimulatorID); !errors.Is(err, ErrDisabled) || calls.Load() != 0 {
					t.Fatal("disabled preference allowed a provider read")
				}
			}
		})
	}
}

func TestBundledPreferencesFailedEnableRemainsDisabled(t *testing.T) {
	store := &bundledPreferenceStub{saveErr: errors.New("private-save-error")}
	calls := 0
	manager := newManagerWithPreferenceStore("", providerFunc(func(context.Context, string) (Observation, string, error) {
		calls++
		return sample(), "connected", nil
	}), store)
	state, err := manager.SetEnabled(SimulatorID, true)
	if err != ErrPreference || state.Enabled || state.PreferenceError == "" || !reflect.DeepEqual(store.saves, []bool{true}) || len(manager.Capabilities()) != 0 {
		t.Fatal("failed preference save enabled the simulator or lost its static error")
	}
	if _, err := manager.Test(context.Background(), SimulatorID); err != ErrDisabled || calls != 0 {
		t.Fatal("failed enable admitted a read")
	}
}

func TestBundledPreferencesFailedDisableCancelsAndDiscardsLateRead(t *testing.T) {
	store := &bundledPreferenceStub{enabled: true}
	entered, release := make(chan struct{}), make(chan struct{})
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	var calls atomic.Int32
	var readContext context.Context
	manager := newManagerWithPreferenceStore("", providerFunc(func(ctx context.Context, _ string) (Observation, string, error) {
		if calls.Add(1) == 1 {
			return sample(), "connected", nil
		}
		readContext = ctx
		close(entered)
		<-release // Deliberately return late even after cancellation.
		value := sample()
		value.Value = 99
		return value, "connected", nil
	}), store)
	first, err := manager.Test(context.Background(), SimulatorID)
	if err != nil || first.LastObservation == nil || first.LastObservation.Value != 22.5 {
		t.Fatal("initial saved simulated reading failed")
	}
	done := make(chan State, 1)
	go func() { state, _ := manager.Test(context.Background(), SimulatorID); done <- state }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("second read did not start")
	}
	store.saveErr = errors.New("private-disable-storage-error")
	disabled, err := manager.SetEnabled(SimulatorID, false)
	if err != ErrPreference || disabled.Enabled || disabled.PreferenceError == "" || !disabled.Stale || readContext.Err() == nil || len(manager.Capabilities()) != 0 {
		t.Fatal("failed persistent disable did not revoke and cancel in RAM")
	}
	if _, err := manager.Test(context.Background(), SimulatorID); err != ErrDisabled || calls.Load() != 2 {
		t.Fatal("disabled manager admitted another provider read")
	}
	store.saveErr = nil
	if _, err := manager.SetEnabled(SimulatorID, true); err != nil {
		t.Fatal("explicit reenable failed")
	}
	if _, err := manager.Test(context.Background(), SimulatorID); err != ErrBusy {
		t.Fatal("still-running old provider lost its busy slot")
	}
	close(release)
	released = true
	select {
	case state := <-done:
		if state.Busy || state.LastObservation == nil || state.LastObservation.Value != 22.5 || !state.Stale || state.LastCheck.Status == "success" || state.Availability != "unknown" {
			t.Fatal("late old result replaced the saved value after reenable")
		}
	case <-time.After(time.Second):
		t.Fatal("late provider did not complete")
	}
	if !reflect.DeepEqual(store.saves, []bool{false, true}) || store.loads != 1 {
		t.Fatal("lifecycle checks repeated preference I/O")
	}
}

func TestBundledPreferencesV1ReadParity(t *testing.T) {
	enabled := `{"version":1,"enabled":{"` + SimulatorID + `":true}}`
	for _, scenario := range []struct {
		name, body string
		absent     bool
		enabled    bool
		failed     bool
	}{
		{name: "missing", absent: true},
		{name: "enabled", body: enabled, enabled: true},
		{name: "disabled", body: `{"version":1,"enabled":{"` + SimulatorID + `":false}}`},
		{name: "missing map", body: `{"version":1}`},
		{name: "null map", body: `{"version":1,"enabled":null}`},
		{name: "null enabled value", body: `{"version":1,"enabled":{"` + SimulatorID + `":null}}`},
		{name: "unknown fields retained as compatible", body: `{"version":1,"future":true,"enabled":{"other":true}}`},
		{name: "legacy duplicate field", body: `{"version":99,"version":1}`},
		{name: "exact existing byte ceiling", body: enabled + strings.Repeat(" ", 8192-len(enabled)), enabled: true},
		{name: "over existing byte ceiling", body: enabled + strings.Repeat(" ", 8193-len(enabled)), failed: true},
		{name: "unsupported version", body: `{"version":2}`, failed: true},
		{name: "root null", body: `null`, failed: true},
		{name: "invalid map value", body: `{"version":1,"enabled":{"other":"yes"}}`, failed: true},
		{name: "malformed", body: `{"version":1`, failed: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "extensions.json")
			if !scenario.absent {
				if err := os.WriteFile(path, []byte(scenario.body), 0600); err != nil {
					t.Fatal("cannot prepare generated preferences")
				}
			}
			got, err := (bundledPreferencesFile{path: path}).Load()
			if got != scenario.enabled || (err != nil) != scenario.failed {
				t.Fatal("v1 codec, byte ceiling or missing behavior changed")
			}
			manager := newManager(path, providerFunc(func(context.Context, string) (Observation, string, error) {
				t.Error("construction started the provider")
				return Observation{}, "unknown", nil
			}))
			state := manager.Snapshot()
			if state.Enabled != scenario.enabled || (state.PreferenceError != "") != scenario.failed {
				t.Fatal("production manager did not consume the file repository result")
			}
			if scenario.absent {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("missing preference was automatically written")
				}
			} else if original, err := os.ReadFile(path); err != nil || string(original) != scenario.body {
				t.Fatal("loading preferences rewrote the original bytes")
			}
		})
	}
}

func TestBundledPreferencesFileSaveAndMutablePathParity(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first", "extensions.json")
	if err := os.MkdirAll(filepath.Dir(first), 0700); err != nil {
		t.Fatal("cannot prepare synthetic directory")
	}
	sentinel := first + ".tmp"
	if err := os.WriteFile(sentinel, []byte("unrelated predictable-stage sentinel"), 0600); err != nil {
		t.Fatal("cannot prepare stage sentinel")
	}
	manager := newManager(first, providerFunc(func(context.Context, string) (Observation, string, error) { return sample(), "connected", nil }))
	if _, err := manager.SetEnabled(SimulatorID, true); err != nil {
		t.Fatal("explicit save failed")
	}
	want, _ := json.MarshalIndent(preferences{Version: 1, Enabled: map[string]bool{SimulatorID: true}}, "", "  ")
	if data, err := os.ReadFile(first); err != nil || !bytes.Equal(data, want) {
		t.Fatal("saved v1 preference bytes changed")
	}
	if !newManager(first, Simulator{}).Snapshot().Enabled {
		t.Fatal("restart did not read the saved enabled preference")
	}
	second := filepath.Join(root, "second", "extensions.json")
	manager.path = second // Existing internal compatibility/fault seam.
	if _, err := manager.SetEnabled(SimulatorID, false); err != nil {
		t.Fatal("changed-path explicit save failed")
	}
	if enabled, err := (bundledPreferencesFile{path: second}).Load(); err != nil || enabled {
		t.Fatal("default adapter did not follow the current manager path")
	}
	if data, _ := os.ReadFile(first); !bytes.Equal(data, want) {
		t.Fatal("changed-path save replaced the prior file")
	}
	manager.path = filepath.Join(root, "blocked-directory")
	if os.Mkdir(manager.path, 0700) != nil {
		t.Fatal("cannot prepare rename refusal")
	}
	if _, err := manager.SetEnabled(SimulatorID, true); err != ErrPreference {
		t.Fatal("rename failure did not preserve its existing static error")
	}
	if stages, err := filepath.Glob(filepath.Join(root, ".extension-preference-*")); err != nil || len(stages) != 0 {
		t.Fatal("failed save retained its exclusively created stage")
	}
	if data, _ := os.ReadFile(sentinel); string(data) != "unrelated predictable-stage sentinel" {
		t.Fatal("save modified an unrelated predictable stage")
	}
}

func TestBundledPreferencesEmptyAndDirectoryPathsRemainCompatible(t *testing.T) {
	for _, path := range []string{"", t.TempDir()} {
		manager := newManager(path, Simulator{})
		state := manager.Snapshot()
		if state.Enabled || (state.PreferenceError != "") != (path != "") {
			t.Fatal("empty/directory load behavior changed")
		}
		if _, err := manager.SetEnabled(SimulatorID, true); err != ErrPreference {
			t.Fatal("empty/directory target unexpectedly became writable")
		}
	}
}
