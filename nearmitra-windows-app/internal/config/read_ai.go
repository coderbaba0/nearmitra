package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"nearmitra-windows-app/internal/models"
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
// Each call reads a fresh snapshot, so an MCP process does not cache old settings.
func ReadAIConfig() (models.AIConfig, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = "."
	}
	cfg := AppConfig{AIConfig: defaultAIConfig()}
	data, err := os.ReadFile(filepath.Join(appData, "NearMitra", "config.json"))
	if os.IsNotExist(err) {
		return cfg.AIConfig, nil
	}
	if err != nil {
		return models.AIConfig{}, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return models.AIConfig{}, err
	}
	return cfg.AIConfig, nil
}
