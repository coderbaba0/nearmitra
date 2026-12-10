//go:build windows

package diagnosticlog

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

type fileIdentity struct{ volume, high, low uint32 }

type nativeFile struct {
	file     *os.File
	identity fileIdentity
	limit    int64
}

func ordinaryInfo(handle windows.Handle) (windows.ByHandleFileInformation, error) {
	var info windows.ByHandleFileInformation
	kind, err := windows.GetFileType(handle)
	if err != nil || kind != windows.FILE_TYPE_DISK {
		return info, ErrUnavailable
	}
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return info, ErrUnavailable
	}
	const denied = windows.FILE_ATTRIBUTE_DIRECTORY | windows.FILE_ATTRIBUTE_REPARSE_POINT | windows.FILE_ATTRIBUTE_ENCRYPTED | windows.FILE_ATTRIBUTE_READONLY
	if info.FileAttributes&denied != 0 || info.NumberOfLinks != 1 {
		return info, ErrUnavailable
	}
	return info, nil
}

func identity(info windows.ByHandleFileInformation) fileIdentity {
	return fileIdentity{info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow}
}

func boundedSize(info windows.ByHandleFileInformation, limit int64) (int64, error) {
	bytes := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
	if bytes > uint64(limit) {
		return 0, ErrLimit
	}
	return int64(bytes), nil
}

func reservedComponent(part string) bool {
	base := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		return base[3] >= '1' && base[3] <= '9'
	}
	return false
}

// Check ancestors before traversing a reparse directory. Opened-object checks
// and exclusive append ownership follow. This is supported-location policy,
// not atomic hostile-directory or arbitrary privileged-process protection.
func localPath(path string) (string, error) {
	clean := filepath.Clean(path)
	volume := filepath.VolumeName(clean)
	if !filepath.IsAbs(clean) || len(volume) != 2 || volume[1] != ':' || len(clean) <= 3 || strings.Contains(clean[2:], ":") {
		return "", ErrUnavailable
	}
	root := volume + `\`
	name, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return "", ErrUnavailable
	}
	kind := windows.GetDriveType(name)
	if kind != windows.DRIVE_FIXED && kind != windows.DRIVE_REMOVABLE {
		return "", ErrUnavailable
	}
	parts := strings.Split(strings.TrimPrefix(clean, root), `\`)
	for _, part := range parts {
		if part == "" || strings.TrimRight(part, " .") != part || reservedComponent(part) {
			return "", ErrUnavailable
		}
	}
	current := root
	for i := -1; i < len(parts); i++ {
		if i >= 0 {
			current = filepath.Join(current, parts[i])
		}
		name, err = windows.UTF16PtrFromString(current)
		if err != nil {
			return "", ErrUnavailable
		}
		attributes, err := windows.GetFileAttributes(name)
		if os.IsNotExist(err) {
			return clean, nil
		}
		if err != nil || attributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_ENCRYPTED) != 0 || i < len(parts)-1 && attributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
			return "", ErrUnavailable
		}
	}
	return clean, nil
}

func openFile(path string, limit int64) (appendFile, int64, error) {
	clean, err := localPath(path)
	if err != nil {
		return nil, 0, err
	}
	name, err := windows.UTF16PtrFromString(clean)
	if err != nil {
		return nil, 0, ErrUnavailable
	}
	// OPEN_ALWAYS never truncates an existing file. The append-only right avoids
	// overwriting prior bytes; FILE_SHARE_READ excludes writers and replacement
	// while this owner is alive. Readers must in turn share write access.
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.FILE_APPEND_DATA, windows.FILE_SHARE_READ, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, 0, ErrUnavailable
	}
	file := os.NewFile(uintptr(handle), clean)
	info, err := ordinaryInfo(handle)
	if err != nil {
		_ = file.Close()
		return nil, 0, err
	}
	size, err := boundedSize(info, limit)
	if err != nil {
		_ = file.Close()
		return nil, 0, err
	}
	return &nativeFile{file: file, identity: identity(info), limit: limit}, size, nil
}

func (f *nativeFile) Size() (int64, error) {
	info, err := ordinaryInfo(windows.Handle(f.file.Fd()))
	if err != nil || identity(info) != f.identity {
		return 0, ErrUnavailable
	}
	return boundedSize(info, f.limit)
}

func (f *nativeFile) Write(p []byte) (int, error) { return f.file.Write(p) }
func (f *nativeFile) Sync() error                 { return f.file.Sync() }
func (f *nativeFile) Close() error                { return f.file.Close() }
