//go:build windows

package extensions

import (
	"golang.org/x/sys/windows"
	"io"
	"nearmitra-windows-app/internal/resource"
	"os"
	"path/filepath"
	"strings"
)

// One explicit operator file is read once before the host listens. No watcher,
// remote path argument, file enumeration or profile editing endpoint exists.
func NewHTTPProfileAdapterFile(path string) (AdapterDefinition, error) {
	profile, err := readLocalHTTPProfile(path)
	if err != nil {
		return AdapterDefinition{}, err
	}
	return NewHTTPProfileAdapter(profile)
}

// LoadLocalHTTPProfileCatalog reads only the explicitly named bounded local
// files. It registers approved metadata but never creates a provider listener,
// contacts an upstream endpoint or changes the saved grant.
func LoadLocalHTTPProfileCatalog(paths []string) (*LocalAdapterCatalog, error) {
	return LoadLocalAdapterCatalog(paths, nil)
}

func LoadLocalAdapterCatalog(paths, compositePaths []string) (*LocalAdapterCatalog, error) {
	if len(paths)+len(compositePaths) > maxAdapterRegistrations-len(defaultAdapterCatalog.entries) {
		return nil, ErrHTTPProfileInvalid
	}
	profiles := make([]HTTPProfile, 0, len(paths))
	for _, path := range paths {
		profile, err := readLocalHTTPProfile(path)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	composites := make([]resource.CompositeProfile, 0, len(compositePaths))
	for _, path := range compositePaths {
		data, err := readLocalProfileBytes(path)
		if err != nil {
			return nil, err
		}
		profile, err := ParseCachedCompositeProfile(data)
		if err != nil {
			return nil, err
		}
		composites = append(composites, profile)
	}
	return NewLocalAdapterCatalog(profiles, composites)
}

func readLocalHTTPProfile(path string) (HTTPProfile, error) {
	data, err := readLocalProfileBytes(path)
	if err != nil {
		return HTTPProfile{}, err
	}
	return ParseHTTPProfile(data)
}

// The same ordinary-local, explicit 4 KiB file boundary serves both installed
// declarative factories. It performs no discovery, provider read or code load.
func readLocalProfileBytes(path string) ([]byte, error) {
	abs, err := filepath.Abs(path)
	if err != nil || path == "" || strings.HasPrefix(abs, `\\`) {
		return nil, ErrHTTPProfileInvalid
	}
	volume, err := windows.UTF16PtrFromString(filepath.VolumeName(abs) + `\`)
	if err != nil {
		return nil, ErrHTTPProfileInvalid
	}
	drive := windows.GetDriveType(volume)
	if drive != windows.DRIVE_FIXED && drive != windows.DRIVE_REMOVABLE && drive != windows.DRIVE_RAMDISK {
		return nil, ErrHTTPProfileInvalid
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil || !strings.EqualFold(filepath.Clean(resolved), abs) {
		return nil, ErrHTTPProfileInvalid
	}
	info, err := os.Lstat(abs)
	if err != nil || !info.Mode().IsRegular() || info.Size() > HTTPProfileLimit {
		return nil, ErrHTTPProfileInvalid
	}
	file, err := os.Open(abs)
	if err != nil {
		return nil, ErrHTTPProfileInvalid
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, ErrHTTPProfileInvalid
	}
	data, err := io.ReadAll(io.LimitReader(file, HTTPProfileLimit+1))
	if err != nil || len(data) > HTTPProfileLimit {
		return nil, ErrHTTPProfileInvalid
	}
	return data, nil
}
