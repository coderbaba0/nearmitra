package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/protocols/models"
)

func failedLoadFixture(t *testing.T, body []byte) (*ConfigManager, *int) {
	t.Helper()
	cm, _ := writerFixture(t)
	if err := os.WriteFile(cm.path, body, 0600); err != nil {
		t.Fatal(err)
	}
	writes := new(int)
	cm.writeFile = func(path string, data []byte, mode os.FileMode) error {
		*writes += 1
		return os.WriteFile(path, data, mode)
	}
	return cm, writes
}

func TestNilConfigOwnerReportsStaticStartupFailure(t *testing.T) {
	var cm *ConfigManager
	if cm.StartupError() != errStartupConfig {
		t.Error("typed nil configuration owner did not fail closed")
	}
}

func TestConfigLoadRejectsInvalidSavedJSONWithoutRewrite(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"malformed", `{"device_id":`},
		{"empty", ""},
		{"whitespace", " \n\t"},
		{"null", "null"},
		{"array", "[]"},
		{"scalar", `"fixture-value"`},
		{"trailing object", `{} {}`},
		{"trailing invalid", `{} fixture-invalid`},
		{"wrong typed preference", `{"device_id":"changed-id","auto_start":"not-a-bool"}`},
		{"invalid UTF-8", "{\"device_id\":\"\xff\"}"},
		{"partial grant decode", `{"ai_config":{"allowed_peers":["forged-peer"],"revoked_peers":123},"streaming_security":{"trusted_devices":["forged-trust"]}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(tc.body)
			cm, writes := failedLoadFixture(t, body)
			retainedAllowed := cm.config.AIConfig.AllowedPeers
			retainedRevoked := cm.config.AIConfig.RevokedPeers
			retainedTrusted := cm.config.StreamingSecurity.TrustedDevices
			cm.load()
			if cm.StartupError() != errStartupConfig {
				t.Error("invalid saved configuration did not report the static startup failure")
			}
			if *writes != 0 {
				t.Error("invalid saved configuration reached the file writer")
			}
			if !reflect.DeepEqual(cm.GetConfig(), AppConfig{}) {
				t.Error("invalid saved configuration exposed identity, credentials or permissions")
			}
			if !reflect.DeepEqual(retainedAllowed, []string{"allowed-a", "allowed-b"}) ||
				!reflect.DeepEqual(retainedRevoked, []string{"revoked-a", "revoked-b"}) ||
				!reflect.DeepEqual(retainedTrusted, []string{"trusted-a", "trusted-b"}) {
				t.Error("failed decoding mutated retained permission-list storage")
			}
			after, err := os.ReadFile(cm.path)
			if err != nil || !bytes.Equal(after, body) {
				t.Error("invalid saved configuration was rewritten", err)
			}
		})
	}
}

func TestConfigLoadReadFailureDoesNotWrite(t *testing.T) {
	cm, writes := failedLoadFixture(t, []byte(`{"device_id":"saved-fixture"}`))
	before, err := os.ReadFile(cm.path)
	if err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(cm.path)
	if err != nil {
		t.Fatal(err)
	}
	// Deny sharing on this disposable ordinary file. ReadFile must fail without
	// relying on Unix mode bits or changing any real user permissions.
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if handle != windows.InvalidHandle {
			_ = windows.CloseHandle(handle)
		}
	})
	cm.load()
	closeErr := windows.CloseHandle(handle)
	handle = windows.InvalidHandle
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if *writes != 0 || !reflect.DeepEqual(cm.GetConfig(), AppConfig{}) {
		t.Error("unreadable saved configuration was treated as fresh defaults")
	}
	if cm.StartupError() != errStartupConfig {
		t.Error("read failure lost the static startup failure")
	}
	after, err := os.ReadFile(cm.path)
	if err != nil || !bytes.Equal(before, after) {
		t.Error("unreadable saved file bytes changed", err)
	}
}

func TestConfigLoadDirectoryIsNotMissingConfiguration(t *testing.T) {
	cm := &ConfigManager{config: permissionSnapshotFixture(), path: filepath.Join(t.TempDir(), "config.json")}
	if err := os.Mkdir(cm.path, 0700); err != nil {
		t.Fatal(err)
	}
	writes := 0
	cm.writeFile = func(string, []byte, os.FileMode) error { writes++; return nil }
	cm.load()
	if writes != 0 || !reflect.DeepEqual(cm.GetConfig(), AppConfig{}) {
		t.Error("directory read failure was treated as missing configuration")
	}
}

func TestFailedConfigOwnerBlocksEveryMutationAndRegistryAction(t *testing.T) {
	// Defense in depth for this regression fixture: even a broken guard cannot
	// launch reg.exe from PATH and modify the real user's startup preference.
	t.Setenv("PATH", filepath.Join(t.TempDir(), "no-executables"))
	body := []byte(`{"fixture-private-content":`)
	cm, writes := failedLoadFixture(t, body)
	cm.load()
	failure := cm.StartupError()
	if failure != errStartupConfig {
		t.Fatal("fixture did not enter failed startup state")
	}
	cm.SetThemeMode("light")
	cm.SetSaveDirectory(filepath.Join(t.TempDir(), "not-created"))
	cm.SetDeviceName("changed")
	cm.SetDeviceIdentity("changed", "changed")
	if name, emoji := cm.ResetDeviceIdentity(); name != "" || emoji != "" {
		t.Error("failed owner attempted identity reset")
	}
	cm.SetAIConfig(permissionSnapshotFixture().AIConfig)
	cm.SetStreamingSecurity(permissionSnapshotFixture().StreamingSecurity)
	cm.AddTrustedDevice("forged-grant")
	cm.RemoveTrustedDevice("trusted-a")
	cm.SetNotifications(true)
	for _, enabled := range []bool{true, false} {
		if err := cm.SetAutoStart(enabled); err != failure {
			t.Error("failed owner reached the registry action or changed its startup failure")
		}
	}
	if err := cm.Save(); err != failure {
		t.Error("failed owner permitted Save or lost the exact startup failure")
	}
	if !reflect.DeepEqual(cm.GetConfig(), AppConfig{}) || !reflect.DeepEqual(cm.config, AppConfig{}) ||
		!reflect.DeepEqual(cm.GetStreamingSecurity(), models.StreamingSecurityConfig{}) ||
		cm.IsNotificationsEnabled() || cm.IsAutoStartEnabled() || *writes != 0 {
		t.Error("failed owner exposed settings/permissions, accepted a mutation or wrote the file")
	}
	if failure.Error() != "saved configuration is unavailable or invalid; startup refused" {
		t.Error("startup failure exposed raw filesystem or input details")
	}
	after, err := os.ReadFile(cm.path)
	if err != nil || !bytes.Equal(after, body) {
		t.Error("failed owner mutations rewrote the saved file", err)
	}
}

func TestFailedConfigOwnerDoesNotAutomaticallyRecover(t *testing.T) {
	cm, writes := failedLoadFixture(t, []byte("null"))
	cm.load()
	if cm.StartupError() != errStartupConfig {
		t.Fatal("fixture did not enter failed startup state")
	}
	repaired, err := json.Marshal(permissionSnapshotFixture())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cm.path, repaired, 0600); err != nil {
		t.Fatal(err)
	}
	cm.load()
	if cm.StartupError() != errStartupConfig || *writes != 0 || !reflect.DeepEqual(cm.GetConfig(), AppConfig{}) {
		t.Error("failed owner automatically re-enabled itself")
	}
	after, err := os.ReadFile(cm.path)
	if err != nil || !bytes.Equal(after, repaired) {
		t.Error("failed owner rewrote the repaired temporary file", err)
	}
	// A separately constructed owner represents the next explicit startup, not
	// an automatic live repair or transfer of grants into the failed owner.
	restarted := &ConfigManager{config: permissionSnapshotFixture(), path: cm.path}
	restarted.load()
	if restarted.StartupError() != nil || !reflect.DeepEqual(restarted.GetConfig(), permissionSnapshotFixture()) {
		t.Error("a subsequent explicit owner could not load the valid existing file")
	}
}

func TestConfigMissingAndValidLegacyFilesKeepExistingDefaults(t *testing.T) {
	for _, mode := range []string{"missing", "sparse object", "unknown fields"} {
		t.Run(mode, func(t *testing.T) {
			cm := &ConfigManager{config: permissionSnapshotFixture(), path: filepath.Join(t.TempDir(), "config.json")}
			if mode != "missing" {
				body := []byte(`{}`)
				if mode == "unknown fields" {
					body = []byte(`{"future_fixture_field":true}`)
				}
				if err := os.WriteFile(cm.path, body, 0600); err != nil {
					t.Fatal(err)
				}
			}
			writes := 0
			cm.writeFile = func(path string, data []byte, mode os.FileMode) error {
				writes++
				return os.WriteFile(path, data, mode)
			}
			cm.load()
			if cm.StartupError() != nil || writes != 1 || !reflect.DeepEqual(cm.GetConfig(), permissionSnapshotFixture()) {
				t.Error("valid/missing configuration changed the existing defaults or save behavior")
			}
			want, err := json.MarshalIndent(permissionSnapshotFixture(), "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			after, err := os.ReadFile(cm.path)
			if err != nil || !bytes.Equal(after, want) {
				t.Error("valid/missing configuration changed existing persisted JSON", err)
			}
		})
	}
}
