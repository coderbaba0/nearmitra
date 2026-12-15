package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/providers/capabilities"
)

func compatibilityFixtureServer(calls *atomic.Int32) *mcp.Server {
	server := newCompatibilityServer(&mcp.Implementation{Name: "nearmitra-windows", Version: "1.0.0"})
	closed := false
	tool := func(name string) *mcp.Tool {
		return &mcp.Tool{Name: name, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closed}}
	}
	addCompatibleTool(server, tool("list_windows_capabilities"), func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, capabilities.WindowsView, error) {
		calls.Add(1)
		return nil, capabilities.WindowsView{}, nil
	})
	addCompatibleTool(server, tool("get_windows_audio_activity"), func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, audioipc.Snapshot, error) {
		calls.Add(1)
		return nil, audioipc.Snapshot{}, nil
	})
	addCompatibleTool(server, tool("get_windows_resource_workspace"), func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, capabilities.ResourceWorkspace, error) {
		calls.Add(1)
		return nil, capabilities.ResourceWorkspace{}, nil
	})
	addCompatibleTool(server, tool("get_windows_replay_result"), func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, audioipc.ReplaySnapshot, error) {
		calls.Add(1)
		return nil, audioipc.ReplaySnapshot{}, nil
	})
	return server
}

// Both ends use the official SDK IOTransport over net.Pipe. This records only
// test protocol bytes; it opens no listener, real desktop pipe or provider.
type compatibilityWire struct {
	net.Conn
	mu   sync.Mutex
	data []byte
}

func (w *compatibilityWire) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.data = append(w.data, data...)
	return w.Conn.Write(data)
}

func (w *compatibilityWire) snapshot() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return bytes.Clone(w.data)
}

func compatibilityConnect(t *testing.T, server *mcp.Server, version string) (*mcp.ClientSession, *compatibilityWire) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	left, right := net.Pipe()
	wire := &compatibilityWire{Conn: left}
	owner, err := server.Connect(ctx, &mcp.IOTransport{Reader: left, Writer: wire}, nil)
	if err != nil {
		cancel()
		left.Close()
		right.Close()
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "compatibility-fixture", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: right, Writer: right}, &mcp.ClientSessionOptions{ProtocolVersion: version})
	if err != nil {
		cancel()
		left.Close()
		right.Close()
		owner.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		session.Close()
		owner.Close()
		cancel()
	})
	return session, wire
}

func compatibilityListedPackets(t *testing.T, wire *compatibilityWire) []map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(wire.snapshot()))
	var results []map[string]any
	for {
		var packet struct {
			Result map[string]any `json:"result"`
		}
		if err := decoder.Decode(&packet); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal("SDK emitted invalid test protocol JSON", err)
		}
		if _, ok := packet.Result["tools"]; ok {
			results = append(results, packet.Result)
		}
	}
	return results
}

func TestMCPCompatibilitySchemasAndLegacyVersions(t *testing.T) {
	for _, version := range []string{"2025-06-18", "2025-03-26", "2024-11-05", "2025-11-25"} {
		t.Run(version, func(t *testing.T) {
			var calls atomic.Int32
			session, wire := compatibilityConnect(t, compatibilityFixtureServer(&calls), version)
			want := version
			if version == "2025-11-25" {
				want = "2025-06-18" // The previously unsupported version negotiates down.
			}
			if got := session.InitializeResult().ProtocolVersion; got != want {
				t.Fatalf("protocol=%q, want %q", got, want)
			}
			listed, err := session.ListTools(context.Background(), &mcp.ListToolsParams{})
			if err != nil || len(listed.Tools) != 4 || calls.Load() != 0 {
				t.Fatal("listing changed tools or invoked a handler", listed, err, calls.Load())
			}
			packets := compatibilityListedPackets(t, wire)
			if len(packets) != 1 {
				t.Fatal("missing single tools/list response", len(packets))
			}
			packet := packets[0]
			if len(packet) != 1 {
				t.Fatal("new result fields leaked into the legacy list response", packet)
			}
			tools := packet["tools"].([]any)
			assertMCPToolsListSchemas(t, tools) // Existing independent pre-upgrade golden.
			for _, raw := range tools {
				item := raw.(map[string]any)
				annotations := item["annotations"].(map[string]any)
				if !reflect.DeepEqual(annotations, map[string]any{"readOnlyHint": true, "openWorldHint": false}) {
					t.Fatal("legacy annotation omission changed", annotations)
				}
			}
		})
	}
}

func TestMCPCompatibilityConcurrentSDKListsDoNotInvokeTools(t *testing.T) {
	var calls atomic.Int32
	session, wire := compatibilityConnect(t, compatibilityFixtureServer(&calls), "2025-06-18")
	const requests = 16
	results := make(chan error, requests)
	for i := 0; i < requests; i++ {
		go func() {
			listed, err := session.ListTools(context.Background(), &mcp.ListToolsParams{})
			if err == nil && len(listed.Tools) != 4 {
				err = errors.New("incomplete concurrent tools/list")
			}
			results <- err
		}()
	}
	for i := 0; i < requests; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	packets := compatibilityListedPackets(t, wire)
	if len(packets) != requests || calls.Load() != 0 {
		t.Fatal("concurrent listing lost responses or invoked tools", len(packets), calls.Load())
	}
	for _, packet := range packets {
		assertMCPToolsListSchemas(t, packet["tools"].([]any))
	}
}

func TestMCPCompatibilityKeepsSDKInputAndOutputValidation(t *testing.T) {
	server := newCompatibilityServer(&mcp.Implementation{Name: "nearmitra-windows", Version: "1"})
	var calls atomic.Int32
	var invalid atomic.Bool
	addCompatibleTool(server, &mcp.Tool{Name: "get_windows_audio_activity"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, map[string]any, error) {
		calls.Add(1)
		var version any = 1
		if invalid.Load() {
			version = "invalid"
		}
		return nil, map[string]any{"version": version, "available": false, "active": false, "observed_at": "2026-12-12T00:00:00Z"}, nil
	})
	session, _ := compatibilityConnect(t, server, "2025-06-18")
	call := func(arguments any) (*mcp.CallToolResult, error) {
		return session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_windows_audio_activity", Arguments: arguments})
	}
	if result, err := call(map[string]any{"unexpected": true}); err == nil && !result.IsError {
		t.Fatal("SDK accepted arguments outside the preserved input schema")
	}
	if calls.Load() != 0 {
		t.Fatal("invalid input reached the handler")
	}
	if result, err := call(map[string]any{}); err != nil || result.IsError || calls.Load() != 1 {
		t.Fatal("valid typed call failed", result, err, calls.Load())
	}
	invalid.Store(true)
	if result, err := call(map[string]any{}); err == nil && !result.IsError {
		t.Fatal("SDK accepted output outside the preserved schema")
	}
	if calls.Load() != 2 {
		t.Fatal("validation changed call count", calls.Load())
	}
}

func TestMCPCompatibilityProjectionOwnsMetadataSchemaAndHints(t *testing.T) {
	closed, destructive := false, false
	input := map[string]any{"type": "object", "properties": map[string]any{"value": map[string]any{"type": "string"}}}
	tool := &mcp.Tool{Meta: mcp.Meta{"source": map[string]any{"id": "fixture"}}, Name: "fixture", Title: "Title", Description: "Description", InputSchema: input, OutputSchema: map[string]any{"type": "object"}, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closed, DestructiveHint: &destructive, Title: "Annotation title"}}
	listed := &mcp.ListToolsResult{Meta: mcp.Meta{"sequence": json.Number("9007199254740993"), "nested": map[string]any{"value": "original"}}, NextCursor: "cursor", Tools: []*mcp.Tool{tool}}
	read := compatibleToolsList(func(context.Context, string, mcp.Request) (mcp.Result, error) { return listed, nil })
	get := func() *compatibleToolsListResult {
		result, err := read(context.Background(), "tools/list", nil)
		if err != nil {
			t.Fatal(err)
		}
		return result.(*compatibleToolsListResult)
	}
	first := get()
	if first.NextCursor != "cursor" || first.Tools[0].Title != "Title" || first.Tools[0].Description != "Description" || first.Tools[0].Annotations.Title != "Annotation title" {
		t.Fatal("projection dropped metadata fields", first)
	}
	before, err := json.Marshal(first)
	if err != nil || !bytes.Contains(before, []byte(`"sequence":9007199254740993`)) || !bytes.Contains(before, []byte(`"destructiveHint":false`)) {
		t.Fatal("projection changed number precision or explicit pointer false", string(before), err)
	}
	first.GetMeta()["nested"].(map[string]any)["value"] = "mutated"
	first.Tools[0].Meta["source"].(map[string]any)["id"] = "mutated"
	first.Tools[0].InputSchema[0] = ' '
	first.Tools[0].OutputSchema[0] = ' '
	*first.Tools[0].Annotations.OpenWorldHint = true
	*first.Tools[0].Annotations.DestructiveHint = true
	second := get()
	after, err := json.Marshal(second)
	if err != nil || !bytes.Equal(before, after) || closed || destructive {
		t.Fatal("caller mutation reached source or subsequent result", string(after), err)
	}
}

func TestMCPCompatibilityProjectionOnlyTouchesSuccessfulToolLists(t *testing.T) {
	want := &mcp.ListToolsResult{Tools: []*mcp.Tool{}}
	failure := errors.New("fixture failure")
	for _, scenario := range []string{"other-method", "error", "typed-nil"} {
		t.Run(scenario, func(t *testing.T) {
			method := "tools/list"
			var result mcp.Result = want
			var err error
			if scenario == "other-method" {
				method = "resources/list"
			} else if scenario == "error" {
				err = failure
			} else {
				result = (*mcp.ListToolsResult)(nil)
			}
			got, gotErr := compatibleToolsList(func(context.Context, string, mcp.Request) (mcp.Result, error) { return result, err })(context.Background(), method, nil)
			if got != result || gotErr != err {
				t.Fatal("middleware changed an unrelated result/error")
			}
		})
	}
}

func TestMCPCompatibilitySchemaBytesAreIndependentAndNamesClosed(t *testing.T) {
	first, err := compatibleSchema("get_windows_audio_activity")
	if err != nil {
		t.Fatal(err)
	}
	want := bytes.Clone(first.OutputSchema)
	first.InputSchema[0], first.OutputSchema[0] = ' ', ' '
	second, err := compatibleSchema(first.Name)
	if err != nil || !bytes.Equal(second.OutputSchema, want) || !json.Valid(second.InputSchema) {
		t.Fatal("registration schema bytes share mutable storage", err)
	}
	if _, err := compatibleSchema("arbitrary-new-tool"); err == nil {
		t.Fatal("unreviewed tool accepted outside the four-tool contract")
	}
}
