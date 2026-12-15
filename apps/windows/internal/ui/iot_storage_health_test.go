package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/providers/iot"
)

func iotHealthRequest(t *testing.T, schedules bool, method string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var data []byte
	if body != nil {
		if raw, ok := body.([]byte); ok {
			data = raw
		} else {
			var err error
			data, err = json.Marshal(body)
			if err != nil {
				t.Fatal("cannot encode generated IoT request")
			}
		}
	}
	route := "/api/iot/config"
	if schedules {
		route = "/api/iot/schedule?id=generated-on"
	}
	request := httptest.NewRequest(method, route, bytes.NewReader(data))
	response := httptest.NewRecorder()
	server := &HTTPServer{}
	if schedules {
		server.handleIOTSchedule(response, request)
	} else {
		server.handleIOTConfig(response, request)
	}
	return response
}

func assertIotHealthResponse(t *testing.T, response *httptest.ResponseRecorder, code int, expected any, observation iot.StorageObservation) {
	t.Helper()
	if response.Code != code || response.Header().Get("X-NearMitra-IOT-Storage-Notice") != observation.Notice {
		t.Fatal("IoT status or current storage notice changed")
	}
	if code == 200 {
		data, err := json.Marshal(expected)
		if err != nil || response.Body.String() != string(data)+"\n" || response.Header().Get("Content-Type") != "application/json" {
			t.Fatal("existing IoT JSON response contract changed")
		}
		if _, observed := response.Header()[http.CanonicalHeaderKey("X-NearMitra-IOT-Storage-Notice")]; !observed {
			t.Fatal("observed success was indistinguishable from an absent observation")
		}
	}
	if strings.Contains(observation.Notice, "private-generated") || strings.Contains(observation.Notice, "127.0.0.1") {
		t.Fatal("IoT notice exposed a file/provider value")
	}
}

func TestIOTStorageHealthActualHandlers(t *testing.T) {
	const childKey = "NEARMITRA_IOT_HEALTH_HTTP_FIXTURE"
	kind := os.Getenv(childKey)
	if kind == "" {
		for _, name := range []string{"unobserved", "missing", "config load failure", "config save failure then success", "schedule load failure", "schedule action failures then success", "background persistence failure", "validation and methods"} {
			t.Run(name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestIOTStorageHealthActualHandlers$")
				command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				command.Env = append(os.Environ(), childKey+"="+name)
				if output, err := command.CombinedOutput(); err != nil || ctx.Err() != nil {
					_ = output // Do not disclose unexpected child diagnostics.
					t.Fatal("generated IoT HTTP fixture failed; inspect this isolated case")
				}
			})
		}
		return
	}
	root := t.TempDir()
	configPath := filepath.Join(root, "hardware.json")
	schedulePath := filepath.Join(root, "relay-schedules.json")
	config := iot.GatewayConfig{Relays: [4]string{"http://127.0.0.1:1/generated-relay"}, ScaleURL: "http://127.0.0.1:1/generated-scale"}
	rows := []iot.RelaySchedule{
		{ID: "generated-on", Channel: 1, At: time.Now().Add(time.Hour).UTC(), DurationSeconds: 60, Power: true, Status: "pending"},
		{ID: "generated-on_off", Channel: 1, At: time.Now().Add(2 * time.Hour).UTC(), Status: "pending"},
	}
	write := func(path string, value any) {
		data, err := json.Marshal(value)
		if err != nil || os.WriteFile(path, data, 0600) != nil {
			t.Fatal("cannot write generated IoT fixture")
		}
	}
	bind := func() {
		write(configPath, config)
		write(schedulePath, rows)
		if iot.LoadGatewayConfig(configPath) != nil || iot.LoadRelaySchedules(schedulePath) != nil {
			t.Fatal("cannot load generated IoT fixtures")
		}
	}
	block := func(path string) {
		if os.Remove(path) != nil || os.Mkdir(path, 0700) != nil {
			t.Fatal("cannot create generated native publication failure")
		}
	}
	switch kind {
	case "unobserved", "missing":
		if kind == "missing" {
			if iot.LoadGatewayConfig(configPath) != nil || iot.LoadRelaySchedules(schedulePath) != nil {
				t.Fatal("true absence was not retained")
			}
		}
		gatewayObservation, scheduleObservation := iot.GatewayStorageObservation(), iot.RelayScheduleStorageObservation()
		expected := "unknown"
		if kind == "missing" {
			expected = "missing"
		}
		if gatewayObservation.Outcome != expected || scheduleObservation.Outcome != expected {
			t.Fatal("unobserved and missing storage were conflated")
		}
		for i := 0; i < 4; i++ {
			assertIotHealthResponse(t, iotHealthRequest(t, false, http.MethodGet, nil), 200, iot.GatewayConfig{}, gatewayObservation)
			assertIotHealthResponse(t, iotHealthRequest(t, true, http.MethodGet, nil), 200, []iot.RelaySchedule{}, scheduleObservation)
		}
		if _, err := os.Stat(configPath); !os.IsNotExist(err) {
			t.Fatal("passive config GET created a file")
		}
		if _, err := os.Stat(schedulePath); !os.IsNotExist(err) {
			t.Fatal("passive schedule GET created a file")
		}
	case "config load failure", "schedule load failure":
		bind()
		target := configPath
		if kind == "schedule load failure" {
			target = schedulePath
		}
		if os.WriteFile(target, []byte("generated malformed private-generated JSON"), 0600) != nil {
			t.Fatal("cannot prepare generated load failure")
		}
		if kind == "config load failure" {
			if iot.LoadGatewayConfig(configPath) == nil {
				t.Fatal("malformed config did not fail")
			}
			observation := iot.GatewayStorageObservation()
			if observation.Operation != "load" || observation.Outcome != "failed" {
				t.Fatal("actual config load failure not observed")
			}
			// A repaired file alone must not silently update the cache via GET.
			write(configPath, iot.GatewayConfig{})
			for i := 0; i < 4; i++ {
				assertIotHealthResponse(t, iotHealthRequest(t, false, http.MethodGet, nil), 200, config, observation)
			}
			if iot.GatewayStorageObservation() != observation {
				t.Fatal("passive config GET changed file observation")
			}
		} else {
			if iot.LoadRelaySchedules(schedulePath) == nil {
				t.Fatal("malformed schedules did not fail")
			}
			observation := iot.RelayScheduleStorageObservation()
			write(schedulePath, []iot.RelaySchedule{})
			for i := 0; i < 4; i++ {
				assertIotHealthResponse(t, iotHealthRequest(t, true, http.MethodGet, nil), 200, rows, observation)
			}
			if observation.Operation != "load" || observation.Outcome != "failed" || iot.RelayScheduleStorageObservation() != observation {
				t.Fatal("schedule failure was hidden or GET changed its observation")
			}
		}
	case "config save failure then success":
		bind()
		block(configPath)
		candidate := config
		candidate.ScaleURL = "http://127.0.0.1:1/new-scale"
		before := iot.GetScaleConfiguration()
		response := iotHealthRequest(t, false, http.MethodPost, candidate)
		observation := iot.GatewayStorageObservation()
		assertIotHealthResponse(t, response, 400, nil, observation)
		if observation.Operation != "save" || observation.Outcome != "failed" || iot.GetGatewayConfig() != config || iot.GetScaleConfiguration() != before {
			t.Fatal("failed config publication changed RAM/revision or hid health")
		}
		assertIotHealthResponse(t, iotHealthRequest(t, false, http.MethodGet, nil), 200, config, observation)
		if os.Remove(configPath) != nil {
			t.Fatal("cannot release generated config publication failure")
		}
		response = iotHealthRequest(t, false, http.MethodPost, candidate)
		observation = iot.GatewayStorageObservation()
		assertIotHealthResponse(t, response, 200, candidate, observation)
		if observation.Outcome != "ok" || observation.Notice != "" || iot.GetGatewayConfig() != candidate {
			t.Fatal("existing explicit successful save did not clear failure notice")
		}
	case "schedule action failures then success":
		bind()
		block(schedulePath)
		candidate := iot.RelaySchedule{Channel: 1, At: time.Now().Add(3 * time.Hour), DurationSeconds: 60}
		response := iotHealthRequest(t, true, http.MethodPost, candidate)
		observation := iot.RelayScheduleStorageObservation()
		assertIotHealthResponse(t, response, 400, nil, observation)
		if observation.Operation != "save" || observation.Outcome != "failed" || !reflect.DeepEqual(iot.GetRelaySchedules(), rows) {
			t.Fatal("failed schedule add lost rollback or file health")
		}
		response = iotHealthRequest(t, true, http.MethodDelete, nil)
		observation = iot.RelayScheduleStorageObservation()
		assertIotHealthResponse(t, response, 400, nil, observation)
		current := iot.GetRelaySchedules()
		if len(current) != 2 || current[0].Status != "cancelled" || current[1].Status != "cancelled" {
			t.Fatal("failed save changed existing RAM-first pending cancellation")
		}
		assertIotHealthResponse(t, iotHealthRequest(t, true, http.MethodGet, nil), 200, current, observation)
		if os.Remove(schedulePath) != nil {
			t.Fatal("cannot release generated schedule publication failure")
		}
		response = iotHealthRequest(t, true, http.MethodPost, candidate)
		observation = iot.RelayScheduleStorageObservation()
		assertIotHealthResponse(t, response, 200, iot.GetRelaySchedules(), observation)
		if observation.Outcome != "ok" || observation.Notice != "" {
			t.Fatal("existing explicit schedule retry did not clear health")
		}
	case "background persistence failure":
		bind()
		now := time.Now().UTC()
		rows = []iot.RelaySchedule{{ID: "expired-generated-on", Channel: 1, At: now.Add(-time.Hour), DurationSeconds: 60, Power: true, Status: "pending"}}
		write(schedulePath, rows)
		if iot.LoadRelaySchedules(schedulePath) != nil {
			t.Fatal("cannot load generated expired start")
		}
		block(schedulePath)
		iot.RunRelaySchedules(now) // Expired ON is skipped; never sends device control.
		current, observation := iot.GetRelaySchedulesWithStorageObservation()
		if len(current) != 1 || current[0].Status != "skipped" || observation.Outcome != "failed" || observation.Operation != "save" {
			t.Fatal("existing background ignored-save failure is still hidden")
		}
		assertIotHealthResponse(t, iotHealthRequest(t, true, http.MethodGet, nil), 200, current, observation)
	case "validation and methods":
		bind()
		beforeConfig, beforeSchedules := iot.GatewayStorageObservation(), iot.RelayScheduleStorageObservation()
		assertIotHealthResponse(t, iotHealthRequest(t, false, http.MethodPost, iot.GatewayConfig{ScaleURL: "invalid-url"}), 400, nil, beforeConfig)
		assertIotHealthResponse(t, iotHealthRequest(t, true, http.MethodPost, iot.RelaySchedule{Channel: 99}), 400, nil, beforeSchedules)
		for _, schedules := range []bool{false, true} {
			observation := beforeConfig
			if schedules {
				observation = beforeSchedules
			}
			for _, invalid := range []struct {
				method string
				body   any
				code   int
			}{{http.MethodPut, nil, 405}, {http.MethodPost, []byte("{"), 400}} {
				response := iotHealthRequest(t, schedules, invalid.method, invalid.body)
				assertIotHealthResponse(t, response, invalid.code, nil, observation)
				if _, observed := response.Header()[http.CanonicalHeaderKey("X-NearMitra-IOT-Storage-Notice")]; observed {
					t.Fatal("prevalidation failure published an unattempted file observation")
				}
			}
		}
		if iot.GatewayStorageObservation() != beforeConfig || iot.RelayScheduleStorageObservation() != beforeSchedules {
			t.Fatal("validation/method rejection pretended to attempt file storage")
		}
	default:
		t.Fatal("unsupported generated fixture")
	}
}
