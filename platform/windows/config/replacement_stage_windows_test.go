//go:build windows

package config

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

type replacementStageSnapshot struct {
	data       []byte
	info       windows.ByHandleFileInformation
	security   *windows.SECURITY_DESCRIPTOR
	principals nativeAccessPrincipals
}

// Keep bytes, native identity and permissions tied to the same opened object.
// The raw metadata query also permits snapshots of deliberately rejected links.
func replacementStageSnapshotAt(t *testing.T, path string) replacementStageSnapshot {
	t.Helper()
	file, err := openConfigReadFile(path, configSnapshotSharing)
	if err != nil {
		t.Fatal("cannot open the generated replacement snapshot")
	}
	defer func() {
		if file.Close() != nil {
			t.Error("cannot close the generated replacement snapshot")
		}
	}()
	handle := windows.Handle(file.Fd())
	var snapshot replacementStageSnapshot
	if windows.GetFileInformationByHandle(handle, &snapshot.info) != nil {
		t.Fatal("cannot inspect generated replacement metadata")
	}
	snapshot.security, err = windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal("cannot inspect generated replacement access")
	}
	snapshot.principals = nativeHandlePrincipals(t, handle)
	snapshot.data, err = io.ReadAll(file)
	if err != nil {
		t.Fatal("cannot read the generated replacement bytes")
	}
	return snapshot
}

func replacementStageStableMetadataEqual(before, after windows.ByHandleFileInformation) bool {
	return before.VolumeSerialNumber == after.VolumeSerialNumber &&
		before.FileIndexHigh == after.FileIndexHigh && before.FileIndexLow == after.FileIndexLow &&
		before.FileSizeHigh == after.FileSizeHigh && before.FileSizeLow == after.FileSizeLow &&
		before.CreationTime == after.CreationTime && before.LastWriteTime == after.LastWriteTime &&
		before.FileAttributes == after.FileAttributes && before.NumberOfLinks == after.NumberOfLinks
}

func assertReplacementStageUnchanged(t *testing.T, before, after replacementStageSnapshot) {
	t.Helper()
	if !bytes.Equal(before.data, after.data) || !replacementStageStableMetadataEqual(before.info, after.info) ||
		before.principals != after.principals || nativeAccessSignature(before.security) != nativeAccessSignature(after.security) {
		t.Fatal("replacement preparation changed an untouched generated object")
	}
}

func assertReplacementStagePreparedPolicy(t *testing.T, before, after *windows.SECURITY_DESCRIPTOR) {
	t.Helper()
	want, got := nativeDACLPolicyFor(before), nativeDACLPolicyFor(after)
	if !reflect.DeepEqual(want, got) {
		logNativeAccessDifference(t, before, after)
		t.Fatal("stage preparation changed exact ordered permissions or protection")
	}
	control, _, err := after.Control()
	if err != nil || want.Control&windows.SE_DACL_PROTECTED == 0 && control&windows.SE_DACL_AUTO_INHERITED == 0 {
		t.Fatal("unprotected stage did not retain current inheritance bookkeeping")
	}
}

func TestNativeReplacementStagePreparationPreservesPublication(t *testing.T) {
	for _, fixture := range []string{"natural", "legacy", "protected", "duplicated_inheritance"} {
		t.Run(fixture, func(t *testing.T) {
			path, _ := nativeSettingsFixture(t)
			if fixture == "legacy" {
				path, _ = nativeLegacyStagingFixture(t)
			}
			if fixture == "protected" {
				security, err := privateConfigSecurity()
				if err != nil {
					t.Fatal("cannot prepare the protected generated fixture")
				}
				dacl, _, err := security.DACL()
				if err != nil || windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
					windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil) != nil {
					t.Fatal("cannot establish generated protected access")
				}
				runtime.KeepAlive(security)
			}
			if fixture == "duplicated_inheritance" {
				path, _ = nativeLegacyStagingFixture(t)
				user, err := windows.GetCurrentProcessToken().GetTokenUser()
				if err != nil {
					t.Fatal("cannot identify the generated duplicate-ACL fixture user")
				}
				sid := user.User.Sid.String()
				security := nativeTestDescriptor(t, "D:AI(A;;FA;;;SY)(A;;FA;;;BA)(A;;FA;;;"+sid+")(A;ID;FA;;;SY)(A;ID;FA;;;BA)(A;ID;FA;;;"+sid+")")
				dacl, _, err := security.DACL()
				if err != nil || windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
					windows.DACL_SECURITY_INFORMATION, nil, nil, dacl, nil) != nil {
					t.Fatal("cannot establish the observed six-entry generated ACL")
				}
				actual, err := (nativeDiskOps{}).inspect(path)
				if err != nil || nativeAccessSignature(actual.security) != nativeAccessSignature(security) {
					t.Fatal("duplicate fixture lacks the exact three explicit and three inherited entries")
				}
				runtime.KeepAlive(security)
			}
			// Give the original a distinct creation time so preservation is
			// established independently of how quickly the stage is created.
			name, err := windows.UTF16PtrFromString(path)
			if err != nil {
				t.Fatal("cannot encode the generated replacement path")
			}
			handle, err := windows.CreateFile(name, windows.FILE_WRITE_ATTRIBUTES, 0, nil,
				windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
			if err != nil {
				t.Fatal("cannot prepare generated creation-time evidence")
			}
			creation := windows.NsecToFiletime(time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC).UnixNano())
			setErr := windows.SetFileTime(handle, &creation, nil, nil)
			closeErr := windows.CloseHandle(handle)
			if setErr != nil || closeErr != nil {
				t.Fatal("cannot establish generated creation-time evidence")
			}
			before := replacementStageSnapshotAt(t, path)
			stagePath := filepath.Join(filepath.Dir(path), "replacement-protected-stage.tmp")
			backupPath := filepath.Join(filepath.Dir(path), "replacement-protected-backup.bak")
			stage, err := (nativeDiskOps{}).create(stagePath, before.security)
			if err != nil {
				t.Fatal("cannot create the owned replacement stage")
			}
			next := []byte(`{"device_id":"replacement-stage-fixture","theme_mode":"light"}`)
			written, writeErr := stage.Write(next)
			syncErr := stage.Sync()
			closeErr = stage.Close()
			if written != len(next) || writeErr != nil || syncErr != nil || closeErr != nil {
				t.Fatal("cannot complete the owned replacement stage")
			}
			stageBefore := replacementStageSnapshotAt(t, stagePath)
			if stageBefore.info.CreationTime == before.info.CreationTime {
				t.Fatal("fixture did not establish distinct original and stage creation times")
			}
			if err := prepareConfigReplacementStage(stagePath); err != nil {
				t.Fatal("cannot prepare the completed owned replacement stage")
			}
			stageAfter := replacementStageSnapshotAt(t, stagePath)
			if !bytes.Equal(stageBefore.data, stageAfter.data) || !replacementStageStableMetadataEqual(stageBefore.info, stageAfter.info) || stageBefore.principals != stageAfter.principals {
				t.Fatal("stage preparation changed native identity, bytes, principals or file metadata")
			}
			assertReplacementStagePreparedPolicy(t, stageBefore.security, stageAfter.security)
			assertReplacementStageUnchanged(t, before, replacementStageSnapshotAt(t, path))
			if err := prepareConfigReplacementStage(stagePath); err != nil {
				t.Fatal("already prepared stage was not accepted idempotently")
			}
			assertReplacementStageUnchanged(t, stageAfter, replacementStageSnapshotAt(t, stagePath))
			if err := (nativeDiskOps{}).replace(path, stagePath, backupPath); err != nil {
				t.Fatal("prepared native replacement failed")
			}
			after := replacementStageSnapshotAt(t, path)
			if !bytes.Equal(after.data, next) || after.principals != before.principals ||
				nativeAccessSignature(after.security) != nativeAccessSignature(before.security) ||
				after.info.CreationTime != before.info.CreationTime ||
				after.info.VolumeSerialNumber != stageBefore.info.VolumeSerialNumber ||
				after.info.FileIndexHigh != stageBefore.info.FileIndexHigh || after.info.FileIndexLow != stageBefore.info.FileIndexLow {
				logNativeAccessDifference(t, before.security, after.security)
				beforeControl, _, _ := stageBefore.security.Control()
				afterControl, _, _ := stageAfter.security.Control()
				t.Logf("native replacement preparation diagnostic: stageControlBefore=%#04x stageControlAfter=%#04x", beforeControl, afterControl)
				t.Fatal("native replacement did not restore exact original policy, principals and creation time on the complete stage object")
			}
			backup := replacementStageSnapshotAt(t, backupPath)
			if !bytes.Equal(backup.data, before.data) || backup.principals != before.principals ||
				backup.info.VolumeSerialNumber != before.info.VolumeSerialNumber ||
				backup.info.FileIndexHigh != before.info.FileIndexHigh || backup.info.FileIndexLow != before.info.FileIndexLow ||
				backup.info.CreationTime != before.info.CreationTime || nativeAccessSignature(backup.security) != nativeAccessSignature(before.security) {
				t.Fatal("replacement did not retain original bytes, identity and policy in its backup")
			}
			if _, err := os.Lstat(stagePath); !os.IsNotExist(err) {
				t.Fatal("successful replacement left a separately named stage")
			}
		})
	}
}

func TestNativeReplacementStagePreparationRefusesSharedOrUnsupportedObjects(t *testing.T) {
	for _, fixture := range []string{"shared", "hardlink", "readonly", "directory", "missing"} {
		t.Run(fixture, func(t *testing.T) {
			target, _ := nativeSettingsFixture(t)
			beforeTarget := replacementStageSnapshotAt(t, target)
			stagePath := filepath.Join(filepath.Dir(target), "rejected-replacement-stage.tmp")
			if fixture == "missing" {
				if prepareConfigReplacementStage(stagePath) == nil {
					t.Fatal("missing replacement stage was accepted")
				}
				assertReplacementStageUnchanged(t, beforeTarget, replacementStageSnapshotAt(t, target))
				return
			}
			if fixture == "directory" {
				if os.Mkdir(stagePath, 0700) != nil {
					t.Fatal("cannot prepare the generated directory rejection")
				}
				if prepareConfigReplacementStage(stagePath) == nil {
					t.Fatal("directory was accepted as a replacement stage")
				}
				assertReplacementStageUnchanged(t, beforeTarget, replacementStageSnapshotAt(t, target))
				return
			}
			if os.WriteFile(stagePath, []byte("public rejected stage fixture"), 0600) != nil {
				t.Fatal("cannot prepare the generated rejected stage")
			}
			if fixture == "hardlink" {
				if os.Link(stagePath, stagePath+".link") != nil {
					t.Fatal("cannot prepare the generated multi-link stage")
				}
			}
			if fixture == "readonly" {
				if os.Chmod(stagePath, 0400) != nil {
					t.Fatal("cannot prepare the generated read-only stage")
				}
				t.Cleanup(func() {
					if os.Chmod(stagePath, 0600) != nil {
						t.Error("cannot restore the owned rejection fixture for cleanup")
					}
				})
			}
			beforeStage := replacementStageSnapshotAt(t, stagePath)
			var shared *os.File
			if fixture == "shared" {
				var err error
				shared, err = openConfigReadFile(stagePath, configSnapshotSharing)
				if err != nil {
					t.Fatal("cannot hold the generated stage observer")
				}
			}
			err := prepareConfigReplacementStage(stagePath)
			if shared != nil && shared.Close() != nil {
				t.Fatal("cannot close the generated stage observer")
			}
			if err == nil {
				t.Fatal("replacement preparation accepted the shared or unsupported stage")
			}
			if fixture == "shared" && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
				t.Fatal("held stage did not produce the real native sharing failure")
			}
			assertReplacementStageUnchanged(t, beforeStage, replacementStageSnapshotAt(t, stagePath))
			assertReplacementStageUnchanged(t, beforeTarget, replacementStageSnapshotAt(t, target))
		})
	}
}

func TestNativeReplacementStagePreparationFailureRetainsRecovery(t *testing.T) {
	path, _ := nativeSettingsFixture(t)
	before := replacementStageSnapshotAt(t, path)
	ops := &observedNativeSettings{}
	store := &configDiskStore{path: path, ops: ops}
	if _, err := store.read(); err != nil {
		t.Fatal("cannot initialize generated recovery fixture")
	}
	next := []byte(`{"device_id":"replacement-recovery-fixture","theme_mode":"light"}`)
	var stagePath, backupPath string
	var staged replacementStageSnapshot
	var preparationErr error
	replaceCalls := 0
	ops.replaceNative = func(target, stage, backup string) error {
		replaceCalls++
		stagePath, backupPath = stage, backup
		staged = replacementStageSnapshotAt(t, stage)
		observer, err := openConfigReadFile(stage, configSnapshotSharing)
		if err != nil {
			t.Fatal("cannot retain generated stage observer")
		}
		preparationErr = (nativeDiskOps{}).replace(target, stage, backup)
		if observer.Close() != nil {
			t.Fatal("cannot close generated stage observer")
		}
		return preparationErr
	}
	result := store.write(next)
	if !errors.Is(preparationErr, windows.ERROR_SHARING_VIOLATION) || replaceCalls != 1 ||
		result.outcome != recoveryRequired || result.err != errConfigRecovery ||
		store.blocked != errConfigRecovery || checkConfigPending(path) != errConfigRecovery {
		t.Fatal("failed native stage preparation did not retain the recovery barrier")
	}
	assertReplacementStageUnchanged(t, before, replacementStageSnapshotAt(t, path))
	assertReplacementStageUnchanged(t, staged, replacementStageSnapshotAt(t, stagePath))
	if !bytes.Equal(staged.data, next) {
		t.Fatal("retained stage does not contain the complete requested replacement")
	}
	if _, err := os.Lstat(backupPath); !os.IsNotExist(err) {
		t.Fatal("failed stage preparation moved the original into a backup")
	}
	steps := len(ops.steps)
	if retry := store.write(next); retry.outcome != recoveryRequired || retry.err != errConfigRecovery ||
		len(ops.steps) != steps || replaceCalls != 1 {
		t.Fatal("released stage observer caused a retry or bypassed recovery")
	}
	for _, step := range ops.steps {
		if step.Operation == "remove" || step.Operation == "publish" {
			t.Fatal("failed stage preparation removed recovery evidence or attempted fallback publication")
		}
	}
	if _, err := newConfigDiskStore(path).read(); err != errConfigRecovery {
		t.Fatal("fresh store accepted an incomplete replacement without review")
	}
}

func TestNativeReplacementStagePolicyRejectsChangedPermissions(t *testing.T) {
	const principals = "O:S-1-5-21-111-222-333-1001G:S-1-5-21-111-222-333-513"
	const inherited = "(D;ID;FR;;;NU)(A;ID;FA;;;OW)(A;ID;FR;;;SY)"
	const explicit = "(D;;FR;;;NU)(A;;FA;;;OW)(A;;FR;;;SY)"
	policy := func(sddl string) replacementStageSecurity {
		t.Helper()
		value, err := replacementStageSecurityFor(nativeTestDescriptor(t, sddl))
		if err != nil {
			t.Fatal("cannot inspect generated replacement policy control")
		}
		return value
	}
	before := policy(principals + "D:" + inherited)
	for _, valid := range []string{principals + "D:AI" + inherited} {
		if !replacementStageSecurityPreserved(before, policy(valid)) {
			t.Fatal("stage-only preparation rejected unchanged exact ordered permissions")
		}
	}
	cases := []struct{ name, sddl string }{
		{"missing_auto_inherited", principals + "D:" + inherited},
		{"changed_protection", principals + "D:PAI" + inherited},
		{"absent", principals},
		{"null", principals + "D:NO_ACCESS_CONTROL"},
		{"empty", principals + "D:P"},
		{"auto_inherit_request", principals + "D:ARAI" + inherited},
		{"cleared_inherited_markers", principals + "D:AI" + explicit},
		{"added_entry", principals + "D:AI" + inherited + "(A;;FA;;;WD)"},
		{"removed_entry", principals + "D:AI(D;ID;FR;;;NU)(A;ID;FA;;;OW)"},
		{"changed_mask", principals + "D:AI(D;ID;FR;;;NU)(A;ID;FR;;;OW)(A;ID;FR;;;SY)"},
		{"changed_sid", principals + "D:AI(D;ID;FR;;;NU)(A;ID;FA;;;WD)(A;ID;FR;;;SY)"},
		{"changed_type", principals + "D:AI(D;ID;FR;;;NU)(D;ID;FA;;;OW)(A;ID;FR;;;SY)"},
		{"reordered", principals + "D:AI(A;ID;FA;;;OW)(D;ID;FR;;;NU)(A;ID;FR;;;SY)"},
		{"changed_other_flag", principals + "D:AI(D;ID;FR;;;NU)(A;OIID;FA;;;OW)(A;ID;FR;;;SY)"},
		{"changed_owner", "O:S-1-5-21-111-222-333-1002G:S-1-5-21-111-222-333-513D:AI" + inherited},
		{"changed_group", "O:S-1-5-21-111-222-333-1001G:S-1-5-21-111-222-333-514D:AI" + inherited},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if replacementStageSecurityPreserved(before, policy(test.sddl)) {
				t.Fatal("replacement preparation accepted a changed grant, principal or policy")
			}
		})
	}
	// New inherited markers on a previously explicit ACE are never a permitted
	// stage-preparation transformation.
	if replacementStageSecurityPreserved(policy(principals+"D:"+explicit), policy(principals+"D:AI"+inherited)) {
		t.Fatal("replacement preparation accepted newly inherited markers")
	}
	base := policy(principals + "D:AI" + inherited)
	for _, field := range []string{"owner_defaulted", "group_defaulted", "dacl_defaulted", "acl_revision", "descriptor_revision"} {
		t.Run(field, func(t *testing.T) {
			changed := base
			switch field {
			case "owner_defaulted":
				changed.ownerDefaulted = !changed.ownerDefaulted
			case "group_defaulted":
				changed.groupDefaulted = !changed.groupDefaulted
			case "dacl_defaulted":
				changed.daclDefaulted = !changed.daclDefaulted
			case "acl_revision":
				changed.aclRevision++
			case "descriptor_revision":
				changed.revision++
			}
			if replacementStageSecurityPreserved(base, changed) {
				t.Fatal("replacement protection accepted changed principal or ACL metadata")
			}
		})
	}
	// A null DACL grants all access; an empty one grants none. They must never
	// compare equal, while an unchanged present-null DACL can acquire AI only.
	nullSD := nativeTestDescriptor(t, principals+"D:NO_ACCESS_CONTROL")
	nullBefore, err := replacementStageSecurityFor(nullSD)
	if err != nil {
		t.Fatal("cannot inspect generated null-DACL policy")
	}
	nullAI, err := nullSD.ToAbsolute()
	if err != nil || nullAI.SetControl(windows.SE_DACL_AUTO_INHERITED, windows.SE_DACL_AUTO_INHERITED) != nil {
		t.Fatal("cannot prepare generated null-DACL bookkeeping")
	}
	nullAfter, err := replacementStageSecurityFor(nullAI)
	if err != nil || !replacementStageSecurityPreserved(nullBefore, nullAfter) ||
		replacementStageSecurityPreserved(nullBefore, policy(principals+"D:AI")) ||
		replacementStageSecurityPreserved(policy(principals+"D:"), nullAfter) {
		t.Fatal("replacement preparation confused null and empty DACLs")
	}
}

// Test-only contrast for the disproved stage-only bookkeeping hypothesis.
// Production replacement refreshes the original legacy target instead.
func prepareConfigReplacementStage(path string) (err error) {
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
	if before.control&(windows.SE_DACL_PROTECTED|windows.SE_DACL_AUTO_INHERITED) != 0 {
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
		windows.DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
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

// Only the stored auto-inherited bookkeeping bit may change. Preserve every
// ordered grant/denial byte, including all inherited markers and duplicates.
func replacementStageSecurityPreserved(before, after replacementStageSecurity) bool {
	const controls = windows.SE_DACL_PRESENT | windows.SE_DACL_DEFAULTED | windows.SE_DACL_AUTO_INHERIT_REQ | windows.SE_DACL_PROTECTED
	if after.control&windows.SE_DACL_AUTO_INHERITED == 0 || after.control&controls != before.control&controls ||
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
		if !bytes.Equal(prior, current) {
			return false
		}
	}
	return true
}
