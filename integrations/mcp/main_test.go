package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"nearmitra-windows-app/platform/windows/audioipc"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMCPStdioInitializeListAndCall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	exe := filepath.Join(t.TempDir(), "NearMitra-MCP.exe")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	var requests atomic.Int32
	metadata := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != "GET" || r.URL.Path != "/api/tags" {
			t.Errorf("non-metadata request: %s %s", r.Method, r.URL)
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"test:latest"}]}`))
	}))
	defer metadata.Close()
	root := t.TempDir()
	dir := filepath.Join(root, "NearMitra")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"ai_config": map[string]any{"enabled": true, "provider": "ollama", "ollama_url": metadata.URL, "ollama_model": "test", "openai_api_key": "PRIVATE-CREDENTIAL", "allowed_peers": []string{"PRIVATE-PEER"}}})
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, body, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, exe)
	cmd.Env = append(os.Environ(), "APPDATA="+root, "USERPROFILE="+filepath.Join(root, "profile"))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		stdin.Close()
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	encoder := json.NewEncoder(stdin)
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 4096), 2<<20)
	request := func(id int, method string, params any) map[string]any {
		t.Helper()
		if err := encoder.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
			t.Fatal(err)
		}
		for scanner.Scan() {
			line := scanner.Bytes()
			if bytes.Contains(line, []byte("PRIVATE-")) {
				t.Fatal("protocol result leaked credentials/permissions")
			}
			var packet map[string]any
			if err := json.Unmarshal(line, &packet); err != nil {
				t.Fatalf("non-protocol stdout: %s", line)
			}
			if packet["id"] == float64(id) {
				if packet["error"] != nil {
					t.Fatalf("%s: %v", method, packet["error"])
				}
				return packet["result"].(map[string]any)
			}
		}
		t.Fatalf("no %s response: %v stderr=%s", method, scanner.Err(), stderr.String())
		return nil
	}
	init := request(1, "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "smoke", "version": "1"}})
	if init["serverInfo"].(map[string]any)["name"] != "nearmitra-windows" {
		t.Fatal("incorrect server")
	}
	if err := encoder.Encode(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); err != nil {
		t.Fatal(err)
	}
	listed := request(2, "tools/list", map[string]any{})
	tools := listed["tools"].([]any)
	if len(tools) != 4 || requests.Load() != 0 {
		t.Fatal("unexpected tools or startup probe")
	}
	names := map[string]bool{}
	for _, tool := range tools {
		item := tool.(map[string]any)
		names[item["name"].(string)] = true
		if item["annotations"].(map[string]any)["readOnlyHint"] != true {
			t.Fatal("tool is not advertised as read-only")
		}
	}
	if !names["list_windows_capabilities"] || !names["get_windows_audio_activity"] || !names["get_windows_resource_workspace"] || !names["get_windows_replay_result"] {
		t.Fatal("unexpected tools")
	}
	assertMCPToolsListSchemas(t, tools)
	called := request(3, "tools/call", map[string]any{"name": "list_windows_capabilities", "arguments": map[string]any{}})
	result := called["structuredContent"].(map[string]any)
	if result["ollama"].(map[string]any)["status"] != "available" || result["audio"] == nil || result["desktop_capture_session"].(map[string]any)["status"] != "unknown" || requests.Load() != 1 {
		t.Fatalf("incorrect tool result: %v", result)
	}
	metadata.Close()
	called = request(4, "tools/call", map[string]any{"name": "list_windows_capabilities", "arguments": map[string]any{}})
	result = called["structuredContent"].(map[string]any)
	if result["ollama"].(map[string]any)["status"] != "unavailable" || result["audio"] == nil || result["desktop_capture_session"].(map[string]any)["status"] != "unknown" {
		t.Fatalf("runtime loss hid audio or reused stale readiness: %v", result)
	}
	activity := request(5, "tools/call", map[string]any{"name": "get_windows_audio_activity", "arguments": map[string]any{}})
	snapshot := activity["structuredContent"].(map[string]any)
	if snapshot["version"] != float64(1) || requests.Load() != 1 {
		t.Fatalf("activity tool changed protocol or queried inference: %v", snapshot)
	}
	if _, ok := snapshot["available"].(bool); !ok {
		t.Fatal("activity tool omitted availability")
	}
	workspace := request(6, "tools/call", map[string]any{"name": "get_windows_resource_workspace", "arguments": map[string]any{}})["structuredContent"].(map[string]any)
	if workspace["version"] != float64(1) || requests.Load() != 1 {
		t.Fatal("workspace read changed protocol or probed providers")
	}
	var replay audioipc.ReplayState
	listener, err := audioipc.ListenReplayResult(replay.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	readReplay := func(id int) map[string]any {
		return request(id, "tools/call", map[string]any{"name": "get_windows_replay_result", "arguments": map[string]any{}})["structuredContent"].(map[string]any)
	}
	if readReplay(7)["status"] != "no_completed_replay" {
		t.Fatal("idle desktop replay state wrong")
	}
	count, expected, measured, difference, tolerance, declared := 3, 12.75, 12.75, 0.0, 0.1, true
	replay.Store(audioipc.ReplayResult{SchemaVersion: 1, Mode: "replay", BatchID: "stdio-test", Outcome: "MATCH", Reason: "within tolerance", CameraCount: &count, ExpectedWeightKG: &expected, MeasuredChangeKG: &measured, DifferenceKG: &difference, ToleranceKG: &tolerance, Source: "imported_file", CameraDeclaredVerified: &declared, RunTime: time.Now()}, "test", 1)
	first := readReplay(8)
	second := readReplay(9)
	if first["status"] != "completed" || first["result"].(map[string]any)["run_time"] != second["result"].(map[string]any)["run_time"] || first["result"].(map[string]any)["independently_verified_by_nearmitra"] != false || requests.Load() != 1 {
		t.Fatal("replay read changed state, probed provider or promoted verification")
	}
	listener.Close()
	if readReplay(10)["status"] != "desktop_unavailable" {
		t.Fatal("closed desktop not distinguished")
	}
	stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("exit: %v stderr=%s", err, stderr.String())
	}
	after, _ := os.ReadFile(configPath)
	if string(after) != string(body) {
		t.Fatal("MCP rewrote desktop config")
	}
	if _, err := os.Stat(filepath.Join(root, "profile")); !os.IsNotExist(err) {
		t.Fatal("MCP initialized desktop directories")
	}
	if strings.Contains(stderr.String(), "PRIVATE-") {
		t.Fatal("secret logged")
	}
	t.Log("initialize, tools/list (four read-only tools), all tools/call, cached replay IPC states, and clean stdio EOF passed")
}

// Captured and inspected before the portable Workspace DTO extraction. Compare
// every input/output schema field, including required/nullable/omitted fields,
// independently of JSON object order or the server's tool registration order.
// There is deliberately no update flag or test-generated golden write path.
func assertMCPToolsListSchemas(t *testing.T, tools []any) {
	t.Helper()
	actual := make([]map[string]any, 0, len(tools))
	for _, tool := range tools {
		item, ok := tool.(map[string]any)
		if !ok {
			t.Fatal("invalid tools/list entry")
		}
		if _, ok := item["inputSchema"].(map[string]any); !ok {
			t.Fatal("missing tools/list input schema", item["name"])
		}
		if _, ok := item["outputSchema"].(map[string]any); !ok {
			t.Fatal("missing tools/list output schema", item["name"])
		}
		actual = append(actual, map[string]any{"name": item["name"], "inputSchema": item["inputSchema"], "outputSchema": item["outputSchema"]})
	}
	sort.Slice(actual, func(i, j int) bool { return actual[i]["name"].(string) < actual[j]["name"].(string) })
	data, err := os.ReadFile(filepath.Join("testdata", "tools-list-schema.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected []map[string]any
	if err := json.Unmarshal(data, &expected); err != nil {
		t.Fatal("invalid pre-extraction schema golden", err)
	}
	if !reflect.DeepEqual(actual, expected) {
		got, _ := json.MarshalIndent(actual, "", "  ")
		t.Fatalf("complete tools/list input/output schema contract changed; review against the pre-extraction golden\ngot: %s", got)
	}
}
