//go:build windows

package config

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Diagnose the native boundary using a deterministic legacy inherited ACL. Each
// descriptor variant remains subject to the same exact policy and owner/group
// assertions before any payload is written. The variants are experiments, not
// production permission changes or accepted fixes for a failed assertion.
func TestNativeConfigStagePreservesInheritedAccessBeforePayload(t *testing.T) {
	for _, fixture := range []string{"natural", "legacy"} {
		for _, variant := range []string{"captured", "cloned_auto_inherited", "cloned_dacl_only", "cloned_full_principals"} {
			passed := t.Run(fixture+"/"+variant, func(t *testing.T) {
				var path string
				var before diskTarget
				var err error
				if fixture == "legacy" {
					path, before = nativeLegacyStagingFixture(t)
				} else {
					path, _ = nativeSettingsFixture(t)
					before, err = (nativeDiskOps{}).inspect(path)
					if err != nil || !before.exists {
						t.Fatal("cannot inspect the natural inherited-access staging fixture")
					}
				}
				beforePrincipals := nativeTargetPrincipals(t, path, before)
				security := before.security
				var ownerCopy, groupCopy *windows.SID
				switch variant {
				case "cloned_auto_inherited":
					security, err = before.security.ToAbsolute()
					if err != nil || security.SetControl(windows.SE_DACL_AUTO_INHERITED, windows.SE_DACL_AUTO_INHERITED) != nil {
						t.Fatal("cannot prepare independent auto-inherited descriptor experiment")
					}
				case "cloned_dacl_only":
					control, _, controlErr := before.security.Control()
					dacl, defaulted, daclErr := before.security.DACL()
					security, err = windows.NewSecurityDescriptor()
					if controlErr != nil || daclErr != nil || err != nil || security.SetDACL(dacl, control&windows.SE_DACL_PRESENT != 0, defaulted) != nil {
						t.Fatal("cannot prepare independent DACL-only descriptor experiment")
					}
					const controls = windows.SE_DACL_PROTECTED | windows.SE_DACL_AUTO_INHERIT_REQ | windows.SE_DACL_AUTO_INHERITED
					if security.SetControl(controls, control&controls) != nil {
						t.Fatal("cannot retain captured DACL control bits in descriptor experiment")
					}
				case "cloned_full_principals":
					security, err = before.security.ToAbsolute()
					if err != nil {
						t.Fatal("cannot prepare independent full-principal descriptor experiment")
					}
					ownerCopy, err = windows.StringToSid(beforePrincipals.Owner)
					if err != nil {
						t.Fatal("cannot copy the captured numeric owner SID")
					}
					groupCopy, err = windows.StringToSid(beforePrincipals.Group)
					if err != nil || security.SetOwner(ownerCopy, beforePrincipals.OwnerDefaulted) != nil || security.SetGroup(groupCopy, beforePrincipals.GroupDefaulted) != nil {
						t.Fatal("cannot retain the exact captured owner/group in descriptor experiment")
					}
				}
				if nativeAccessSignature(security) != nativeAccessSignature(before.security) {
					t.Fatal("descriptor experiment changed the captured DACL policy")
				}
				stagePath := filepath.Join(filepath.Dir(path), "native-staging-acl.tmp")
				backupPath := filepath.Join(filepath.Dir(path), "native-staging-acl.bak")
				stage, err := (nativeDiskOps{}).create(stagePath, security)
				runtime.KeepAlive(before.security)
				runtime.KeepAlive(ownerCopy)
				runtime.KeepAlive(groupCopy)
				if err != nil {
					t.Fatal("native empty-stage creation failed")
				}
				closed := false
				defer func() {
					if !closed && stage.Close() != nil {
						t.Error("cannot close the owned native staging fixture")
					}
				}()
				file, ok := stage.(*os.File)
				if !ok {
					t.Fatal("native stage did not retain its actual file handle")
				}
				handle := windows.Handle(file.Fd())
				info, infoErr := configFileInfo(handle)
				stagedSecurity, securityErr := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
				if infoErr != nil || securityErr != nil {
					t.Fatal("cannot inspect the actual native empty stage")
				}
				size := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
				stagePrincipals := nativeHandlePrincipals(t, handle)
				if size != 0 || nativeAccessSignature(stagedSecurity) != nativeAccessSignature(before.security) || stagePrincipals != beforePrincipals {
					logNativeAccessDifference(t, before.security, stagedSecurity)
					t.Logf("empty-stage diagnostic: bytes=%d beforePrincipals=%+v stagePrincipals=%+v", size, beforePrincipals, stagePrincipals)
					t.Fatal("native stage changed inherited access or owner/group before payload")
				}
				next := []byte(`{"device_id":"native-staging-fixture","theme_mode":"light"}`)
				written, writeErr := stage.Write(next)
				syncErr := stage.Sync()
				closeErr := stage.Close()
				closed = true
				if writeErr != nil || written != len(next) || syncErr != nil || closeErr != nil {
					t.Fatal("cannot complete the owned native staging payload")
				}
				if err := (nativeDiskOps{}).replace(path, stagePath, backupPath); err != nil {
					t.Fatal("native staging fixture replacement failed")
				}
				after, err := (nativeDiskOps{}).inspect(path)
				if err != nil || !after.exists || !bytes.Equal(after.data, next) || after.identity == before.identity {
					t.Fatal("native staging fixture did not publish a distinct complete file")
				}
				if nativeAccessSignature(after.security) != nativeAccessSignature(before.security) {
					logNativeAccessDifference(t, before.security, after.security)
					t.Fatal("native replacement changed the captured inherited DACL")
				}
				if nativeTargetPrincipals(t, path, after) != beforePrincipals {
					t.Fatal("native staging replacement changed the captured owner/group")
				}
			})
			t.Logf("native staging diagnostic: fixture=%s variant=%s strictAllPhasesPassed=%t", fixture, variant, passed)
		}
	}
}

// SetFileSecurityW is used only to construct generated legacy metadata. It is
// not a proposed production ACL update mechanism. Establish the exact observed
// precondition instead of depending on a hosted image's current TEMP directory.
func nativeLegacyStagingFixture(t *testing.T) (string, diskTarget) {
	t.Helper()
	parent := t.TempDir()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal("cannot identify the synthetic staging fixture user")
	}
	sid := user.User.Sid.String()
	parentSecurity := nativeTestDescriptor(t, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;"+sid+")")
	parentDACL, _, err := parentSecurity.DACL()
	if err != nil || windows.SetNamedSecurityInfo(parent, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, parentDACL, nil) != nil {
		t.Fatal("cannot prepare the owned inheritable staging fixture parent")
	}
	runtime.KeepAlive(parentSecurity)
	path := filepath.Join(parent, "native-legacy-staging.json")
	if os.WriteFile(path, []byte(`{"device_id":"native-staging-fixture","theme_mode":"dark"}`), 0600) != nil {
		t.Fatal("cannot prepare the ordinary staging target")
	}
	initial, err := (nativeDiskOps{}).inspect(path)
	if err != nil || !initial.exists {
		t.Fatal("cannot inspect the initial staging target")
	}
	initialPrincipals := nativeTargetPrincipals(t, path, initial)
	legacy, err := initial.security.ToAbsolute()
	if err != nil || legacy.SetControl(windows.SE_DACL_AUTO_INHERITED|windows.SE_DACL_AUTO_INHERIT_REQ, 0) != nil {
		t.Fatal("cannot prepare the independent legacy descriptor")
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot encode the owned legacy staging fixture path")
	}
	setLegacySecurity := windows.NewLazySystemDLL("advapi32.dll").NewProc("SetFileSecurityW")
	if setLegacySecurity.Find() != nil {
		t.Fatal("native legacy fixture setup API is unavailable")
	}
	result, _, _ := setLegacySecurity.Call(uintptr(unsafe.Pointer(name)), uintptr(windows.DACL_SECURITY_INFORMATION), uintptr(unsafe.Pointer(legacy)))
	runtime.KeepAlive(name)
	runtime.KeepAlive(legacy)
	if result == 0 {
		t.Fatal("cannot establish the generated legacy inherited DACL")
	}
	before, err := (nativeDiskOps{}).inspect(path)
	if err != nil || !before.exists || before.identity != initial.identity {
		t.Fatal("legacy fixture preparation changed the target identity")
	}
	control, revision, err := before.security.Control()
	expected := nativeTestDescriptor(t, "D:(A;ID;FA;;;SY)(A;ID;FA;;;BA)(A;ID;FA;;;"+sid+")")
	if err != nil || uint16(control) != 0x8004 || revision != 1 || nativeAccessSignature(before.security) != nativeAccessSignature(expected) {
		logNativeAccessDifference(t, expected, before.security)
		t.Fatal("legacy staging fixture lacks the exact three inherited entries with AI/AR clear")
	}
	if nativeTargetPrincipals(t, path, before) != initialPrincipals {
		t.Fatal("legacy staging fixture preparation changed owner/group")
	}
	return path, before
}
