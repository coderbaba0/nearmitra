//go:build windows

package diagnosticlog

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("temporary diagnostic file could not be read")
	}
	return data
}

func mustSeed(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal("temporary diagnostic file could not be created")
	}
}

func TestNativeAppendKeepsExistingPrefixAndSyncs(t *testing.T) {
	for _, exists := range []bool{false, true} {
		t.Run(map[bool]string{false: "first use", true: "existing"}[exists], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.log")
			var prefix []byte
			if exists {
				prefix = []byte("prior\n")
				mustSeed(t, path, prefix)
			}
			var warning bytes.Buffer
			w, err := Open(path, 64, &warning)
			if err != nil {
				t.Fatal("supported temporary file was refused", err)
			}
			defer w.Close()
			if n, err := w.Write([]byte("new\n")); n != 4 || err != nil {
				t.Fatal("native append or sync failed", err)
			}
			want := append(append([]byte(nil), prefix...), []byte("new\n")...)
			if !bytes.Equal(mustRead(t, path), want) || warning.Len() != 0 {
				t.Fatal("native append changed prefix or emitted warning")
			}
			if err := w.Close(); err != nil {
				t.Fatal("native close failed")
			}
			again, err := Open(path, 64, &warning)
			if err != nil {
				t.Fatal("next owner could not reopen saved append")
			}
			defer again.Close()
			if n, err := again.Write([]byte("next\n")); n != 5 || err != nil || !bytes.Equal(mustRead(t, path), append(want, []byte("next\n")...)) {
				t.Fatal("restarted owner did not preserve prior append")
			}
		})
	}
}

func TestNativeEightMiBBoundaryRetainsBytes(t *testing.T) {
	for _, scenario := range []string{"fill remaining bytes", "already full", "oversized"} {
		t.Run(scenario, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "panic.log")
			size := MaxBytes
			if scenario == "fill remaining bytes" {
				size -= 3
			}
			if scenario == "oversized" {
				size++
			}
			prior := bytes.Repeat([]byte{'p'}, int(size))
			mustSeed(t, path, prior)
			var warning bytes.Buffer
			w, err := Open(path, MaxBytes, &warning)
			if scenario == "oversized" {
				if w != nil || !errors.Is(err, ErrLimit) || sha256.Sum256(mustRead(t, path)) != sha256.Sum256(prior) || warning.String() != warningText {
					t.Fatal("oversized file was opened or changed")
				}
				return
			}
			if err != nil {
				t.Fatal("supported boundary file was refused")
			}
			defer w.Close()
			if scenario == "fill remaining bytes" {
				if n, err := w.Write([]byte("end")); n != 3 || err != nil {
					t.Fatal("exact remaining bytes did not fit")
				}
				prior = append(prior, []byte("end")...)
			}
			for i := 0; i < 2; i++ {
				if n, err := w.Write([]byte("overflow")); n != 0 || !errors.Is(err, ErrLimit) {
					t.Fatal("limit did not stop native append")
				}
			}
			if sha256.Sum256(mustRead(t, path)) != sha256.Sum256(prior) || warning.String() != warningText {
				t.Fatal("limit changed existing bytes or repeated warning")
			}
		})
	}
}

func TestNativeRefusesUnsupportedFilesWithoutModification(t *testing.T) {
	for _, scenario := range []string{"readonly", "hardlink", "directory", "existing writer"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "app.log")
			prior := []byte("retained diagnostic bytes")
			if scenario == "directory" {
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				mustSeed(t, path, prior)
			}
			switch scenario {
			case "readonly":
				p, err := windows.UTF16PtrFromString(path)
				if err != nil || windows.SetFileAttributes(p, windows.FILE_ATTRIBUTE_READONLY) != nil {
					t.Fatal("readonly fixture failed")
				}
				t.Cleanup(func() { _ = windows.SetFileAttributes(p, windows.FILE_ATTRIBUTE_NORMAL) })
			case "hardlink":
				if err := os.Link(path, filepath.Join(root, "independent.log")); err != nil {
					t.Fatal("hardlink fixture failed")
				}
			case "existing writer":
				other, err := os.OpenFile(path, os.O_RDWR, 0)
				if err != nil {
					t.Fatal("writer fixture failed")
				}
				defer other.Close()
			}
			var warning bytes.Buffer
			w, err := Open(path, 64, &warning)
			if w != nil || !errors.Is(err, ErrUnavailable) || warning.String() != warningText {
				if w != nil {
					_ = w.Close()
				}
				t.Fatal("unsupported file was accepted")
			}
			if scenario != "directory" && !bytes.Equal(mustRead(t, path), prior) {
				t.Fatal("refusal changed existing bytes")
			}
		})
	}
}

func TestNativeOwnerExcludesCompetingWriteAndReplacement(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "app.log")
	mustSeed(t, path, []byte("prior"))
	w, err := Open(path, 64, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if other, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0); err == nil {
		_ = other.Close()
		t.Fatal("another writer acquired active file")
	}
	if err := os.Rename(path, filepath.Join(root, "moved.log")); err == nil {
		t.Fatal("active file could be replaced")
	}
	if n, err := w.Write([]byte("next")); n != 4 || err != nil || string(mustRead(t, path)) != "priornext" {
		t.Fatal("active owner failed append")
	}
}

func TestNativePathRefusalsDoNotCreateDirectoriesOrAlternateStreams(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{
		"relative-diagnostic.log",
		filepath.Join(root, "missing", "app.log"),
		filepath.Join(root, "app.log") + ":hidden",
		filepath.Join(root, "NUL.log"),
		filepath.Join(root, "COM1.log"),
		filepath.Join(root, "trailing. "),
		string([]byte{'C', ':', '\\', 0}),
		"\\\\127.0.0.1\\unused-share\\app.log",
	} {
		var warning bytes.Buffer
		if w, err := Open(path, 64, &warning); w != nil || !errors.Is(err, ErrUnavailable) || warning.String() != warningText {
			if w != nil {
				_ = w.Close()
			}
			t.Fatal("unsupported path was accepted")
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("path refusals created files or directories")
	}
	for _, limit := range []int64{0, -1} {
		var warning bytes.Buffer
		if w, err := Open(filepath.Join(root, "app.log"), limit, &warning); w != nil || !errors.Is(err, ErrUnavailable) || warning.String() != warningText {
			t.Fatal("invalid cap was accepted")
		}
	}
}

func TestNativeReparseRefusalPreservesTarget(t *testing.T) {
	for _, ancestor := range []bool{false, true} {
		t.Run(map[bool]string{false: "file", true: "ancestor"}[ancestor], func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "target")
			if err := os.Mkdir(target, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(target, "app.log")
			mustSeed(t, path, []byte("target prior"))
			alias := filepath.Join(root, "alias")
			source := path
			if ancestor {
				source = target
			}
			if err := os.Symlink(source, alias); err != nil {
				t.Skip("temporary symlink unavailable: platform privilege")
			}
			if ancestor {
				alias = filepath.Join(alias, "app.log")
			}
			var warning bytes.Buffer
			w, err := Open(alias, 64, &warning)
			if w != nil || !errors.Is(err, ErrUnavailable) || string(mustRead(t, path)) != "target prior" || strings.Contains(warning.String(), root) {
				if w != nil {
					_ = w.Close()
				}
				t.Fatal("reparse refusal changed target or leaked path")
			}
		})
	}
}
