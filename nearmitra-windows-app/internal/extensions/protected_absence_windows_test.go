//go:build windows

package extensions

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
)

func protectedAbsenceSymlink(t *testing.T, target, link string) (os.FileInfo, string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) || os.IsPermission(err) {
			t.Skip("native file symlink fixture requires unavailable Windows privilege/developer mode")
		}
		t.Fatal("cannot prepare generated file symlink")
	}
	info, err := os.Lstat(link)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("generated fixture is not a file symlink")
	}
	destination, err := os.Readlink(link)
	if err != nil {
		t.Fatal("cannot inspect generated symlink destination")
	}
	return info, destination
}

func assertProtectedAbsenceSymlink(t *testing.T, path string, before os.FileInfo, destination string) {
	t.Helper()
	after, err := os.Lstat(path)
	if err != nil || after.Mode()&os.ModeSymlink == 0 || !os.SameFile(before, after) {
		t.Error("protected operation replaced or removed an existing canonical symlink")
	}
	afterDestination, err := os.Readlink(path)
	if err != nil || afterDestination != destination {
		t.Error("protected operation changed the canonical symlink destination")
	}
}

func protectedAbsenceNames(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal("cannot inspect generated protected-file directory")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func TestProtectedAbsenceTrueMissingRetainsFirstUse(t *testing.T) {
	for _, parentMissing := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing leaf", true: "missing parent"}[parentMissing], func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "identity.dpapi")
			if parentMissing {
				path = filepath.Join(root, "missing-parent", "identity.dpapi")
			}
			var value simulatorIdentity
			err := protectedLoad(path, &value)
			var openError *os.PathError
			if !errors.Is(err, os.ErrNotExist) || !errors.As(err, &openError) || openError.Op != "open" || openError.Path != path || !reflect.DeepEqual(value, simulatorIdentity{}) {
				t.Fatal("true absence changed the original open error or supplied an identity")
			}
			if len(protectedAbsenceNames(t, root)) != 0 {
				t.Fatal("missing protected load created a file or parent directory")
			}
			provider, err := NewExternalSimulator(path, "online", nil)
			if err != nil || provider == nil {
				t.Fatal("true first use no longer creates a generated identity")
			}
			before, err := os.ReadFile(path)
			if err != nil || len(before) == 0 || protectedLoad(path, &value) != nil || !reflect.DeepEqual(value, provider.identity) {
				t.Fatal("first-use identity is not compatible with current-user protected loading")
			}
			reloaded, err := NewExternalSimulator(path, "online", nil)
			if err != nil || reloaded == nil || reloaded.Fingerprint() != provider.Fingerprint() || reloaded.Identity() != provider.Identity() {
				t.Fatal("existing generated identity changed on constructor reload")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) || !reflect.DeepEqual(protectedAbsenceNames(t, filepath.Dir(path)), []string{"identity.dpapi"}) {
				t.Error("first-use reload rewrote identity bytes or retained a stage")
			}
		})
	}
}

func TestProtectedAbsenceDanglingIdentityCannotRegenerate(t *testing.T) {
	root := t.TempDir()
	target, link := filepath.Join(root, "missing-identity.dpapi"), filepath.Join(root, "identity.dpapi")
	before, destination := protectedAbsenceSymlink(t, target, link)
	var value simulatorIdentity
	err := protectedLoad(link, &value)
	if err == nil || errors.Is(err, os.ErrNotExist) || !reflect.DeepEqual(value, simulatorIdentity{}) {
		t.Error("dangling canonical identity was classified as true first-use absence")
	}
	requests := 0
	provider, err := NewExternalSimulator(link, "online", func(SimulatorCounts) { requests++ })
	if err == nil || provider != nil {
		t.Error("constructor generated an identity over an existing unresolved canonical link")
	}
	if requests != 0 {
		t.Error("identity refusal invoked an adapter request callback")
	}
	assertProtectedAbsenceSymlink(t, link, before, destination)
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Error("identity refusal created or changed the unresolved target")
	}
	if !reflect.DeepEqual(protectedAbsenceNames(t, root), []string{"identity.dpapi"}) {
		t.Error("identity refusal created a target or retained a staging file")
	}
}

func TestProtectedAbsenceValidIdentityFileLinkRemainsCompatible(t *testing.T) {
	root := t.TempDir()
	target, link := filepath.Join(root, "identity.dpapi"), filepath.Join(root, "linked-identity.dpapi")
	provider, err := NewExternalSimulator(target, "online", nil)
	if err != nil {
		t.Fatal("cannot prepare generated protected identity")
	}
	beforeBytes, err := os.ReadFile(target)
	if err != nil {
		t.Fatal("cannot inspect generated protected identity bytes")
	}
	before, destination := protectedAbsenceSymlink(t, target, link)
	var value simulatorIdentity
	if protectedLoad(link, &value) != nil || !reflect.DeepEqual(value, provider.identity) {
		t.Fatal("valid protected file symlink was rejected or changed its identity")
	}
	linkedProvider, err := NewExternalSimulator(link, "online", nil)
	if err != nil || linkedProvider == nil || linkedProvider.Fingerprint() != provider.Fingerprint() || linkedProvider.Identity() != provider.Identity() {
		t.Fatal("valid linked identity did not retain its existing fingerprint and instance")
	}
	assertProtectedAbsenceSymlink(t, link, before, destination)
	afterBytes, err := os.ReadFile(target)
	if err != nil || !bytes.Equal(beforeBytes, afterBytes) || !reflect.DeepEqual(protectedAbsenceNames(t, root), []string{"identity.dpapi", "linked-identity.dpapi"}) {
		t.Error("valid linked reload rewrote protected bytes or retained a stage")
	}
}

func TestProtectedAbsenceDanglingAccessIsVisibleAndCannotRead(t *testing.T) {
	root := t.TempDir()
	target, link := filepath.Join(root, "missing-access.dpapi"), filepath.Join(root, "access.dpapi")
	before, destination := protectedAbsenceSymlink(t, target, link)
	manager := NewExternalManager(link)
	requests := 0
	manager.call = func(context.Context, adapterRequest) (adapterCallResult, error) {
		requests++
		return adapterCallResult{}, errors.New("generated fixture forbids adapter transport")
	}
	for i := 0; i < 3; i++ {
		state := manager.Snapshot()
		if state.Enabled || state.Pairing != "unpaired" || state.PreferenceError == "" || state.LastObservation != nil || len(manager.Capabilities()) != 0 {
			t.Error("unresolved saved access was hidden as ordinary absence or became available")
		}
	}
	if _, err := manager.Read(context.Background()); err != ErrDisabled || requests != 0 {
		t.Error("unresolved saved access admitted a provider read")
	}
	assertProtectedAbsenceSymlink(t, link, before, destination)
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Error("disabled access lookup created the unresolved target")
	}
	if !reflect.DeepEqual(protectedAbsenceNames(t, root), []string{"access.dpapi"}) {
		t.Error("disabled access lookup created a target or retained a stage")
	}
}
