//go:build windows

package config

import (
	"errors"
	"reflect"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var setConfigReplacementTargetSecurity = windows.NewLazySystemDLL("advapi32.dll").NewProc("SetFileSecurityW")

// Refresh only an existing legacy inherited descriptor before ReplaceFile.
// Captured owner/group/DACL and controls must remain literally unchanged,
// including AI and every inherited marker. The copied AI request selects the native refresh
// mechanism; it is not permission to change stored policy or protection.
//
// Modern, protected and wholly explicit descriptors need no WRITE_DAC access.
// A legacy inherited target additionally requires WRITE_DAC; inability to obtain
// or preserve that access fails closed without a different publication path.
func refreshConfigReplacementTarget(path string) (err error) {
	if err := localConfigPath(path); err != nil {
		return err
	}
	// Retain the actual data-read owner while inspecting and refreshing access.
	// Omitting FILE_SHARE_WRITE prevents admitted in-place data writers. Existing
	// delete-sharing snapshot readers remain compatible with this owner.
	file, err := openConfigReadFile(path, configSnapshotSharing)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	readHandle := windows.Handle(file.Fd())
	beforeInfo, err := configFileInfo(readHandle)
	if err != nil {
		return err
	}
	const information = windows.OWNER_SECURITY_INFORMATION | windows.GROUP_SECURITY_INFORMATION | windows.DACL_SECURITY_INFORMATION
	beforeSD, err := windows.GetSecurityInfo(readHandle, windows.SE_FILE_OBJECT, information)
	if err != nil {
		return err
	}
	before, err := replacementStageSecurityFor(beforeSD)
	if err != nil {
		return err
	}
	if before.control&(windows.SE_DACL_PROTECTED|windows.SE_DACL_AUTO_INHERITED) != 0 || !configReplacementTargetHasInheritedACE(before) {
		return nil
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Security-only access does not establish a data-sharing exclusion. Keep the
	// read handle above as the payload owner and verify this is the same object.
	securityHandle, err := windows.CreateFile(name, windows.READ_CONTROL|windows.WRITE_DAC|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, windows.CloseHandle(securityHandle)) }()
	securityInfo, err := configFileInfo(securityHandle)
	if err != nil {
		return err
	}
	securitySD, err := windows.GetSecurityInfo(securityHandle, windows.SE_FILE_OBJECT, information)
	if err != nil {
		return err
	}
	securityBefore, err := replacementStageSecurityFor(securitySD)
	if err != nil {
		return err
	}
	if !replacementStageMetadataEqual(beforeInfo, securityInfo) || !reflect.DeepEqual(before, securityBefore) {
		return errConfigReplacementAccess
	}
	copySD, err := beforeSD.ToAbsolute()
	if err != nil {
		return err
	}
	if err := copySD.SetControl(windows.SE_DACL_AUTO_INHERITED, windows.SE_DACL_AUTO_INHERITED); err != nil {
		return err
	}
	if err := setConfigReplacementTargetSecurity.Find(); err != nil {
		return err
	}
	// SetFileSecurityW is path based. Check its name against the retained opened
	// identity immediately around the call. This is the existing cooperating-
	// writer boundary, not a compare-and-swap against a hostile parent directory.
	if err := verifyConfigReplacementTargetPath(path, beforeInfo); err != nil {
		return err
	}
	result, _, callErr := setConfigReplacementTargetSecurity.Call(uintptr(unsafe.Pointer(name)),
		uintptr(windows.DACL_SECURITY_INFORMATION), uintptr(unsafe.Pointer(copySD)))
	runtime.KeepAlive(name)
	runtime.KeepAlive(copySD)
	runtime.KeepAlive(beforeSD)
	pathErr := verifyConfigReplacementTargetPath(path, beforeInfo)
	if result == 0 {
		if callErr == nil || callErr == syscall.Errno(0) {
			callErr = syscall.EINVAL
		}
		return errors.Join(callErr, pathErr)
	}
	if pathErr != nil {
		return pathErr
	}
	// An unexpected native change is not normalized or restored over a possibly
	// changed object. Return an error and let the existing recovery barrier hold.
	for _, handle := range []windows.Handle{readHandle, securityHandle} {
		afterInfo, err := configFileInfo(handle)
		if err != nil {
			return err
		}
		afterSD, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, information)
		if err != nil {
			return err
		}
		after, err := replacementStageSecurityFor(afterSD)
		if err != nil {
			return err
		}
		if !replacementStageMetadataEqual(beforeInfo, afterInfo) || !reflect.DeepEqual(before, after) {
			return errConfigReplacementAccess
		}
	}
	return nil
}

func configReplacementTargetHasInheritedACE(policy replacementStageSecurity) bool {
	for _, ace := range policy.aces {
		if len(ace) > 1 && ace[1]&windows.INHERITED_ACE != 0 {
			return true
		}
	}
	return false
}

func verifyConfigReplacementTargetPath(path string, before windows.ByHandleFileInformation) (err error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, windows.CloseHandle(handle)) }()
	current, err := configFileInfo(handle)
	if err != nil {
		return err
	}
	if !replacementStageMetadataEqual(before, current) {
		return errConfigReplacementAccess
	}
	return nil
}
