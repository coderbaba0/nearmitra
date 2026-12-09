//go:build windows

package chat

import (
	"bytes"
	"os"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
)

func TestHistoryReadSharingFailureRemainsStickyAfterHandleCloses(t *testing.T) {
	history, path, rows, original := storedHistoryFixture(t)
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot prepare temporary sharing fixture")
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal("cannot lock temporary history fixture")
	}
	t.Cleanup(func() {
		if handle != windows.InvalidHandle {
			_ = windows.CloseHandle(handle)
		}
	})
	history.load()
	initiallyUnavailable := NewHistory(path)
	closeErr := windows.CloseHandle(handle)
	handle = windows.InvalidHandle
	if closeErr != nil {
		t.Fatal("cannot release temporary fixture handle")
	}
	if history.StorageError() != ErrHistoryStorage || initiallyUnavailable.StorageError() != ErrHistoryStorage || history.ClearAllChat() != ErrHistoryStorage || initiallyUnavailable.ClearAllChat() != ErrHistoryStorage || !reflect.DeepEqual(history.GetMessages(), rows) || len(initiallyUnavailable.GetMessages()) != 0 {
		t.Error("read denial lost status, overwrote file or forgot last successful cache")
	}
	history.load()
	if history.StorageError() != ErrHistoryStorage {
		t.Error("sharing-error owner automatically reenabled itself")
	}
	restarted := NewHistory(path)
	after, readErr := os.ReadFile(path)
	if readErr != nil || !bytes.Equal(after, original) || restarted.StorageError() != nil || !reflect.DeepEqual(restarted.GetMessages(), rows) {
		t.Error("read error changed fixture bytes or blocked a new explicit owner")
	}
}
