//go:build windows

package extensions

import (
	"golang.org/x/sys/windows"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// One explicit operator file is read once before the host listens. No watcher,
// remote path argument, file enumeration or profile editing endpoint exists.
func NewHTTPProfileAdapterFile(path string) (AdapterDefinition, error) {
	abs, err := filepath.Abs(path)
	if err != nil || path == "" || strings.HasPrefix(abs, `\\`) {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	volume, err := windows.UTF16PtrFromString(filepath.VolumeName(abs) + `\`)
	if err != nil {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	drive := windows.GetDriveType(volume)
	if drive != windows.DRIVE_FIXED && drive != windows.DRIVE_REMOVABLE && drive != windows.DRIVE_RAMDISK {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil || !strings.EqualFold(filepath.Clean(resolved), abs) {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	info, err := os.Lstat(abs)
	if err != nil || !info.Mode().IsRegular() || info.Size() > HTTPProfileLimit {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	file, err := os.Open(abs)
	if err != nil {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	data, err := io.ReadAll(io.LimitReader(file, HTTPProfileLimit+1))
	if err != nil || len(data) > HTTPProfileLimit {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	profile, err := ParseHTTPProfile(data)
	if err != nil {
		return AdapterDefinition{}, err
	}
	return NewHTTPProfileAdapter(profile)
}
