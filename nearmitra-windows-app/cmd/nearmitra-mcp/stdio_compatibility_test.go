package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

// Capture predates the dependency update. Runtime schema input is a separate
// production file; this test never regenerates either compatibility fixture.
func TestMCPLegacyStdioVersionsAndCompleteToolList(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	exe := filepath.Join(t.TempDir(), "NearMitra-MCP.exe")
	if data, err := exec.CommandContext(ctx, "go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, data)
	}
	var providerCalls atomic.Int32
	metadata := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerCalls.Add(1)
		http.Error(w, "unexpected provider call", http.StatusInternalServerError)
	}))
	defer metadata.Close()
	captured, err := os.ReadFile(filepath.Join("testdata", "tools-list-full.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]any
	if err := json.Unmarshal(captured, &expected); err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"2025-06-18", "2025-03-26", "2024-11-05", "2025-11-25"} {
		t.Run(version, func(t *testing.T) {
			profile := t.TempDir()
			dir := filepath.Join(profile, "NearMitra")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			settings, _ := json.Marshal(map[string]any{"ai_config": map[string]any{"enabled": true, "provider": "ollama", "ollama_url": metadata.URL, "ollama_model": "fixture"}})
			configPath := filepath.Join(dir, "config.json")
			if err := os.WriteFile(configPath, settings, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(ctx, exe)
			cmd.Env = append(os.Environ(), "APPDATA="+profile, "LOCALAPPDATA="+profile, "USERPROFILE="+profile)
			stdin, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				_ = stdin.Close()
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			scanner := bufio.NewScanner(stdout)
			scanner.Buffer(make([]byte, 4096), 2<<20)
			request := func(id int, method string, params any) map[string]any {
				t.Helper()
				body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
				body = append(body, '\n')
				// Exercise actual OS stdio fragments, not just an in-memory codec.
				for len(body) > 0 {
					count := min(7, len(body))
					if _, err := stdin.Write(body[:count]); err != nil {
						t.Fatal(err)
					}
					body = body[count:]
				}
				for scanner.Scan() {
					var response map[string]any
					if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
						t.Fatal("non-protocol stdout")
					}
					if response["id"] != float64(id) {
						continue
					}
					if response["error"] != nil {
						t.Fatalf("%s rejected: %v", method, response["error"])
					}
					result, ok := response["result"].(map[string]any)
					if !ok {
						t.Fatal("invalid result")
					}
					return result
				}
				t.Fatalf("missing %s response: %v", method, scanner.Err())
				return nil
			}
			initialized := request(1, "initialize", map[string]any{"protocolVersion": version, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "legacy-compatibility", "version": "1"}})
			negotiated := version
			if version == "2025-11-25" {
				negotiated = "2025-06-18"
			}
			if initialized["protocolVersion"] != negotiated {
				t.Fatalf("negotiated %v, expected %s", initialized["protocolVersion"], negotiated)
			}
			if _, err := stdin.Write([]byte("{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}\n")); err != nil {
				t.Fatal(err)
			}
			listed := request(2, "tools/list", map[string]any{})
			if !reflect.DeepEqual(listed, expected) {
				t.Fatal("complete pre-upgrade tools/list contract changed")
			}
			assertMCPToolsListSchemas(t, listed["tools"].([]any))
			if result := request(3, "ping", map[string]any{}); len(result) != 0 {
				t.Fatal("ping contract changed")
			}
			_ = stdin.Close()
			if err := cmd.Wait(); err != nil {
				t.Fatalf("stdio EOF: %v", err)
			}
			after, err := os.ReadFile(configPath)
			if err != nil || !bytes.Equal(settings, after) {
				t.Fatal("handshake/list mutated settings")
			}
		})
	}
	if providerCalls.Load() != 0 {
		t.Fatalf("handshake/list/ping made %d provider calls", providerCalls.Load())
	}
}
