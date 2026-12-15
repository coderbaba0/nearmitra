package audioipc

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// SDDL may print the current user's numeric SID as an alias such as LA. Inspect
// the descriptor returned by Windows rather than treating its display text as
// identity. This test-only check also verifies the owner and exact ACE policy.
func pipeSecurityDescriptorError(sd *windows.SECURITY_DESCRIPTOR, sid string) error {
	if sd == nil || !sd.IsValid() {
		return fmt.Errorf("invalid security descriptor")
	}
	expected, err := windows.StringToSid(sid)
	if err != nil {
		return fmt.Errorf("expected SID: %w", err)
	}
	owner, defaulted, err := sd.Owner()
	if err != nil || defaulted || owner == nil || !owner.IsValid() || !owner.Equals(expected) {
		return fmt.Errorf("owner does not equal the expected user SID")
	}
	control, _, err := sd.Control()
	if err != nil || control&windows.SE_DACL_PRESENT == 0 || control&windows.SE_DACL_PROTECTED == 0 {
		return fmt.Errorf("DACL is absent or unprotected")
	}
	dacl, defaulted, err := sd.DACL()
	if err != nil || defaulted || dacl == nil || dacl.AceCount != 2 {
		return fmt.Errorf("DACL must contain exactly the two explicit policy entries")
	}
	network, err := windows.CreateWellKnownSid(windows.WinNetworkSid)
	if err != nil {
		return fmt.Errorf("network SID: %w", err)
	}
	entries := []struct {
		kind uint8
		sid  *windows.SID
	}{
		{windows.ACCESS_DENIED_ACE_TYPE, network},
		{windows.ACCESS_ALLOWED_ACE_TYPE, expected},
	}
	for index, want := range entries {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, uint32(index), &ace); err != nil || ace == nil {
			return fmt.Errorf("ACE %d could not be inspected", index)
		}
		if ace.Header.AceType != want.kind || ace.Header.AceFlags != 0 {
			return fmt.Errorf("ACE %d has an unexpected type, order or inheritance flag", index)
		}
		// Windows maps GA to FILE_ALL_ACCESS (0x001f01ff) on an actual pipe.
		const fileAllAccess windows.ACCESS_MASK = windows.STANDARD_RIGHTS_REQUIRED | windows.SYNCHRONIZE | 0x1ff
		if ace.Mask != windows.GENERIC_ALL && ace.Mask != fileAllAccess {
			return fmt.Errorf("ACE %d does not specify exactly full access", index)
		}
		// Basic allow and deny ACEs have the same Header/Mask/SidStart layout;
		// GetAce returns that layout for either type after the type check above.
		actual := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if !actual.IsValid() || int(ace.Header.AceSize) != int(unsafe.Offsetof(ace.SidStart))+actual.Len() || !actual.Equals(want.sid) {
			return fmt.Errorf("ACE %d does not contain exactly the expected SID", index)
		}
	}
	runtime.KeepAlive(sd)
	return nil
}

func TestPipeSecurityDescriptorWindowsSIDAlias(t *testing.T) {
	// Resolve Windows' local administrator alias in memory. An arbitrary domain
	// SID ending in RID 500 does not necessarily use this machine-local alias.
	// No account, pipe, filesystem permission or process identity is changed.
	sd, err := windows.SecurityDescriptorFromString("O:LAD:P(D;;GA;;;NU)(A;;GA;;;LA)")
	if err != nil {
		t.Fatal(err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !owner.IsValid() {
		t.Fatalf("local administrator alias did not resolve to a valid SID: %v", err)
	}
	sid := owner.String()
	if !strings.HasPrefix(sid, "S-1-5-21-") || !strings.HasSuffix(sid, "-500") {
		t.Fatalf("local administrator alias has unexpected numeric SID: %s", sid)
	}
	text := sd.String()
	if !strings.Contains(text, ";;;LA)") || strings.Contains(text, ";;;"+sid+")") {
		t.Fatalf("fixture did not exercise Windows SID alias formatting: %s", text)
	}
	if err := pipeSecurityDescriptorError(sd, sid); err != nil {
		t.Fatalf("numeric SID was rejected after Windows alias formatting: %v; %s", err, text)
	}
	t.Logf("in-memory local administrator alias retains binary identity: %s", text)
}

func TestPipeSecurityDescriptorSemantics(t *testing.T) {
	const sid = "S-1-5-21-111111111-222222222-333333333-1001"
	const other = "S-1-5-21-111111111-222222222-333333333-1002"
	owner := "O:" + sid
	deny := "(D;;GA;;;NU)"
	allow := "(A;;GA;;;" + sid + ")"
	cases := []struct {
		name, sddl string
		valid      bool
	}{
		{"numeric_generic_all", owner + "D:P" + deny + allow, true},
		{"mapped_file_all_access", owner + "D:P(D;;FA;;;NU)(A;;FA;;;" + sid + ")", true},
		{"wrong_owner", "O:SYD:P" + deny + allow, false},
		{"wrong_user_allow", owner + "D:P" + deny + "(A;;GA;;;" + other + ")", false},
		{"administrators_allow", owner + "D:P" + deny + "(A;;GA;;;BA)", false},
		{"everyone_allow", owner + "D:P" + deny + "(A;;GA;;;WD)", false},
		{"network_allow", owner + "D:P" + deny + "(A;;GA;;;NU)", false},
		{"additional_administrators_allow", owner + "D:P" + deny + allow + "(A;;GA;;;BA)", false},
		{"additional_everyone_allow", owner + "D:P" + deny + allow + "(A;;GA;;;WD)", false},
		{"additional_network_allow", owner + "D:P" + deny + allow + "(A;;GA;;;NU)", false},
		{"missing_network_deny", owner + "D:P" + allow, false},
		{"wrong_deny_identity", owner + "D:P(D;;GA;;;WD)" + allow, false},
		{"reversed_ace_order", owner + "D:P" + allow + deny, false},
		{"deny_instead_of_user_allow", owner + "D:P" + deny + "(D;;GA;;;" + sid + ")", false},
		{"unprotected_dacl", owner + "D:" + deny + allow, false},
		{"absent_dacl", owner, false},
		{"null_dacl", owner + "D:NO_ACCESS_CONTROL", false},
		{"empty_dacl", owner + "D:P", false},
		{"wrong_user_mask", owner + "D:P" + deny + "(A;;GR;;;" + sid + ")", false},
		{"wrong_network_mask", owner + "D:P(D;;GR;;;NU)" + allow, false},
		{"extra_user_mask", owner + "D:P" + deny + "(A;;0x101f01ff;;;" + sid + ")", false},
		{"inherited_user_allow", owner + "D:P" + deny + "(A;ID;GA;;;" + sid + ")", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			sd, err := windows.SecurityDescriptorFromString(test.sddl)
			if err != nil {
				t.Fatalf("invalid test fixture: %v", err)
			}
			err = pipeSecurityDescriptorError(sd, sid)
			if (err == nil) != test.valid {
				t.Fatalf("policy accepted=%t, want %t: %v; %s", err == nil, test.valid, err, sd.String())
			}
		})
	}
}
