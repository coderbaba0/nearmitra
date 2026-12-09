//go:build windows

package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/internal/credentials"
)

func TestCredentialBoundedInspectionPreservesUnlimitedCallers(t *testing.T) {
	const limit = 64
	for _, size := range []int{limit - 1, limit, limit + 1} {
		path := filepath.Join(t.TempDir(), "generated.bin")
		body := bytes.Repeat([]byte{'x'}, size)
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
		bounded, err := inspectConfigFileLimited(path, configSnapshotSharing, limit)
		if size <= limit {
			if err != nil || !bounded.exists || !bytes.Equal(bounded.data, body) {
				t.Fatal("bounded inspection lost valid boundary bytes")
			}
		} else if !errors.Is(err, errConfigReadLimit) || bounded.exists || bounded.data != nil {
			t.Fatal("oversized inspection returned bytes or availability")
		}
		for _, inspect := range []func(string) (diskTarget, error){(nativeDiskOps{}).inspect, readConfigSnapshot} {
			unlimited, err := inspect(path)
			if err != nil || !unlimited.exists || !bytes.Equal(unlimited.data, body) {
				t.Fatal("new credential bound changed existing unlimited callers")
			}
		}
	}
	for _, limit := range []int64{-1, 1<<63 - 1} {
		if _, err := inspectConfigFileLimited("not accessed", configSnapshotSharing, limit); !errors.Is(err, errConfigReadLimit) {
			t.Fatal("invalid bound could overflow or disable the limit")
		}
	}
}

func TestCredentialBoundedInspectionRejectsSparseHighSizeWithoutReading(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sparse-generated.bin")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			_ = file.Close()
		}
	})
	var returned uint32
	handle := windows.Handle(file.Fd())
	if err := windows.DeviceIoControl(handle, windows.FSCTL_SET_SPARSE, nil, 0, nil, 0, &returned, nil); err != nil {
		t.Skip("temporary volume does not support the sparse-file fixture")
	}
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(handle, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_SPARSE_FILE == 0 {
		t.Fatal("sparse mode was not established; large extent was not created")
	}
	// Sparse mode is verified before setting a >4GiB logical extent. This
	// allocates no corresponding payload and exercises FileSizeHigh as well.
	if err := file.Truncate(1<<32 + 17); err != nil {
		t.Fatal("cannot prepare sparse generated extent")
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	closed = true
	got, err := inspectConfigFileLimited(path, configSnapshotSharing, credentials.MaxRecordBytes)
	if !errors.Is(err, errConfigReadLimit) || got.data != nil || got.exists {
		t.Fatal("sparse oversize was read or its high size bits were ignored")
	}
}
