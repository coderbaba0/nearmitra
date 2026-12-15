// Package usersecret owns the current-Windows-user DPAPI byte primitive only.
// It does not choose paths, serialize data, store identities or grant access.
package usersecret

import (
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Protect returns an owned Go copy of current-user DPAPI ciphertext. It neither
// uses machine-wide protection nor opens a consent UI. The caller retains its
// input and is responsible for its plaintext lifetime.
func Protect(plain []byte) ([]byte, error) {
	input, err := blob(plain)
	if err != nil {
		return nil, err
	}
	var output windows.DataBlob
	err = windows.CryptProtectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output)
	runtime.KeepAlive(plain)
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	return append([]byte(nil), unsafe.Slice(output.Data, int(output.Size))...), nil
}

// Unprotect returns owned Go plaintext, or nil on failure. It clears its native
// plaintext before LocalFree; callers can clear the returned buffer after use.
// This is not a secure-erasure guarantee: decoded values, runtime/native copies,
// paging and crash dumps are outside this buffer's lifetime control.
func Unprotect(ciphertext []byte) ([]byte, error) {
	input, err := blob(ciphertext)
	if err != nil {
		return nil, err
	}
	var output windows.DataBlob
	err = windows.CryptUnprotectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output)
	runtime.KeepAlive(ciphertext)
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	native := unsafe.Slice(output.Data, int(output.Size))
	defer clear(native)
	return append([]byte(nil), native...), nil
}

func blob(data []byte) (windows.DataBlob, error) {
	// DATA_BLOB.cbData is DWORD-sized; never silently truncate a Go slice length.
	if uint64(len(data)) > uint64(^uint32(0)) {
		return windows.DataBlob{}, errors.New("DPAPI input exceeds native length limit")
	}
	result := windows.DataBlob{Size: uint32(len(data))}
	if len(data) != 0 {
		result.Data = &data[0]
	}
	return result, nil
}
