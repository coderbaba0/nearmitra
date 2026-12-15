//go:build windows

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/protocols/models"
)

func snapshotAIConfigFixture(t *testing.T) (string, AppConfig, []byte) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("USERPROFILE", filepath.Join(root, "profile"))
	path := filepath.Join(root, "NearMitra", "config.json")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal("cannot prepare temporary snapshot directory")
	}
	cfg := AppConfig{
		DeviceID: "snapshot-fixture", DeviceName: "Fixture", AvatarEmoji: "fixture",
		ThemeMode: "dark", SaveDirectory: filepath.Join(root, "saved"),
		AIConfig: models.AIConfig{Provider: "ollama", OllamaURL: "http://127.0.0.1:11434", OllamaModel: "before:latest"},
	}
	body, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil || os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot prepare temporary snapshot settings")
	}
	return path, cfg, body
}

func snapshotDirectoryNames(t *testing.T, path string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal("cannot inspect temporary snapshot artifacts")
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestReadAIConfigSnapshotUsesDeleteSharingWhileWriterInspectStaysStrict(t *testing.T) {
	path, cfg, before := snapshotAIConfigFixture(t)
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot encode temporary snapshot path")
	}
	// A pre-existing DELETE access requires every new observer to permit
	// delete sharing, even though this test never deletes through that handle.
	holder, err := windows.CreateFile(name, windows.DELETE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal("cannot hold temporary delete-access observer")
	}
	defer windows.CloseHandle(holder)
	if _, err := (nativeDiskOps{}).inspect(path); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Fatal("strict writer inspection unexpectedly permits delete sharing")
	}
	got, err := ReadAIConfig()
	if err != nil || !reflect.DeepEqual(got, cfg.AIConfig) {
		t.Fatal("actual read-only AI consumer still blocks native replacement")
	}
	after, err := readConfigSnapshot(path)
	if err != nil || !bytes.Equal(after.data, before) || !reflect.DeepEqual(snapshotDirectoryNames(t, path), []string{"config.json"}) {
		t.Fatal("read-only AI consumer modified settings or created artifacts")
	}
}

func TestConfigSnapshotRemainsCoherentAcrossGuardedReplacement(t *testing.T) {
	path, cfg, before := snapshotAIConfigFixture(t)
	store := newConfigDiskStore(path)
	initial, err := store.read()
	if err != nil {
		t.Fatal("cannot initialize temporary guarded owner")
	}
	initialPrincipals := nativeTargetPrincipals(t, path, initial)
	// Use the exact opener/sharing mode consumed by readConfigSnapshot.
	file, err := openConfigReadFile(path, configSnapshotSharing)
	if err != nil {
		t.Fatal("cannot hold temporary read-only snapshot")
	}
	defer file.Close()
	handle := windows.Handle(file.Fd())
	oldInfo, err := configFileInfo(handle)
	if err != nil {
		t.Fatal("snapshot failed ordinary-file checks before replacement")
	}
	oldSecurity, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil || nativeAccessSignature(oldSecurity) != nativeAccessSignature(initial.security) {
		t.Fatal("snapshot access metadata is not from the opened object")
	}
	if nativeHandlePrincipals(t, handle) != initialPrincipals {
		t.Fatal("snapshot owner/group is not from the expected opened object")
	}
	name, _ := windows.UTF16PtrFromString(path)
	inPlace, err := windows.CreateFile(name, windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if err == nil {
		windows.CloseHandle(inPlace)
		t.Fatal("read-only snapshot permits in-place modification")
	}
	if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Fatal("in-place write was not excluded by snapshot sharing")
	}
	cfg.AIConfig.OllamaModel = "after:latest"
	next, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal("cannot encode replacement fixture")
	}
	result := store.write(next)
	if result.outcome != committed || result.err != nil || result.warning != nil || store.blocked != nil || checkConfigPending(path) != nil {
		t.Fatal("a read-only snapshot blocked guarded replacement or required recovery")
	}
	// Replacement can unlink the old object. Its already-captured ordinary
	// metadata remains the snapshot's identity; do not relax links==1 policy.
	var oldAfter windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(handle, &oldAfter) != nil || oldAfter.VolumeSerialNumber != oldInfo.VolumeSerialNumber || oldAfter.FileIndexHigh != oldInfo.FileIndexHigh || oldAfter.FileIndexLow != oldInfo.FileIndexLow {
		t.Fatal("held snapshot changed file identity after replacement")
	}
	if oldAfter.NumberOfLinks == 0 {
		if _, err := configFileInfo(handle); err != errUnsupportedConfigLocation {
			t.Fatal("snapshot work weakened the existing single-link policy")
		}
	}
	securityAfter, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil || !nativeHeldAccessEqual(oldSecurity, securityAfter, oldAfter.NumberOfLinks) {
		logNativeAccessDifference(t, oldSecurity, securityAfter)
		t.Fatal("held snapshot changed its opened-object access metadata")
	}
	if nativeHandlePrincipals(t, handle) != initialPrincipals {
		t.Fatal("held snapshot changed its opened-object owner/group")
	}
	oldBytes, err := io.ReadAll(file)
	var oldConfig AppConfig
	if err != nil || !bytes.Equal(oldBytes, before) || json.Unmarshal(oldBytes, &oldConfig) != nil || oldConfig.AIConfig.OllamaModel != "before:latest" {
		t.Fatal("held snapshot mixed old and newly published model settings")
	}
	current, err := (nativeDiskOps{}).inspect(path)
	if err != nil || !bytes.Equal(current.data, next) || current.identity == initial.identity {
		t.Fatal("guarded replacement did not publish a distinct complete object")
	}
	if nativeTargetPrincipals(t, path, current) != initialPrincipals {
		t.Fatal("guarded replacement changed the published object owner/group")
	}
	got, err := ReadAIConfig()
	if err != nil || got.OllamaModel != "after:latest" {
		t.Fatal("next AI snapshot did not read the new selected model")
	}
	if !reflect.DeepEqual(snapshotDirectoryNames(t, path), []string{"config.json", "config.json.lock-v1"}) {
		t.Fatal("successful overlapping snapshot left staging or recovery artifacts")
	}
}

func TestReadAIConfigSnapshotPreservesRecoveryBarrier(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(map[bool]string{false: "canonical present", true: "canonical missing"}[missing], func(t *testing.T) {
			path, _, before := snapshotAIConfigFixture(t)
			if missing && os.Remove(path) != nil {
				t.Fatal("cannot prepare missing canonical fixture")
			}
			if os.WriteFile(configPendingPath(path), []byte("invalid synthetic intent"), 0600) != nil {
				t.Fatal("cannot prepare temporary recovery barrier")
			}
			names := snapshotDirectoryNames(t, path)
			if cfg, err := ReadAIConfig(); err != errConfigRecovery || !reflect.DeepEqual(cfg, models.AIConfig{}) {
				t.Fatal("snapshot consumed pending recovery as defaults or model readiness")
			}
			if !reflect.DeepEqual(snapshotDirectoryNames(t, path), names) {
				t.Fatal("snapshot repaired or removed recovery evidence")
			}
			if missing {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatal("snapshot recreated the missing canonical file")
				}
			} else if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, before) {
				t.Fatal("snapshot modified saved settings behind recovery barrier")
			}
		})
	}
}

func TestReadAIConfigSnapshotPreservesUnsupportedAndInvalidRefusal(t *testing.T) {
	for _, mode := range []string{"hardlink", "readonly", "directory", "invalid JSON", "invalid UTF8"} {
		t.Run(mode, func(t *testing.T) {
			path, _, _ := snapshotAIConfigFixture(t)
			switch mode {
			case "hardlink":
				if os.Link(path, path+".link") != nil {
					t.Fatal("cannot prepare temporary hardlink")
				}
			case "readonly":
				if os.Chmod(path, 0444) != nil {
					t.Fatal("cannot prepare temporary read-only file")
				}
				defer os.Chmod(path, 0600)
			case "directory":
				if os.Remove(path) != nil || os.Mkdir(path, 0700) != nil {
					t.Fatal("cannot prepare temporary directory target")
				}
			case "invalid JSON":
				if os.WriteFile(path, []byte(`{"ai_config":`), 0600) != nil {
					t.Fatal("cannot prepare invalid temporary JSON")
				}
			case "invalid UTF8":
				if os.WriteFile(path, []byte{'{', '"', 0xff, '"', ':', '0', '}'}, 0600) != nil {
					t.Fatal("cannot prepare invalid temporary UTF8")
				}
			}
			names := snapshotDirectoryNames(t, path)
			if cfg, err := ReadAIConfig(); err == nil || !reflect.DeepEqual(cfg, models.AIConfig{}) {
				t.Fatal("read-only snapshot weakened existing file/data policy")
			}
			if !reflect.DeepEqual(snapshotDirectoryNames(t, path), names) {
				t.Fatal("rejected snapshot created or removed settings artifacts")
			}
		})
	}
}
