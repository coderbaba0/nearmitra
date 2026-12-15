//go:build windows

package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/core/storage/localfile"
)

func localParentNames(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal("cannot inspect generated parent fixture")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func TestPrepareLocalFileParentCreatesOnlyMissingParents(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "new-profile", "NearMitra", "wan_config.json")
	store := NewBoundedLocalFileStore(path, 8<<20)
	if len(localParentNames(t, root)) != 0 {
		t.Fatal("ordinary store factory created a directory")
	}
	if err := PrepareLocalFileParent(path, 0755); err != nil {
		t.Fatal("cannot prepare ordinary generated local parents")
	}
	if info, err := os.Stat(filepath.Dir(path)); err != nil || !info.IsDir() {
		t.Fatal("preparer did not create missing parent directories")
	}
	if len(localParentNames(t, filepath.Dir(path))) != 0 {
		t.Fatal("preparer created a canonical file, lock or recovery artifact")
	}
	read, err := store.Read()
	if err != nil || read.Exists || read.Data != nil {
		t.Fatal("prepared first-use store did not retain absence")
	}
	body := []byte(`{"internet_mode_enabled":false,"discovery_mode":"publicRadar","firebase_rtdb_url":""}`)
	result := store.Write(body)
	if result.Outcome != localfile.Committed || result.Err != nil || result.Warning != nil {
		t.Fatal("ordinary first-use store could not publish after explicit preparation")
	}
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(actual, body) {
		t.Fatal("prepared store changed canonical opaque bytes")
	}
}

func TestPrepareLocalFileParentPreservesExistingEntries(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "wan_config.json")
	body := []byte("generated existing bytes; no normalization requested")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal("cannot prepare generated canonical fixture")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal("cannot inspect generated file")
	}
	names := localParentNames(t, root)
	if err := PrepareLocalFileParent(path, 0755); err != nil {
		t.Fatal("existing ordinary parent refused")
	}
	actual, readErr := os.ReadFile(path)
	after, statErr := os.Stat(path)
	if readErr != nil || statErr != nil || !bytes.Equal(actual, body) || !os.SameFile(info, after) || info.Mode() != after.Mode() || !reflect.DeepEqual(localParentNames(t, root), names) {
		t.Fatal("preparation changed the canonical file, permissions or directory entries")
	}
}

func TestPrepareLocalFileParentRejectsUnsupportedNamesBeforeCreation(t *testing.T) {
	root := t.TempDir()
	for _, scenario := range []struct {
		name string
		path string
		want error
	}{
		{"empty path", "", errConfigStorage},
		{"UNC namespace", `\\nearmitra-generated-invalid\share\private-parent\wan_config.json`, errUnsupportedConfigLocation},
		{"device namespace", `\\?\C:\private-parent\wan_config.json`, errUnsupportedConfigLocation},
		{"alternate stream", filepath.Join(root, "private-parent", "wan_config.json:stream"), errUnsupportedConfigLocation},
		{"ambiguous component", filepath.Join(root, "private-parent.", "wan_config.json"), errUnsupportedConfigLocation},
		{"invalid component", filepath.Join(root, "private\x00parent", "wan_config.json"), errConfigStorage},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			before := localParentNames(t, root)
			err := PrepareLocalFileParent(scenario.path, 0755)
			if err != scenario.want || strings.Contains(err.Error(), "private-parent") || strings.Contains(err.Error(), root) {
				t.Fatal("unsupported preparation returned a raw path/error or wrong classification")
			}
			if !reflect.DeepEqual(localParentNames(t, root), before) {
				t.Fatal("unsupported preparation created a local artifact")
			}
		})
	}
	ancestor := filepath.Join(root, "ordinary-file")
	if err := os.WriteFile(ancestor, []byte("generated file ancestor"), 0600); err != nil {
		t.Fatal("cannot prepare non-directory ancestor")
	}
	if err := PrepareLocalFileParent(filepath.Join(ancestor, "wan_config.json"), 0755); err != errUnsupportedConfigLocation {
		t.Fatal("non-directory ancestor was traversed")
	}
	if body, err := os.ReadFile(ancestor); err != nil || string(body) != "generated file ancestor" {
		t.Fatal("refused ancestor bytes changed")
	}
}

func TestPrepareLocalFileParentRefusesReparseBeforeTraversal(t *testing.T) {
	root := t.TempDir()
	target := t.TempDir()
	link := filepath.Join(root, "linked-parent")
	if err := os.Symlink(target, link); err != nil {
		if errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) {
			t.Skip("native temporary symlink fixture requires unavailable privilege or filesystem support")
		}
		t.Fatal("cannot prepare temporary parent link")
	}
	before, err := os.Lstat(link)
	if err != nil {
		t.Fatal("cannot inspect generated parent link")
	}
	if err := PrepareLocalFileParent(filepath.Join(link, "must-not-create", "wan_config.json"), 0755); err != errUnsupportedConfigLocation {
		t.Fatal("reparse parent was accepted")
	}
	after, err := os.Lstat(link)
	if err != nil || !os.SameFile(before, after) || len(localParentNames(t, target)) != 0 {
		t.Fatal("preparation replaced the link or traversed it to create a directory")
	}
}

func TestPrepareLocalFileParentLeavesOpenedFilePolicyToStore(t *testing.T) {
	for _, kind := range []string{"readonly", "hardlink"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "wan_config.json")
			body := []byte("generated leaf remains unchanged")
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal("cannot prepare generated leaf")
			}
			if kind == "readonly" {
				if err := os.Chmod(path, 0400); err != nil {
					t.Fatal("cannot prepare temporary readonly file")
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			} else if err := os.Link(path, path+".alias"); err != nil {
				t.Fatal("cannot prepare temporary hardlink")
			}
			before := localParentNames(t, root)
			// The preparer checks namespace/parents. The same opened-object
			// inspection that already protects native stores checks this leaf.
			if err := PrepareLocalFileParent(path, 0755); err != nil {
				t.Fatal("parent preparation introduced a new leaf policy")
			}
			store := NewBoundedLocalFileStore(path, 8<<20)
			if read, err := store.Read(); err == nil || read.Exists || read.Data != nil {
				t.Fatal("native store accepted unsupported opened file")
			}
			if result := store.Write([]byte("replacement")); result.Outcome != localfile.NotCommitted || result.Err == nil {
				t.Fatal("native store wrote refused leaf")
			}
			actual, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(actual, body) || !reflect.DeepEqual(localParentNames(t, root), before) {
				t.Fatal("preparation/refusal changed leaf bytes or created artifacts")
			}
		})
	}
}
