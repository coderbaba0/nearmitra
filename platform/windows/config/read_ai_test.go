package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadAIConfigDoesNotInitializeOrWrite(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("USERPROFILE", filepath.Join(root, "profile"))
	cfg, err := ReadAIConfig()
	if err != nil || cfg.Provider != defaultAIConfig().Provider {
		t.Fatalf("defaults: %+v %v", cfg, err)
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatal("read created directories or settings")
	}
	dir := filepath.Join(root, "NearMitra")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.json")
	for _, model := range []string{"first", "second"} {
		body := []byte(`{"ai_config":{"provider":"ollama","ollama_model":"` + model + `"}}`)
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := ReadAIConfig()
		after, _ := os.ReadFile(path)
		if err != nil || cfg.OllamaModel != model || string(after) != string(body) {
			t.Fatal("read cached or rewrote settings")
		}
	}
	if err := os.WriteFile(path, []byte(`invalid`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadAIConfig(); err == nil {
		t.Fatal("invalid config silently treated as valid")
	}
}
