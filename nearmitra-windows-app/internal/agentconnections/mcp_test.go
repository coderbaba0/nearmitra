package agentconnections

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalMCPRejectsUntrustedCommandShapesBeforeLaunch(t *testing.T) {
	for _, path := range []string{"cmd.exe", "NearMitra-MCP.exe", `\\server\share\NearMitra-MCP.exe`, filepath.Join(t.TempDir(), "other.exe")} {
		if ValidateExecutable(path) == nil {
			t.Fatal("unsafe path accepted")
		}
		result := TestLocal(context.Background(), path)
		if result.LocalTestPassed || result.ActualClientVerified || result.Checks[0].Status != "failed" || result.Checks[1].Status != "not_run" {
			t.Fatal("failed launch reported success")
		}
	}
	file := filepath.Join(t.TempDir(), "NearMitra-MCP.exe")
	if err := os.WriteFile(file, []byte("fixture, never executed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateExecutable(file); err != nil {
		t.Fatal(err)
	}
}
