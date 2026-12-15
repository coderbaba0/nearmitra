package ui

import (
	"bytes"
	"context"
	"encoding/json"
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

type gatewayHTTPStore struct {
	data          []byte
	result        localfile.WriteResult
	reads, writes int
}

func (s *gatewayHTTPStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{Exists: true, Data: bytes.Clone(s.data)}, nil
}
func (s *gatewayHTTPStore) Write(value []byte) localfile.WriteResult {
	s.writes++
	if s.result.Outcome == localfile.Committed && s.result.Err == nil {
		s.data = bytes.Clone(value)
	}
	return s.result
}

func TestGatewayStorageActualHTTP(t *testing.T) {
	const key = "NEARMITRA_GATEWAY_STORAGE_HTTP_FIXTURE"
	kind := os.Getenv(key)
	if kind == "" {
		for _, name := range []string{"clean", "warning", "failed", "unknown", "contradictory", "corrupt native", "pending native", "nil factory"} {
			t.Run(name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGatewayStorageActualHTTP$")
				command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				command.Env = append(os.Environ(), key+"="+name)
				if output, err := command.CombinedOutput(); err != nil || ctx.Err() != nil {
					_ = output
					t.Fatal("generated guarded gateway HTTP fixture failed")
				}
			})
		}
		return
	}
	root := t.TempDir()
	path := filepath.Join(root, "hardware.json")
	prior := iot.GatewayConfig{ScaleURL: "http://127.0.0.1:1/prior"}
	candidate := iot.GatewayConfig{ScaleURL: "http://127.0.0.1:1/candidate"}
	body, _ := json.Marshal(prior)
	store := &gatewayHTTPStore{data: body, result: localfile.WriteResult{Outcome: localfile.Committed}}
	factories := 0
	factory := iot.GatewayStoreFactory(func(got string) (localfile.Store, error) {
		factories++
		if got != path {
			t.Error("actual handler selected another gateway resource")
		}
		if strings.HasSuffix(kind, "native") {
			return config.NewBoundedLocalFileStore(got, iot.GatewayConfigMaxBytes), nil
		}
		return store, nil
	})
	switch kind {
	case "warning":
		store.result.Warning = errors.New("private-generated-write-detail")
	case "failed":
		store.result = localfile.WriteResult{Err: errors.New("private-generated-write-detail")}
	case "unknown":
		store.result.Outcome = localfile.RecoveryRequired
	case "contradictory":
		store.result.Err = errors.New("private-generated-write-detail")
	case "corrupt native":
		body = []byte("{generated malformed settings")
	case "nil factory":
		factory = nil
	}
	if os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot seed generated handler fallback trap")
	}
	if kind == "pending native" && os.WriteFile(path+".pending-v1", []byte("generated handler barrier"), 0600) != nil {
		t.Fatal("cannot seed generated recovery barrier")
	}
	if iot.ConfigureGatewayStore(path, factory) != nil {
		t.Fatal("cannot bind generated guarded handler")
	}
	loadErr := iot.LoadGatewayConfig(path)
	schedulesBefore := iot.RelayScheduleStorageObservation()
	refused := kind == "corrupt native" || kind == "pending native" || kind == "nil factory"
	if (loadErr != nil) != refused {
		t.Fatal("guarded handler load did not preserve supported/refused distinction")
	}
	oldScale := iot.GetScaleConfiguration()
	response := iotHealthRequest(t, false, http.MethodPost, candidate)
	committed := kind == "clean" || kind == "warning"
	code := 400
	expected := iot.GatewayConfig{}
	if committed {
		code, expected = 200, candidate
	} else if !refused {
		expected = prior
	}
	observation := iot.GatewayStorageObservation()
	assertIotHealthResponse(t, response, code, candidate, observation)
	if iot.GetGatewayConfig() != expected {
		t.Fatal("actual handler published unproven gateway data")
	}
	if committed {
		if iot.GetScaleConfiguration().Revision != oldScale.Revision+1 {
			t.Fatal("proven gateway save did not update scale identity once")
		}
		if (observation.Outcome == "warning") != (kind == "warning") {
			t.Fatal("known warning was hidden or invented")
		}
	} else if iot.GetScaleConfiguration() != oldScale || strings.Contains(response.Body.String(), root) || strings.Contains(response.Body.String(), "private-generated") {
		t.Fatal("failed save changed scale identity or exposed private failure data")
	}
	if kind != "clean" {
		assertIotHealthResponse(t, iotHealthRequest(t, false, http.MethodPost, candidate), 400, nil, iot.GatewayStorageObservation())
		if !refused && store.writes != 1 {
			t.Fatal("failed/warning handler retried its file write")
		}
	}
	beforeReads, beforeWrites := store.reads, store.writes
	for i := 0; i < 4; i++ {
		assertIotHealthResponse(t, iotHealthRequest(t, false, http.MethodGet, nil), 200, expected, iot.GatewayStorageObservation())
	}
	if store.reads != beforeReads || store.writes != beforeWrites || iot.RelayScheduleStorageObservation() != schedulesBefore {
		t.Fatal("cached gateway GET retried storage or altered the schedule store")
	}
	if refused {
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(body, after) || factories > 1 {
			t.Fatal("refused handler repaired data or recreated its store")
		}
	}
}
