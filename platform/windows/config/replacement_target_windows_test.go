//go:build windows

package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func assertTargetRefreshUnchanged(t *testing.T, before, after replacementStageSnapshot) {
	t.Helper()
	assertReplacementStageUnchanged(t, before, after)
	priorControl, priorRevision, priorErr := before.security.Control()
	currentControl, currentRevision, currentErr := after.security.Control()
	if priorErr != nil || currentErr != nil || priorControl != currentControl || priorRevision != currentRevision {
		logNativeAccessDifference(t, before.security, after.security)
		t.Fatal("target refresh changed literal descriptor controls, including AI")
	}
}

// Test fixture construction only, confined to generated ordinary files. No
// owner/group, privilege or parent permission change is requested by this call.
func setTargetRefreshFixtureSecurity(t *testing.T, path string, security *windows.SECURITY_DESCRIPTOR) {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot encode generated target fixture")
	}
	setSecurity := windows.NewLazySystemDLL("advapi32.dll").NewProc("SetFileSecurityW")
	if setSecurity.Find() != nil {
		t.Fatal("generated legacy fixture API is unavailable")
	}
	result, _, _ := setSecurity.Call(uintptr(unsafe.Pointer(name)), uintptr(windows.DACL_SECURITY_INFORMATION), uintptr(unsafe.Pointer(security)))
	runtime.KeepAlive(name)
	runtime.KeepAlive(security)
	if result == 0 {
		t.Fatal("cannot establish generated legacy fixture access")
	}
}

func targetRefreshAccessFixture(t *testing.T, mode string) string {
	t.Helper()
	path, _ := nativeSettingsFixture(t)
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal("cannot identify generated target fixture user")
	}
	// OWNER_RIGHTS removes the owner's implicit WRITE_DAC grant. The current
	// user keeps data read/write and DELETE so native inspection and owned test
	// cleanup remain possible without permissions or privilege changes.
	entries := "(D;;WD;;;OW)(A;;FRFWSD;;;" + user.User.Sid.String() + ")"
	if mode != "explicit_legacy" {
		entries += "(A;ID;FR;;;SY)"
	}
	security := nativeTestDescriptor(t, "D:"+entries)
	if mode == "legacy" || mode == "explicit_legacy" {
		absolute, err := security.ToAbsolute()
		if err != nil || absolute.SetControl(windows.SE_DACL_AUTO_INHERITED|windows.SE_DACL_AUTO_INHERIT_REQ, 0) != nil {
			t.Fatal("cannot prepare generated legacy access controls")
		}
		setTargetRefreshFixtureSecurity(t, path, absolute)
	} else {
		dacl, _, err := security.DACL()
		flags := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION | windows.UNPROTECTED_DACL_SECURITY_INFORMATION)
		if mode == "protected" {
			flags = windows.DACL_SECURITY_INFORMATION | windows.PROTECTED_DACL_SECURITY_INFORMATION
		}
		if err != nil || windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, flags, nil, nil, dacl, nil) != nil {
			t.Fatal("cannot prepare generated modern access controls")
		}
		runtime.KeepAlive(security)
	}
	return path
}

func targetRefreshWriteDACDenied(t *testing.T, path string) {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot encode generated WRITE_DAC control")
	}
	handle, err := windows.CreateFile(name, windows.READ_CONTROL|windows.WRITE_DAC|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err == nil {
		if windows.CloseHandle(handle) != nil {
			t.Fatal("cannot close unexpectedly admitted generated WRITE_DAC control")
		}
		t.Fatal("generated OWNER_RIGHTS fixture did not deny WRITE_DAC")
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Fatal("generated WRITE_DAC control failed for a different native reason")
	}
}

func TestNativeReplacementTargetRefreshKeepsLiteralLegacyPolicy(t *testing.T) {
	for _, fixture := range []string{"natural", "forced_legacy"} {
		t.Run(fixture, func(t *testing.T) {
			path, _ := nativeSettingsFixture(t)
			if fixture == "forced_legacy" {
				path, _ = nativeLegacyStagingFixture(t)
			}
			before := replacementStageSnapshotAt(t, path)
			for attempt := 0; attempt < 2; attempt++ {
				if refreshConfigReplacementTarget(path) != nil {
					t.Fatal("cannot refresh generated replacement target")
				}
				assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, path))
			}
		})
	}
}

func TestNativeReplacementTargetRefreshKeepsDeleteSharingReaders(t *testing.T) {
	path, _ := nativeLegacyStagingFixture(t)
	name, _ := windows.UTF16PtrFromString(path)
	handle, err := windows.CreateFile(name, windows.FILE_WRITE_ATTRIBUTES, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		t.Fatal("cannot open generated creation-time fixture")
	}
	creation := windows.NsecToFiletime(time.Date(2002, time.January, 2, 0, 0, 0, 0, time.UTC).UnixNano())
	setErr, closeErr := windows.SetFileTime(handle, &creation, nil, nil), windows.CloseHandle(handle)
	if setErr != nil || closeErr != nil {
		t.Fatal("cannot establish generated creation-time fixture")
	}
	before := replacementStageSnapshotAt(t, path)
	reader, err := openConfigReadFile(path, configSnapshotSharing)
	if err != nil {
		t.Fatal("cannot retain generated delete-sharing reader")
	}
	defer func() {
		if reader.Close() != nil {
			t.Error("cannot close generated delete-sharing reader")
		}
	}()
	if refreshConfigReplacementTarget(path) != nil {
		t.Fatal("target refresh rejected a compatible retained reader")
	}
	assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, path))
	stagePath, backupPath := path+".refresh-stage", path+".refresh-backup"
	stage, err := (nativeDiskOps{}).create(stagePath, before.security)
	if err != nil {
		t.Fatal("cannot create generated replacement stage")
	}
	next := []byte(`{"device_id":"target-refresh-fixture","theme_mode":"light"}`)
	writeErr, closeErr := writeStaging(stage, next)
	if writeErr != nil || closeErr != nil {
		t.Fatal("cannot complete generated replacement stage")
	}
	stageBefore := replacementStageSnapshotAt(t, stagePath)
	if (nativeDiskOps{}).replace(path, stagePath, backupPath) != nil {
		t.Fatal("retained reader prevented the actual native replacement")
	}
	after, backup := replacementStageSnapshotAt(t, path), replacementStageSnapshotAt(t, backupPath)
	if !bytes.Equal(after.data, next) || after.principals != before.principals ||
		nativeAccessSignature(after.security) != nativeAccessSignature(before.security) || after.info.CreationTime != creation ||
		after.info.VolumeSerialNumber != stageBefore.info.VolumeSerialNumber || after.info.FileIndexHigh != stageBefore.info.FileIndexHigh || after.info.FileIndexLow != stageBefore.info.FileIndexLow {
		t.Fatal("native target replacement changed final original policy, principals, creation time or complete stage identity")
	}
	// ReplaceFile retains its existing AI-bookkeeping exception. Literal AI is
	// required around the refresh itself, while all backup ACE bytes/markers,
	// protection, principals, identity, bytes and stable metadata stay exact.
	assertReplacementStageUnchanged(t, before, backup)
	held, err := nativeHandlePrincipalsForRefresh(reader)
	if err != nil || held != before.principals {
		t.Fatal("held reader no longer describes the original principals")
	}
	var heldInfo windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(windows.Handle(reader.Fd()), &heldInfo) != nil ||
		heldInfo.VolumeSerialNumber != before.info.VolumeSerialNumber || heldInfo.FileIndexHigh != before.info.FileIndexHigh || heldInfo.FileIndexLow != before.info.FileIndexLow {
		t.Fatal("held reader adopted the replacement file identity")
	}
}

func nativeHandlePrincipalsForRefresh(file *os.File) (nativeAccessPrincipals, error) {
	sd, err := windows.GetSecurityInfo(windows.Handle(file.Fd()), windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return nativeAccessPrincipals{}, err
	}
	return nativePrincipalsFor(sd)
}

func TestNativeReplacementTargetLegacyRefreshRequiresGrantedWriteDAC(t *testing.T) {
	path := targetRefreshAccessFixture(t, "legacy")
	before := replacementStageSnapshotAt(t, path)
	control, _, err := before.security.Control()
	if err != nil || control&(windows.SE_DACL_PROTECTED|windows.SE_DACL_AUTO_INHERITED) != 0 {
		t.Fatal("WRITE_DAC fixture did not retain the legacy inheritance model")
	}
	targetRefreshWriteDACDenied(t, path)
	if err := refreshConfigReplacementTarget(path); !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Fatal("legacy refresh did not return the genuine native WRITE_DAC denial")
	}
	assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, path))
}

func TestNativeReplacementTargetModernProtectedAndExplicitSkipWriteDAC(t *testing.T) {
	for _, mode := range []string{"modern", "protected", "explicit_legacy"} {
		t.Run(mode, func(t *testing.T) {
			path := targetRefreshAccessFixture(t, mode)
			before := replacementStageSnapshotAt(t, path)
			control, _, err := before.security.Control()
			if err != nil || mode == "modern" && control&windows.SE_DACL_AUTO_INHERITED == 0 ||
				mode == "protected" && control&windows.SE_DACL_PROTECTED == 0 {
				t.Fatal("generated skip fixture lacks its declared control state")
			}
			targetRefreshWriteDACDenied(t, path)
			if refreshConfigReplacementTarget(path) != nil {
				t.Fatal("a descriptor needing no refresh attempted denied WRITE_DAC access")
			}
			assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, path))
		})
	}
}

func TestNativeReplacementTargetRefreshRefusesUnsupportedOrWritingObjects(t *testing.T) {
	for _, mode := range []string{"missing", "directory", "hardlink", "readonly", "shared_writer"} {
		t.Run(mode, func(t *testing.T) {
			path, _ := nativeSettingsFixture(t)
			if mode == "missing" {
				path += ".absent"
				if refreshConfigReplacementTarget(path) == nil {
					t.Fatal("target refresh accepted a missing object")
				}
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatal("target refresh created a missing object")
				}
				return
			}
			if mode == "directory" {
				path = filepath.Dir(path)
				before, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
					windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
				if err != nil || refreshConfigReplacementTarget(path) == nil {
					t.Fatal("target refresh accepted a generated directory")
				}
				after, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
					windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
				if err != nil || before.String() != after.String() {
					t.Fatal("rejected directory access changed")
				}
				return
			}
			if mode == "hardlink" && os.Link(path, path+".link") != nil {
				t.Fatal("cannot prepare generated linked target")
			}
			if mode == "readonly" {
				if os.Chmod(path, 0400) != nil {
					t.Fatal("cannot prepare generated read-only target")
				}
				t.Cleanup(func() {
					if os.Chmod(path, 0600) != nil {
						t.Error("cannot restore owned read-only target for cleanup")
					}
				})
			}
			before := replacementStageSnapshotAt(t, path)
			var writer windows.Handle
			if mode == "shared_writer" {
				name, _ := windows.UTF16PtrFromString(path)
				var err error
				writer, err = windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE,
					windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
					nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
				if err != nil {
					t.Fatal("cannot retain generated data writer")
				}
			}
			err := refreshConfigReplacementTarget(path)
			if mode == "shared_writer" && windows.CloseHandle(writer) != nil {
				t.Fatal("cannot close generated data writer")
			}
			if err == nil || mode == "shared_writer" && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
				t.Fatal("unsupported target or active writer was not refused before refresh")
			}
			assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, path))
		})
	}
}

func TestNativeReplacementTargetRefreshFailureRetainsRecovery(t *testing.T) {
	path := targetRefreshAccessFixture(t, "legacy")
	before := replacementStageSnapshotAt(t, path)
	ops := &observedNativeSettings{}
	store := &configDiskStore{path: path, ops: ops}
	if _, err := store.read(); err != nil {
		t.Fatal("cannot initialize generated legacy denial store")
	}
	var stagePath, backupPath string
	var refreshErr error
	refreshCalls := 0
	ops.replaceNative = func(target, stage, backup string) error {
		stagePath, backupPath = stage, backup
		refreshCalls++
		refreshErr = refreshConfigReplacementTarget(target)
		return refreshErr
	}
	next := []byte(`{"device_id":"target-refresh-denied","theme_mode":"light"}`)
	result := store.write(next)
	if !errors.Is(refreshErr, windows.ERROR_ACCESS_DENIED) || refreshCalls != 1 ||
		result.outcome != recoveryRequired || result.err != errConfigRecovery || store.blocked != errConfigRecovery || checkConfigPending(path) != errConfigRecovery {
		t.Fatal("actual target-refresh denial did not retain the native recovery barrier")
	}
	assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, path))
	if staged, err := os.ReadFile(stagePath); err != nil || !bytes.Equal(staged, next) {
		t.Fatal("target-refresh failure lost its complete generated stage")
	}
	if _, err := os.Lstat(backupPath); !os.IsNotExist(err) {
		t.Fatal("target-refresh failure published a backup")
	}
	steps := len(ops.steps)
	if retry := store.write(next); retry.outcome != recoveryRequired || retry.err != errConfigRecovery || len(ops.steps) != steps || refreshCalls != 1 {
		t.Fatal("failed refresh was retried or bypassed the recovery barrier")
	}
	if _, err := newConfigDiskStore(path).read(); err != errConfigRecovery {
		t.Fatal("fresh owner bypassed the retained target-refresh barrier")
	}
}

func TestNativeReplacementTargetRefreshKeepsKnownUncommittedClassification(t *testing.T) {
	for _, code := range []syscall.Errno{1175, 1176} {
		t.Run(code.Error(), func(t *testing.T) {
			path, _ := nativeLegacyStagingFixture(t)
			before := replacementStageSnapshotAt(t, path)
			ops := &observedNativeSettings{}
			store := &configDiskStore{path: path, ops: ops}
			if _, err := store.read(); err != nil {
				t.Fatal("cannot initialize generated known-uncommitted store")
			}
			refreshCalls := 0
			var stagePath, backupPath string
			ops.replaceNative = func(target, stage, backup string) error {
				stagePath, backupPath = stage, backup
				if refreshConfigReplacementTarget(target) != nil {
					t.Fatal("actual refresh failed before injected publication result")
				}
				refreshCalls++
				assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, target))
				return code
			}
			result := store.write([]byte(`{"device_id":"injected-publication-fixture","theme_mode":"light"}`))
			if result.outcome != notCommitted || result.err != errConfigStorage || result.warning != nil || store.blocked != nil || refreshCalls != 1 {
				t.Fatal("injected known-uncommitted result changed its established classification")
			}
			assertTargetRefreshUnchanged(t, before, replacementStageSnapshotAt(t, path))
			for _, artifact := range []string{stagePath, backupPath, configPendingPath(path)} {
				if _, err := os.Lstat(artifact); !os.IsNotExist(err) {
					t.Fatal("known-uncommitted cleanup retained a stage, backup or marker")
				}
			}
			t.Logf("injected errno=%d after actual verified target refresh; native ReplaceFile error was not executed", uint32(code))
		})
	}
}

func TestNativeReplacementTargetRefreshRetainsFutureParentGrantRemoval(t *testing.T) {
	parent := t.TempDir()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal("cannot identify generated propagation fixture user")
	}
	const neutral = "S-1-5-21-111222333-444555666-777888999-20261215"
	baseEntries := "(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;" + user.User.Sid.String() + ")"
	parentBase := nativeTestDescriptor(t, "D:P"+baseEntries)
	parentWithNeutral := nativeTestDescriptor(t, "D:P"+baseEntries+"(A;OICI;FR;;;"+neutral+")")
	withNeutral, _, err := parentWithNeutral.DACL()
	if err != nil || windows.SetNamedSecurityInfo(parent, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, withNeutral, nil) != nil {
		t.Fatal("cannot prepare generated neutral parent grant")
	}
	runtime.KeepAlive(parentWithNeutral)
	paths := []string{filepath.Join(parent, "reference.json"), filepath.Join(parent, "refreshed.json")}
	old := []byte("generated original propagation bytes")
	before := make([]replacementStageSnapshot, 2)
	for index, path := range paths {
		if os.WriteFile(path, old, 0600) != nil {
			t.Fatal("cannot create generated propagation child")
		}
		initial := replacementStageSnapshotAt(t, path)
		legacy, err := initial.security.ToAbsolute()
		if err != nil || legacy.SetControl(windows.SE_DACL_AUTO_INHERITED|windows.SE_DACL_AUTO_INHERIT_REQ, 0) != nil {
			t.Fatal("cannot prepare generated legacy propagation controls")
		}
		setTargetRefreshFixtureSecurity(t, path, legacy)
		before[index] = replacementStageSnapshotAt(t, path)
		if neutralTargetRefreshEntries(t, before[index].security, neutral) != 1 {
			t.Fatal("generated child did not inherit exactly one neutral grant")
		}
	}
	if refreshConfigReplacementTarget(paths[1]) != nil {
		t.Fatal("cannot refresh generated propagation target")
	}
	assertTargetRefreshUnchanged(t, before[1], replacementStageSnapshotAt(t, paths[1]))
	stage, err := (nativeDiskOps{}).create(paths[1]+".stage", before[1].security)
	if err != nil {
		t.Fatal("cannot stage generated propagation replacement")
	}
	next := []byte("generated next propagation bytes")
	writeErr, closeErr := writeStaging(stage, next)
	if writeErr != nil || closeErr != nil || (nativeDiskOps{}).replace(paths[1], paths[1]+".stage", paths[1]+".backup") != nil {
		t.Fatal("cannot publish generated propagation replacement")
	}
	baseDACL, _, err := parentBase.DACL()
	if err != nil || windows.SetNamedSecurityInfo(parent, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, baseDACL, nil) != nil {
		t.Fatal("cannot remove generated neutral parent grant")
	}
	runtime.KeepAlive(parentBase)
	reference, refreshed := replacementStageSnapshotAt(t, paths[0]), replacementStageSnapshotAt(t, paths[1])
	if neutralTargetRefreshEntries(t, reference.security, neutral) != 0 || neutralTargetRefreshEntries(t, refreshed.security, neutral) != 0 {
		t.Fatal("reference or refreshed child retained the removed neutral parent grant")
	}
	if nativeAccessSignature(reference.security) != nativeAccessSignature(refreshed.security) ||
		reference.principals != before[0].principals || refreshed.principals != before[1].principals ||
		!bytes.Equal(reference.data, old) || !bytes.Equal(refreshed.data, next) {
		t.Fatal("future parent propagation diverged between reference and refreshed replacement")
	}
	t.Log("native inherited-entry removal verified on generated objects; effective AccessCheck NOT RUN")
}

func neutralTargetRefreshEntries(t *testing.T, security *windows.SECURITY_DESCRIPTOR, neutral string) int {
	t.Helper()
	dacl, _, err := security.DACL()
	if err != nil || dacl == nil {
		t.Fatal("cannot inspect generated neutral access entries")
	}
	count := 0
	for index := uint32(0); index < uint32(dacl.AceCount); index++ {
		var entry *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(dacl, index, &entry) != nil || entry == nil || entry.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			t.Fatal("generated propagation fixture has an unexpected access entry")
		}
		sid := (*windows.SID)(unsafe.Pointer(&entry.SidStart))
		if !sid.IsValid() {
			t.Fatal("generated propagation fixture has an invalid numeric SID")
		}
		if sid.String() == neutral {
			count++
		}
	}
	runtime.KeepAlive(security)
	return count
}
