package ui

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/providers/iot"
)

func TestScheduleStorageActualHTTP(t *testing.T) {
	const key = "NEARMITRA_SCHEDULE_STORAGE_HTTP_FIXTURE"
	kind := os.Getenv(key)
	if kind == "" {
		for _, name := range []string{"clean", "warning", "failed", "unknown", "contradictory", "corrupt native", "pending native", "nil factory"} {
			t.Run(name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestScheduleStorageActualHTTP$")
				command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				command.Env = append(os.Environ(), key+"="+name)
				if output, err := command.CombinedOutput(); err != nil || ctx.Err() != nil {
					t.Fatalf("generated schedule HTTP fixture failed: %s", output)
				}
			})
		}
		return
	}
	root := t.TempDir()
	path := filepath.Join(root, "relay-schedules.json")
	if iot.LoadGatewayConfig(filepath.Join(root, "hardware.json")) != nil || iot.SaveGatewayConfig(iot.GatewayConfig{Relays: [4]string{"http://127.0.0.1:1/generated-never-called"}}) != nil {
		t.Fatal("cannot configure generated gateway metadata")
	}
	body := []byte("[]")
	store := &gatewayHTTPStore{data: body, result: localfile.WriteResult{Outcome: localfile.Committed}}
	factory := iot.RelayScheduleStoreFactory(func(got string) (localfile.Store, error) {
		if got != path {
			t.Fatal("handler selected another schedule resource")
		}
		if strings.HasSuffix(kind, "native") {
			return config.NewBoundedLocalFileStore(got, iot.RelayScheduleMaxBytes), nil
		}
		return store, nil
	})
	switch kind {
	case "warning":
		store.result.Warning = errors.New("private-generated-native-detail")
	case "failed":
		store.result = localfile.WriteResult{Err: errors.New("private-generated-native-detail")}
	case "unknown":
		store.result.Outcome = localfile.RecoveryRequired
	case "contradictory":
		store.result.Err = errors.New("private-generated-native-detail")
	case "corrupt native":
		body = []byte("[generated invalid schedules")
	case "nil factory":
		factory = nil
	}
	if os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot seed generated fallback trap")
	}
	if kind == "pending native" && os.WriteFile(path+".pending-v1", []byte("generated schedule barrier"), 0600) != nil {
		t.Fatal("cannot seed generated recovery barrier")
	}
	if iot.ConfigureRelayScheduleStore(path, factory) != nil {
		t.Fatal("cannot bind generated schedule store")
	}
	loadErr := iot.LoadRelaySchedules(path)
	refused := kind == "corrupt native" || kind == "pending native" || kind == "nil factory"
	if (loadErr != nil) != refused {
		t.Fatal("load did not distinguish supported and refused input")
	}
	candidate := iot.RelaySchedule{Channel: 1, At: time.Now().Add(time.Hour), DurationSeconds: 30}
	response := iotHealthRequest(t, true, http.MethodPost, candidate)
	committed := kind == "clean" || kind == "warning"
	code := 400
	if committed {
		code = 200
	}
	rows, observation := iot.GetRelaySchedulesWithStorageObservation()
	assertIotHealthResponse(t, response, code, rows, observation)
	if (len(rows) == 2) != committed || strings.Contains(response.Body.String(), root) || strings.Contains(response.Body.String(), "private-generated") {
		t.Fatal("handler published unproven rows or leaked private diagnostics")
	}
	if (observation.Outcome == "warning") != (kind == "warning") {
		t.Fatal("handler hid or invented committed warning")
	}
	if kind != "clean" {
		candidate.At = candidate.At.Add(time.Hour)
		if retry := iotHealthRequest(t, true, http.MethodPost, candidate); retry.Code != 400 {
			t.Fatal("blocked store accepted another timer")
		}
		if !refused && store.writes != 1 {
			t.Fatal("blocked store retried publication")
		}
	}
	beforeReads, beforeWrites := store.reads, store.writes
	for i := 0; i < 4; i++ {
		rows, observation := iot.GetRelaySchedulesWithStorageObservation()
		assertIotHealthResponse(t, iotHealthRequest(t, true, http.MethodGet, nil), 200, rows, observation)
	}
	if store.reads != beforeReads || store.writes != beforeWrites {
		t.Fatal("cached GET retried schedule storage")
	}
	if refused {
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(body, after) {
			t.Fatal("refused HTTP action repaired or replaced original input")
		}
	}
}
