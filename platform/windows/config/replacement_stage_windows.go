//go:build windows

package config

import (
	"bytes"
	"encoding/binary"
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var errConfigReplacementAccess = errors.New("settings replacement stage access could not be preserved")

// Protect only a completed, unpublished replacement stage. ReplaceFile copies
// the target's original DACL onto this object; protecting its current DACL avoids
// merging the same inherited grants into its existing unprotected ACL again.
// The target, parent, permanent lock and recovery marker are never modified here.
func protectConfigReplacementStage(path string) (err error) {
	if err := localConfigPath(path); err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Request data-read access as ReplaceFile itself does: security-only opens
	// are exempt from the data-sharing checks and would not establish exclusive
	// ownership against an already-open payload reader.
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.WRITE_DAC,
		0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, windows.CloseHandle(handle)) }()
	beforeInfo, err := configFileInfo(handle)
	if err != nil {
		return err
	}
	const information = windows.OWNER_SECURITY_INFORMATION | windows.GROUP_SECURITY_INFORMATION | windows.DACL_SECURITY_INFORMATION
	beforeSD, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, information)
	if err != nil {
		return err
	}
	before, err := replacementStageSecurityFor(beforeSD)
	if err != nil {
		return err
	}
	if before.control&windows.SE_DACL_PROTECTED != 0 {
		return nil
	}
	// An absent DACL cannot be preserved by a DACL_SECURITY_INFORMATION write.
	// A present null DACL is distinct and is retained exactly as null.
	if before.control&windows.SE_DACL_PRESENT == 0 {
		return errConfigReplacementAccess
	}
	dacl, _, err := beforeSD.DACL()
	if err != nil {
		return err
	}
	err = windows.SetSecurityInfo(handle, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, dacl, nil)
	runtime.KeepAlive(beforeSD)
	if err != nil {
		return err
	}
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
	if !replacementStageMetadataEqual(beforeInfo, afterInfo) || !replacementStageSecurityPreserved(before, after) {
		return errConfigReplacementAccess
	}
	return nil
}

// Security updates may change the object's security-change time. They must not
// change its identity, payload extent, file attributes, creation or last-write
// metadata. Last-access time is deliberately not a publication invariant.
func replacementStageMetadataEqual(before, after windows.ByHandleFileInformation) bool {
	return before.VolumeSerialNumber == after.VolumeSerialNumber &&
		before.FileIndexHigh == after.FileIndexHigh && before.FileIndexLow == after.FileIndexLow &&
		before.NumberOfLinks == after.NumberOfLinks && before.FileAttributes == after.FileAttributes &&
		before.FileSizeHigh == after.FileSizeHigh && before.FileSizeLow == after.FileSizeLow &&
		before.CreationTime == after.CreationTime && before.LastWriteTime == after.LastWriteTime
}

type replacementStageSecurity struct {
	control                        windows.SECURITY_DESCRIPTOR_CONTROL
	revision                       uint32
	owner, group                   string
	ownerDefaulted, groupDefaulted bool
	daclDefaulted                  bool
	nullDACL                       bool
	aclRevision                    byte
	aces                           [][]byte
}

func replacementStageSecurityFor(sd *windows.SECURITY_DESCRIPTOR) (policy replacementStageSecurity, err error) {
	if sd == nil || !sd.IsValid() {
		return policy, errConfigReplacementAccess
	}
	policy.control, policy.revision, err = sd.Control()
	if err != nil {
		return policy, err
	}
	owner, ownerDefaulted, err := sd.Owner()
	if err != nil || owner == nil || !owner.IsValid() {
		return policy, errConfigReplacementAccess
	}
	group, groupDefaulted, err := sd.Group()
	if err != nil || group == nil || !group.IsValid() {
		return policy, errConfigReplacementAccess
	}
	policy.owner, policy.group = owner.String(), group.String()
	policy.ownerDefaulted, policy.groupDefaulted = ownerDefaulted, groupDefaulted
	if policy.control&windows.SE_DACL_PRESENT == 0 {
		return policy, nil
	}
	dacl, defaulted, err := sd.DACL()
	if err != nil {
		return policy, err
	}
	policy.daclDefaulted = defaulted
	policy.nullDACL = dacl == nil
	if dacl == nil {
		return policy, nil
	}
	header := unsafe.Slice((*byte)(unsafe.Pointer(dacl)), 8)
	aclSize := int(binary.LittleEndian.Uint16(header[2:4]))
	if aclSize < 8 {
		return policy, errConfigReplacementAccess
	}
	policy.aclRevision = header[0]
	for index := uint32(0); index < uint32(dacl.AceCount); index++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(dacl, index, &ace) != nil || ace == nil {
			return policy, errConfigReplacementAccess
		}
		size := int(ace.Header.AceSize)
		base, address := uintptr(unsafe.Pointer(dacl)), uintptr(unsafe.Pointer(ace))
		if address < base {
			return policy, errConfigReplacementAccess
		}
		offset := address - base
		if size < int(unsafe.Sizeof(windows.ACE_HEADER{})) || offset < 8 || offset > uintptr(aclSize) || size > aclSize-int(offset) {
			return policy, errConfigReplacementAccess
		}
		policy.aces = append(policy.aces, bytes.Clone(unsafe.Slice((*byte)(unsafe.Pointer(ace)), size)))
	}
	runtime.KeepAlive(sd)
	return policy, nil
}

// Temporary protection may clear inherited markers without changing any ordered
// grant or denial. No new marker, other flag, SID, mask, entry or ordering change
// is accepted. The published target must separately retain its original DACL.
func replacementStageSecurityPreserved(before, after replacementStageSecurity) bool {
	const controls = windows.SE_DACL_PRESENT | windows.SE_DACL_DEFAULTED | windows.SE_DACL_AUTO_INHERIT_REQ | windows.SE_DACL_PROTECTED
	if after.control&controls != (before.control|windows.SE_DACL_PROTECTED)&controls ||
		before.revision != after.revision || before.owner != after.owner || before.group != after.group ||
		before.ownerDefaulted != after.ownerDefaulted || before.groupDefaulted != after.groupDefaulted ||
		before.daclDefaulted != after.daclDefaulted || before.nullDACL != after.nullDACL ||
		before.aclRevision != after.aclRevision || len(before.aces) != len(after.aces) {
		return false
	}
	for index, prior := range before.aces {
		current := after.aces[index]
		if len(prior) != len(current) {
			return false
		}
		for offset, value := range prior {
			if offset == 1 && current[offset] == value&^windows.INHERITED_ACE {
				continue
			}
			if current[offset] != value {
				return false
			}
		}
	}
	return true
}
