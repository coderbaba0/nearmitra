package agentconnections

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// The copied test executable is a finite stdio fixture. It never starts a
// desktop, model, listener or provider, and rejects new protocol discovery.
func TestMain(m *testing.M) {
	if os.Getenv("NEARMITRA_AGENT_MCP_PROTOCOL_FIXTURE") == "1" {
		os.Exit(runMCPProtocolFixture())
	}
	os.Exit(m.Run())
}

func runMCPProtocolFixture() int {
	decoder, encoder := json.NewDecoder(os.Stdin), json.NewEncoder(os.Stdout)
	var methods []string
	for {
		var request struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				ProtocolVersion string `json:"protocolVersion"`
				Name            string `json:"name"`
			} `json:"params"`
		}
		if err := decoder.Decode(&request); err != nil {
			if err == io.EOF {
				return 0
			}
			return 2
		}
		methods = append(methods, request.Method)
		if err := os.WriteFile(os.Getenv("NEARMITRA_AGENT_MCP_FIXTURE_LOG"), mustMCPFixtureJSON(methods), 0600); err != nil {
			return 3
		}
		var result any
		switch request.Method {
		case "initialize":
			if request.Params.ProtocolVersion != "2025-06-18" {
				return 4
			}
			result = map[string]any{"protocolVersion": "2025-06-18", "serverInfo": map[string]any{"name": "nearmitra-windows", "version": "fixture"}, "capabilities": map[string]any{"tools": map[string]any{}}}
		case "notifications/initialized":
			continue
		case "tools/list":
			var tools []any
			for _, name := range []string{"list_windows_capabilities", "get_windows_audio_activity", "get_windows_resource_workspace", "get_windows_replay_result"} {
				tools = append(tools, map[string]any{"name": name, "inputSchema": map[string]any{"type": "object"}})
			}
			result = map[string]any{"tools": tools}
		case "tools/call":
			if request.Params.Name != "get_windows_resource_workspace" {
				return 5
			}
			result = map[string]any{"content": []any{}, "structuredContent": map[string]any{"version": 1, "available": true}}
		default:
			return 6
		}
		if err := encoder.Encode(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": result}); err != nil {
			return 7
		}
	}
}

func mustMCPFixtureJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return data
}

func TestLocalMCPKeepsLegacyInitializeAndOneSavedRead(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	exe, logPath := filepath.Join(dir, "NearMitra-MCP.exe"), filepath.Join(dir, "methods.json")
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, data, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEARMITRA_AGENT_MCP_PROTOCOL_FIXTURE", "1")
	t.Setenv("NEARMITRA_AGENT_MCP_FIXTURE_LOG", logPath)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result := TestLocal(ctx, exe)
	if !result.LocalTestPassed || !result.DesktopAvailable || result.ActualClientVerified || len(result.Tools) != 4 {
		t.Fatalf("legacy handshake/saved read: %+v", result)
	}
	data, err = os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	var methods []string
	if err := json.Unmarshal(data, &methods); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(methods, []string{"initialize", "notifications/initialized", "tools/list", "tools/call"}) {
		t.Fatalf("unexpected protocol/action sequence: %v", methods)
	}
}
