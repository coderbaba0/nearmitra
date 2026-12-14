//go:build windows

package extensionhost

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nearmitra-windows-app/internal/extensions"
)

func nativeProfile(t *testing.T) string {
	t.Helper()
	profile := t.TempDir()
	t.Setenv("APPDATA", profile)
	return filepath.Join(profile, "NearMitra")
}

func newNativeManager(t *testing.T) *extensions.Manager {
	t.Helper()
	manager, err := New(nil)
	if err != nil || manager == nil || manager.External() == nil {
		t.Fatal("native Core composition did not retain its extension owners", err)
	}
	return manager
}

func TestNativeCompositionPersistsPreferenceWithoutRestoringObservations(t *testing.T) {
	root := nativeProfile(t)
	manager := newNativeManager(t)
	if state := manager.Snapshot(); state.Enabled || state.LastObservation != nil || state.PreferenceError != "" {
		t.Fatal("first-use composition invented an enabled preference, reading or storage fault")
	}
	for _, name := range []string{"extensions.json", "external-extension.dpapi"} {
		if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatal("first-use construction created a canonical preference or grant")
		}
	}
	state, err := manager.SetEnabled(extensions.SimulatorID, true)
	if err != nil || !state.Enabled || state.LastObservation != nil {
		t.Fatal("native preference publication failed or performed an implicit reading", err)
	}
	path := filepath.Join(root, "extensions.json")
	before, err := os.ReadFile(path)
	if err != nil || len(before) == 0 {
		t.Fatal("native preference did not reach the generated profile")
	}
	reloaded := newNativeManager(t)
	external := reloaded.External()
	for i := 0; i < 4; i++ {
		state := reloaded.Snapshot()
		if !state.Enabled || state.Availability != "unknown" || state.LastObservation != nil || state.PreferenceError != "" || reloaded.External() != external {
			t.Fatal("restart/cache access replaced an owner, established readiness or restored an observation")
		}
		reloaded.Capabilities()
		if external.Snapshot().Enabled || external.Snapshot().Pairing != "unpaired" {
			t.Fatal("bundled preference supplied an external access grant")
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("cached composed reads rewrote the native preference")
	}
	if state, err := reloaded.SetEnabled(extensions.SimulatorID, false); err != nil || state.Enabled {
		t.Fatal("native replacement failed to persist the disabled preference", err)
	}
	if state := newNativeManager(t).Snapshot(); state.Enabled || state.LastObservation != nil || state.PreferenceError != "" {
		t.Fatal("new native owner lost the explicit disable or restored a live reading")
	}
}

func TestNativeCompositionRefusesCorruptOversizeAndPendingStores(t *testing.T) {
	for _, tc := range []struct {
		name, target string
		body         []byte
		pending      bool
	}{
		{"corrupt preference", "extensions.json", []byte("PUBLIC invalid preference fixture"), false},
		{"oversize preference", "extensions.json", bytes.Repeat([]byte("p"), int(extensions.BundledPreferenceMaxBytes)+1), false},
		{"pending preference", "extensions.json", []byte("PUBLIC pending preference fixture"), true},
		{"corrupt access", "external-extension.dpapi", []byte("PUBLIC invalid protected access fixture"), false},
		{"oversize access", "external-extension.dpapi", bytes.Repeat([]byte("a"), int(extensions.AccessMaxBytes)+1), false},
		{"pending access", "external-extension.dpapi", []byte("PUBLIC pending access fixture"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := nativeProfile(t)
			if err := os.MkdirAll(root, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, tc.target)
			if tc.pending {
				path += ".pending-v1"
			}
			if err := os.WriteFile(path, tc.body, 0600); err != nil {
				t.Fatal(err)
			}
			manager := newNativeManager(t)
			external := manager.External()
			for i := 0; i < 3; i++ {
				if strings.HasPrefix(tc.target, "extensions") {
					state := manager.Snapshot()
					if state.Enabled || state.LastObservation != nil || state.PreferenceError == "" {
						t.Fatal("unsupported native preference did not fail closed")
					}
					if _, err := manager.Test(context.Background(), extensions.SimulatorID); !errors.Is(err, extensions.ErrDisabled) {
						t.Fatal("disabled native preference admitted a provider operation", err)
					}
				} else {
					state := external.Snapshot()
					if state.Enabled || state.Pairing != "unpaired" || state.LastObservation != nil || state.PreferenceError == "" {
						t.Fatal("unsupported protected store supplied a grant or hid its failure")
					}
					if _, err := external.Read(context.Background()); !errors.Is(err, extensions.ErrDisabled) {
						t.Fatal("unsupported protected store admitted a provider operation", err)
					}
				}
				manager.Capabilities()
			}
			if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, tc.body) {
				t.Fatal("failed composed storage load repaired, deleted or replaced the generated evidence")
			}
		})
	}
}

func TestNativeCompositionFailedEnableKeepsSavedPreferenceAndDeniesRead(t *testing.T) {
	root := nativeProfile(t)
	manager := newNativeManager(t)
	if _, err := manager.SetEnabled(extensions.SimulatorID, false); err != nil {
		t.Fatal("cannot prepare generated disabled preference", err)
	}
	path := filepath.Join(root, "extensions.json")
	before, err := os.ReadFile(path)
	if err != nil || os.Chmod(path, 0400) != nil {
		t.Fatal("cannot prepare generated read-only preference")
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0600) })
	reloaded := newNativeManager(t)
	state, err := reloaded.SetEnabled(extensions.SimulatorID, true)
	if err == nil || state.Enabled || state.PreferenceError == "" || strings.Contains(state.PreferenceError, path) {
		t.Fatal("failed native publication granted access or exposed a path")
	}
	if _, err := reloaded.Test(context.Background(), extensions.SimulatorID); !errors.Is(err, extensions.ErrDisabled) {
		t.Fatal("failed native enable admitted a provider operation", err)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, before) {
		t.Fatal("failed native publication changed the saved preference")
	}
}

func TestNativeCompositionMissingProfileDoesNotFallBackToWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("APPDATA", "")
	manager := newNativeManager(t)
	if state := manager.Snapshot(); state.Enabled || state.LastObservation != nil || state.PreferenceError == "" {
		t.Fatal("missing profile supplied bundled access or hid unavailable storage")
	}
	if state := manager.External().Snapshot(); state.Enabled || state.Pairing != "unpaired" || state.PreferenceError == "" {
		t.Fatal("missing profile supplied external access or hid unavailable storage")
	}
	if _, err := manager.SetEnabled(extensions.SimulatorID, true); err == nil {
		t.Fatal("missing profile accepted a persistent enable")
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal("missing profile created a working-directory fallback", err)
	}
}
