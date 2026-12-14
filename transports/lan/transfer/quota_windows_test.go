//go:build windows

package transfer

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"testing"
)

func TestTransferQuotaSendPreflightWithoutPayloadAllocation(t *testing.T) {
	// Truncate creates only logical size on NTFS; no 10 GB payload is written.
	path := filepath.Join(t.TempDir(), "oversized.bin")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var returned uint32
	handle := windows.Handle(file.Fd())
	if err := windows.DeviceIoControl(handle, windows.FSCTL_SET_SPARSE, nil, 0, nil, 0, &returned, nil); err != nil {
		t.Skip("temporary filesystem lacks sparse support")
	}
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(handle, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_SPARSE_FILE == 0 {
		t.Fatal("sparse fixture not established")
	}
	if err = file.Truncate(MaxTransferBytes + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	file.Close()
	if err := SendFile("invalid-no-dial", path, nil); !errors.Is(err, ErrTransferLimit) {
		t.Fatalf("send did not preflight: %v", err)
	}
	if err := sendFolderArchive("invalid-no-dial", "folder", path, nil); !errors.Is(err, ErrTransferLimit) {
		t.Fatalf("archive did not preflight: %v", err)
	}
	// Folder metadata preflight must also reject a single oversized source.
	err = withFolderArchive(filepath.Dir(path), zipFolder, func(string) error { t.Fatal("oversized folder reached transfer"); return nil })
	if !errors.Is(err, ErrTransferLimit) {
		t.Fatal(err)
	}
}
