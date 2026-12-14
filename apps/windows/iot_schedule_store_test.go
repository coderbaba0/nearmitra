package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/providers/iot"
)

func TestScheduleRootFactoryUsesNative8MiBRole(t *testing.T) {
	for _, kind := range []string{"first use", "exact limit", "above limit", "pending"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "new-profile", "relay-schedules.json")
			store, err := scheduleStoreForPath(path)
			if err != nil {
				t.Fatal("root schedule factory could not prepare supported parent")
			}
			switch kind {
			case "first use":
				value, err := store.Read()
				if err != nil || value.Exists || len(value.Data) != 0 {
					t.Fatal("root factory did not distinguish first use")
				}
				result := store.Write([]byte("[]"))
				if result.Outcome != localfile.Committed || result.Err != nil || result.Warning != nil {
					t.Fatal("root factory did not use native publication")
				}
			case "exact limit", "above limit":
				size := iot.RelayScheduleMaxBytes
				if kind == "above limit" {
					size++
				}
				body := append([]byte("[]"), bytes.Repeat([]byte{' '}, size-2)...)
				if os.WriteFile(path, body, 0600) != nil {
					t.Fatal("cannot write generated boundary fixture")
				}
				value, err := store.Read()
				if kind == "exact limit" && (err != nil || !value.Exists || len(value.Data) != size) {
					t.Fatal("root factory used a smaller file role")
				}
				if kind == "above limit" && (err == nil || len(value.Data) != 0) {
					t.Fatal("root factory did not enforce the approved schedule role")
				}
			case "pending":
				if os.WriteFile(path+".pending-v1", []byte("generated schedule barrier"), 0600) != nil {
					t.Fatal("cannot create generated recovery fixture")
				}
				if _, err := store.Read(); err == nil {
					t.Fatal("root factory ignored recovery evidence")
				}
			}
		})
	}
	if store, err := scheduleStoreForPath("\\\\generated.invalid\\share\\relay-schedules.json"); err == nil || store != nil {
		t.Fatal("root factory accepted an unsupported network location")
	}
}

func TestScheduleRootCompositionBeforeAnyLegacyLoad(t *testing.T) {
	const key = "NEARMITRA_SCHEDULE_ROOT_FIXTURE"
	kind := os.Getenv(key)
	if kind == "" {
		for _, name := range []string{"healthy", "corrupt", "pending"} {
			t.Run(name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestScheduleRootCompositionBeforeAnyLegacyLoad$")
				command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				command.Env = append(os.Environ(), key+"="+name)
				if output, err := command.CombinedOutput(); err != nil || ctx.Err() != nil {
					t.Fatalf("generated schedule root composition fixture failed: %s", output)
				}
			})
		}
		return
	}
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	path := filepath.Join(root, "NearMitra", "relay-schedules.json")
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		t.Fatal("cannot prepare generated profile")
	}
	body := []byte("[]")
	if kind == "corrupt" {
		body = []byte("[generated corrupt schedules")
	}
	if os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot seed generated schedules")
	}
	if kind == "pending" && os.WriteFile(path+".pending-v1", []byte("generated schedule barrier"), 0600) != nil {
		t.Fatal("cannot seed generated recovery barrier")
	}
	if configureIOTGatewayStore() != nil || iot.LoadGatewayConfig(filepath.Join(root, "NearMitra", "hardware.json")) != nil || iot.SaveGatewayConfig(iot.GatewayConfig{Relays: [4]string{"http://127.0.0.1:1/generated-never-called"}}) != nil {
		t.Fatal("cannot configure generated relay metadata")
	}
	if configureIOTScheduleStore() != nil || configureIOTScheduleStore() == nil {
		t.Fatal("root schedule composition did not bind exactly once")
	}
	loadErr := iot.LoadRelaySchedules(path)
	addErr := iot.AddRelaySchedule(iot.RelaySchedule{Channel: 1, At: time.Now().Add(time.Hour), DurationSeconds: 30})
	if kind == "healthy" {
		if loadErr != nil || addErr != nil || len(iot.GetRelaySchedules()) != 2 {
			t.Fatal("root production binding could not persist the ON/OFF pair")
		}
		if _, err := os.Stat(path + ".lock-v1"); err != nil {
			t.Fatal("root production binding used the legacy schedule writer")
		}
	} else {
		if loadErr == nil || addErr == nil || len(iot.GetRelaySchedules()) != 0 {
			t.Fatal("refused load allowed a new schedule or invented recovery rows")
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(body, after) {
			t.Fatal("failed root schedule operation repaired or replaced input")
		}
	}
}
