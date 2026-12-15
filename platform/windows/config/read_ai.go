package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"unicode/utf8"

	"nearmitra-windows-app/protocols/models"
)

func defaultAIConfig() models.AIConfig {
	return models.AIConfig{
		Enabled: true, ShareAI: false, Provider: "gemini",
		GeminiModel: "gemini-2.0-flash", OpenAIModel: "gpt-4o-mini",
		OllamaURL: "http://127.0.0.1:11434", OllamaModel: "qwen2.5:latest",
		Temperature: 0.7, SystemPrompt: "You are NearMitra AI on Windows, a helpful and fast local assistant.",
	}
}

// ReadAIConfig uses the desktop's saved configuration and defaults without
// initializing desktop services, creating directories, or writing settings.
// Each call opens a fresh snapshot, so an MCP process does not cache settings.
// A concurrent atomic save may finish while this call reads the previous
// complete object; the returned model always belongs to the object read.
func ReadAIConfig() (models.AIConfig, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = "."
	}
	cfg := AppConfig{AIConfig: defaultAIConfig()}
	path, err := filepath.Abs(filepath.Join(appData, "NearMitra", "config.json"))
	if err != nil {
		return models.AIConfig{}, errConfigStorage
	}
	if err := checkConfigPending(path); err != nil {
		return models.AIConfig{}, err
	}
	// Read one native file handle with delete sharing, preserving the same
	// ordinary-local policy without blocking guarded atomic replacement.
	// No lock/marker/directory creation or cleanup occurs in this MCP path.
	target, readErr := readSettingsSnapshot(path)
	if err := checkConfigPending(path); err != nil {
		return models.AIConfig{}, err
	}
	if readErr != nil {
		return models.AIConfig{}, settingsLimitError(storageError(readErr))
	}
	if target.exists {
		trimmed := bytes.TrimSpace(target.data)
		if len(trimmed) == 0 || trimmed[0] != '{' || !utf8.Valid(target.data) || json.Unmarshal(target.data, &cfg) != nil {
			return models.AIConfig{}, errStartupConfig
		}
	}
	return cfg.AIConfig, nil
}
