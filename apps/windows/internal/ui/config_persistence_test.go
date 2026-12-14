package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/transports/lan/network"
)

func TestConfigurationPersistenceHandlers(t *testing.T) {
	if os.Getenv("NEARMITRA_CONFIG_HANDLER_CHILD") != "1" {
		// A child test process gives config.Get its own known temporary path.
		// No test-only production constructor or access to another test's
		// singleton/profile is required. This launches the test binary, not app.
		root := t.TempDir()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestConfigurationPersistenceHandlers$", "-test.count=1")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		cmd.Env = os.Environ()
		for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
			cmd.Env = append(cmd.Env, key+"="+root)
		}
		cmd.Env = append(cmd.Env, "PATH="+filepath.Join(root, "no-executables"), "NEARMITRA_CONFIG_HANDLER_CHILD=1", "NEARMITRA_FIREBASE_RTDB_URL=")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated settings-handler regression failed: %v\n%s", err, output)
		}
		return
	}
	cm := config.Get()
	if cm.StartupError() != nil {
		t.Fatal("temporary configuration did not initialize")
	}
	before := cm.GetConfig()
	t.Cleanup(func() { restorePersistenceHandlerConfig(cm, before) })
	path := filepath.Join(os.Getenv("APPDATA"), "NearMitra", "config.json")
	for _, tc := range []struct {
		name, body string
		handler    func(*HTTPServer, http.ResponseWriter, *http.Request)
		check      func(*testing.T, *config.ConfigManager)
		revoke     bool
	}{
		{"profile", `{"name":"fixture-private-name","emoji":"fixture-icon"}`, (*HTTPServer).handleProfileUpdate, func(t *testing.T, cm *config.ConfigManager) {
			if cm.GetConfig().DeviceName != "fixture-private-name" || cm.GetConfig().AvatarEmoji != "fixture-icon" {
				t.Error("profile RAM update was rolled back")
			}
		}, false},
		{"profile reset", `{}`, (*HTTPServer).handleProfileReset, nil, false},
		{"theme", `{"theme":"light"}`, (*HTTPServer).handleSetTheme, func(t *testing.T, cm *config.ConfigManager) {
			if cm.GetConfig().ThemeMode != "light" {
				t.Error("theme RAM update was rolled back")
			}
		}, false},
		{"notifications", `{"enabled":false}`, (*HTTPServer).handleNotifications, func(t *testing.T, cm *config.ConfigManager) {
			if cm.IsNotificationsEnabled() {
				t.Error("notification RAM update was rolled back")
			}
		}, false},
		{"autostart", `{"enabled":false}`, (*HTTPServer).handleAutoStart, nil, false},
		{"AI model", `{"provider":"ollama","model":"fixture-model"}`, (*HTTPServer).handleAISetModel, func(t *testing.T, cm *config.ConfigManager) {
			if cm.GetConfig().AIConfig.OllamaModel != "fixture-model" {
				t.Error("model RAM update was rolled back")
			}
		}, false},
		{"AI configuration", `{"provider":"ollama","system_prompt":"fixture-private-prompt"}`, (*HTTPServer).handleAISetConfig, func(t *testing.T, cm *config.ConfigManager) {
			if cm.GetConfig().AIConfig.SystemPrompt != "fixture-private-prompt" {
				t.Error("AI RAM update was rolled back")
			}
		}, false},
		{"AI sharing disable", `{"enabled":false}`, (*HTTPServer).handleAIShareToggle, func(t *testing.T, cm *config.ConfigManager) {
			if cm.GetConfig().AIConfig.ShareAI {
				t.Error("AI sharing revocation was rolled back")
			}
		}, false},
		{"AI peer revoke", `{"peer_id":"fixture-peer","allow":false}`, (*HTTPServer).handleAIPeerPermission, func(t *testing.T, cm *config.ConfigManager) {
			cfg := cm.GetConfig().AIConfig
			if len(cfg.AllowedPeers) != 0 || len(cfg.RevokedPeers) != 1 || cfg.RevokedPeers[0] != "fixture-peer" {
				t.Error("AI peer revocation was rolled back")
			}
		}, false},
		{"stream permissions revoke", `{"allow_camera":false,"allow_audio":false,"allow_screen":false,"always_trust":false,"trusted_devices":[]}`, (*HTTPServer).handleStreamingSecurity, func(t *testing.T, cm *config.ConfigManager) {
			security := cm.GetStreamingSecurity()
			if security.AllowCamera || security.AllowAudio || security.AllowScreen || security.AlwaysTrust {
				t.Error("stream permission revocation was rolled back")
			}
		}, true},
		{"stream trust revoke", `{"device_id":"fixture-peer","action":"remove"}`, (*HTTPServer).handleStreamingTrustDevice, func(t *testing.T, cm *config.ConfigManager) {
			if len(cm.GetStreamingSecurity().TrustedDevices) != 0 {
				t.Error("stream trust revocation was rolled back")
			}
		}, true},
		{"stream trust grant", `{"device_id":"fixture-second-peer","action":"add"}`, (*HTTPServer).handleStreamingTrustDevice, func(t *testing.T, cm *config.ConfigManager) {
			if len(cm.GetStreamingSecurity().TrustedDevices) != 2 {
				t.Error("stream trust RAM update was rolled back")
			}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			restorePersistenceHandlerConfig(cm, before)
			security := models.StreamingSecurityConfig{AllowCamera: true, AllowAudio: true, AllowScreen: true, AlwaysTrust: true, TrustedDevices: []string{"fixture-peer"}}
			cm.SetStreamingSecurity(security)
			aiConfig := cm.GetConfig().AIConfig
			aiConfig.ShareAI = true
			aiConfig.AllowedPeers = []string{"fixture-peer"}
			aiConfig.RevokedPeers = nil
			cm.SetAIConfig(aiConfig)
			if err := cm.Save(); err != nil {
				t.Fatal("temporary baseline could not be saved")
			}
			previous, err := os.ReadFile(path)
			if err != nil {
				t.Fatal("temporary baseline could not be read")
			}
			media := newIncomingMediaFixture(t)
			media.attach(t)
			request := media.offer(t)
			media.active(t, request)
			hs := &HTTPServer{cfgMgr: cm, aiService: &ai.AIService{}, discovery: &network.DiscoveryService{}}
			if strings.HasPrefix(tc.name, "profile") {
				// The failure path must return before ScanLANNow. Leave no
				// discovery owner here, so a regression cannot scan real LANs.
				hs.discovery = nil
			}
			hs.incomingMediaOnce.Do(func() { hs.mediaAuthorization = media.m })
			name, err := windows.UTF16PtrFromString(path)
			if err != nil {
				t.Fatal("temporary path invalid")
			}
			// Sharing denied makes inspection fail before any staging/marker or
			// replacement. This is transient; release it before restoring state.
			handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
			if err != nil {
				t.Fatal("temporary file lock failed")
			}
			t.Cleanup(func() {
				if handle != windows.InvalidHandle {
					_ = windows.CloseHandle(handle)
				}
			})
			out := httptest.NewRecorder()
			tc.handler(hs, out, httptest.NewRequest(http.MethodPost, "/fixture-settings", strings.NewReader(tc.body)))
			if out.Code != http.StatusInternalServerError {
				t.Error("failed persistence was reported as successful")
			}
			for _, private := range []string{path, "fixture-private-prompt", "fixture-private-name", "fixture-peer", "fixture-second-peer"} {
				if strings.Contains(out.Body.String(), private) {
					t.Error("settings error exposed private fixture content")
				}
			}
			if strings.Contains(out.Body.String(), `"success":true`) {
				t.Error("failure included the success response")
			}
			if tc.check != nil {
				tc.check(t, cm)
			}
			if tc.revoke && (media.m.request.State != "closed" || len(media.notices) != 1) {
				t.Error("persistence failure delayed media session revocation")
			}
			if err := windows.CloseHandle(handle); err != nil {
				t.Error("temporary file lock cleanup failed")
			}
			handle = windows.InvalidHandle
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, previous) {
				t.Error("definite precommit failure changed persisted bytes")
			}
			if cm.StartupError() != nil {
				t.Error("transient save failure poisoned the running configuration owner")
			}
		})
	}
	// Success and GET contracts remain on the same handlers; no capture,
	// inference, registry operation or device discovery is performed here.
	restorePersistenceHandlerConfig(cm, before)
	hs := &HTTPServer{cfgMgr: cm}
	for _, tc := range []struct {
		handler             func(*HTTPServer, http.ResponseWriter, *http.Request)
		method, body, field string
		want                any
	}{
		{(*HTTPServer).handleAIShareToggle, http.MethodPost, `{"enabled":false}`, "share_ai", false},
		{(*HTTPServer).handleNotifications, http.MethodPost, `{"enabled":false}`, "notifications", false},
		{(*HTTPServer).handleStreamingSecurity, http.MethodPost, `{"allow_camera":false}`, "success", true},
		{(*HTTPServer).handleStreamingSecurity, http.MethodGet, "", "allow_camera", false},
	} {
		out := httptest.NewRecorder()
		tc.handler(hs, out, httptest.NewRequest(tc.method, "/fixture-settings", strings.NewReader(tc.body)))
		var response map[string]any
		if out.Code != 200 || json.Unmarshal(out.Body.Bytes(), &response) != nil || response[tc.field] != tc.want {
			t.Error("existing settings success/GET contract changed")
		}
	}
}

func restorePersistenceHandlerConfig(cm *config.ConfigManager, cfg config.AppConfig) {
	cm.SetDeviceIdentity(cfg.DeviceName, cfg.AvatarEmoji)
	cm.SetThemeMode(cfg.ThemeMode)
	cm.SetSaveDirectory(cfg.SaveDirectory)
	cm.SetAIConfig(cfg.AIConfig)
	cm.SetStreamingSecurity(cfg.StreamingSecurity)
	cm.SetNotifications(cfg.NotificationsEnabled)
}
