package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("expected test server executable")
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return fmt.Errorf("missing build info")
	}
	var sdk string
	for _, dep := range info.Deps {
		if dep.Path == "github.com/modelcontextprotocol/go-sdk" {
			sdk = dep.Version
		}
	}
	if sdk != "v1.0.0" {
		return fmt.Errorf("fixture must use original SDK")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[1])
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	client := mcp.NewClient(&mcp.Implementation{Name: "original-sdk-compatibility", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command, TerminateDuration: 200 * time.Millisecond}, nil)
	if err != nil {
		return err
	}
	defer session.Close()
	if session.InitializeResult().ProtocolVersion != "2025-06-18" {
		return fmt.Errorf("legacy version changed")
	}
	tools, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil || len(tools.Tools) != 4 {
		return fmt.Errorf("legacy tool list failed")
	}
	for _, tool := range tools.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			return fmt.Errorf("tool permission hint changed")
		}
	}
	called, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_windows_resource_workspace", Arguments: map[string]any{}})
	if err != nil || called.IsError {
		return fmt.Errorf("legacy saved read failed")
	}
	data, err := json.Marshal(called.StructuredContent)
	if err != nil {
		return err
	}
	var view struct {
		Version    int  `json:"version"`
		Available  bool `json:"available"`
		Extensions []struct {
			Observation *struct {
				Value      float64 `json:"value"`
				Simulated  bool    `json:"simulated"`
				ObservedAt string  `json:"observed_at"`
			} `json:"last_observation"`
		} `json:"extension_capabilities"`
	}
	if json.Unmarshal(data, &view) != nil || view.Version != 1 {
		return fmt.Errorf("legacy workspace contract changed")
	}
	report := map[string]any{"client_sdk": sdk, "protocol": session.InitializeResult().ProtocolVersion, "tools": len(tools.Tools), "workspace_version": view.Version, "workspace_available": view.Available, "saved_tool_calls": 1}
	for _, ext := range view.Extensions {
		if ext.Observation != nil && ext.Observation.Simulated {
			report["simulated_value"] = ext.Observation.Value
			report["observed_at"] = ext.Observation.ObservedAt
		}
	}
	return json.NewEncoder(os.Stdout).Encode(report)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Legacy SDK compatibility fixture failed.")
		os.Exit(1)
	}
}
