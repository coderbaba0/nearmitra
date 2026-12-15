package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

// These managers never call Get/load or use real profile/configuration data.
func permissionSnapshotManager(t *testing.T, cfg AppConfig) *ConfigManager {
	t.Helper()
	return &ConfigManager{config: cfg, path: filepath.Join(t.TempDir(), "config.json")}
}

func permissionSnapshotFixture() AppConfig {
	return AppConfig{
		DeviceID: "fixture-pc", DeviceName: "Fixture PC", AvatarEmoji: "fixture-avatar",
		ThemeMode: "dark", SaveDirectory: "fixture-downloads", AutoStart: true,
		MinimizeTray: false, NotificationsEnabled: true,
		AIConfig: models.AIConfig{
			Enabled: true, ShareAI: true, AllowedPeers: []string{"allowed-a", "allowed-b"},
			RevokedPeers: []string{"revoked-a", "revoked-b"}, Provider: "ollama",
			GeminiModel: "fixture-gemini", GeminiAPIKey: "synthetic-gemini-key",
			OpenAIModel: "fixture-openai", OpenAIAPIKey: "synthetic-openai-key",
			GroqModel: "fixture-groq", GroqAPIKey: "synthetic-groq-key",
			OllamaURL: "http://127.0.0.1:11434", OllamaModel: "fixture:latest",
			Temperature: 0.42, SystemPrompt: "Synthetic fixture prompt",
		},
		StreamingSecurity: models.StreamingSecurityConfig{
			AllowCamera: true, AllowAudio: false, AllowScreen: true, AlwaysTrust: false,
			TrustedDevices: []string{"trusted-a", "trusted-b"},
		},
	}
}

func permissionSnapshotJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func permissionAssertCurrentAndSaved(t *testing.T, cm *ConfigManager, expected []byte) {
	t.Helper()
	if got := permissionSnapshotJSON(t, cm.GetConfig()); !bytes.Equal(got, expected) {
		t.Error("permission mutation escaped its snapshot/input without an explicit manager update")
	}
	if err := cm.Save(); err != nil {
		t.Fatal("temporary configuration save failed", err)
	}
	data, err := os.ReadFile(cm.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved AppConfig
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(permissionSnapshotJSON(t, saved), expected) {
		t.Error("unrelated save persisted an unauthorized alias mutation or changed scalar/JSON values")
	}
}

func TestPermissionSnapshotsCannotMutateManagerState(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*ConfigManager)
	}{
		{"GetConfig allowed peers", func(cm *ConfigManager) { cm.GetConfig().AIConfig.AllowedPeers[0] = "forged-allow" }},
		{"GetConfig revoked peers", func(cm *ConfigManager) { cm.GetConfig().AIConfig.RevokedPeers[0] = "erased-revocation" }},
		{"GetConfig trusted devices", func(cm *ConfigManager) { cm.GetConfig().StreamingSecurity.TrustedDevices[0] = "forged-trust" }},
		{"GetStreamingSecurity trusted devices", func(cm *ConfigManager) { cm.GetStreamingSecurity().TrustedDevices[0] = "forged-trust" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cm := permissionSnapshotManager(t, permissionSnapshotFixture())
			expected := permissionSnapshotJSON(t, permissionSnapshotFixture())
			tc.mutate(cm)
			permissionAssertCurrentAndSaved(t, cm, expected)
		})
	}
}

func TestPermissionSetterInputsCannotMutateManagerStateAfterReturn(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*AppConfig)
	}{
		{"SetAIConfig allowed peers", func(cfg *AppConfig) { cfg.AIConfig.AllowedPeers[0] = "forged-allow" }},
		{"SetAIConfig revoked peers", func(cfg *AppConfig) { cfg.AIConfig.RevokedPeers[0] = "erased-revocation" }},
		{"SetStreamingSecurity trusted devices", func(cfg *AppConfig) { cfg.StreamingSecurity.TrustedDevices[0] = "forged-trust" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cm := permissionSnapshotManager(t, permissionSnapshotFixture())
			input := permissionSnapshotFixture()
			expected := permissionSnapshotJSON(t, input)
			cm.SetAIConfig(input.AIConfig)
			cm.SetStreamingSecurity(input.StreamingSecurity)
			tc.mutate(&input)
			permissionAssertCurrentAndSaved(t, cm, expected)
		})
	}
}

func TestPermissionSnapshotsPreserveNilEmptyAndPopulatedJSON(t *testing.T) {
	for _, tc := range []struct {
		name string
		list []string
		wire string
	}{
		{"nil", nil, "null"},
		{"empty", []string{}, "[]"},
		{"populated", []string{"fixture-peer"}, `["fixture-peer"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cm := permissionSnapshotManager(t, AppConfig{})
			ai := models.AIConfig{AllowedPeers: tc.list, RevokedPeers: tc.list}
			security := models.StreamingSecurityConfig{TrustedDevices: tc.list}
			cm.SetAIConfig(ai)
			cm.SetStreamingSecurity(security)
			cfg := cm.GetConfig()
			if (cfg.AIConfig.AllowedPeers == nil) != (tc.list == nil) || (cfg.AIConfig.RevokedPeers == nil) != (tc.list == nil) ||
				(cfg.StreamingSecurity.TrustedDevices == nil) != (tc.list == nil) || (cm.GetStreamingSecurity().TrustedDevices == nil) != (tc.list == nil) {
				t.Error("nil and nonnil empty permission lists were conflated")
			}
			for _, projection := range []struct {
				value any
				names []string
			}{
				{cfg.AIConfig, []string{"allowed_peers", "revoked_peers"}},
				{cfg.StreamingSecurity, []string{"trusted_devices"}},
				{cm.GetStreamingSecurity(), []string{"trusted_devices"}},
			} {
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(permissionSnapshotJSON(t, projection.value), &fields); err != nil {
					t.Fatal(err)
				}
				for _, name := range projection.names {
					if raw, present := fields[name]; !present || string(raw) != tc.wire {
						t.Errorf("%s JSON = %s, want %s", name, raw, tc.wire)
					}
				}
			}
			permissionAssertCurrentAndSaved(t, cm, permissionSnapshotJSON(t, AppConfig{AIConfig: ai, StreamingSecurity: security}))
		})
	}
}

func TestPermissionRetainedSnapshotsSurviveExplicitOwnerUpdates(t *testing.T) {
	cm := permissionSnapshotManager(t, permissionSnapshotFixture())
	retained := cm.GetConfig()
	retainedSecurity := cm.GetStreamingSecurity()
	before := permissionSnapshotJSON(t, retained)
	beforeSecurity := permissionSnapshotJSON(t, retainedSecurity)

	replacementAI := permissionSnapshotFixture().AIConfig
	replacementAI.Provider = "groq"
	replacementAI.AllowedPeers = []string{"allowed-c"}
	replacementAI.RevokedPeers = []string{"revoked-c"}
	cm.SetAIConfig(replacementAI)
	cm.AddTrustedDevice("trusted-c")
	cm.AddTrustedDevice("trusted-c") // Existing duplicate suppression stays intact.
	cm.RemoveTrustedDevice("trusted-b")
	if !bytes.Equal(permissionSnapshotJSON(t, retained), before) || !bytes.Equal(permissionSnapshotJSON(t, retainedSecurity), beforeSecurity) {
		t.Error("an older snapshot changed after explicit owner updates")
	}
	expected := permissionSnapshotFixture()
	expected.AIConfig = replacementAI
	expected.StreamingSecurity.TrustedDevices = []string{"trusted-a", "trusted-c"}
	permissionAssertCurrentAndSaved(t, cm, permissionSnapshotJSON(t, expected))
}
