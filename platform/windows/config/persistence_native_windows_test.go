//go:build windows

package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func nativeSettingsFixture(t *testing.T) (string, []byte) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	body := []byte(`{"device_id":"native-fixture","theme_mode":"dark"}`)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal("cannot prepare temporary settings fixture")
	}
	return path, body
}

func nativeAccessSignature(sd *windows.SECURITY_DESCRIPTOR) string {
	return nativeDACLSignature(sd)
}

// Called only after an existing synthetic-fixture access assertion fails. Keep
// the assertion unchanged and expose metadata needed to distinguish native ACL
// drift from descriptor formatting; never log file contents or real settings.
func logNativeAccessDifference(t *testing.T, before, after *windows.SECURITY_DESCRIPTOR) {
	t.Helper()
	for _, item := range []struct {
		name string
		sd   *windows.SECURITY_DESCRIPTOR
	}{{"before", before}, {"after", after}} {
		if item.sd == nil {
			t.Logf("native access diagnostic %s: descriptor=nil", item.name)
			continue
		}
		if !item.sd.IsValid() {
			t.Logf("native access diagnostic %s: descriptor invalid", item.name)
			continue
		}
		control, revision, controlErr := item.sd.Control()
		dacl, defaulted, daclErr := item.sd.DACL()
		aceCount := -1
		if dacl != nil {
			aceCount = int(dacl.AceCount)
		}
		t.Logf("native access diagnostic %s: control=%#04x revision=%d controlErr=%v daclDefaulted=%t daclErr=%v aceCount=%d sddl=%q",
			item.name, control, revision, controlErr, defaulted, daclErr, aceCount, item.sd.String())
	}
}

func TestNativeConfigInspectReadsIdentityBytesAndDACL(t *testing.T) {
	path, body := nativeSettingsFixture(t)
	got, err := (nativeDiskOps{}).inspect(path)
	if err != nil || !got.exists || !bytes.Equal(got.data, body) || got.security == nil || got.identity == (diskIdentity{}) {
		t.Fatal("same-object settings snapshot did not include identity, bytes and security")
	}
	got.data[0] = '!'
	again, err := (nativeDiskOps{}).inspect(path)
	if err != nil || !bytes.Equal(again.data, body) || again.identity != got.identity {
		t.Fatal("inspection cached mutable bytes or changed stable file identity")
	}
}

func TestNativeConfigAbsentInspectionDoesNotCreateProfile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "not-created", "NearMitra", "config.json")
	got, err := (nativeDiskOps{}).inspect(path)
	if err != nil || got.exists || got.data != nil || got.security == nil {
		t.Fatal("missing first-use settings did not return private creation security")
	}
	if _, err := os.Lstat(filepath.Join(root, "not-created")); !os.IsNotExist(err) {
		t.Fatal("read-only inspection created a directory")
	}
}

func TestNativeConfigCreateProtectsBytesBeforeWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-settings.tmp")
	security, err := privateConfigSecurity()
	if err != nil {
		t.Fatal("cannot obtain fixture creation security")
	}
	stage, err := (nativeDiskOps{}).create(path, security)
	if err != nil || stage == nil {
		t.Fatal("temporary staging creation failed")
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			_ = stage.Close()
		}
	})
	native := stage.(*os.File)
	info, statErr := native.Stat()
	actual, aclErr := windows.GetSecurityInfo(windows.Handle(native.Fd()), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if statErr != nil || info.Size() != 0 || aclErr != nil || nativeAccessSignature(actual) != nativeAccessSignature(security) {
		t.Fatal("staging did not apply protected access before payload")
	}
	if other, err := (nativeDiskOps{}).create(path, security); err == nil || other != nil {
		if other != nil {
			_ = other.Close()
		}
		t.Fatal("exclusive staging creation reused an existing name")
	}
	if n, err := stage.Write([]byte("fixture bytes")); err != nil || n != len("fixture bytes") {
		t.Fatal("staging write failed")
	}
	if err := stage.Sync(); err != nil {
		t.Fatal("staging sync failed")
	}
	if err := stage.Close(); err != nil {
		t.Fatal("staging close failed")
	}
	closed = true
}

func TestNativeConfigPermanentLockExcludesCompetingOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json.lock-v1")
	security, err := privateConfigSecurity()
	if err != nil {
		t.Fatal("cannot obtain lock security")
	}
	first, err := (nativeDiskOps{}).lock(path, security)
	if err != nil {
		t.Fatal("first lock failed")
	}
	t.Cleanup(func() { _ = first.Close() })
	start := time.Now()
	second, err := (nativeDiskOps{}).lock(path, security)
	if err == nil || second != nil || time.Since(start) > time.Second {
		if second != nil {
			_ = second.Close()
		}
		t.Fatal("competing lock succeeded or waited without a bound")
	}
	if err := first.Close(); err != nil {
		t.Fatal("cannot release first lock")
	}
	before, err := (nativeDiskOps{}).inspect(path)
	if err != nil || !before.exists || len(before.data) != 0 {
		t.Fatal("lock Close removed or wrote the stable sidecar")
	}
	reopened, err := (nativeDiskOps{}).lock(path, security)
	if err != nil {
		t.Fatal("released sidecar could not be acquired")
	}
	if err := reopened.Close(); err != nil {
		t.Fatal("cannot release reopened lock")
	}
	after, err := (nativeDiskOps{}).inspect(path)
	if err != nil || before.identity != after.identity || before.security.String() != after.security.String() {
		t.Fatal("reopening lock replaced its identity or access")
	}
}

func TestNativeConfigReplacePreservesProtectedDACLAndCreationTime(t *testing.T) {
	path, previous := nativeSettingsFixture(t)
	security, err := privateConfigSecurity()
	if err != nil {
		t.Fatal("cannot obtain fixture DACL")
	}
	dacl, _, err := security.DACL()
	if err != nil || windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil) != nil {
		t.Fatal("cannot prepare protected fixture DACL")
	}
	name, _ := windows.UTF16PtrFromString(path)
	handle, err := windows.CreateFile(name, windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal("cannot open temporary creation-time fixture")
	}
	creation := windows.NsecToFiletime(time.Date(2003, 4, 5, 6, 7, 8, 0, time.UTC).UnixNano())
	setErr := windows.SetFileTime(handle, &creation, nil, nil)
	closeErr := windows.CloseHandle(handle)
	if setErr != nil || closeErr != nil {
		t.Fatal("cannot set temporary creation time")
	}
	before, err := (nativeDiskOps{}).inspect(path)
	if err != nil {
		t.Fatal("cannot inspect prepared fixture")
	}
	stagePath, backup := filepath.Join(filepath.Dir(path), "staging.tmp"), filepath.Join(filepath.Dir(path), "backup.bak")
	stage, err := (nativeDiskOps{}).create(stagePath, before.security)
	if err != nil {
		t.Fatal("cannot stage replacement")
	}
	next := []byte(`{"device_id":"native-fixture","theme_mode":"light"}`)
	_, writeErr := stage.Write(next)
	syncErr := stage.Sync()
	closeErr = stage.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		t.Fatal("cannot complete staged fixture")
	}
	if err := (nativeDiskOps{}).replace(path, stagePath, backup); err != nil {
		t.Fatal("native temporary replacement failed")
	}
	after, err := (nativeDiskOps{}).inspect(path)
	old, backupErr := os.ReadFile(backup)
	if err != nil || backupErr != nil || !bytes.Equal(old, previous) || !bytes.Equal(after.data, next) || after.security.String() != before.security.String() || after.identity == before.identity {
		t.Fatal("replacement did not preserve original backup/access or publish new file")
	}
	handle, err = windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal("cannot inspect committed creation time")
	}
	info, infoErr := configFileInfo(handle)
	closeErr = windows.CloseHandle(handle)
	if infoErr != nil || closeErr != nil || info.CreationTime != creation {
		t.Fatal("native replacement changed original creation time")
	}
}

func TestNativeConfigInitialPublicationDoesNotReplaceDestination(t *testing.T) {
	for _, raced := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "config.json")
		stagePath := path + ".tmp"
		if err := os.WriteFile(stagePath, []byte("new fixture"), 0600); err != nil {
			t.Fatal("cannot create publication fixture")
		}
		if raced {
			if err := os.WriteFile(path, []byte("other fixture owner"), 0600); err != nil {
				t.Fatal("cannot create competing fixture")
			}
		}
		err := (nativeDiskOps{}).publishNew(stagePath, path)
		data, readErr := os.ReadFile(path)
		if readErr != nil || raced && (err == nil || string(data) != "other fixture owner") || !raced && (err != nil || string(data) != "new fixture") {
			t.Fatal("first publication replaced a competing destination or failed ordinary creation")
		}
	}
}

func TestNativeConfigRejectsUnsupportedObjectsWithoutChangingBytes(t *testing.T) {
	for _, mode := range []string{"hardlink", "readonly", "directory", "sharing denial"} {
		t.Run(mode, func(t *testing.T) {
			path, previous := nativeSettingsFixture(t)
			var handle windows.Handle = windows.InvalidHandle
			switch mode {
			case "hardlink":
				if err := os.Link(path, path+".link"); err != nil {
					t.Fatal("cannot prepare temporary hardlink")
				}
			case "readonly":
				if err := os.Chmod(path, 0400); err != nil {
					t.Fatal("cannot prepare readonly fixture")
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			case "directory":
				path = filepath.Dir(path)
			case "sharing denial":
				name, _ := windows.UTF16PtrFromString(path)
				var err error
				handle, err = windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0)
				if err != nil {
					t.Fatal("cannot prepare sharing-denied fixture")
				}
				t.Cleanup(func() {
					if handle != windows.InvalidHandle {
						_ = windows.CloseHandle(handle)
					}
				})
			}
			if _, err := (nativeDiskOps{}).inspect(path); err == nil {
				t.Error("unsupported or busy settings file was accepted")
			}
			if handle != windows.InvalidHandle {
				_ = windows.CloseHandle(handle)
				handle = windows.InvalidHandle
			}
			if mode != "directory" {
				got, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(got, previous) {
					t.Error("rejected object contents changed")
				}
			}
		})
	}
}

func TestNativeConfigPathAndInheritedEncryptionPolicy(t *testing.T) {
	for _, kind := range []uint32{windows.DRIVE_UNKNOWN, windows.DRIVE_NO_ROOT_DIR, windows.DRIVE_REMOTE, windows.DRIVE_CDROM, windows.DRIVE_RAMDISK} {
		if supportedConfigDrive(kind) {
			t.Error("unestablished/nonlocal drive accepted")
		}
	}
	for _, path := range []string{`\\server\share\config.json`, `\\?\C:\config.json`, "relative.json", `C:\fixture.json:stream`, `C:\ambiguous.\config.json`, `C:\ambiguous \config.json`} {
		if !errors.Is(localConfigPath(path), errUnsupportedConfigLocation) {
			t.Error("unsupported settings namespace was accepted")
		}
	}
	for _, flags := range []uint32{windows.FILE_ATTRIBUTE_REPARSE_POINT, windows.FILE_ATTRIBUTE_ENCRYPTED} {
		if supportedConfigAncestor(windows.FILE_ATTRIBUTE_DIRECTORY|flags) || supportedConfigFile(flags, 1) {
			t.Error("linked/encrypted target or inherited directory encryption accepted")
		}
	}
	if !supportedConfigAncestor(windows.FILE_ATTRIBUTE_DIRECTORY) || supportedConfigAncestor(windows.FILE_ATTRIBUTE_NORMAL) || !supportedConfigFile(windows.FILE_ATTRIBUTE_NORMAL, 1) || supportedConfigFile(windows.FILE_ATTRIBUTE_NORMAL, 2) {
		t.Error("ordinary file/ancestor policy changed")
	}
}
