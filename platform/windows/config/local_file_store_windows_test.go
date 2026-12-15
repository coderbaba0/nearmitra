//go:build windows

package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
)

func TestLocalFileStoreFactoryAndReadPreserveOpaqueBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	store := NewLocalFileStore(path)
	if _, err := os.Lstat(path + ".lock-v1"); !os.IsNotExist(err) {
		t.Fatal("factory performed I/O")
	}
	got, err := store.Read()
	if err != nil || got.Exists || got.Data != nil {
		t.Fatal("first-use absence was confused with existing empty bytes")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("first read created a canonical file")
	}
	// The shared writer is a byte boundary, not another JSON schema validator.
	body := []byte("opaque generated fixture bytes")
	result := store.Write(body)
	if result.Outcome != localfile.Committed || result.Err != nil || result.Warning != nil {
		t.Fatal("first opaque publication failed")
	}
	read, err := NewLocalFileStore(path).Read()
	if err != nil || !read.Exists || !bytes.Equal(read.Data, body) {
		t.Fatal("adapter changed opaque bytes or existence")
	}
	read.Data[0] = '!'
	again, err := store.Read()
	if err != nil || !bytes.Equal(again.Data, body) {
		t.Fatal("read bytes aliased the store revision or saved file")
	}
}

func TestLocalFileStoreMapsNativePublicationOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name, fault string
		existing    bool
		outcome     localfile.Outcome
		wantError   bool
		wantWarning bool
	}{
		{"committed", "", true, localfile.Committed, false, false},
		{"known uncommitted", "1175", true, localfile.NotCommitted, true, false},
		{"unknown partial", "1177", true, localfile.RecoveryRequired, true, false},
		{"unknown first publication", "unknown first", false, localfile.RecoveryRequired, true, false},
		{"committed cleanup warning", "marker cleanup", true, localfile.Committed, false, true},
		{"committed verification warning", "postcommit inspect", true, localfile.Committed, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			old, next := []byte("[]"), []byte(`[{"id":"generated-new"}]`)
			if tc.existing {
				if err := os.WriteFile(path, old, 0600); err != nil {
					t.Fatal(err)
				}
			}
			disk := newConfigDiskStore(path)
			store := &localFileStore{disk: disk}
			if _, err := store.Read(); err != nil {
				t.Fatal("cannot establish generated loaded revision")
			}
			ops := &faultDisk{fault: tc.fault}
			disk.ops = ops
			result := store.Write(next)
			if result.Outcome != tc.outcome || (result.Err != nil) != tc.wantError || (result.Warning != nil) != tc.wantWarning || ops.mutations != 1 {
				t.Fatal("adapter changed native publication outcome", result, ops.mutations)
			}
			for _, err := range []error{result.Err, result.Warning} {
				if err != nil && (strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), path) || strings.Contains(err.Error(), "generated-new")) {
					t.Fatal("adapter exposed native fault details or stored payload")
				}
			}
			if tc.outcome == localfile.NotCommitted {
				got, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(got, old) || checkConfigPending(path) != nil {
					t.Fatal("known noncommit changed canonical bytes or retained recovery")
				}
			}
			if tc.outcome == localfile.Committed {
				got, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(got, next) {
					t.Fatal("committed result did not retain published bytes")
				}
			}
			if tc.wantWarning || tc.outcome == localfile.RecoveryRequired {
				before := ops.mutations
				repeated := store.Write(old)
				if repeated.Outcome != localfile.RecoveryRequired || repeated.Err != errConfigRecovery || ops.mutations != before {
					t.Fatal("blocked adapter retried or hid recovery")
				}
				if read, err := NewLocalFileStore(path).Read(); err != errConfigRecovery || read.Exists || read.Data != nil {
					t.Fatal("new owner consumed bytes across the recovery barrier")
				}
			}
		})
	}
}

func TestLocalFileStoreNilAdapterFailsClosed(t *testing.T) {
	for _, store := range []*localFileStore{nil, {}} {
		if read, err := store.Read(); err != errConfigStorage || read.Exists || read.Data != nil {
			t.Fatal("nil adapter returned available data")
		}
		if result := store.Write([]byte("[]")); result.Outcome != localfile.NotCommitted || result.Err != errConfigStorage || result.Warning != nil {
			t.Fatal("nil adapter claimed publication")
		}
	}
}
