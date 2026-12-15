//go:build windows

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// This diagnostic compares inheritance mechanisms on generated files in the
// same untouched parent. Only the target_* and both_* experiments update their
// generated target's bookkeeping; they are not production repair proposals.
// Mandatory publication-policy assertions remain in the existing native tests.
func TestNativeConfigReplacementInheritanceMechanisms(t *testing.T) {
	parent := t.TempDir()
	parentSD, err := windows.GetNamedSecurityInfo(parent, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil || parentSD == nil {
		t.Fatal("cannot inspect the owned inheritance diagnostic parent")
	}
	parentControl, _, err := parentSD.Control()
	if err != nil {
		t.Fatal("cannot inspect owned parent inheritance controls")
	}
	parentJSON, err := json.Marshal(struct {
		Control uint16 `json:"control"`
		SDDL    string `json:"sddl"`
	}{uint16(parentControl), parentSD.String()})
	if err != nil || len(parentJSON) > 2048 {
		t.Fatal("owned parent inheritance diagnostic exceeds its bound")
	}
	t.Logf("native inheritance parent: %s", parentJSON)
	for _, variant := range []string{"raw_replace", "stage_dacl", "stage_unprotected", "target_dacl", "both_dacl", "target_file_security_ai"} {
		row := nativeInheritanceMechanismRow{Variant: variant}
		row.SafetyChecksPassed = t.Run(variant, func(t *testing.T) {
			target := filepath.Join(parent, variant+".json")
			stagePath := filepath.Join(parent, variant+".tmp")
			backupPath := filepath.Join(parent, variant+".bak")
			if os.WriteFile(target, []byte("public original inheritance fixture"), 0600) != nil {
				t.Fatal("cannot create the generated inheritance target")
			}
			before := replacementStageSnapshotAt(t, target)
			row.BeforeTargetControl = nativeInheritanceControl(t, before.security)
			row.BeforeTargetSDDL = before.security.String()
			row.BeforeOwner, row.BeforeGroup = before.principals.Owner, before.principals.Group
			row.BeforeACECount = len(nativeDACLPolicyFor(before.security).ACEs)
			stage, err := (nativeDiskOps{}).create(stagePath, before.security)
			if err != nil {
				t.Fatal("cannot create the generated inheritance stage")
			}
			closed := false
			defer func() {
				if !closed && stage.Close() != nil {
					t.Error("cannot close the generated inheritance stage")
				}
			}()
			file, ok := stage.(*os.File)
			if !ok {
				t.Fatal("inheritance diagnostic did not retain the actual stage handle")
			}
			handle := windows.Handle(file.Fd())
			info, infoErr := configFileInfo(handle)
			createdSD, securityErr := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
			if infoErr != nil || securityErr != nil || info.FileSizeHigh != 0 || info.FileSizeLow != 0 ||
				nativeAccessSignature(createdSD) != nativeAccessSignature(before.security) || nativeHandlePrincipals(t, handle) != before.principals {
				t.Fatal("generated empty stage changed policy or principals before payload")
			}
			row.CreatedStageControl = nativeInheritanceControl(t, createdSD)
			next := []byte("public complete inheritance replacement fixture")
			written, writeErr := stage.Write(next)
			syncErr := stage.Sync()
			closeErr := stage.Close()
			closed = true
			if written != len(next) || writeErr != nil || syncErr != nil || closeErr != nil {
				t.Fatal("cannot complete the generated inheritance stage")
			}
			stageBefore := replacementStageSnapshotAt(t, stagePath)
			if variant == "target_dacl" || variant == "both_dacl" {
				nativeInheritanceSetDACL(t, target, false)
			}
			if variant == "target_file_security_ai" {
				nativeInheritanceSetFileAI(t, target, before.security)
			}
			if variant == "stage_dacl" || variant == "both_dacl" {
				nativeInheritanceSetDACL(t, stagePath, false)
			}
			if variant == "stage_unprotected" {
				nativeInheritanceSetDACL(t, stagePath, true)
			}
			preparedTarget := replacementStageSnapshotAt(t, target)
			preparedStage := replacementStageSnapshotAt(t, stagePath)
			row.PreparedTargetControl = nativeInheritanceControl(t, preparedTarget.security)
			row.PreparedStageControl = nativeInheritanceControl(t, preparedStage.security)
			row.PreparedStageSDDL = preparedStage.security.String()
			if nativeAccessSignature(before.security) != nativeAccessSignature(preparedTarget.security) {
				logNativeAccessDifference(t, before.security, preparedTarget.security)
			}
			if nativeAccessSignature(stageBefore.security) != nativeAccessSignature(preparedStage.security) {
				logNativeAccessDifference(t, stageBefore.security, preparedStage.security)
			}
			// Native bookkeeping experiments must preserve exact ordered policy,
			// principals, bytes and metadata before any replacement is attempted.
			assertReplacementStageUnchanged(t, before, preparedTarget)
			assertReplacementStageUnchanged(t, stageBefore, preparedStage)
			row.PreparationExact = true
			row.ReplaceErrno = nativeInheritanceRawReplace(t, target, stagePath, backupPath)
			if row.ReplaceErrno != 0 {
				t.Fatal("raw native inheritance replacement failed")
			}
			after := replacementStageSnapshotAt(t, target)
			backup := replacementStageSnapshotAt(t, backupPath)
			row.FinalControl = nativeInheritanceControl(t, after.security)
			row.FinalACECount = len(nativeDACLPolicyFor(after.security).ACEs)
			row.AfterOwner, row.AfterGroup = after.principals.Owner, after.principals.Group
			row.FinalPolicyExact = nativeAccessSignature(before.security) == nativeAccessSignature(after.security)
			row.FinalPrincipalsExact = before.principals == after.principals
			row.FinalCreationExact = before.info.CreationTime == after.info.CreationTime
			row.FinalPayloadExact = bytes.Equal(after.data, next)
			row.FinalIdentityIsStage = nativeInheritanceIdentityEqual(stageBefore.info, after.info)
			row.BackupPayloadExact = bytes.Equal(backup.data, before.data)
			row.BackupIdentityOriginal = nativeInheritanceIdentityEqual(before.info, backup.info)
			row.BackupPolicyExact = nativeAccessSignature(before.security) == nativeAccessSignature(backup.security)
			row.BackupPrincipalsExact = before.principals == backup.principals
			if !row.FinalPrincipalsExact || !row.FinalCreationExact || !row.FinalPayloadExact ||
				!row.FinalIdentityIsStage || !row.BackupPayloadExact || !row.BackupIdentityOriginal ||
				!row.BackupPrincipalsExact {
				t.Fatal("inheritance diagnostic changed required native bytes, identity, principals or metadata")
			}
			// Final drift is an observed diagnostic result, not a weakened
			// production acceptance criterion or a substitute for strict tests.
		})
		encoded, err := json.Marshal(row)
		if err != nil || len(encoded) > 2048 {
			t.Fatal("native inheritance mechanism diagnostic exceeds its bound")
		}
		t.Logf("native inheritance mechanism: %s", encoded)
	}
	afterParent, err := windows.GetNamedSecurityInfo(parent, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil || afterParent == nil || parentSD.String() != afterParent.String() {
		t.Fatal("inheritance experiments changed the owned parent security")
	}
}

type nativeInheritanceMechanismRow struct {
	Variant                string `json:"variant"`
	SafetyChecksPassed     bool   `json:"safetyChecksPassed"`
	PreparationExact       bool   `json:"preparationExact"`
	BeforeTargetControl    uint16 `json:"beforeTargetControl"`
	CreatedStageControl    uint16 `json:"createdStageControl"`
	PreparedTargetControl  uint16 `json:"preparedTargetControl"`
	PreparedStageControl   uint16 `json:"preparedStageControl"`
	FinalControl           uint16 `json:"finalControl"`
	BeforeACECount         int    `json:"beforeACECount"`
	FinalACECount          int    `json:"finalACECount"`
	ReplaceErrno           uint32 `json:"replaceErrno"`
	BeforeTargetSDDL       string `json:"beforeTargetSDDL"`
	PreparedStageSDDL      string `json:"preparedStageSDDL"`
	BeforeOwner            string `json:"beforeOwner"`
	BeforeGroup            string `json:"beforeGroup"`
	AfterOwner             string `json:"afterOwner"`
	AfterGroup             string `json:"afterGroup"`
	FinalPolicyExact       bool   `json:"finalPolicyExact"`
	FinalPrincipalsExact   bool   `json:"finalPrincipalsExact"`
	FinalCreationExact     bool   `json:"finalCreationExact"`
	FinalPayloadExact      bool   `json:"finalPayloadExact"`
	FinalIdentityIsStage   bool   `json:"finalIdentityIsStage"`
	BackupPayloadExact     bool   `json:"backupPayloadExact"`
	BackupIdentityOriginal bool   `json:"backupIdentityOriginal"`
	BackupPolicyExact      bool   `json:"backupPolicyExact"`
	BackupPrincipalsExact  bool   `json:"backupPrincipalsExact"`
}

func nativeInheritanceControl(t *testing.T, sd *windows.SECURITY_DESCRIPTOR) uint16 {
	t.Helper()
	control, _, err := sd.Control()
	if err != nil {
		t.Fatal("cannot inspect generated inheritance controls")
	}
	return uint16(control)
}

func nativeInheritanceSetDACL(t *testing.T, path string, explicitlyUnprotected bool) {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot encode generated inheritance experiment")
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.WRITE_DAC, 0,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		t.Fatal("cannot own the generated inheritance experiment")
	}
	defer func() {
		if windows.CloseHandle(handle) != nil {
			t.Error("cannot close the generated inheritance experiment")
		}
	}()
	if _, err := configFileInfo(handle); err != nil {
		t.Fatal("inheritance experiment is not an ordinary generated file")
	}
	sd, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal("cannot snapshot generated inheritance access")
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal("cannot inspect generated inheritance DACL")
	}
	flags := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION)
	if explicitlyUnprotected {
		flags |= windows.UNPROTECTED_DACL_SECURITY_INFORMATION
	}
	err = windows.SetSecurityInfo(handle, windows.SE_FILE_OBJECT, flags, nil, nil, dacl, nil)
	runtime.KeepAlive(sd)
	if err != nil {
		t.Fatal("generated inheritance DACL experiment failed")
	}
}

func nativeInheritanceSetFileAI(t *testing.T, path string, before *windows.SECURITY_DESCRIPTOR) {
	t.Helper()
	copy, err := before.ToAbsolute()
	if err != nil || copy.SetControl(windows.SE_DACL_AUTO_INHERITED, windows.SE_DACL_AUTO_INHERITED) != nil {
		t.Fatal("cannot copy generated inheritance bookkeeping")
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot encode generated legacy inheritance experiment")
	}
	setFileSecurity := windows.NewLazySystemDLL("advapi32.dll").NewProc("SetFileSecurityW")
	if setFileSecurity.Find() != nil {
		t.Fatal("generated legacy inheritance setup API unavailable")
	}
	result, _, callErr := setFileSecurity.Call(uintptr(unsafe.Pointer(name)),
		uintptr(windows.DACL_SECURITY_INFORMATION), uintptr(unsafe.Pointer(copy)))
	runtime.KeepAlive(name)
	runtime.KeepAlive(copy)
	if result == 0 {
		var errno syscall.Errno
		_ = errors.As(callErr, &errno)
		t.Fatalf("generated legacy inheritance setup failed; errno=%d", uint32(errno))
	}
}

func nativeInheritanceRawReplace(t *testing.T, target, stage, backup string) uint32 {
	t.Helper()
	if replaceConfigFile.Find() != nil {
		t.Fatal("raw native replacement API unavailable")
	}
	destination, destinationErr := windows.UTF16PtrFromString(target)
	source, sourceErr := windows.UTF16PtrFromString(stage)
	old, oldErr := windows.UTF16PtrFromString(backup)
	if destinationErr != nil || sourceErr != nil || oldErr != nil {
		t.Fatal("cannot encode generated raw replacement paths")
	}
	result, _, callErr := replaceConfigFile.Call(uintptr(unsafe.Pointer(destination)),
		uintptr(unsafe.Pointer(source)), uintptr(unsafe.Pointer(old)), 0, 0, 0)
	runtime.KeepAlive(destination)
	runtime.KeepAlive(source)
	runtime.KeepAlive(old)
	if result != 0 {
		return 0
	}
	var errno syscall.Errno
	if !errors.As(callErr, &errno) || errno == 0 {
		return uint32(windows.ERROR_INVALID_FUNCTION)
	}
	return uint32(errno)
}

func nativeInheritanceIdentityEqual(before, after windows.ByHandleFileInformation) bool {
	return before.VolumeSerialNumber == after.VolumeSerialNumber &&
		before.FileIndexHigh == after.FileIndexHigh && before.FileIndexLow == after.FileIndexLow
}
