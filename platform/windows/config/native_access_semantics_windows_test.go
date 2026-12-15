//go:build windows

package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// GetSecurityInfo(DACL_SECURITY_INFORMATION) may include incidental owner/group
// fields. Compare the requested DACL, not the full descriptor's SDDL display.
// Preserve every policy bit and ACE byte; AI alone remains the pre-existing
// creation/replacement bookkeeping exception.
type nativeDACLPolicy struct {
	Control     windows.SECURITY_DESCRIPTOR_CONTROL
	Revision    uint32
	State       string
	Defaulted   bool
	ACLRevision byte
	ACEs        [][]byte
}

func nativeDACLPolicyFor(sd *windows.SECURITY_DESCRIPTOR) nativeDACLPolicy {
	if sd == nil || !sd.IsValid() {
		panic("invalid native test security descriptor")
	}
	control, revision, err := sd.Control()
	if err != nil {
		panic("cannot inspect native test security descriptor control")
	}
	const bits = windows.SE_DACL_PRESENT | windows.SE_DACL_DEFAULTED | windows.SE_DACL_AUTO_INHERIT_REQ | windows.SE_DACL_PROTECTED
	policy := nativeDACLPolicy{Control: control & bits, Revision: revision, State: "absent"}
	if control&windows.SE_DACL_PRESENT == 0 {
		return policy
	}
	dacl, defaulted, err := sd.DACL()
	if err != nil {
		panic("cannot inspect native test DACL")
	}
	policy.Defaulted = defaulted
	policy.State = "null"
	if dacl == nil {
		return policy
	}
	header := unsafe.Slice((*byte)(unsafe.Pointer(dacl)), 8)
	aclSize := int(binary.LittleEndian.Uint16(header[2:4]))
	if aclSize < 8 {
		panic("invalid native test ACL size")
	}
	policy.State = "acl"
	policy.ACLRevision = header[0]
	for index := uint32(0); index < uint32(dacl.AceCount); index++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(dacl, index, &ace) != nil || ace == nil {
			panic("cannot inspect native test ACE")
		}
		size := int(ace.Header.AceSize)
		offset := uintptr(unsafe.Pointer(ace)) - uintptr(unsafe.Pointer(dacl))
		if size < int(unsafe.Sizeof(windows.ACE_HEADER{})) || offset < 8 || offset+uintptr(size) > uintptr(aclSize) {
			panic("invalid native test ACE bounds")
		}
		policy.ACEs = append(policy.ACEs, bytes.Clone(unsafe.Slice((*byte)(unsafe.Pointer(ace)), size)))
	}
	runtime.KeepAlive(sd)
	return policy
}

func nativeDACLSignature(sd *windows.SECURITY_DESCRIPTOR) string {
	encoded, err := json.Marshal(nativeDACLPolicyFor(sd))
	if err != nil {
		panic("cannot encode native test DACL policy")
	}
	return string(encoded)
}

// A name-less old file can materialize inherited ACEs as explicit entries when
// its last backup name is deleted. Only the same held object's verified zero
// link state permits clearing INHERITED_ACE, never adding it or changing any
// other flag, byte, entry, order or descriptor policy.
func nativeHeldAccessEqual(before, after *windows.SECURITY_DESCRIPTOR, links uint32) bool {
	want, got := nativeDACLPolicyFor(before), nativeDACLPolicyFor(after)
	if links == 0 && len(want.ACEs) == len(got.ACEs) {
		for index := range want.ACEs {
			oldFlags, newFlags := want.ACEs[index][1], got.ACEs[index][1]
			if oldFlags&windows.INHERITED_ACE != 0 && newFlags == oldFlags&^windows.INHERITED_ACE {
				want.ACEs[index][1] = newFlags
			}
		}
	}
	return reflect.DeepEqual(want, got)
}

type nativeAccessPrincipals struct {
	Owner, Group                   string
	OwnerDefaulted, GroupDefaulted bool
}

func nativePrincipalsFor(sd *windows.SECURITY_DESCRIPTOR) (nativeAccessPrincipals, error) {
	if sd == nil || !sd.IsValid() {
		return nativeAccessPrincipals{}, fmt.Errorf("invalid native test principal descriptor")
	}
	owner, ownerDefaulted, err := sd.Owner()
	if err != nil || owner == nil || !owner.IsValid() {
		return nativeAccessPrincipals{}, fmt.Errorf("native test owner unavailable")
	}
	group, groupDefaulted, err := sd.Group()
	if err != nil || group == nil || !group.IsValid() {
		return nativeAccessPrincipals{}, fmt.Errorf("native test primary group unavailable")
	}
	principals := nativeAccessPrincipals{owner.String(), group.String(), ownerDefaulted, groupDefaulted}
	runtime.KeepAlive(sd)
	return principals, nil
}

func nativeHandlePrincipals(t *testing.T, handle windows.Handle) nativeAccessPrincipals {
	t.Helper()
	sd, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal("cannot inspect synthetic opened-object owner/group")
	}
	principals, err := nativePrincipalsFor(sd)
	if err != nil {
		t.Fatal(err)
	}
	return principals
}

func nativeTargetPrincipals(t *testing.T, path string, target diskTarget) nativeAccessPrincipals {
	t.Helper()
	if !target.exists {
		t.Fatal("cannot inspect owner/group of a nonexistent synthetic target")
	}
	file, err := openConfigReadFile(path, configSnapshotSharing)
	if err != nil {
		t.Fatal("cannot open synthetic target owner/group snapshot")
	}
	defer func() {
		if file.Close() != nil {
			t.Error("cannot close synthetic target owner/group snapshot")
		}
	}()
	handle := windows.Handle(file.Fd())
	info, err := configFileInfo(handle)
	identity := diskIdentity{info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow}
	if err != nil || identity != target.identity {
		t.Fatal("owner/group snapshot does not describe the expected opened file identity")
	}
	return nativeHandlePrincipals(t, handle)
}

func nativeTestDescriptor(t *testing.T, sddl string) *windows.SECURITY_DESCRIPTOR {
	t.Helper()
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		t.Fatalf("invalid synthetic descriptor: %v", err)
	}
	return sd
}

func TestNativeAccessSignatureExcludesIncidentalDescriptorPrincipals(t *testing.T) {
	const entries = "(A;ID;FA;;;SY)(A;ID;FA;;;BA)(A;ID;FA;;;OW)"
	before := nativeTestDescriptor(t, "O:S-1-5-21-111-222-333-1001G:S-1-5-21-111-222-333-513D:"+entries)
	after := nativeTestDescriptor(t, "D:AI"+entries)
	legacy := func(sd *windows.SECURITY_DESCRIPTOR) string {
		header, entries, found := strings.Cut(sd.String(), "(")
		header = strings.ReplaceAll(header, "AI", "")
		if !found {
			return header
		}
		return header + "(" + entries
	}
	if legacy(before) == legacy(after) {
		t.Fatal("fixture did not reproduce the old incidental-owner/group comparison failure")
	}
	if nativeAccessSignature(before) != nativeAccessSignature(after) {
		t.Fatal("unchanged requested DACL rejected because nonrequested descriptor fields differed")
	}
}

func TestNativeAccessPolicyRejectsPermissionAndControlChanges(t *testing.T) {
	const entries = "(D;ID;FR;;;NU)(A;ID;FA;;;OW)(A;ID;FR;;;SY)"
	base := nativeTestDescriptor(t, "D:PAI"+entries)
	cases := []struct{ name, sddl string }{
		{"absent", "O:SY"},
		{"null", "D:NO_ACCESS_CONTROL"},
		{"empty", "D:P"},
		{"unprotected", "D:AI" + entries},
		{"auto_inherit_request", "D:PARAI" + entries},
		{"changed_mask", "D:P(D;ID;FR;;;NU)(A;ID;FR;;;OW)(A;ID;FR;;;SY)"},
		{"changed_sid", "D:P(D;ID;FR;;;NU)(A;ID;FA;;;WD)(A;ID;FR;;;SY)"},
		{"changed_type", "D:P(D;ID;FR;;;NU)(D;ID;FA;;;OW)(A;ID;FR;;;SY)"},
		{"reordered", "D:P(A;ID;FA;;;OW)(D;ID;FR;;;NU)(A;ID;FR;;;SY)"},
		{"added_entry", "D:P" + entries + "(A;;FA;;;WD)"},
		{"removed_entry", "D:P(D;ID;FR;;;NU)(A;ID;FA;;;OW)"},
		{"changed_inherited_marker", "D:P(D;;FR;;;NU)(A;;FA;;;OW)(A;;FR;;;SY)"},
		{"changed_other_flag", "D:P(D;ID;FR;;;NU)(A;OIID;FA;;;OW)(A;ID;FR;;;SY)"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			candidate := nativeTestDescriptor(t, test.sddl)
			if nativeAccessSignature(base) == nativeAccessSignature(candidate) || nativeHeldAccessEqual(base, candidate, 1) {
				t.Fatal("changed linked/published DACL policy was accepted")
			}
		})
	}
	t.Run("defaulted", func(t *testing.T) {
		candidate, err := base.ToAbsolute()
		if err != nil {
			t.Fatal(err)
		}
		dacl, _, err := candidate.DACL()
		if err != nil || candidate.SetDACL(dacl, true, true) != nil {
			t.Fatal("cannot prepare synthetic defaulted DACL")
		}
		if nativeAccessSignature(base) == nativeAccessSignature(candidate) {
			t.Fatal("changed DACL defaulted state accepted")
		}
	})
	t.Run("acl_revision", func(t *testing.T) {
		candidate := nativeTestDescriptor(t, "D:PAI"+entries)
		dacl, _, err := candidate.DACL()
		if err != nil {
			t.Fatal(err)
		}
		*(*byte)(unsafe.Pointer(dacl)) = 4
		if nativeAccessSignature(base) == nativeAccessSignature(candidate) {
			t.Fatal("changed ACL revision accepted")
		}
	})
}

func TestNativeHeldAccessOnlyClearsInheritedMarkerAfterLastUnlink(t *testing.T) {
	before := nativeTestDescriptor(t, "D:(A;ID;FA;;;SY)(A;ID;FA;;;OW)")
	cleared := nativeTestDescriptor(t, "D:(A;;FA;;;SY)(A;;FA;;;OW)")
	if nativeHeldAccessEqual(before, cleared, 1) || !nativeHeldAccessEqual(before, cleared, 0) || !nativeHeldAccessEqual(before, before, 0) {
		t.Fatal("inherited-marker exception did not require a zero-link old object")
	}
	if nativeHeldAccessEqual(cleared, before, 0) {
		t.Fatal("new inherited markers accepted on an unlinked old object")
	}
	for _, sddl := range []string{
		"D:(A;;FR;;;SY)(A;;FA;;;OW)",
		"D:(A;;FA;;;SY)(A;;FA;;;WD)",
		"D:(A;OI;FA;;;SY)(A;;FA;;;OW)",
		"D:(A;;FA;;;OW)(A;;FA;;;SY)",
		"D:(A;;FA;;;SY)(A;;FA;;;OW)(A;;FA;;;WD)",
		"D:(A;;FA;;;SY)",
		"D:P(A;;FA;;;SY)(A;;FA;;;OW)",
	} {
		if nativeHeldAccessEqual(before, nativeTestDescriptor(t, sddl), 0) {
			t.Fatal("zero-link exception accepted a changed access policy")
		}
	}
}

func TestNativeAccessPrincipalComparisonRejectsChangedOwnerOrGroup(t *testing.T) {
	const owner = "S-1-5-21-111-222-333-1001"
	const group = "S-1-5-21-111-222-333-513"
	base := nativeTestDescriptor(t, "O:"+owner+"G:"+group+"D:P(A;;FA;;;OW)")
	want, err := nativePrincipalsFor(base)
	if err != nil {
		t.Fatal(err)
	}
	for _, sddl := range []string{
		"O:S-1-5-21-111-222-333-1002G:" + group + "D:P(A;;FA;;;OW)",
		"O:" + owner + "G:S-1-5-21-111-222-333-514D:P(A;;FA;;;OW)",
	} {
		got, err := nativePrincipalsFor(nativeTestDescriptor(t, sddl))
		if err != nil || got == want {
			t.Fatal("changed owner/group SID did not fail exact principal comparison")
		}
	}
	for _, ownerDefaulted := range []bool{true, false} {
		candidate, err := base.ToAbsolute()
		if err != nil {
			t.Fatal(err)
		}
		if ownerDefaulted {
			sid, _, err := candidate.Owner()
			if err != nil || candidate.SetOwner(sid, true) != nil {
				t.Fatal("cannot prepare defaulted owner fixture")
			}
		} else {
			sid, _, err := candidate.Group()
			if err != nil || candidate.SetGroup(sid, true) != nil {
				t.Fatal("cannot prepare defaulted group fixture")
			}
		}
		got, err := nativePrincipalsFor(candidate)
		if err != nil || got == want {
			t.Fatal("changed owner/group defaulted state accepted")
		}
	}
}
