package agentconnections

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"io"
	"nearmitra-windows-app/providers/capabilities"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func ValidateExecutable(path string) error {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || !strings.EqualFold(filepath.Base(path), "NearMitra-MCP.exe") {
		return errors.New("Select an absolute local path to your trusted NearMitra-MCP.exe build.")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("Selected NearMitra-MCP.exe was not found as a local regular file.")
	}
	return nil
}

type Check struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}
type TestResult struct {
	LocalTestPassed      bool      `json:"local_test_passed"`
	ActualClientVerified bool      `json:"actual_client_verified"`
	Checks               []Check   `json:"checks"`
	Tools                []string  `json:"tools,omitempty"`
	DesktopAvailable     bool      `json:"desktop_available"`
	ObservedAt           time.Time `json:"observed_at"`
}

func TestLocal(ctx context.Context, path string) TestResult {
	r := TestResult{ObservedAt: time.Now(), Checks: []Check{{"initialize", "not_run", ""}, {"tools/list", "not_run", ""}, {"get_windows_resource_workspace", "not_run", ""}}}
	fail := func(i int, reason string) TestResult {
		r.Checks[i].Status = "failed"
		r.Checks[i].Reason = reason
		return r
	}
	if err := ValidateExecutable(path); err != nil {
		return fail(0, err.Error())
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stderr = io.Discard
	cmd.WaitDelay = time.Second
	client := mcp.NewClient(&mcp.Implementation{Name: "nearmitra-local-diagnostic", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd, TerminateDuration: 200 * time.Millisecond, MaxLineLength: mcp.DefaultMaxLineLength, IncomingLimits: &mcp.IncomingLimits{MaxMessages: 16, MaxBytes: 32 << 20}}, &mcp.ClientSessionOptions{ProtocolVersion: "2025-06-18"})
	if err != nil {
		return fail(0, "MCP initialization failed or timed out. Check the selected executable.")
	}
	defer session.Close()
	if session.InitializeResult().ServerInfo.Name != "nearmitra-windows" {
		return fail(0, "Selected process did not identify as the NearMitra MCP server.")
	}
	r.Checks[0].Status = "passed"
	listed, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		return fail(1, "MCP tool listing failed or timed out.")
	}
	found := false
	for _, tool := range listed.Tools {
		r.Tools = append(r.Tools, tool.Name)
		if tool.Name == "get_windows_resource_workspace" {
			found = true
		}
	}
	if !found {
		return fail(1, "Existing read-only Resource Workspace tool is missing.")
	}
	r.Checks[1].Status = "passed"
	called, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_windows_resource_workspace", Arguments: map[string]any{}})
	if err != nil || called.IsError {
		return fail(2, "Resource Workspace tool call failed or timed out.")
	}
	data, _ := json.Marshal(called.StructuredContent)
	var view capabilities.ResourceWorkspace
	if json.Unmarshal(data, &view) != nil || view.Version != 1 {
		return fail(2, "MCP returned an invalid Workspace snapshot.")
	}
	r.DesktopAvailable = view.Available
	if !view.Available {
		return fail(2, "MCP answered, but desktop data is unavailable. Start the same-user NearMitra desktop.")
	}
	r.Checks[2].Status = "passed"
	r.LocalTestPassed = true
	return r
}
