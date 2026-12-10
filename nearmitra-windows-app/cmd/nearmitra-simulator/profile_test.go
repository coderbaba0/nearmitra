package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/internal/adapterhost"
	"nearmitra-windows-app/internal/extensions"
)

func TestSimulatorFactoryPreservesLegacyModesAndLabels(t *testing.T) {
	for _, mode := range []string{"online", "offline", "read_error"} {
		definition, err := simulatorDefinition(adapterhost.Options{Mode: mode})
		if err != nil || !reflect.DeepEqual(definition.Manifest, extensions.ExternalManifest()) || definition.SourceDescription() != "SIMULATED generated data" {
			t.Fatal("legacy factory changed", mode, err)
		}
	}
}
func TestSimulatorFactoryConsumesTwoProfilesWithoutProviderReadsAtStartup(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "GET" || r.URL.RawQuery != "" {
			t.Error("non-read request")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"reading":22.5}`))
	}))
	defer upstream.Close()
	var operations []string
	for _, test := range []struct{ id, unit string }{{"temperature", "degC"}, {"humidity", "percent"}} {
		p := extensions.HTTPProfile{SchemaVersion: 1, ID: test.id, Name: "Lab fixture", Unit: test.unit, Endpoint: upstream.URL, ValuePath: []string{"reading"}, Simulated: true, Enabled: true}
		data, _ := json.Marshal(p)
		path := filepath.Join(t.TempDir(), "profile.json")
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		before := calls.Load()
		definition, err := simulatorDefinition(adapterhost.Options{Mode: "online", HTTPProfile: path})
		if err != nil || calls.Load() != before || definition.Manifest.Capabilities[0].Unit != test.unit {
			t.Fatal("profile factory failed or read during construction", err)
		}
		if !strings.Contains(definition.SourceDescription(), "CONFIGURED HTTP") || strings.Contains(definition.SourceDescription(), "generated data") {
			t.Fatal("incorrect source label")
		}
		operations = append(operations, definition.Manifest.Capabilities[0].OperationID)
		value, err := definition.Provider.Read(context.Background())
		if err != nil || value.Number == nil || *value.Number != 22.5 || calls.Load() != before+1 {
			t.Fatal("explicit profile read failed", err)
		}
	}
	if operations[0] == operations[1] || calls.Load() != 2 {
		t.Fatal("profiles merged or duplicate requests")
	}
}
func TestSimulatorFactoryRejectsConflictingFlagsAndDisabledProfile(t *testing.T) {
	for _, options := range []adapterhost.Options{{Mode: "online", StatusFile: "PRIVATE_PATH", HTTPProfile: "PRIVATE_PATH"}, {Mode: "offline", HTTPProfile: "PRIVATE_PATH"}} {
		if _, err := simulatorDefinition(options); err == nil || strings.Contains(err.Error(), "PRIVATE_PATH") {
			t.Fatal("invalid flags accepted or path disclosed")
		}
	}
	p := extensions.HTTPProfile{SchemaVersion: 1, ID: "disabled", Name: "Disabled", Unit: "degC", Endpoint: "http://127.0.0.1:1/reading", ValuePath: []string{"reading"}, Simulated: true, Enabled: false}
	data, _ := json.Marshal(p)
	path := filepath.Join(t.TempDir(), "disabled.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := simulatorDefinition(adapterhost.Options{Mode: "online", HTTPProfile: path}); !errors.Is(err, extensions.ErrHTTPProfileDisabled) {
		t.Fatal("disabled profile was launchable", err)
	}
}
