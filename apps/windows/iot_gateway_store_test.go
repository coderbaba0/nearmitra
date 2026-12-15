package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/providers/iot"
)

func TestGatewayRootFactoryUsesNative8MiBRole(t *testing.T) {
	for _, kind := range []string{"first use", "exact limit", "above limit", "pending"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "new-profile", "hardware.json")
			store, err := gatewayStoreForPath(path)
			if err != nil {
				t.Fatal("root gateway factory could not prepare supported parent")
			}
			switch kind {
			case "first use":
				value, err := store.Read()
				if err != nil || value.Exists || len(value.Data) != 0 {
					t.Fatal("root factory did not distinguish first use")
				}
				result := store.Write([]byte("{}"))
				if result.Outcome != localfile.Committed || result.Err != nil || result.Warning != nil {
					t.Fatal("root factory did not use native publication")
				}
			case "exact limit", "above limit":
				size := iot.GatewayConfigMaxBytes
				if kind == "above limit" {
					size++
				}
				body := append([]byte("{}"), bytes.Repeat([]byte{' '}, size-2)...)
				if os.WriteFile(path, body, 0600) != nil {
					t.Fatal("cannot write generated boundary fixture")
				}
				value, err := store.Read()
				if kind == "exact limit" && (err != nil || !value.Exists || len(value.Data) != size) {
					t.Fatal("root factory used a smaller file role")
				}
				if kind == "above limit" && (err == nil || len(value.Data) != 0) {
					t.Fatal("root factory did not enforce the approved gateway role")
				}
			case "pending":
				if os.WriteFile(path+".pending-v1", []byte("generated root barrier"), 0600) != nil {
					t.Fatal("cannot create generated recovery fixture")
				}
				if _, err := store.Read(); err == nil {
					t.Fatal("root factory ignored recovery evidence")
				}
				body, err := os.ReadFile(path + ".pending-v1")
				if err != nil || string(body) != "generated root barrier" {
					t.Fatal("root factory repaired recovery evidence")
				}
			}
		})
	}
	// Lexically rejected before attempting any remote filesystem operation.
	if store, err := gatewayStoreForPath("\\\\generated.invalid\\share\\hardware.json"); err == nil || store != nil {
		t.Fatal("root factory accepted an unsupported network location")
	}
}

func TestGatewayRootCompositionBeforeAnyLegacyLoad(t *testing.T) {
	const key = "NEARMITRA_GATEWAY_ROOT_FIXTURE"
	kind := os.Getenv(key)
	if kind == "" {
		for _, name := range []string{"healthy", "corrupt", "pending"} {
			t.Run(name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGatewayRootCompositionBeforeAnyLegacyLoad$")
				command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				command.Env = append(os.Environ(), key+"="+name)
				if output, err := command.CombinedOutput(); err != nil || ctx.Err() != nil {
					_ = output
					t.Fatal("generated root composition fixture failed")
				}
			})
		}
		return
	}
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	path := filepath.Join(root, "NearMitra", "hardware.json")
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		t.Fatal("cannot prepare generated root profile")
	}
	body := []byte("{}")
	if kind == "corrupt" {
		body = []byte("{generated corrupt settings")
	}
	if os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot seed generated root profile")
	}
	if kind == "pending" && os.WriteFile(path+".pending-v1", []byte("generated root pending"), 0600) != nil {
		t.Fatal("cannot seed generated root barrier")
	}
	if configureIOTGatewayStore() != nil {
		t.Fatal("root composition failed before first load")
	}
	if configureIOTGatewayStore() == nil {
		t.Fatal("root composition replaced a bound owner")
	}
	loadErr := iot.LoadGatewayConfig(path)
	if kind == "healthy" {
		if loadErr != nil || iot.SaveGatewayConfig(iot.GatewayConfig{}) != nil {
			t.Fatal("root production binding could not load/save valid settings")
		}
		if _, err := os.Stat(path + ".lock-v1"); err != nil {
			t.Fatal("root production binding used the legacy writer")
		}
	} else {
		if loadErr == nil || iot.SaveGatewayConfig(iot.GatewayConfig{}) == nil {
			t.Fatal("root production binding fell back after a refused load")
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(body, after) || !strings.Contains(iot.GatewayStorageObservation().Notice, "did not confirm saved state") {
			t.Fatal("root production binding hid failure or repaired input")
		}
	}
}
