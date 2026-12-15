//go:build windows

package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/core/storage/localfile"
)

// Inject the actual Windows disk-full error values into otherwise real native
// temp-file transactions. This does not fill a disk or simulate power removal.
type p3DiskFullOps struct {
	nativeDiskOps
	phase        string
	failure      error
	publications int
}

type p3DiskFullStage struct {
	stagingFile
	phase, role string
	failure     error
}

func (s p3DiskFullStage) Write(data []byte) (int, error) {
	if s.phase == s.role+" write" {
		n, err := s.stagingFile.Write(data[:len(data)/2])
		if err != nil {
			return n, err
		}
		return n, s.failure
	}
	return s.stagingFile.Write(data)
}
func (s p3DiskFullStage) Sync() error {
	if s.phase == s.role+" sync" {
		return s.failure
	}
	return s.stagingFile.Sync()
}
func (d *p3DiskFullOps) create(path string, security *windows.SECURITY_DESCRIPTOR) (stagingFile, error) {
	role := "stage"
	if strings.HasSuffix(path, ".pending-v1") {
		role = "marker"
	}
	if d.phase == role+" create" {
		return nil, d.failure
	}
	file, err := d.nativeDiskOps.create(path, security)
	if err != nil {
		return nil, err
	}
	return p3DiskFullStage{file, d.phase, role, d.failure}, nil
}
func (d *p3DiskFullOps) replace(target, stage, backup string) error {
	d.publications++
	return d.nativeDiskOps.replace(target, stage, backup)
}
func (d *p3DiskFullOps) publishNew(stage, target string) error {
	d.publications++
	return d.nativeDiskOps.publishNew(stage, target)
}

func TestP3DiskFullNativeTransactionsPreserveSavedBytes(t *testing.T) {
	for _, failure := range []struct {
		name string
		err  error
	}{
		{"disk full", windows.ERROR_DISK_FULL},
		{"handle disk full", windows.ERROR_HANDLE_DISK_FULL},
	} {
		for _, phase := range []string{"marker create", "marker write", "marker sync", "stage create", "stage write", "stage sync"} {
			t.Run(failure.name+"/"+phase, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "generated-settings.json")
				original := []byte("{\"old\":\"generated saved data\"}")
				if os.WriteFile(path, original, 0600) != nil {
					t.Fatal("cannot prepare generated saved file")
				}
				store := &localFileStore{disk: newMetadataDiskStore(path, localfile.MaxSettingsBytes)}
				if value, err := store.Read(); err != nil || !value.Exists || !bytes.Equal(value.Data, original) {
					t.Fatal("cannot load generated saved revision")
				}
				ops := &p3DiskFullOps{phase: phase, failure: failure.err}
				store.disk.ops = ops
				result := store.Write([]byte("{\"new\":\"generated candidate\"}"))
				if result.Err == nil || result.Outcome == localfile.Committed || result.Warning != nil || ops.publications != 0 {
					t.Fatal("disk-full prepublication failure claimed a commit or reached publication")
				}
				current, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(current, original) {
					t.Fatal("disk-full transaction changed saved canonical bytes")
				}
				fresh := NewBoundedLocalFileStore(path, localfile.MaxSettingsBytes)
				read, readErr := fresh.Read()
				marker, markerErr := os.ReadFile(path + ".pending-v1")
				if result.Outcome == localfile.RecoveryRequired {
					if readErr == nil || len(read.Data) != 0 || markerErr != nil || len(marker) == 0 {
						t.Fatal("uncertain disk-full result lost its recovery barrier or became readable on restart")
					}
				} else {
					if result.Outcome != localfile.NotCommitted || readErr != nil || !bytes.Equal(read.Data, original) || !os.IsNotExist(markerErr) {
						t.Fatal("proven noncommit was confused with recovery uncertainty")
					}
				}
			})
		}
	}
}
