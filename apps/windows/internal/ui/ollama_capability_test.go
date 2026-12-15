package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/providers/ai"
)

func TestMyAIConfigOnlyProbesOnExplicitRequest(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "GET" || r.URL.Path != "/api/tags" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"selected:latest"}]}`))
	}))
	defer server.Close()
	manager := config.Get()
	old := manager.GetConfig().AIConfig
	t.Cleanup(func() { manager.SetAIConfig(old) })
	cfg := old
	cfg.Enabled = true
	cfg.Provider = "ollama"
	cfg.OllamaURL = server.URL
	cfg.OllamaModel = "selected"
	manager.SetAIConfig(cfg)
	hs := &HTTPServer{cfgMgr: manager}
	read := func(path string) map[string]interface{} {
		t.Helper()
		w := httptest.NewRecorder()
		hs.routes().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("status=%d", w.Code)
		}
		var result map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	plain := read("/api/ai/get-config")
	if calls.Load() != 0 || plain["local_ollama_capability"] != nil {
		t.Fatal("ordinary UI read probed runtime")
	}
	checked := read("/api/ai/get-config?check_local_ollama=1")
	observation, ok := checked["local_ollama_capability"].(map[string]interface{})
	if !ok || observation["status"] != "available" || observation["model"] != "selected" || calls.Load() != 1 {
		t.Fatalf("diagnostic not wired: %v", checked)
	}
	delete(checked, "local_ollama_capability")
	if !reflect.DeepEqual(plain, checked) {
		t.Fatal("existing config response changed")
	}
	if !reflect.DeepEqual(manager.GetConfig().AIConfig, cfg) {
		t.Fatal("diagnostic changed My AI or permissions")
	}
	if ok, _ := ai.SharedAccess(cfg, "new-peer"); ok {
		t.Fatal("probe granted a peer access")
	}
}

func TestMyAIProbeKeepsCheckedConfigSnapshot(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	manager := config.Get()
	old := manager.GetConfig().AIConfig
	t.Cleanup(func() { manager.SetAIConfig(old) })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		changed := manager.GetConfig().AIConfig
		changed.OllamaModel = "new-selection"
		manager.SetAIConfig(changed)
		_, _ = w.Write([]byte(`{"models":[{"name":"original:latest"}]}`))
	}))
	defer server.Close()
	cfg := old
	cfg.Enabled, cfg.Provider, cfg.OllamaURL, cfg.OllamaModel = true, "ollama", server.URL, "original"
	manager.SetAIConfig(cfg)
	w := httptest.NewRecorder()
	(&HTTPServer{cfgMgr: manager}).handleAIGetConfig(w, httptest.NewRequest("GET", "/api/ai/get-config?check_local_ollama=1", nil))
	var response struct {
		Model       string                    `json:"ollama_model"`
		Observation ai.LocalOllamaObservation `json:"local_ollama_capability"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Model != "original" || response.Observation.Model != "original" || response.Observation.Status != "available" || manager.GetConfig().AIConfig.OllamaModel != "new-selection" {
		t.Fatalf("probe mixed saved configurations: %+v", response)
	}
}
