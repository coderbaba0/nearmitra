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

func assertReplacementStageProtectedPolicy(t *testing.T, before, after *windows.SECURITY_DESCRIPTOR) {
	t.Helper()
	want, got := nativeDACLPolicyFor(before), nativeDACLPolicyFor(after)
	want.Control |= windows.SE_DACL_PROTECTED
	if len(want.ACEs) == len(got.ACEs) {
		for i := range want.ACEs {
			// Protection can materialize an inherited grant as explicit. No
			// other flag, grant, principal, byte, entry or order may change.
			if want.ACEs[i][1]&windows.INHERITED_ACE != 0 && got.ACEs[i][1] == want.ACEs[i][1]&^windows.INHERITED_ACE {
				want.ACEs[i][1] = got.ACEs[i][1]
			}
		}
	}
	if !reflect.DeepEqual(want, got) {
		logNativeAccessDifference(t, before, after)
		t.Fatal("stage protection changed a grant or more than its permitted inheritance bookkeeping")
	}
}

func TestNativeReplacementStageProtectionPreservesPublication(t *testing.T) {
	for _, fixture := range []string{"natural", "legacy", "protected"} {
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
			if err := protectConfigReplacementStage(stagePath); err != nil {
				t.Fatal("cannot protect the completed owned replacement stage")
			}
			stageAfter := replacementStageSnapshotAt(t, stagePath)
			if !bytes.Equal(stageBefore.data, stageAfter.data) || !replacementStageStableMetadataEqual(stageBefore.info, stageAfter.info) || stageBefore.principals != stageAfter.principals {
				t.Fatal("stage protection changed native identity, bytes, principals or file metadata")
			}
			assertReplacementStageProtectedPolicy(t, stageBefore.security, stageAfter.security)
			assertReplacementStageUnchanged(t, before, replacementStageSnapshotAt(t, path))
			if err := protectConfigReplacementStage(stagePath); err != nil {
				t.Fatal("already protected stage was not accepted idempotently")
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
				if protectConfigReplacementStage(stagePath) == nil {
					t.Fatal("missing replacement stage was accepted")
				}
				assertReplacementStageUnchanged(t, beforeTarget, replacementStageSnapshotAt(t, target))
				return
			}
			if fixture == "directory" {
				if os.Mkdir(stagePath, 0700) != nil {
					t.Fatal("cannot prepare the generated directory rejection")
				}
				if protectConfigReplacementStage(stagePath) == nil {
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
			err := protectConfigReplacementStage(stagePath)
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
	for _, valid := range []string{principals + "D:P" + inherited, principals + "D:PAI" + explicit} {
		if !replacementStageSecurityPreserved(before, policy(valid)) {
			t.Fatal("stage-only protection rejected unchanged effective ordered permissions")
		}
	}
	cases := []struct{ name, sddl string }{
		{"unprotected", principals + "D:" + inherited},
		{"absent", principals},
		{"null", principals + "D:NO_ACCESS_CONTROL"},
		{"empty", principals + "D:P"},
		{"auto_inherit_request", principals + "D:PAR" + explicit},
		{"added_entry", principals + "D:P" + explicit + "(A;;FA;;;WD)"},
		{"removed_entry", principals + "D:P(D;;FR;;;NU)(A;;FA;;;OW)"},
		{"changed_mask", principals + "D:P(D;;FR;;;NU)(A;;FR;;;OW)(A;;FR;;;SY)"},
		{"changed_sid", principals + "D:P(D;;FR;;;NU)(A;;FA;;;WD)(A;;FR;;;SY)"},
		{"changed_type", principals + "D:P(D;;FR;;;NU)(D;;FA;;;OW)(A;;FR;;;SY)"},
		{"reordered", principals + "D:P(A;;FA;;;OW)(D;;FR;;;NU)(A;;FR;;;SY)"},
		{"changed_other_flag", principals + "D:P(D;;FR;;;NU)(A;OI;FA;;;OW)(A;;FR;;;SY)"},
		{"changed_owner", "O:S-1-5-21-111-222-333-1002G:S-1-5-21-111-222-333-513D:P" + explicit},
		{"changed_group", "O:S-1-5-21-111-222-333-1001G:S-1-5-21-111-222-333-514D:P" + explicit},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if replacementStageSecurityPreserved(before, policy(test.sddl)) {
				t.Fatal("replacement protection accepted a changed grant, principal or policy")
			}
		})
	}
	// New inherited markers on a previously explicit ACE are never a permitted
	// stage-protection transformation.
	if replacementStageSecurityPreserved(policy(principals+"D:"+explicit), policy(principals+"D:P"+inherited)) {
		t.Fatal("replacement protection accepted newly inherited markers")
	}
	base := policy(principals + "D:P" + explicit)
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
}
