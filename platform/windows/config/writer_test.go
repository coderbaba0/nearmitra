package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

func writerFixture(t *testing.T) (*ConfigManager, []byte) {
	t.Helper()
	cfg := permissionSnapshotFixture()
	path := filepath.Join(t.TempDir(), "config.json")
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return &ConfigManager{config: cfg, path: path}, data
}

func TestConfigWriterFailureKeepsRAMRevocationAndPreviousDiskBytes(t *testing.T) {
	cm, previous := writerFixture(t)
	failure := errors.New("synthetic configuration write failure")
	var writes []AppConfig
	cm.writeFile = func(path string, data []byte, mode os.FileMode) error {
		if path != cm.path || mode != 0644 {
			t.Error("configuration write path or mode changed")
		}
		var cfg AppConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
		writes = append(writes, cfg)
		return failure
	}
	ai := cm.GetConfig().AIConfig
	ai.ShareAI, ai.AllowedPeers, ai.RevokedPeers = false, nil, []string{"allowed-a"}
	cm.SetAIConfig(ai)
	ai.RevokedPeers[0] = "mutated-input"
	if current := cm.GetConfig().AIConfig; current.ShareAI || current.AllowedPeers != nil ||
		!reflect.DeepEqual(current.RevokedPeers, []string{"allowed-a"}) {
		t.Error("failed persistence reverted the current AI revocation or lost the detached setter input")
	}
	cm.RemoveTrustedDevice("trusted-a")
	if current := cm.GetStreamingSecurity(); !reflect.DeepEqual(current.TrustedDevices, []string{"trusted-b"}) {
		t.Error("failed persistence reverted the current stream trust removal")
	}
	security := models.StreamingSecurityConfig{TrustedDevices: []string{}}
	cm.SetStreamingSecurity(security)
	current := cm.GetStreamingSecurity()
	if current.AllowCamera || current.AllowAudio || current.AllowScreen || current.AlwaysTrust ||
		current.TrustedDevices == nil || len(current.TrustedDevices) != 0 {
		t.Error("failed persistence restored media access or changed empty-list semantics")
	}
	if err := cm.Save(); err != failure {
		t.Errorf("Save error = %v, want the exact writer error", err)
	}
	if len(writes) != 4 {
		t.Errorf("owner setter/Save writes = %d, want 4", len(writes))
	}
	if len(writes) == 4 {
		if writes[0].AIConfig.ShareAI || !reflect.DeepEqual(writes[0].AIConfig.RevokedPeers, []string{"allowed-a"}) ||
			!reflect.DeepEqual(writes[1].StreamingSecurity.TrustedDevices, []string{"trusted-b"}) ||
			writes[2].StreamingSecurity.AllowCamera || !reflect.DeepEqual(writes[2], writes[3]) {
			t.Error("persistence did not receive the actual current owner updates")
		}
	}
	after, err := os.ReadFile(cm.path)
	if err != nil || !bytes.Equal(after, previous) {
		t.Error("failed injected write changed the previous temporary disk bytes", err)
	}
}

func TestConfigWriterConsumesExistingSettingsSetters(t *testing.T) {
	for _, tc := range []struct {
		name  string
		set   func(*ConfigManager)
		check func(AppConfig) bool
	}{
		{"theme", func(cm *ConfigManager) { cm.SetThemeMode("light") }, func(cfg AppConfig) bool { return cfg.ThemeMode == "light" }},
		{"profile", func(cm *ConfigManager) { cm.SetDeviceIdentity("Research PC", "fixture-icon") }, func(cfg AppConfig) bool {
			return cfg.DeviceName == "Research PC" && cfg.AvatarEmoji == "fixture-icon" && cfg.DeviceID == "fixture-pc"
		}},
		{"notifications", func(cm *ConfigManager) { cm.SetNotifications(false) }, func(cfg AppConfig) bool { return !cfg.NotificationsEnabled }},
		{"trusted device", func(cm *ConfigManager) { cm.AddTrustedDevice("trusted-c") }, func(cfg AppConfig) bool {
			return reflect.DeepEqual(cfg.StreamingSecurity.TrustedDevices, []string{"trusted-a", "trusted-b", "trusted-c"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cm, previous := writerFixture(t)
			calls := 0
			cm.writeFile = func(path string, data []byte, mode os.FileMode) error {
				calls++
				var cfg AppConfig
				if err := json.Unmarshal(data, &cfg); err != nil {
					t.Fatal(err)
				}
				if path != cm.path || mode != 0644 || !tc.check(cfg) {
					t.Error("settings setter did not reach the existing file contract")
				}
				return nil
			}
			tc.set(cm)
			if calls != 1 || !tc.check(cm.GetConfig()) {
				t.Errorf("setter writes = %d, want one current update", calls)
			}
			after, err := os.ReadFile(cm.path)
			if err != nil || !bytes.Equal(after, previous) {
				t.Error("injected writer was bypassed", err)
			}
		})
	}
}

func TestConfigLoadConsumesWriterAndPreservesValidDecodeBehavior(t *testing.T) {
	// Malformed inputs are now covered by the fail-closed load regression;
	// their former unconditional re-save is deliberately no longer compatible.
	cm, _ := writerFixture(t)
	want := permissionSnapshotFixture()
	want.DeviceID, want.DeviceName, want.ThemeMode = "saved-pc", "Saved PC", "light"
	body, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cm.path, body, 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	cm.writeFile = func(path string, data []byte, mode os.FileMode) error {
		calls++
		expected, err := json.MarshalIndent(want, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if path != cm.path || mode != 0644 || !bytes.Equal(data, expected) {
			t.Error("startup changed its path, formatting or saved identity")
		}
		return errors.New("synthetic startup write failure")
	}
	cm.load()
	if calls != 1 || cm.StartupError() != errStartupConfig || !reflect.DeepEqual(cm.GetConfig(), AppConfig{}) {
		t.Error("failed startup publication exposed settings instead of refusing startup", calls)
	}
	after, err := os.ReadFile(cm.path)
	if err != nil || !bytes.Equal(after, body) {
		t.Error("startup bypassed its writer after injected failure", err)
	}
}

func TestConfigWriterNilFallbackPreservesJSONAndPermissionLists(t *testing.T) {
	for _, list := range [][]string{nil, {}, {"fixture-peer"}} {
		cm, _ := writerFixture(t)
		cm.config.AIConfig.AllowedPeers, cm.config.AIConfig.RevokedPeers = list, list
		cm.config.StreamingSecurity.TrustedDevices = list
		if cm.writeFile != nil {
			t.Fatal("literal manager unexpectedly requires writer setup")
		}
		if err := cm.Save(); err != nil {
			t.Fatal(err)
		}
		expected, err := json.MarshalIndent(cm.config, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		after, err := os.ReadFile(cm.path)
		if err != nil || !bytes.Equal(after, expected) {
			t.Error("fallback changed existing JSON bytes", err)
		}
		var saved AppConfig
		if err := json.Unmarshal(after, &saved); err != nil {
			t.Fatal(err)
		}
		if (saved.AIConfig.AllowedPeers == nil) != (list == nil) ||
			(saved.AIConfig.RevokedPeers == nil) != (list == nil) ||
			(saved.StreamingSecurity.TrustedDevices == nil) != (list == nil) {
			t.Error("fallback changed nil versus nonnil empty permission lists")
		}
	}
}

func TestConfigWriterRemainsSerializedByExistingOwnerLock(t *testing.T) {
	cm, previous := writerFixture(t)
	var active, peak, calls atomic.Int32
	cm.writeFile = func(path string, data []byte, mode os.FileMode) error {
		concurrent := active.Add(1)
		defer active.Add(-1)
		for prior := peak.Load(); concurrent > prior && !peak.CompareAndSwap(prior, concurrent); prior = peak.Load() {
		}
		runtime.Gosched()
		var cfg AppConfig
		if json.Unmarshal(data, &cfg) != nil || path != cm.path || mode != 0644 || cfg.DeviceID != "fixture-pc" {
			t.Error("concurrent save lost the file contract")
		}
		calls.Add(1)
		return nil
	}
	var workers sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func() { defer workers.Done(); <-start; cm.SetThemeMode("light") }()
	}
	close(start)
	workers.Wait()
	if calls.Load() != 20 || peak.Load() != 1 {
		t.Errorf("writer calls=%d peak concurrent=%d, want 20/1", calls.Load(), peak.Load())
	}
	after, err := os.ReadFile(cm.path)
	if err != nil || !bytes.Equal(after, previous) {
		t.Error("concurrent injected writer was bypassed", err)
	}
}
