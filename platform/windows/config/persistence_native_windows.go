//go:build windows

package config

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// These types and native errors stay inside the configuration owner. No file
// path, security descriptor or raw system error belongs in public diagnostics.
type diskIdentity struct{ volume, indexHigh, indexLow uint32 }

type diskTarget struct {
	exists   bool
	data     []byte
	security *windows.SECURITY_DESCRIPTOR
	identity diskIdentity
}

type stagingFile interface {
	Name() string
	Write([]byte) (int, error)
	Sync() error
	Close() error
}

type nativeDiskOps struct{}

var errUnsupportedConfigLocation = errors.New("settings require an ordinary local single-link unencrypted file")
var errConfigReadLimit = errors.New("stored file exceeds its supported read bound")

func supportedConfigDrive(kind uint32) bool {
	return kind == windows.DRIVE_FIXED || kind == windows.DRIVE_REMOVABLE
}

func supportedConfigFile(attributes, links uint32) bool {
	const denied = windows.FILE_ATTRIBUTE_DIRECTORY | windows.FILE_ATTRIBUTE_REPARSE_POINT | windows.FILE_ATTRIBUTE_ENCRYPTED | windows.FILE_ATTRIBUTE_READONLY
	return attributes&denied == 0 && links == 1
}

func supportedConfigAncestor(attributes uint32) bool {
	return attributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 && attributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_ENCRYPTED) == 0
}

// Validate from the drive root down, before traversing a reparse directory that
// could lead onto a network share. This is a supported-location check, not a
// hostile-directory security boundary or cross-process lock.
func localConfigPath(path string) error {
	clean := filepath.Clean(path)
	volume := filepath.VolumeName(clean)
	if !filepath.IsAbs(clean) || len(volume) != 2 || volume[1] != ':' || len(clean) <= len(volume)+1 || strings.Contains(clean[2:], ":") {
		return errUnsupportedConfigLocation
	}
	root := volume + `\`
	name, err := windows.UTF16PtrFromString(root)
	if err != nil || !supportedConfigDrive(windows.GetDriveType(name)) {
		return errUnsupportedConfigLocation
	}
	components := strings.Split(strings.TrimPrefix(clean, root), `\`)
	for _, part := range components {
		if part == "" || strings.TrimRight(part, " .") != part {
			return errUnsupportedConfigLocation
		}
	}
	current := root
	for i := -1; i < len(components); i++ {
		if i >= 0 {
			current = filepath.Join(current, components[i])
		}
		name, err = windows.UTF16PtrFromString(current)
		if err != nil {
			return err
		}
		attributes, attrErr := windows.GetFileAttributes(name)
		if os.IsNotExist(attrErr) {
			// Read-only discovery may inspect a first-use profile that does
			// not exist yet. No directory is created by checking its location.
			return nil
		}
		if attrErr != nil {
			return attrErr
		}
		if attributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_ENCRYPTED) != 0 || i < len(components)-1 && !supportedConfigAncestor(attributes) {
			return errUnsupportedConfigLocation
		}
	}
	return nil
}

func configFileInfo(handle windows.Handle) (windows.ByHandleFileInformation, error) {
	var info windows.ByHandleFileInformation
	kind, err := windows.GetFileType(handle)
	if err != nil {
		return info, err
	}
	if kind != windows.FILE_TYPE_DISK {
		return info, errUnsupportedConfigLocation
	}
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return info, err
	}
	if !supportedConfigFile(info.FileAttributes, info.NumberOfLinks) {
		return info, errUnsupportedConfigLocation
	}
	return info, nil
}

func privateConfigSecurity() (*windows.SECURITY_DESCRIPTOR, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FA;;;" + user.User.Sid.String() + ")")
}

func (nativeDiskOps) inspect(path string) (target diskTarget, err error) {
	// Writer inspection keeps excluding replacement while it takes its
	// same-object snapshot. Read-only observers use a separate sharing mode.
	return inspectConfigFile(path, windows.FILE_SHARE_READ)
}

const configSnapshotSharing = windows.FILE_SHARE_READ | windows.FILE_SHARE_DELETE

// A read-only observer may retain an old object while the guarded writer
// atomically replaces its name. In-place writes remain excluded. This is a
// point-in-time snapshot, not a promise of the latest concurrently saved state.
func readConfigSnapshot(path string) (diskTarget, error) {
	return inspectConfigFile(path, configSnapshotSharing)
}

// The caller selects sharing only; all location, opened-object, identity,
// access and byte checks stay common to strict writer and read-only snapshots.
func inspectConfigFile(path string, sharing uint32) (target diskTarget, err error) {
	return inspectConfigFileLimited(path, sharing, 0)
}

// A zero limit preserves the existing configuration/history inspection path.
// Credential callers opt into a bound on the same opened object: metadata
// rejects oversized files before allocation, and LimitReader also caps reads.
func inspectConfigFileLimited(path string, sharing uint32, maxBytes int64) (target diskTarget, err error) {
	if maxBytes < 0 || maxBytes > (1<<63)-2 {
		return target, errConfigReadLimit
	}
	if err := localConfigPath(path); err != nil {
		return target, err
	}
	// File bytes, file identity and DACL come from the SAME opened object.
	file, err := openConfigReadFile(path, sharing)
	if os.IsNotExist(err) {
		target.security, err = privateConfigSecurity()
		return target, err
	}
	if err != nil {
		return target, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	handle := windows.Handle(file.Fd())
	info, err := configFileInfo(handle)
	if err != nil {
		return target, err
	}
	fileBytes := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
	if maxBytes > 0 && fileBytes > uint64(maxBytes) {
		return target, errConfigReadLimit
	}
	target.security, err = windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return target, err
	}
	if maxBytes > 0 {
		target.data, err = readMetadataPayload(file, maxBytes)
	} else {
		target.data, err = io.ReadAll(file)
	}
	if err != nil {
		return target, err
	}
	target.exists = true
	target.identity = diskIdentity{volume: info.VolumeSerialNumber, indexHigh: info.FileIndexHigh, indexLow: info.FileIndexLow}
	return target, nil
}

func openConfigReadFile(path string, sharing uint32) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.READ_CONTROL, sharing, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

func openConfigFile(path string, security *windows.SECURITY_DESCRIPTOR, disposition uint32) (*os.File, error) {
	if err := localConfigPath(path); err != nil {
		return nil, err
	}
	if security == nil {
		return nil, errUnsupportedConfigLocation
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	attributes := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: security}
	// Share0 and CREATE_NEW establish ownership before any plaintext is written.
	// OPEN_ALWAYS is used only for the permanent, empty cooperating-writer lock.
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, &attributes, disposition, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	runtime.KeepAlive(security)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), path)
	if _, err := configFileInfo(handle); err != nil {
		// No payload has been written. Keep the caller's reserved empty path on
		// an uncertain post-create failure rather than deleting through a race.
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func (nativeDiskOps) lock(path string, security *windows.SECURITY_DESCRIPTOR) (io.Closer, error) {
	// Never unlink the stable lock file on Close: deleting/recreating it could
	// allow two cooperating writers to hold distinct lock objects at one name.
	file, err := openConfigFile(path, security, windows.OPEN_ALWAYS)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (nativeDiskOps) create(path string, security *windows.SECURITY_DESCRIPTOR) (stagingFile, error) {
	file, err := openConfigFile(path, security, windows.CREATE_NEW)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func configMetadata(path string) (err error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, windows.CloseHandle(handle)) }()
	_, err = configFileInfo(handle)
	return err
}

func configNamespacePaths(paths ...string) error {
	for _, path := range paths {
		if err := localConfigPath(path); err != nil {
			return err
		}
		if !strings.EqualFold(filepath.Dir(paths[0]), filepath.Dir(path)) {
			return errUnsupportedConfigLocation
		}
	}
	return nil
}

var replaceConfigFile = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReplaceFileW")

func (nativeDiskOps) replace(target, stage, backup string) error {
	if err := configNamespacePaths(target, stage, backup); err != nil {
		return err
	}
	for _, path := range []string{target, stage} {
		if err := configMetadata(path); err != nil {
			return err
		}
	}
	if _, err := os.Lstat(backup); !os.IsNotExist(err) {
		if err == nil {
			return os.ErrExist
		}
		return err
	}
	if err := replaceConfigFile.Find(); err != nil {
		return err
	}
	destination, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	source, err := windows.UTF16PtrFromString(stage)
	if err != nil {
		return err
	}
	old, err := windows.UTF16PtrFromString(backup)
	if err != nil {
		return err
	}
	// Refresh only an existing legacy inherited target, requiring its complete
	// stored access and metadata to remain unchanged. Preparation is not a
	// native replacement outcome: never let one of its errors be classified as
	// a known-uncommitted ReplaceFile error that permits evidence cleanup.
	if err := refreshConfigReplacementTarget(target); err != nil {
		return errConfigReplacementAccess
	}
	// No unsupported WRITE_THROUGH, ignore-ACL/merge, copy or truncating flags.
	result, _, callErr := replaceConfigFile.Call(uintptr(unsafe.Pointer(destination)), uintptr(unsafe.Pointer(source)), uintptr(unsafe.Pointer(old)), 0, 0, 0)
	runtime.KeepAlive(destination)
	runtime.KeepAlive(source)
	runtime.KeepAlive(old)
	if result == 0 {
		if callErr == syscall.Errno(0) {
			return syscall.EINVAL
		}
		return callErr
	}
	return nil
}

func (nativeDiskOps) publishNew(stage, target string) error {
	if err := configNamespacePaths(stage, target); err != nil {
		return err
	}
	if err := configMetadata(stage); err != nil {
		return err
	}
	source, err := windows.UTF16PtrFromString(stage)
	if err != nil {
		return err
	}
	destination, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	// A concurrently created destination is preserved, never replaced/copied.
	return windows.MoveFileEx(source, destination, 0)
}

func (nativeDiskOps) remove(path string) error {
	if err := localConfigPath(path); err != nil {
		return err
	}
	if err := configMetadata(path); err != nil {
		return err
	}
	return os.Remove(path)
}
