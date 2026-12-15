//go:build windows

package config

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
)

const bundledStoreFixtureLimit int64 = 8192

func boundedStoreDirectory(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal("cannot inspect generated store directory")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func TestBoundedLocalFileStoreFactoryRejectsInvalidBoundsWithoutIO(t *testing.T) {
	for _, limit := range []int64{-1, 0, math.MaxInt64} {
		t.Run(strconv.FormatInt(limit, 10), func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "absent-parent", "extensions.json")
			store := NewBoundedLocalFileStore(path, limit)
			if store == nil {
				t.Fatal("invalid factory bound must provide a fail-closed store")
			}
			if read, err := store.Read(); err == nil || read.Exists || read.Data != nil {
				t.Fatal("invalid bound supplied readable state")
			}
			if result := store.Write([]byte("generated")); result.Outcome != localfile.NotCommitted || result.Err == nil || result.Warning != nil {
				t.Fatal("invalid bound claimed publication")
			}
			if len(boundedStoreDirectory(t, root)) != 0 {
				t.Fatal("invalid bound performed filesystem I/O")
			}
		})
	}
	root := t.TempDir()
	store := NewBoundedLocalFileStore(filepath.Join(root, "absent-parent", "extensions.json"), bundledStoreFixtureLimit)
	if store == nil || len(boundedStoreDirectory(t, root)) != 0 {
		t.Fatal("valid factory constructed files before a read or write")
	}
}

func TestBoundedLocalFileStoreReadsExactLimitAndRefusesOversize(t *testing.T) {
	for _, size := range []int{0, 8191, 8192, 8193} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "extensions.json")
			body := bytes.Repeat([]byte("x"), size)
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal("cannot prepare opaque generated payload")
			}
			store := NewBoundedLocalFileStore(path, bundledStoreFixtureLimit)
			read, err := store.Read()
			if size <= int(bundledStoreFixtureLimit) {
				if err != nil || !read.Exists || !bytes.Equal(read.Data, body) {
					t.Fatal("bounded reader changed valid opaque bytes or exact-limit behavior")
				}
			} else {
				if !errors.Is(err, localfile.ErrSizeLimit) || read.Exists || read.Data != nil {
					t.Fatal("oversized saved file supplied a partial successful read")
				}
				if _, err := os.Lstat(path + ".lock-v1"); !os.IsNotExist(err) {
					t.Fatal("known oversized metadata reached the lock/publication path")
				}
			}
			actual, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(actual, body) {
				t.Fatal("bounded read changed saved fixture bytes")
			}
		})
	}
}

func TestBoundedLocalFileStoreWritesExactLimitAndRejectsBeforeIO(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "extensions.json")
	store := NewBoundedLocalFileStore(path, bundledStoreFixtureLimit)
	body := bytes.Repeat([]byte("b"), int(bundledStoreFixtureLimit))
	result := store.Write(body)
	if result.Outcome != localfile.Committed || result.Err != nil || result.Warning != nil {
		t.Fatal("exact-limit native publication failed")
	}
	before := boundedStoreDirectory(t, root)
	result = store.Write(append(bytes.Clone(body), '!'))
	if result.Outcome != localfile.NotCommitted || !errors.Is(result.Err, localfile.ErrSizeLimit) || result.Warning != nil {
		t.Fatal("oversized candidate was not a known refusal")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, body) || !reflect.DeepEqual(before, boundedStoreDirectory(t, root)) {
		t.Fatal("oversized candidate touched saved bytes or publication artifacts")
	}
	// A size refusal must precede even parent inspection/lock creation.
	missingRoot := t.TempDir()
	missing := NewBoundedLocalFileStore(filepath.Join(missingRoot, "not-created", "extensions.json"), bundledStoreFixtureLimit)
	result = missing.Write(bytes.Repeat([]byte("o"), 8193))
	if result.Outcome != localfile.NotCommitted || !errors.Is(result.Err, localfile.ErrSizeLimit) || len(boundedStoreDirectory(t, missingRoot)) != 0 {
		t.Fatal("oversized first save performed I/O or lost the size reason")
	}
	if read, err := NewBoundedLocalFileStore(path, bundledStoreFixtureLimit).Read(); err != nil || !bytes.Equal(read.Data, body) {
		t.Fatal("refused write prevented an unchanged file from being read by a fresh owner")
	}
}

func TestBoundedLocalFileStoreRetainsNativePublicationOutcomes(t *testing.T) {
	for _, scenario := range []struct {
		name, fault string
		existing    bool
		outcome     localfile.Outcome
		warning     bool
	}{
		{"committed", "", true, localfile.Committed, false},
		{"known-uncommitted", "1175", true, localfile.NotCommitted, false},
		{"uncertain-replace", "1177", true, localfile.RecoveryRequired, false},
		{"uncertain-first-publication", "unknown first", false, localfile.RecoveryRequired, false},
		{"committed-cleanup-warning", "marker cleanup", true, localfile.Committed, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "extensions.json")
			old, next := []byte("generated old opaque data"), []byte("generated new opaque data")
			if scenario.existing {
				if err := os.WriteFile(path, old, 0600); err != nil {
					t.Fatal("cannot prepare generated canonical file")
				}
			}
			store := NewBoundedLocalFileStore(path, bundledStoreFixtureLimit)
			if _, err := store.Read(); err != nil {
				t.Fatal("cannot establish native revision")
			}
			native, ok := store.(*localFileStore)
			if !ok || native.disk == nil || native.disk.maxBytes != bundledStoreFixtureLimit {
				t.Fatal("factory did not select its supplied role-specific bound")
			}
			ops := &faultDisk{fault: scenario.fault}
			native.disk.ops = ops
			result := store.Write(next)
			if result.Outcome != scenario.outcome || (result.Warning != nil) != scenario.warning || (result.Err != nil) != (scenario.outcome != localfile.Committed) || ops.mutations != 1 {
				t.Fatal("bounded facade changed native publication truth")
			}
			for _, err := range []error{result.Err, result.Warning} {
				if err != nil && (strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), path) || strings.Contains(err.Error(), "generated")) {
					t.Fatal("bounded facade exposed native fault details or saved data")
				}
			}
			if scenario.outcome == localfile.NotCommitted {
				actual, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(actual, old) || checkConfigPending(path) != nil {
					t.Fatal("known refusal changed canonical bytes or retained a pending marker")
				}
			}
			if scenario.outcome == localfile.Committed {
				actual, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(actual, next) {
					t.Fatal("known commit lost published bytes")
				}
			}
			if scenario.warning || scenario.outcome == localfile.RecoveryRequired {
				mutations := ops.mutations
				retry := store.Write(old)
				if retry.Outcome != localfile.RecoveryRequired || retry.Err != errConfigRecovery || ops.mutations != mutations {
					t.Fatal("blocked owner automatically retried or hid recovery")
				}
				if read, err := NewBoundedLocalFileStore(path, bundledStoreFixtureLimit).Read(); err != errConfigRecovery || read.Exists || read.Data != nil {
					t.Fatal("fresh bounded owner crossed retained recovery evidence")
				}
			}
		})
	}
}

func TestBoundedLocalFileStoreDoesNotChangeHistoryDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	body := bytes.Repeat([]byte("h"), 8193)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal("cannot prepare generated larger history payload")
	}
	if _, err := NewBoundedLocalFileStore(path, bundledStoreFixtureLimit).Read(); !errors.Is(err, localfile.ErrSizeLimit) {
		t.Fatal("bundled role accepted a larger history payload")
	}
	read, err := NewLocalFileStore(path).Read()
	if err != nil || !read.Exists || !bytes.Equal(read.Data, body) {
		t.Fatal("bundled bound leaked into the existing history factory")
	}
}
