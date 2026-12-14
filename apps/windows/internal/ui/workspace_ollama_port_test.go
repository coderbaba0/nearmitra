package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/capabilities"
)

func workspaceOllamaPortManager(t *testing.T) *config.ConfigManager {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	manager := config.Get()
	previous := manager.GetConfig().AIConfig
	t.Cleanup(func() { manager.SetAIConfig(previous) })
	return manager
}

func workspaceOllamaPortConfig(manager *config.ConfigManager, endpoint, model string) models.AIConfig {
	cfg := manager.GetConfig().AIConfig
	cfg.Enabled, cfg.Provider, cfg.OllamaURL, cfg.OllamaModel = true, "ollama", endpoint, model
	cfg.ShareAI = false
	cfg.AllowedPeers, cfg.RevokedPeers = []string{"saved-grant-only"}, []string{"saved-revocation"}
	cfg.OpenAIAPIKey, cfg.GeminiAPIKey, cfg.SystemPrompt = "PRIVATE_OPENAI_KEY", "PRIVATE_GEMINI_KEY", "PRIVATE_SYSTEM_PROMPT"
	return cfg
}

func workspaceOllamaPortBindPhone(hs *HTTPServer, calls *atomic.Int32) *resource.Workspace {
	ports := hs.workspacePorts()
	ports.Peers = func() resource.PeerSnapshot {
		return workspacePeerSnapshot([]*models.Peer{{ID: "fixture-phone", InternetDeviceID: "fixture-phone-claim", Name: "Mock phone", IP: "192.0.2.44", DiscoverySession: 1, IsOnline: true}})
	}
	ports.Phone = workspacePhoneProvider(func(_ context.Context, ip string) (map[string]interface{}, error) {
		calls.Add(1)
		return batteryFixture(), nil
	})
	w := resource.NewWorkspace(ports)
	hs.resourceWorkspaceOnce.Do(func() { hs.workspace = w })
	return hs.resourceWorkspace()
}
func workspaceOllamaPortMetadata(t *testing.T, calls *atomic.Int32, beforeReply func(), model string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/api/tags" || r.URL.RawQuery != "" || r.ContentLength > 0 {
			t.Errorf("discovery made a non-metadata request: %s %s", r.Method, r.URL)
			http.Error(w, "metadata only", http.StatusBadRequest)
			return
		}
		if beforeReply != nil {
			beforeReply()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": model}}})
	}))
	t.Cleanup(server.Close)
	return server
}

func workspaceOllamaPortAssertSaved(t *testing.T, w *resource.Workspace, expected capabilities.ResourceWorkspace) {
	t.Helper()
	for i := 0; i < 3; i++ {
		view := w.Snapshot()
		if view.Ollama.Model != expected.Ollama.Model || view.Ollama.Status != expected.Ollama.Status || !view.Ollama.ObservedAt.Equal(expected.Ollama.ObservedAt) || view.Battery.LastSuccess == nil || view.Battery.LastSuccess.Percent != 73 {
			t.Fatal("cached snapshot changed the saved model observation or phone result")
		}
		data, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{"PRIVATE_", "gps", "11.11", "DO_NOT_EXPOSE", "/api/tags"} {
			if strings.Contains(string(data), private) {
				t.Fatalf("private provider/config data leaked: %s", data)
			}
		}
	}
}

func TestWorkspaceOllamaPortReadsCurrentConfigOnlyOnExplicitCheck(t *testing.T) {
	manager := workspaceOllamaPortManager(t)
	var oldRequests, selectedRequests, phoneRequests atomic.Int32
	oldServer := workspaceOllamaPortMetadata(t, &oldRequests, nil, "old-selection:latest")
	selectedServer := workspaceOllamaPortMetadata(t, &selectedRequests, nil, "selected:latest")
	manager.SetAIConfig(workspaceOllamaPortConfig(manager, oldServer.URL, "old-selection"))
	hs := &HTTPServer{cfgMgr: manager}
	w := workspaceOllamaPortBindPhone(hs, &phoneRequests)
	for i := 0; i < 3; i++ {
		if view := w.Snapshot(); view.Ollama.Status != "unknown" || view.Ollama.Model != "" || view.Ollama.ModelFound {
			t.Fatal("factory/cached snapshot probed or captured a configured model")
		}
	}
	if oldRequests.Load() != 0 || selectedRequests.Load() != 0 || phoneRequests.Load() != 0 {
		t.Fatal("factory or cached snapshots initiated provider I/O")
	}
	selected := workspaceOllamaPortConfig(manager, selectedServer.URL, "selected")
	manager.SetAIConfig(selected)
	if err := w.SelectPeer("fixture-phone"); err != nil {
		t.Fatal(err)
	}
	before := time.Now()
	view := completeWorkspaceCheck(t, w)
	after := time.Now()
	if view.Ollama.OperationID != ai.LocalOllamaInferenceID || view.Ollama.Model != "selected" || view.Ollama.Status != "available" || !view.Ollama.ModelFound || !view.Ollama.RuntimeAnswered || !view.Ollama.LocalEndpoint || view.Ollama.ObservedAt.Before(before) || view.Ollama.ObservedAt.After(after) || view.Workflow == nil || view.Workflow.Ollama.Model != "selected" || oldRequests.Load() != 0 || selectedRequests.Load() != 1 || phoneRequests.Load() != 1 {
		t.Fatalf("probe used a factory-time config or wrong provider: view=%+v old=%d selected=%d phone=%d", view.Ollama, oldRequests.Load(), selectedRequests.Load(), phoneRequests.Load())
	}
	workspaceOllamaPortAssertSaved(t, w, view)
	if !reflect.DeepEqual(manager.GetConfig().AIConfig, selected) || oldRequests.Load() != 0 || selectedRequests.Load() != 1 || phoneRequests.Load() != 1 {
		t.Fatal("cached reads changed configuration/permissions or initiated more requests")
	}
	if allowed, _ := ai.SharedAccess(manager.GetConfig().AIConfig, "new-peer"); allowed {
		t.Fatal("metadata discovery granted peer access")
	}
}

func TestWorkspaceOllamaPortKeepsTheActuallyCheckedModel(t *testing.T) {
	manager := workspaceOllamaPortManager(t)
	var originalRequests, nextRequests, phoneRequests atomic.Int32
	nextServer := workspaceOllamaPortMetadata(t, &nextRequests, nil, "next-selection:latest")
	originalServer := workspaceOllamaPortMetadata(t, &originalRequests, func() {
		changed := manager.GetConfig().AIConfig
		changed.OllamaURL, changed.OllamaModel = nextServer.URL, "next-selection"
		manager.SetAIConfig(changed)
	}, "original:latest")
	original := workspaceOllamaPortConfig(manager, originalServer.URL, "original")
	manager.SetAIConfig(original)
	hs := &HTTPServer{cfgMgr: manager}
	w := workspaceOllamaPortBindPhone(hs, &phoneRequests)
	if err := w.SelectPeer("fixture-phone"); err != nil {
		t.Fatal(err)
	}
	view := completeWorkspaceCheck(t, w)
	if view.Ollama.Model != "original" || view.Ollama.Status != "available" || !view.Ollama.ModelFound || view.Workflow == nil || view.Workflow.Ollama.Model != "original" || originalRequests.Load() != 1 || nextRequests.Load() != 0 || phoneRequests.Load() != 1 {
		t.Fatalf("config change relabeled the checked model: observation=%+v original=%d next=%d", view.Ollama, originalRequests.Load(), nextRequests.Load())
	}
	expected := original
	expected.OllamaURL, expected.OllamaModel = nextServer.URL, "next-selection"
	if !reflect.DeepEqual(manager.GetConfig().AIConfig, expected) {
		t.Fatal("probe changed additional configuration or permissions")
	}
	workspaceOllamaPortAssertSaved(t, w, view)
	if originalRequests.Load() != 1 || nextRequests.Load() != 0 || phoneRequests.Load() != 1 {
		t.Fatal("saved read re-probed after configuration changed")
	}
	if allowed, _ := ai.SharedAccess(manager.GetConfig().AIConfig, "new-peer"); allowed {
		t.Fatal("metadata discovery granted peer access")
	}
}

func TestWorkspaceOllamaPortNilConfigManagerRemainsUnconfigured(t *testing.T) {
	manager := workspaceOllamaPortManager(t)
	var metadataRequests, phoneRequests atomic.Int32
	server := workspaceOllamaPortMetadata(t, &metadataRequests, nil, "selected:latest")
	configured := workspaceOllamaPortConfig(manager, server.URL, "selected")
	manager.SetAIConfig(configured)
	hs := &HTTPServer{}
	w := workspaceOllamaPortBindPhone(hs, &phoneRequests)
	for i := 0; i < 3; i++ {
		w.Snapshot()
	}
	if metadataRequests.Load() != 0 || phoneRequests.Load() != 0 {
		t.Fatal("nil-manager factory/snapshot initiated a request")
	}
	if err := w.SelectPeer("fixture-phone"); err != nil {
		t.Fatal(err)
	}
	view := completeWorkspaceCheck(t, w)
	if view.Ollama.Status != "unavailable" || view.Ollama.Model != "" || view.Ollama.Reason != "Ollama is not the configured My AI provider." || view.Ollama.ModelFound || metadataRequests.Load() != 0 || phoneRequests.Load() != 1 {
		t.Fatalf("nil manager consulted unrelated persisted My AI configuration: %+v", view.Ollama)
	}
	workspaceOllamaPortAssertSaved(t, w, view)
	if !reflect.DeepEqual(manager.GetConfig().AIConfig, configured) || metadataRequests.Load() != 0 || phoneRequests.Load() != 1 {
		t.Fatal("nil-manager check changed settings or read a provider")
	}
}
