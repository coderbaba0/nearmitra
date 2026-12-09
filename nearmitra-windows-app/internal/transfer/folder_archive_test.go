package transfer

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func folderArchiveTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMP", dir)
	t.Setenv("TEMP", dir)
	t.Setenv("TMPDIR", dir)
	if filepath.Clean(os.TempDir()) != filepath.Clean(dir) {
		t.Fatal("fixture does not own the selected temporary directory")
	}
	return dir
}

func folderArchiveSource(t *testing.T, parent, value string) string {
	t.Helper()
	source := filepath.Join(parent, "Shared")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "value.txt"), []byte(value), 0644); err != nil {
		t.Fatal(err)
	}
	return source
}

func readFolderArchive(path, want string) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].Name != "value.txt" {
		return fmt.Errorf("unexpected archive entries: %v", z.File)
	}
	r, err := z.File[0].Open()
	if err != nil {
		return err
	}
	data, readErr := io.ReadAll(r)
	closeErr := r.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		return err
	}
	if string(data) != want {
		return fmt.Errorf("archive content = %q, want %q", data, want)
	}
	return nil
}

func TestFolderArchiveConcurrentSameBasenameOwnsSeparateTemporaryPaths(t *testing.T) {
	first := folderArchiveSource(t, t.TempDir(), "first synthetic source")
	second := folderArchiveSource(t, t.TempDir(), "second synthetic source")
	temp := folderArchiveTemp(t)
	predictable := filepath.Join(temp, "Shared.zip")
	const existing = "pre-existing synthetic file must remain unchanged"
	if err := os.WriteFile(predictable, []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}

	ready := make(chan string, 2)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseAll()
	results := make(chan error, 2)
	finished := make(chan struct{}, 2)
	t.Cleanup(func() {
		releaseAll()
		deadline := time.NewTimer(5 * time.Second)
		defer deadline.Stop()
		for i := 0; i < 2; i++ {
			select {
			case <-finished:
			case <-deadline.C:
				t.Error("archive workers did not finish before fixture cleanup")
				return
			}
		}
	})
	for _, input := range []struct{ source, value string }{{first, "first synthetic source"}, {second, "second synthetic source"}} {
		go func(source, value string) {
			defer func() { finished <- struct{}{} }()
			results <- withFolderArchive(source, zipFolder, func(path string) error {
				ready <- path
				<-release
				return readFolderArchive(path, value)
			})
		}(input.source, input.value)
	}
	paths := make([]string, 0, 2)
	for len(paths) != 2 {
		select {
		case path := <-ready:
			paths = append(paths, path)
		case err := <-results:
			t.Fatalf("archive failed before its consumer: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("concurrent archives did not reach their consumers")
		}
	}
	if paths[0] == paths[1] || filepath.Dir(paths[0]) == filepath.Dir(paths[1]) {
		t.Fatalf("concurrent sends share an archive namespace: %v", paths)
	}
	for _, path := range paths {
		if filepath.Base(path) != "Shared.zip" || filepath.Dir(filepath.Dir(path)) != temp {
			t.Fatalf("unexpected owned archive path: %s", path)
		}
	}
	releaseAll()
	for range paths {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range paths {
		if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
			t.Fatalf("owned directory remains after send: %s, %v", path, err)
		}
	}
	data, err := os.ReadFile(predictable)
	if err != nil || string(data) != existing {
		t.Fatalf("existing predictable temporary file changed: %q, %v", data, err)
	}
	entries, err := os.ReadDir(temp)
	if err != nil || len(entries) != 1 || entries[0].Name() != "Shared.zip" {
		t.Fatalf("unexpected temporary artifacts: %v, %v", entries, err)
	}
}

func TestFolderArchiveConsumerFailureCleansOwnedDirectory(t *testing.T) {
	source := folderArchiveSource(t, t.TempDir(), "synthetic input")
	temp := folderArchiveTemp(t)
	consumerErr := errors.New("synthetic dispatch failure")
	var consumed string
	err := withFolderArchive(source, zipFolder, func(path string) error {
		consumed = path
		if err := readFolderArchive(path, "synthetic input"); err != nil {
			return err
		}
		return consumerErr
	})
	if !errors.Is(err, consumerErr) || consumed == "" {
		t.Fatalf("consumer error lost: consumed=%q, error=%v", consumed, err)
	}
	entries, err := os.ReadDir(temp)
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed send left temporary archive: %v, %v", entries, err)
	}
}

type folderArchiveFaultOutput struct {
	file       *os.File
	writeErr   error
	closeErr   error
	writes     int
	closeCalls int
}

func (f *folderArchiveFaultOutput) Write(data []byte) (int, error) {
	f.writes++
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return f.file.Write(data)
}

func (f *folderArchiveFaultOutput) Close() error {
	f.closeCalls++
	return errors.Join(f.file.Close(), f.closeErr)
}

func TestFolderArchiveFailureNeverInvokesTransferConsumer(t *testing.T) {
	for _, name := range []string{"walk", "archive_create", "zip_close", "file_close", "both_closes"} {
		t.Run(name, func(t *testing.T) {
			source := t.TempDir() // Empty: ZIP output is written only by ZIP.Close.
			temp := folderArchiveTemp(t)
			zipErr := errors.New("synthetic ZIP finalization failure")
			fileErr := errors.New("synthetic file close failure")
			var output *folderArchiveFaultOutput
			var owned string
			archive := func(src, dest string) error {
				owned = filepath.Dir(dest)
				switch name {
				case "walk":
					src = filepath.Join(src, "missing")
				case "archive_create":
					if err := os.Mkdir(dest, 0755); err != nil {
						return err
					}
					return zipFolder(src, dest)
				}
				file, err := os.Create(dest)
				if err != nil {
					return err
				}
				output = &folderArchiveFaultOutput{file: file}
				if name == "zip_close" || name == "both_closes" {
					output.writeErr = zipErr
				}
				if name == "file_close" || name == "both_closes" {
					output.closeErr = fileErr
				}
				return writeFolderArchive(src, output)
			}
			calls := 0
			err := withFolderArchive(source, archive, func(string) error { calls++; return nil })
			if err == nil || calls != 0 {
				t.Fatalf("unfinished archive reached transfer: calls=%d, error=%v", calls, err)
			}
			if (name == "zip_close" || name == "both_closes") && !errors.Is(err, zipErr) {
				t.Fatalf("ZIP finalization error lost: %v", err)
			}
			if (name == "file_close" || name == "both_closes") && !errors.Is(err, fileErr) {
				t.Fatalf("file close error lost: %v", err)
			}
			if output != nil && (output.closeCalls != 1 || output.writes != 1) {
				t.Fatalf("output lifecycle incorrect: closes=%d writes=%d", output.closeCalls, output.writes)
			}
			if owned == "" {
				t.Fatal("archive never received its owned destination")
			}
			entries, readErr := os.ReadDir(temp)
			if readErr != nil || len(entries) != 0 {
				t.Fatalf("archive failure left temporary artifacts: %v, %v", entries, readErr)
			}
		})
	}
}
