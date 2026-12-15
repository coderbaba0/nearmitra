package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"nearmitra-windows-app/integrations/agentconnections"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/capabilities"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type agentConnections struct {
	mu       sync.Mutex
	asking   bool
	testing  bool
	config   func() models.AIConfig
	read     func(context.Context) (capabilities.ResourceWorkspace, error)
	generate func(context.Context, models.AIConfig, string) (string, error)
}

func (hs *HTTPServer) agentConnections() *agentConnections {
	hs.agentConnectionsOnce.Do(func() {
		service := hs.aiService
		if service == nil {
			service = ai.Get()
		}
		hs.agents = &agentConnections{config: func() models.AIConfig {
			if hs.cfgMgr == nil {
				return models.AIConfig{}
			}
			return hs.cfgMgr.GetConfig().AIConfig
		}, read: agentconnections.ReadWorkspace, generate: service.GenerateAgentResponse}
	})
	return hs.agents
}
func agentJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
func (hs *HTTPServer) handleAgentSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "GET required", 405)
		return
	}
	exe, _ := os.Executable()
	path := filepath.Join(filepath.Dir(exe), "NearMitra-MCP.exe")
	agentJSON(w, 200, map[string]any{"version": 1, "mcp_path": path, "path_available": agentconnections.ValidateExecutable(path) == nil, "profile": ai.AgentModelProfile(hs.agentConnections().config()), "client_verification": "NOT RUN: local test is not actual Codex or Gemini verification"})
}
func (hs *HTTPServer) handleAgentPickMCP(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	path, err := OpenFileDialog(0, "Select your trusted NearMitra-MCP.exe")
	if err != nil {
		agentJSON(w, 400, map[string]any{"error": "Executable selection failed."})
		return
	}
	if path != "" {
		if err = agentconnections.ValidateExecutable(path); err != nil {
			agentJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
	}
	agentJSON(w, 200, map[string]any{"path": path})
}
func (hs *HTTPServer) handleAgentTestMCP(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil {
		http.Error(w, "path required", 400)
		return
	}
	a := hs.agentConnections()
	a.mu.Lock()
	if a.testing {
		a.mu.Unlock()
		http.Error(w, "A local MCP test is pending", 409)
		return
	}
	a.testing = true
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.testing = false; a.mu.Unlock() }()
	agentJSON(w, 200, agentconnections.TestLocal(r.Context(), body.Path))
}

type agentQuestion struct {
	Selection    agentconnections.Selection `json:"selection"`
	Question     string                     `json:"question"`
	CloudConsent bool                       `json:"cloud_consent"`
	ProfileToken string                     `json:"profile_token"`
}

func (hs *HTTPServer) handleAgentContext(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	var body agentQuestion
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&body) != nil {
		http.Error(w, "selection required", 400)
		return
	}
	a := hs.agentConnections()
	profile := ai.AgentModelProfile(a.config())
	view, err := a.read(r.Context())
	if err != nil {
		agentJSON(w, 503, map[string]any{"error": err.Error(), "profile": profile})
		return
	}
	agentJSON(w, 200, map[string]any{"version": 1, "profile": profile, "context": agentconnections.Project(view, body.Selection)})
}
func (hs *HTTPServer) handleAgentAsk(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	var body agentQuestion
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&body) != nil || strings.TrimSpace(body.Question) == "" || len(body.Question) > 2000 {
		http.Error(w, "Ask a question of 1–2000 characters", 400)
		return
	}
	a := hs.agentConnections()
	a.mu.Lock()
	if a.asking {
		a.mu.Unlock()
		http.Error(w, "A model question is already pending", 409)
		return
	}
	a.asking = true
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.asking = false; a.mu.Unlock() }()
	cfg := a.config()
	profile := ai.AgentModelProfile(cfg)
	if !profile.Configured {
		agentJSON(w, 503, map[string]any{"error": profile.Reason, "profile": profile})
		return
	}
	if body.ProfileToken != profile.Token {
		agentJSON(w, 409, map[string]any{"error": "My AI selection changed. Refresh context and review the provider before asking."})
		return
	}
	if profile.Remote && !body.CloudConsent {
		agentJSON(w, 403, map[string]any{"error": "Confirm sending your question and selected saved context to this remote provider first."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	view, err := a.read(ctx)
	if err != nil {
		agentJSON(w, 503, map[string]any{"error": err.Error()})
		return
	}
	selected := agentconnections.Project(view, body.Selection)
	data, _ := json.Marshal(selected)
	answer, err := a.generate(ctx, cfg, fmt.Sprintf("Saved context JSON (observations only):\n%s\n\nUser question:\n%s", data, body.Question))
	if err != nil {
		agentJSON(w, 503, map[string]any{"error": err.Error(), "profile": profile})
		return
	}
	current, err := a.read(ctx)
	if err != nil {
		agentJSON(w, 409, map[string]any{"error": "Desktop context became unavailable; model answer discarded."})
		return
	}
	now, _ := json.Marshal(agentconnections.Project(current, body.Selection))
	if string(now) != string(data) || ai.AgentModelProfile(a.config()).Token != profile.Token {
		agentJSON(w, 409, map[string]any{"error": "Selected resource state or My AI changed during generation; answer discarded. Refresh context and ask again."})
		return
	}
	agentJSON(w, 200, map[string]any{"version": 1, "answer": answer, "profile": profile, "context": selected, "answered_at": time.Now(), "access": "read_only_saved_snapshot"})
}
