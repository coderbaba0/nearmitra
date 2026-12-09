package extensions

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Frozen native calls provide interoperability evidence for the pre-M22l
// credential bytes. They operate on synthetic temporary files only and never
// read a user's saved extension identity or access grant.
func legacyProtectedBytes(t *testing.T, plain []byte) []byte {
	t.Helper()
	input := windows.DataBlob{Size: uint32(len(plain)), Data: &plain[0]}
	var output windows.DataBlob
	if err := windows.CryptProtectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output); err != nil {
		t.Fatal(err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	return append([]byte(nil), unsafe.Slice(output.Data, int(output.Size))...)
}

func legacyUnprotectedBytes(t *testing.T, ciphertext []byte) []byte {
	t.Helper()
	input := windows.DataBlob{Size: uint32(len(ciphertext)), Data: &ciphertext[0]}
	var output windows.DataBlob
	if err := windows.CryptUnprotectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output); err != nil {
		t.Fatal(err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	return append([]byte(nil), unsafe.Slice(output.Data, int(output.Size))...)
}

func TestProtectedSecretLegacyJSONInteroperability(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"object and zero", map[string]any{"version": 1, "value": 0, "label": "fixture <&> हिन्दी", "bytes": []byte{0, 1, 255}}},
		{"array", []any{false, 0, "fixture", nil}},
		{"null", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "nested", "fixture.dpapi")
			if err := protectedSave(path, tc.value); err != nil {
				t.Fatal(err)
			}
			ciphertext, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want, err := json.Marshal(tc.value)
			if err != nil {
				t.Fatal(err)
			}
			if got := legacyUnprotectedBytes(t, ciphertext); !bytes.Equal(got, want) {
				t.Fatal("saved credential bytes no longer decode through the legacy native API/JSON contract")
			}
			if err := os.WriteFile(path, legacyProtectedBytes(t, want), 0600); err != nil {
				t.Fatal(err)
			}
			var got any
			if err := protectedLoad(path, &got); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(got)
			if err != nil || !bytes.Equal(encoded, want) {
				t.Fatal("legacy credential JSON no longer loads into a detached decoded value", err)
			}
		})
	}
}

func TestProtectedSecretLoadBoundsAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		size       int
	}{
		{"empty", "invalid protected extension file", 0},
		{"above bound", "invalid protected extension file", 65537},
		{"at bound malformed ciphertext", "extension credentials unavailable for this Windows user", 65536},
		{"below bound malformed ciphertext", "extension credentials unavailable for this Windows user", 65535},
		{"short malformed ciphertext", "extension credentials unavailable for this Windows user", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fixture.dpapi")
			if err := os.WriteFile(path, bytes.Repeat([]byte{'x'}, tc.size), 0600); err != nil {
				t.Fatal(err)
			}
			value := map[string]string{"saved": "old fixture"}
			err := protectedLoad(path, &value)
			if err == nil || err.Error() != tc.want || value["saved"] != "old fixture" || len(value) != 1 {
				t.Fatal("load bound/error or failed-load destination preservation changed", err)
			}
		})
	}
	t.Run("missing file retains os not-exist", func(t *testing.T) {
		var value any
		if err := protectedLoad(filepath.Join(t.TempDir(), "missing.dpapi"), &value); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("missing file contract changed", err)
		}
	})
	t.Run("invalid decrypted JSON retains syntax error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "fixture.dpapi")
		if err := os.WriteFile(path, legacyProtectedBytes(t, []byte("{")), 0600); err != nil {
			t.Fatal(err)
		}
		var value any
		var syntax *json.SyntaxError
		if err := protectedLoad(path, &value); !errors.As(err, &syntax) {
			t.Fatal("decrypted JSON error changed", err)
		}
	})
	t.Run("type mismatch retains unmarshal error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "fixture.dpapi")
		if err := os.WriteFile(path, legacyProtectedBytes(t, []byte(`{"value":"wrong type"}`)), 0600); err != nil {
			t.Fatal(err)
		}
		var value struct{ Value int }
		var mismatch *json.UnmarshalTypeError
		if err := protectedLoad(path, &value); !errors.As(err, &mismatch) {
			t.Fatal("JSON type error changed", err)
		}
	})
}

func TestProtectedSecretSaveFailuresPreserveExistingFileAndCleanTemp(t *testing.T) {
	for _, value := range []any{make(chan int), math.NaN()} {
		dir := t.TempDir()
		path := filepath.Join(dir, "fixture.dpapi")
		old := []byte("old synthetic fixture bytes")
		if err := os.WriteFile(path, old, 0600); err != nil {
			t.Fatal(err)
		}
		if err := protectedSave(path, value); err == nil {
			t.Fatal("non-JSON value was accepted")
		}
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, old) {
			t.Fatal("marshal failure replaced the existing fixture", err)
		}
		assertNoSecretTemp(t, dir)
	}
	t.Run("rename failure cleans temporary file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "existing-directory")
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err := protectedSave(path, map[string]int{"fixture": 1}); err == nil {
			t.Fatal("saving over a directory unexpectedly succeeded")
		}
		assertNoSecretTemp(t, dir)
	})
	t.Run("file parent fails without replacing it", func(t *testing.T) {
		dir := t.TempDir()
		parent := filepath.Join(dir, "parent-file")
		if err := os.WriteFile(parent, []byte("fixture parent"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := protectedSave(filepath.Join(parent, "fixture.dpapi"), nil); err == nil {
			t.Fatal("non-directory parent was accepted")
		}
		got, err := os.ReadFile(parent)
		if err != nil || string(got) != "fixture parent" {
			t.Fatal("failed save changed parent file", err)
		}
		assertNoSecretTemp(t, dir)
	})
}

func assertNoSecretTemp(t *testing.T, dir string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, ".extension-secret-*"))
	if err != nil || len(files) != 0 {
		t.Fatal("secret temporary-file cleanup changed", err)
	}
}
