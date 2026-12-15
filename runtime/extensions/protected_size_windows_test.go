//go:build windows

package extensions

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/platform/windows/usersecret"
)

// Freeze the reader's existing byte contract independently of the writer. All
// values are generated; no saved user access, identity or private key is read.
const protectedSizeReaderLimit = 64 << 10

func protectedSizeCipherLength(t *testing.T, value any) (int, int) {
	t.Helper()
	plain, err := json.Marshal(value)
	if err != nil {
		t.Fatal("cannot encode generated size fixture")
	}
	defer clear(plain)
	ciphertext, err := usersecret.Protect(plain)
	if err != nil {
		t.Fatal("cannot protect generated size fixture")
	}
	return len(plain), len(ciphertext)
}

func protectedSizeBoundaryValues(t *testing.T) (string, string) {
	t.Helper()
	// Probe a single family of JSON strings. Search is bounded and every final
	// classification is measured; no exact ciphertext length or padding rule
	// is assumed. In particular, the rejected plaintext is below 64 KiB.
	low, high := 0, protectedSizeReaderLimit-3
	_, small := protectedSizeCipherLength(t, "")
	plain, large := protectedSizeCipherLength(t, strings.Repeat("x", high))
	if small > protectedSizeReaderLimit || plain >= protectedSizeReaderLimit || large <= protectedSizeReaderLimit {
		t.Fatal("native DPAPI does not provide the required generated boundary fixtures")
	}
	for high-low > 1 {
		middle := low + (high-low)/2
		_, size := protectedSizeCipherLength(t, strings.Repeat("x", middle))
		if size <= protectedSizeReaderLimit {
			low = middle
		} else {
			high = middle
		}
	}
	readable, oversized := strings.Repeat("x", low), strings.Repeat("x", high)
	smallPlain, smallCipher := protectedSizeCipherLength(t, readable)
	largePlain, largeCipher := protectedSizeCipherLength(t, oversized)
	if smallCipher > protectedSizeReaderLimit || largeCipher <= protectedSizeReaderLimit || largePlain >= protectedSizeReaderLimit {
		t.Fatal("generated native boundary classifications were not stable")
	}
	t.Logf("generated DPAPI boundary: readable plaintext=%d ciphertext=%d; refused plaintext=%d ciphertext=%d; reader limit=%d", smallPlain, smallCipher, largePlain, largeCipher, protectedSizeReaderLimit)
	return readable, oversized
}

func protectedSizeNames(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal("cannot inspect generated size fixture directory")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func TestProtectedSizeRejectsUnreadableCiphertextBeforeParentCreation(t *testing.T) {
	_, oversized := protectedSizeBoundaryValues(t)
	root := t.TempDir()
	path := filepath.Join(root, "must-remain-absent", "fixture.dpapi")
	if err := protectedSave(path, oversized); err == nil {
		t.Error("save accepted ciphertext that the existing reader cannot consume")
	}
	if len(protectedSizeNames(t, root)) != 0 {
		t.Error("oversized rejection created a parent or publication artifact")
	}
}

func TestProtectedSizeFailurePreservesExistingReadableFile(t *testing.T) {
	_, oversized := protectedSizeBoundaryValues(t)
	root := t.TempDir()
	path := filepath.Join(root, "fixture.dpapi")
	prior := map[string]string{"fixture": "generated previous value"}
	if err := protectedSave(path, prior); err != nil {
		t.Fatal("cannot save generated prior fixture")
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot inspect generated prior ciphertext")
	}
	identity, err := os.Stat(path)
	if err != nil {
		t.Fatal("cannot inspect generated prior file identity")
	}
	names := protectedSizeNames(t, root)
	if err := protectedSave(path, oversized); err == nil {
		t.Error("oversized replacement incorrectly reported success")
	}
	after, readErr := os.ReadFile(path)
	afterIdentity, statErr := os.Stat(path)
	if readErr != nil || statErr != nil || !bytes.Equal(after, before) || !os.SameFile(identity, afterIdentity) {
		t.Error("oversized replacement changed the previous readable ciphertext or file identity")
	}
	var loaded map[string]string
	if err := protectedLoad(path, &loaded); err != nil || !reflect.DeepEqual(loaded, prior) {
		t.Error("oversized replacement made the previous saved observation unreadable")
	}
	if !reflect.DeepEqual(protectedSizeNames(t, root), names) {
		t.Error("oversized replacement left a staging or unrelated artifact")
	}
}

func TestProtectedSizeAcceptedBoundaryStillRoundTrips(t *testing.T) {
	readable, _ := protectedSizeBoundaryValues(t)
	path := filepath.Join(t.TempDir(), "ordinary-parent", "fixture.dpapi")
	if err := protectedSave(path, readable); err != nil {
		t.Fatal("save refused a generated ciphertext within the existing read limit")
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 || len(data) > protectedSizeReaderLimit {
		t.Fatal("accepted save produced unreadable ciphertext")
	}
	var loaded string
	if err := protectedLoad(path, &loaded); err != nil || loaded != readable {
		t.Fatal("accepted boundary fixture did not round-trip through the current reader")
	}
	assertNoSecretTemp(t, filepath.Dir(path))
}

func TestProtectedSizeTypedRepositoriesKeepPriorFileOnRefusal(t *testing.T) {
	_, oversized := protectedSizeBoundaryValues(t)
	for _, kind := range []string{"access", "identity"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "generated.dpapi")
			var prior, candidate any
			var save func(any) error
			var load func() (any, error)
			if kind == "access" {
				repository := protectedExternalAccessFile{path: path}
				prior, candidate = externalConfig{Version: 1}, externalConfig{Version: 1, Host: oversized}
				save = func(value any) error { return repository.Save(value.(externalConfig)) }
				load = func() (any, error) { return repository.Load() }
			} else {
				repository := protectedAdapterIdentityFile{path: path}
				// These are storage-only synthetic records, never keys or an
				// adapter constructor. No grant or TLS identity is activated.
				prior, candidate = simulatorIdentity{Version: 1}, simulatorIdentity{Version: 1, GrantOperation: oversized}
				save = func(value any) error { return repository.Save(value.(simulatorIdentity)) }
				load = func() (any, error) { return repository.Load() }
			}
			_, size := protectedSizeCipherLength(t, candidate)
			if size <= protectedSizeReaderLimit {
				t.Fatal("generated typed candidate does not exceed the existing reader limit")
			}
			if err := save(prior); err != nil {
				t.Fatal("cannot save generated typed prior record")
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal("cannot inspect generated typed prior bytes")
			}
			identity, err := os.Stat(path)
			if err != nil {
				t.Fatal("cannot inspect generated typed prior identity")
			}
			if err := save(candidate); err == nil {
				t.Error("typed repository accepted an unreadable protected record")
			}
			after, readErr := os.ReadFile(path)
			afterIdentity, statErr := os.Stat(path)
			if readErr != nil || statErr != nil || !bytes.Equal(after, before) || !os.SameFile(identity, afterIdentity) {
				t.Error("typed repository replaced the previous readable protected record")
			}
			loaded, err := load()
			if err != nil || !reflect.DeepEqual(loaded, prior) {
				t.Error("typed repository no longer returns the previous supported record")
			}
			assertNoSecretTemp(t, root)
		})
	}
}
