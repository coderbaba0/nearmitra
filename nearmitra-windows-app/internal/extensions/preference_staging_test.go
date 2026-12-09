package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func preferenceDirectoryNames(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal("cannot inspect generated preference directory")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func assertPreferenceBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Error("preference operation changed an unrelated generated file")
	}
}

func TestPreferenceStagingPreservesPreexistingFixedTempPaths(t *testing.T) {
	for _, hardlink := range []bool{false, true} {
		t.Run(map[bool]string{false: "ordinary scratch file", true: "hardlinked scratch file"}[hardlink], func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "extensions.json")
			fixedTemp := path + ".tmp"
			alias := filepath.Join(root, "independent.json")
			sentinel := []byte("generated independent bytes; not extension preferences")
			if hardlink {
				if err := os.WriteFile(alias, sentinel, 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Link(alias, fixedTemp); err != nil {
					t.Fatal("cannot prepare temporary hardlink fixture")
				}
			} else if err := os.WriteFile(fixedTemp, sentinel, 0600); err != nil {
				t.Fatal(err)
			}
			beforeInfo, err := os.Stat(fixedTemp)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			provider := providerFunc(func(context.Context, string) (Observation, string, error) {
				calls++
				return sample(), "connected", nil
			})
			manager := newManager(path, provider)
			state, err := manager.SetEnabled(SimulatorID, true)
			if err != nil || !state.Enabled || state.PreferenceError != "" || state.Connected != "unknown" || state.Availability != "unknown" || len(manager.Capabilities()) != 1 {
				t.Fatal("explicit enable lost its existing preference/state contract")
			}
			assertPreferenceBytes(t, fixedTemp, sentinel)
			afterInfo, statErr := os.Stat(fixedTemp)
			if statErr != nil || !os.SameFile(beforeInfo, afterInfo) {
				t.Error("preexisting scratch identity was replaced or removed")
			}
			if hardlink {
				assertPreferenceBytes(t, alias, sentinel)
			}
			wantEntries := 2
			if hardlink {
				wantEntries++
			}
			if got := preferenceDirectoryNames(t, root); len(got) != wantEntries {
				t.Error("successful preference save left an owned stage or removed an unrelated path")
			}
			body, readErr := os.ReadFile(path)
			var saved preferences
			if readErr != nil || json.Unmarshal(body, &saved) != nil || saved.Version != 1 || len(saved.Enabled) != 1 || !saved.Enabled[SimulatorID] {
				t.Fatal("preference schema or enabled value changed")
			}
			restarted := newManager(path, provider)
			if !restarted.Snapshot().Enabled || restarted.Snapshot().LastObservation != nil || restarted.Snapshot().Connected != "unknown" {
				t.Fatal("restart lost preference or invented a connection/reading")
			}
			if disabled, err := restarted.SetEnabled(SimulatorID, false); err != nil || disabled.Enabled || newManager(path, provider).Snapshot().Enabled {
				t.Fatal("disable no longer persists across restart")
			}
			assertPreferenceBytes(t, fixedTemp, sentinel)
			if hardlink {
				assertPreferenceBytes(t, alias, sentinel)
			}
			if len(preferenceDirectoryNames(t, root)) != wantEntries || calls != 0 {
				t.Fatal("preference operations left stages or invoked a provider")
			}
		})
	}
}

func TestPreferenceStagingRenameFailureCleansOnlyOwnedStage(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "extensions.json")
	calls := 0
	provider := providerFunc(func(context.Context, string) (Observation, string, error) {
		calls++
		return sample(), "connected", nil
	})
	manager := newManager(path, provider)
	if _, err := manager.SetEnabled(SimulatorID, true); err != nil {
		t.Fatal("cannot prepare saved enabled preference")
	}
	beforePreference, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(root, "directory-target")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(blocked, "keep.txt")
	markerBytes, scratchBytes := []byte("generated directory marker"), []byte("generated unrelated scratch")
	if err := os.WriteFile(marker, markerBytes, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocked+".tmp", scratchBytes, 0600); err != nil {
		t.Fatal(err)
	}
	beforeNames := preferenceDirectoryNames(t, root)
	manager.path = blocked // Existing rename contract refuses a directory target.
	state, err := manager.SetEnabled(SimulatorID, false)
	if !errors.Is(err, ErrPreference) || state.Enabled || state.PreferenceError == "" || len(manager.Capabilities()) != 0 {
		t.Fatal("failed persistence prevented immediate in-memory disable")
	}
	if _, err := manager.Test(context.Background(), SimulatorID); !errors.Is(err, ErrDisabled) || calls != 0 {
		t.Fatal("failed disable allowed a provider read")
	}
	assertPreferenceBytes(t, path, beforePreference)
	assertPreferenceBytes(t, marker, markerBytes)
	assertPreferenceBytes(t, blocked+".tmp", scratchBytes)
	if got := preferenceDirectoryNames(t, root); !reflect.DeepEqual(got, beforeNames) {
		t.Error("failed rename retained an owned stage or removed an unrelated entry")
	}
	// Runtime revocation survives a failed save; the earlier disk value remains
	// enabled on restart. This narrow staging fix does not promise durability.
	if !newManager(path, provider).Snapshot().Enabled {
		t.Fatal("failed save silently rewrote the earlier persisted preference")
	}
}

func TestPreferenceStagingFailedDisableDiscardsInFlightResult(t *testing.T) {
	root := t.TempDir()
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	manager := newManager(filepath.Join(root, "extensions.json"), providerFunc(func(context.Context, string) (Observation, string, error) {
		close(entered)
		<-release // A late provider result must not restore disabled authority.
		return sample(), "connected", nil
	}))
	if _, err := manager.SetEnabled(SimulatorID, true); err != nil {
		t.Fatal(err)
	}
	done := make(chan State, 1)
	go func() { state, _ := manager.Test(context.Background(), SimulatorID); done <- state }()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("generated provider did not start")
	}
	blocked := filepath.Join(root, "directory-target")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	beforeNames := preferenceDirectoryNames(t, root)
	manager.mu.Lock()
	manager.path = blocked
	manager.mu.Unlock()
	if state, err := manager.SetEnabled(SimulatorID, false); !errors.Is(err, ErrPreference) || state.Enabled {
		t.Fatal("failed save did not revoke the running simulator")
	}
	releaseOnce.Do(func() { close(release) })
	select {
	case state := <-done:
		if state.Enabled || state.Busy || state.LastObservation != nil || state.LastCheck.Status == "success" || len(manager.Capabilities()) != 0 {
			t.Fatal("late result crossed a failed-persistence disable")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("generated in-flight read did not complete")
	}
	if got := preferenceDirectoryNames(t, root); !reflect.DeepEqual(got, beforeNames) {
		t.Fatal("failed disable retained an owned stage")
	}
}
