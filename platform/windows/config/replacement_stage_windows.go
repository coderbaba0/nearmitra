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

var errConfigReplacementAccess = errors.New("settings replacement access could not be preserved")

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
