package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMCPStdioBoundedAdmission(t *testing.T) {
	buildCtx, stopBuild := context.WithTimeout(context.Background(), 60*time.Second)
	defer stopBuild()
	exe := filepath.Join(t.TempDir(), "NearMitra-MCP.exe")
	if data, err := exec.CommandContext(buildCtx, "go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, data)
	}
	for _, blockedOutput := range []bool{false, true} {
		t.Run(fmt.Sprint("blockedOutput=", blockedOutput), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			profile := t.TempDir()
			cmd := exec.CommandContext(ctx, exe)
			cmd.Env = append(os.Environ(), "APPDATA="+profile, "LOCALAPPDATA="+profile, "USERPROFILE="+profile)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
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
			if blockedOutput {
				_, err = io.WriteString(stdin, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"bounded-fixture","version":"1"}}}`+"\n")
				if err != nil {
					t.Fatal(err)
				}
				reader := bufio.NewReader(stdout)
				line, err := reader.ReadBytes('\n')
				if err != nil {
					t.Fatal(err)
				}
				var initialized map[string]any
				if json.Unmarshal(line, &initialized) != nil || initialized["result"] == nil {
					t.Fatal("initialize contract failed")
				}
				_, err = io.WriteString(stdin, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n")
				if err != nil {
					t.Fatal(err)
				}
				// Stop reading stdout. Four-tool list responses fill the OS pipe;
				// the existing connection must cancel/close without waiting on it.
				var requests strings.Builder
				for i := 2; i < 102; i++ {
					fmt.Fprintf(&requests, "{\"jsonrpc\":\"2.0\",\"id\":%d,\"method\":\"tools/list\",\"params\":{}}\n", i)
				}
				_, _ = io.WriteString(stdin, requests.String()) // overload may close stdin mid-write
			} else {
				var batch []string
				for i := 0; i < 17; i++ {
					batch = append(batch, `{"jsonrpc":"2.0","method":"notifications/fixture"}`)
				}
				_, _ = io.WriteString(stdin, "["+strings.Join(batch, ",")+"]\n")
			}
			if err := cmd.Wait(); err == nil {
				t.Fatal("overloaded child exited successfully")
			}
			if ctx.Err() != nil {
				t.Fatal("bounded admission did not terminate its owned child")
			}
			if cmd.ProcessState.ExitCode() != 1 {
				t.Fatalf("exit=%d", cmd.ProcessState.ExitCode())
			}
			const reason = "MCP incoming admission limit exceeded"
			if strings.Count(stderr.String(), reason) != 1 || len(stderr.Bytes()) > 1024 {
				t.Fatalf("expected one bounded static overload log: %q", stderr.String())
			}
		})
	}
}
