package ui

import (
	"context"
	"encoding/json"
	"nearmitra-windows-app/integrations/agentconnections"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/capabilities"
	"nearmitra-windows-app/runtime/extensions"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAgentReadsOnlySavedWorkspaceAndDiscardsDisableRace(t *testing.T) {
	cfg := models.AIConfig{Enabled: true, Provider: "ollama", OllamaModel: "fixture"}
	value := 22.5
	now := time.Now()
	view := capabilities.ResourceWorkspace{Version: 1, Available: true, ExtensionCapabilities: []extensions.CapabilityView{{Capability: extensions.Capability{Simulated: true}, ExtensionID: extensions.SimulatorID, Readiness: "available", LastObservation: &extensions.Observation{Value: value, Unit: "degC", Simulated: true, ObservedAt: now}}}}
	hs := &HTTPServer{}
	calls := 0
	disableDuring := false
	a := &agentConnections{config: func() models.AIConfig { return cfg }, read: func(context.Context) (capabilities.ResourceWorkspace, error) { return view, nil }, generate: func(_ context.Context, _ models.AIConfig, prompt string) (string, error) {
		calls++
		if !strings.Contains(prompt, "22.5") && calls == 1 {
			t.Fatal("missing shared value")
		}
		if disableDuring {
			view.ExtensionCapabilities = nil
		}
		return "SIMULATED 22.5 degC", nil
	}}
	hs.agentConnectionsOnce.Do(func() { hs.agents = a })
	send := func(consent bool) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{"question": "What readings?", "selection": agentconnections.Selection{Extensions: true}, "profile_token": ai.AgentModelProfile(cfg).Token, "cloud_consent": consent})
		r := httptest.NewRequest("POST", "/api/agents/ask", strings.NewReader(string(body)))
		r.Header.Set("X-NearMitra-Workspace", "user-action")
		out := httptest.NewRecorder()
		hs.handleAgentAsk(out, r)
		return out
	}
	if out := send(false); out.Code != 200 {
		t.Fatal(out.Body.String())
	}
	disableDuring = true
	if out := send(false); out.Code != 409 || strings.Contains(out.Body.String(), "22.5") {
		t.Fatal("stale answer survived disable")
	}
	cfg.Provider = "openai"
	cfg.OpenAIModel = "selected"
	cfg.OpenAIAPIKey = "PRIVATE_KEY"
	before := calls
	if out := send(false); out.Code != 403 || calls != before {
		t.Fatal("remote context sent without consent")
	}
}
func TestAgentContextExcludesPrivateData(t *testing.T) {
	view := capabilities.ResourceWorkspace{Version: 1, Available: true, SelectedPeer: &capabilities.WorkspacePeer{Name: "PRIVATE_NAME", RouteIP: "PRIVATE_IP"}}
	data, _ := json.Marshal(agentconnections.Project(view, agentconnections.Selection{Extensions: true}))
	if strings.Contains(string(data), "PRIVATE") || strings.Contains(string(data), "phone_battery") {
		t.Fatal("unselected private context included")
	}
}
