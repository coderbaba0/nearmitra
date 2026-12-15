// Package config manages application settings and persistence under %AppData%\NearMitra\config.json
package config

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"unicode/utf8"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/credentials"
)

// AppConfig represents full persistent user preferences.
type AppConfig struct {
	DeviceID             string                         `json:"device_id"`
	DeviceName           string                         `json:"device_name"`
	AvatarEmoji          string                         `json:"avatar_emoji"`
	ThemeMode            string                         `json:"theme_mode"` // "dark", "light", "system"
	SaveDirectory        string                         `json:"save_directory"`
	AutoStart            bool                           `json:"auto_start"`
	MinimizeTray         bool                           `json:"minimize_tray"`
	NotificationsEnabled bool                           `json:"notifications_enabled"`
	AIConfig             models.AIConfig                `json:"ai_config"`
	StreamingSecurity    models.StreamingSecurityConfig `json:"streaming_security"`
}

// ConfigManager handles thread-safe loading and saving of preferences.
type ConfigManager struct {
	mu         sync.RWMutex
	config     AppConfig
	path       string
	startupErr error
	disk       *configDiskStore
	// Persisted references stay outside AppConfig/public JSON. Resolved values
	// are runtime-only and never copied back into the persisted preferences.
	aiCredentialsRaw     json.RawMessage
	aiCredentialRefs     map[string]credentials.Reference
	aiCredentialKeys     map[string]string
	aiCredentialsInvalid bool
	aiCredentialStore    credentials.Store
	// A nil callback uses the guarded native writer. This private test seam
	// preserves exact injected errors without exposing raw native errors.
	// Configure before use; called under mu, so a writer must not reenter cm.
	writeFile func(string, []byte, os.FileMode) error
}

var (
	instance         *ConfigManager
	once             sync.Once
	errStartupConfig = errors.New("saved configuration is unavailable or invalid; startup refused")
)

// Get returns the singleton ConfigManager instance.
func Get() *ConfigManager {
	once.Do(func() {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = "."
		}
		dir := filepath.Join(appData, "NearMitra")

		downloadsDir := filepath.Join(os.Getenv("USERPROFILE"), "Downloads", "NearMitra")

		cm := &ConfigManager{
			path: filepath.Join(dir, "config.json"),
			config: AppConfig{
				AvatarEmoji:          "💻",
				ThemeMode:            "dark",
				SaveDirectory:        downloadsDir,
				AutoStart:            false,
				MinimizeTray:         true,
				NotificationsEnabled: true,
				AIConfig:             defaultAIConfig(),
				StreamingSecurity: models.StreamingSecurityConfig{
					AllowCamera:    true,
					AllowAudio:     true,
					AllowScreen:    true,
					AlwaysTrust:    true,
					TrustedDevices: []string{},
				},
			},
		}

		// Reject unsupported/recovery locations before creating even first-use
		// profile folders. The loader rechecks under its cooperating-writer lock.
		path, pathErr := filepath.Abs(cm.path)
		if pathErr != nil || checkConfigPending(path) != nil {
			cm.failStartupUnsafe()
			instance = cm
			return
		}
		if _, err := inspectSettingsFile(path); err != nil {
			cm.failStartupErrorUnsafe(err)
			instance = cm
			return
		}
		_ = os.MkdirAll(dir, 0755)
		_ = os.MkdirAll(downloadsDir, 0755)
		cm.load()
		instance = cm
	})
	return instance
}

// load reads config from disk or initializes defaults only for a missing file.
// An invalid/unreadable existing file is never rewritten or repaired. Failure
// is latched for this owner; a new process must explicitly retry after repair.
func (cm *ConfigManager) load() {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return
	}

	if cm.disk == nil {
		cm.disk = newSettingsDiskStore(cm.path)
	}
	target, err := cm.disk.read()
	if err != nil {
		cm.failStartupErrorUnsafe(err)
		return
	}
	if int64(len(target.data)) > localfile.MaxSettingsBytes {
		cm.failStartupErrorUnsafe(errSettingsSizeLimit)
		return
	}
	candidate := cm.config
	rawCredentials := bytes.Clone(cm.aiCredentialsRaw)
	candidate.AIConfig = copyAIConfig(candidate.AIConfig)
	candidate.StreamingSecurity = copyStreamingSecurity(candidate.StreamingSecurity)
	if target.exists {
		trimmed := bytes.TrimSpace(target.data)
		if len(trimmed) == 0 || trimmed[0] != '{' || !utf8.Valid(target.data) || json.Unmarshal(target.data, &candidate) != nil {
			cm.failStartupUnsafe()
			return
		}
		var envelope struct {
			Credentials json.RawMessage `json:"ai_credentials"`
		}
		if json.Unmarshal(target.data, &envelope) != nil {
			cm.failStartupUnsafe()
			return
		}
		rawCredentials = envelope.Credentials
	}
	cm.config = candidate

	if cm.config.DeviceID == "" {
		cm.config.DeviceID = generateRandomID()
	}
	if cm.config.AvatarEmoji == "" {
		cm.config.AvatarEmoji = "💻"
	}
	if cm.config.DeviceName == "" {
		hostname, err := os.Hostname()
		if err == nil && hostname != "" {
			cm.config.DeviceName = hostname
		} else {
			cm.config.DeviceName = "Windows-PC"
		}
	}
	if cm.config.SaveDirectory == "" {
		cm.config.SaveDirectory = filepath.Join(os.Getenv("USERPROFILE"), "Downloads", "NearMitra")
		_ = os.MkdirAll(cm.config.SaveDirectory, 0755)
	}
	cm.loadAICredentialsUnsafe(rawCredentials)

	if err := cm.saveUnsafe(); err != nil || (cm.disk != nil && cm.disk.blocked != nil) {
		// A failed first publication must not expose a new, non-durable
		// identity. Existing-file startup failures also fail closed.
		cm.failStartupErrorUnsafe(err)
	}
}

func (cm *ConfigManager) failStartupUnsafe() {
	cm.startupErr = errStartupConfig
	cm.config = AppConfig{}
	cm.aiCredentialsRaw, cm.aiCredentialRefs, cm.aiCredentialKeys = nil, nil, nil
	cm.aiCredentialsInvalid = false
}

// StartupError reports whether this owner refused its saved configuration.
// It exposes no raw filesystem error, path, settings or credentials.
func (cm *ConfigManager) StartupError() error {
	if cm == nil {
		return errStartupConfig
	}
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.startupErr
}

// Save persists the current RAM settings. Runtime failure never restores old
// permissions; callers receive the outcome for this exact attempt.
func (cm *ConfigManager) Save() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	return cm.saveUnsafe()
}

func (cm *ConfigManager) saveUnsafe() error {
	if cm.startupErr != nil {
		return cm.startupErr
	}
	result := cm.persistCandidateUnsafe(cm.config, cm.aiCredentialsRaw)
	return result.err
}

// GetConfig returns a copy of current config.
func (cm *ConfigManager) GetConfig() AppConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	if cm.startupErr != nil {
		return AppConfig{}
	}
	cfg := cm.config
	cfg.AIConfig = cm.aiConfigForReadUnsafe(cfg.AIConfig)
	cfg.StreamingSecurity = copyStreamingSecurity(cfg.StreamingSecurity)
	return cfg
}

// Permission lists must not share mutable storage across the manager boundary.
// Clone retains nil versus nonnil empty lists and leaves scalar fields intact.
func copyAIConfig(ai models.AIConfig) models.AIConfig {
	ai.AllowedPeers = slices.Clone(ai.AllowedPeers)
	ai.RevokedPeers = slices.Clone(ai.RevokedPeers)
	return ai
}

func copyStreamingSecurity(sec models.StreamingSecurityConfig) models.StreamingSecurityConfig {
	sec.TrustedDevices = slices.Clone(sec.TrustedDevices)
	return sec
}

// SetThemeMode updates the theme preference.
func (cm *ConfigManager) SetThemeMode(mode string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	cm.config.ThemeMode = mode
	return cm.saveUnsafe()
}

// SetSaveDirectory updates default received files storage folder.
func (cm *ConfigManager) SetSaveDirectory(dir string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	cm.config.SaveDirectory = dir
	return cm.saveUnsafe()
}

// SetDeviceName updates local broadcast node name.
func (cm *ConfigManager) SetDeviceName(name string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	cm.config.DeviceName = name
	return cm.saveUnsafe()
}

// SetDeviceIdentity updates local device name and avatar emoji.
func (cm *ConfigManager) SetDeviceIdentity(name, emoji string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	if name != "" {
		cm.config.DeviceName = name
	}
	if emoji != "" {
		cm.config.AvatarEmoji = emoji
	}
	return cm.saveUnsafe()
}

// ResetDeviceIdentity resets name and emoji to hardware defaults.
func (cm *ConfigManager) ResetDeviceIdentity() (string, string) {
	name, emoji, _ := cm.ResetDeviceIdentityWithError()
	return name, emoji
}

// ResetDeviceIdentityWithError is the settings consumer's per-attempt result;
// the existing two-value helper remains compatible for legacy native callers.
func (cm *ConfigManager) ResetDeviceIdentityWithError() (string, string, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return "", "", cm.startupErr
	}
	hostname, err := os.Hostname()
	if err == nil && hostname != "" {
		cm.config.DeviceName = hostname
	} else {
		cm.config.DeviceName = "Windows-PC"
	}
	cm.config.AvatarEmoji = "💻"
	saveErr := cm.saveUnsafe()
	name := cm.config.DeviceName
	emoji := cm.config.AvatarEmoji
	return name, emoji, saveErr
}

// SetAIConfig updates AI provider parameters.
func (cm *ConfigManager) SetAIConfig(ai models.AIConfig) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	cm.config.AIConfig = cm.aiConfigForSaveUnsafe(ai)
	return cm.saveUnsafe()
}

// GetStreamingSecurity returns current media stream permissions and trusted devices.
func (cm *ConfigManager) GetStreamingSecurity() models.StreamingSecurityConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	if cm.startupErr != nil {
		return models.StreamingSecurityConfig{}
	}
	return copyStreamingSecurity(cm.config.StreamingSecurity)
}

// SetStreamingSecurity updates media stream permissions.
func (cm *ConfigManager) SetStreamingSecurity(sec models.StreamingSecurityConfig) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	cm.config.StreamingSecurity = copyStreamingSecurity(sec)
	return cm.saveUnsafe()
}

// AddTrustedDevice adds a peer ID to always-trusted stream list.
func (cm *ConfigManager) AddTrustedDevice(peerID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	for _, id := range cm.config.StreamingSecurity.TrustedDevices {
		if id == peerID {
			return nil
		}
	}
	cm.config.StreamingSecurity.TrustedDevices = append(cm.config.StreamingSecurity.TrustedDevices, peerID)
	return cm.saveUnsafe()
}

// RemoveTrustedDevice removes a peer ID from always-trusted list.
func (cm *ConfigManager) RemoveTrustedDevice(peerID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	filtered := make([]string, 0)
	for _, id := range cm.config.StreamingSecurity.TrustedDevices {
		if id != peerID {
			filtered = append(filtered, id)
		}
	}
	cm.config.StreamingSecurity.TrustedDevices = filtered
	return cm.saveUnsafe()
}

// SetNotifications updates the user desktop notifications preference.
func (cm *ConfigManager) SetNotifications(enabled bool) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.startupErr != nil {
		return cm.startupErr
	}
	cm.config.NotificationsEnabled = enabled
	return cm.saveUnsafe()
}

// IsNotificationsEnabled returns true if desktop notifications are active.
func (cm *ConfigManager) IsNotificationsEnabled() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.startupErr == nil && cm.config.NotificationsEnabled
}

// SetAutoStart configures Windows Registry Run key for auto-starting NearMitra.
func (cm *ConfigManager) SetAutoStart(enabled bool) error {
	cm.mu.Lock()
	if cm.startupErr != nil {
		err := cm.startupErr
		cm.mu.Unlock()
		return err
	}
	cm.config.AutoStart = enabled
	err := cm.saveUnsafe()
	cm.mu.Unlock()
	if err != nil {
		return err
	}

	if SetWindowsAutoStart(enabled) != nil {
		return errors.New("Windows AutoStart could not be updated")
	}
	return nil
}

// IsAutoStartEnabled returns whether NearMitra is configured to run at startup.
func (cm *ConfigManager) IsAutoStartEnabled() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	if cm.startupErr != nil {
		return false
	}
	return cm.config.AutoStart || CheckWindowsAutoStart()
}

// SetWindowsAutoStart writes or removes the registry entry in HKCU\Software\Microsoft\Windows\CurrentVersion\Run.
func SetWindowsAutoStart(enabled bool) error {
	if enabled {
		exePath, err := os.Executable()
		if err != nil {
			exePath = filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "NearMitra", "NearMitra.exe")
		}
		// Set registry key: "NearMitra" = "<exePath>" --minimized
		val := fmt.Sprintf("\"%s\" --minimized", exePath)
		cmd := exec.Command("reg", "add", "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run", "/v", "NearMitra", "/t", "REG_SZ", "/d", val, "/f")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return cmd.Run()
	} else {
		cmd := exec.Command("reg", "delete", "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run", "/v", "NearMitra", "/f")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return cmd.Run()
	}
}

// CheckWindowsAutoStart queries HKCU\Software\Microsoft\Windows\CurrentVersion\Run.
func CheckWindowsAutoStart() bool {
	cmd := exec.Command("reg", "query", "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run", "/v", "NearMitra")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	err := cmd.Run()
	return err == nil
}

// Helper to generate unique 8-byte hex node ID
func generateRandomID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
