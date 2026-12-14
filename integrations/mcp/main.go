// NearMitra-MCP is an opt-in console process. It starts no desktop services or
// network listeners; stdout is reserved for the SDK's stdio protocol transport.
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/platform/windows/windowsaudio"
	"nearmitra-windows-app/providers/capabilities"
)

func main() {
	log.SetOutput(os.Stderr)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	server := newCompatibilityServer(&mcp.Implementation{Name: "nearmitra-windows", Version: "1.0.0"})
	closedWorld := false
	addCompatibleTool(server, &mcp.Tool{
		Name:        "list_windows_capabilities",
		Description: "Observe local Windows audio endpoints and configured loopback Ollama model availability. Does not start capture or inference, change settings, or grant access. Desktop capture session state is unknown in this process.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closedWorld},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, capabilities.WindowsView, error) {
		return nil, capabilities.Discover(ctx, windowsaudio.Observe, config.ReadAIConfig), nil
	})
	addCompatibleTool(server, &mcp.Tool{
		Name:        "get_windows_audio_activity",
		Description: "Read the current user's desktop-owned WASAPI activity snapshot over local Windows IPC. Does not start the app, capture, or inference; no raw audio is returned.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closedWorld},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, audioipc.Snapshot, error) {
		return nil, audioipc.Read(ctx), nil
	})
	addCompatibleTool(server, &mcp.Tool{Name: "get_windows_resource_workspace", Description: "Read the desktop's saved phone battery, gateway scale observation and device-check result. Never contacts a gateway or phone, requests approval, probes Ollama, or starts the desktop.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closedWorld}}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, capabilities.ResourceWorkspace, error) {
		data, reason := audioipc.ReadResourceWorkspace(ctx)
		var snapshot capabilities.ResourceWorkspace
		if reason == "" && (json.Unmarshal(data, &snapshot) != nil || snapshot.Version != 1 || !snapshot.Available) {
			reason = "The desktop returned an invalid or unsupported workspace snapshot."
		}
		if reason != "" {
			snapshot = capabilities.ResourceWorkspace{Version: 1, ObservedAt: time.Now(), Reason: reason}
		}
		return nil, snapshot, nil
	})
	addCompatibleTool(server, &mcp.Tool{Name: "get_windows_replay_result", Description: "Read the desktop's latest compact completed replay declaration via current-user local IPC. Does not open files, run experiments, or contact hardware. Camera verification is an input declaration, never independent verification.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closedWorld}}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, audioipc.ReplaySnapshot, error) {
		return nil, audioipc.ReadReplayResult(ctx), nil
	})
	if err := server.Run(ctx, &mcp.StdioTransport{MaxLineLength: mcp.DefaultMaxLineLength, IncomingLimits: &mcp.IncomingLimits{MaxMessages: 16, MaxBytes: 32 << 20}}); err != nil && ctx.Err() == nil {
		log.Printf("MCP stopped: %v", err)
		os.Exit(1)
	}
}
