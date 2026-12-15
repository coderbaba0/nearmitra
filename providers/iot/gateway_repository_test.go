package iot

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type gatewayRepositoryFixture struct {
	config      GatewayConfig
	found       bool
	loadError   error
	saveError   error
	loads       int
	saves       int
	loadedPath  string
	savedPath   string
	savedConfig GatewayConfig
	beforeLoad  func(string)
	beforeSave  func(string, GatewayConfig)
}

func (r *gatewayRepositoryFixture) Load(path string) (GatewayConfig, bool, error) {
	r.loads++
	r.loadedPath = path
	if r.beforeLoad != nil {
		r.beforeLoad(path)
	}
	return r.config, r.found, r.loadError
}

func (r *gatewayRepositoryFixture) Save(path string, config GatewayConfig) error {
	r.saves++
	r.savedPath, r.savedConfig = path, config
	if r.beforeSave != nil {
		r.beforeSave(path, config)
	}
	return r.saveError
}

func gatewayRepositoryState(t *testing.T) (string, GatewayConfig, uint64) {
	t.Helper()
	gatewayState.Lock()
	previousConfig, previousPath, previousRevision := gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision
	config := gatewayStagingConfig("repository-before")
	path := filepath.Join(t.TempDir(), "hardware.json")
	const revision = 71
	gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision = config, path, revision
	gatewayState.Unlock()
	previousHTTP := hardwareHTTP
	var requests atomic.Int32
	hardwareHTTP = &http.Client{Transport: scheduleStagingNoNetwork{calls: &requests}}
	t.Cleanup(func() {
		hardwareHTTP = previousHTTP
		gatewayState.Lock()
		gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision = previousConfig, previousPath, previousRevision
		gatewayState.Unlock()
		if requests.Load() != 0 {
			t.Error("gateway repository operation made a device request")
		}
	})
	return path, config, revision
}

func TestGatewayRepositoryLoadPublishesOnlyFoundValidResult(t *testing.T) {
	loadFailure := errors.New("generated repository load failure")
	for _, name := range []string{"missing", "partial result with error", "invalid URL", "changed scale", "unchanged scale"} {
		t.Run(name, func(t *testing.T) {
			path, before, revision := gatewayRepositoryState(t)
			repository := &gatewayRepositoryFixture{config: gatewayStagingConfig("repository-after"), found: true}
			wantConfig, wantRevision, wantError := before, revision, false
			switch name {
			case "missing":
				repository.found = false // Ignore even a nonzero result when absent.
			case "partial result with error":
				repository.loadError, wantError = loadFailure, true
			case "invalid URL":
				repository.config.ScaleURL, wantError = "ftp://invalid-gateway.example/scale", true
			case "changed scale":
				wantConfig, wantRevision = repository.config, revision+1
			case "unchanged scale":
				repository.config.ScaleURL = before.ScaleURL
				wantConfig = repository.config
			}
			selected := filepath.Join(filepath.Dir(path), "selected-hardware.json")
			repository.beforeLoad = func(got string) {
				// The caller holds the state lock; inspect directly without reentry.
				if got != selected || gatewayState.Path != selected || gatewayState.Config != before || gatewayState.ScaleRevision != revision {
					t.Error("load did not select the path before reading, or published before a valid result")
				}
			}
			err := loadGatewayConfigWithRepository(selected, repository)
			if (err != nil) != wantError || name == "partial result with error" && err != loadFailure {
				t.Fatal("typed load changed error propagation")
			}
			if repository.loads != 1 || repository.saves != 0 || repository.loadedPath != selected || GetGatewayConfig() != wantConfig || GetScaleConfiguration().Revision != wantRevision {
				t.Fatal("load repeated a repository operation or published missing/invalid/partial state")
			}
			gatewayState.RLock()
			gotPath := gatewayState.Path
			gatewayState.RUnlock()
			if gotPath != selected {
				t.Fatal("failed or missing load lost the selected path")
			}
		})
	}
}

func TestGatewayRepositorySavePreservesPublicationOrdering(t *testing.T) {
	saveFailure := errors.New("generated repository save failure")
	for _, name := range []string{"failure", "changed scale", "unchanged scale", "empty path"} {
		t.Run(name, func(t *testing.T) {
			path, before, revision := gatewayRepositoryState(t)
			config := gatewayStagingConfig("repository-saved")
			repository := &gatewayRepositoryFixture{}
			wantConfig, wantRevision, wantCalls := config, revision+1, 1
			switch name {
			case "failure":
				repository.saveError = saveFailure
				wantConfig, wantRevision = before, revision
			case "unchanged scale":
				config.ScaleURL = before.ScaleURL
				wantConfig, wantRevision = config, revision
			case "empty path":
				gatewayState.Lock()
				gatewayState.Path = ""
				gatewayState.Unlock()
				wantConfig, wantRevision, wantCalls = before, revision, 0
			}
			repository.beforeSave = func(gotPath string, gotConfig GatewayConfig) {
				if gotPath != path || gotConfig != config || gatewayState.Config != before || gatewayState.ScaleRevision != revision {
					t.Error("save changed selected data or published cache/revision before repository success")
				}
			}
			err := saveGatewayConfigWithRepository(config, repository)
			if name == "failure" && err != saveFailure || name == "empty path" && (err == nil || err.Error() != "hardware configuration storage is unavailable") || name != "failure" && name != "empty path" && err != nil {
				t.Fatal("typed save changed failure or empty-path behavior")
			}
			if repository.saves != wantCalls || repository.loads != 0 || GetGatewayConfig() != wantConfig || GetScaleConfiguration().Revision != wantRevision {
				t.Fatal("save repeated I/O or published failed configuration")
			}
			if wantCalls == 1 && (repository.savedPath != path || repository.savedConfig != config) {
				t.Fatal("typed repository received another path or configuration")
			}
		})
	}
}

func TestGatewayRepositoryRejectsInvalidSaveBeforeLockOrRepository(t *testing.T) {
	_, before, revision := gatewayRepositoryState(t)
	invalid := gatewayStagingConfig("invalid-save")
	invalid.SensorURL = "https://user:password@invalid-gateway.example/sensor"
	repository := &gatewayRepositoryFixture{}
	gatewayState.Lock()
	done := make(chan error, 1)
	go func() { done <- saveGatewayConfigWithRepository(invalid, repository) }()
	var err error
	blocked := false
	select {
	case err = <-done:
	case <-time.After(2 * time.Second):
		blocked = true
	}
	gatewayState.Unlock()
	if blocked {
		// Release and join even a regressed implementation before test cleanup.
		select {
		case err = <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("invalid save failed to return after releasing the owner lock")
		}
	}
	if blocked || err == nil || !strings.Contains(err.Error(), "without embedded credentials") || repository.loads != 0 || repository.saves != 0 || GetGatewayConfig() != before || GetScaleConfiguration().Revision != revision {
		t.Fatal("invalid configuration reached the owner lock, repository or publication")
	}
}

func TestGatewayRepositoryFileCodecAndFirstPublication(t *testing.T) {
	_, _, _ = gatewayRepositoryState(t)
	repository := fileGatewayConfigRepository{}
	for _, test := range []struct {
		name, body string
		found      bool
		invalid    bool
		config     GatewayConfig
	}{
		{name: "missing"},
		{name: "null", body: "null", found: true},
		{name: "empty object", body: `{}`, found: true},
		{name: "unknown and repeated fields", body: `{"scale_url":"http://127.0.0.1:1/old","future":true,"scale_url":"http://127.0.0.1:1/new"}`, found: true, config: GatewayConfig{ScaleURL: "http://127.0.0.1:1/new"}},
		{name: "owner validates URL", body: `{"scale_url":"ftp://invalid-gateway.example/scale"}`, found: true, config: GatewayConfig{ScaleURL: "ftp://invalid-gateway.example/scale"}},
		{name: "malformed", body: `{`, invalid: true},
		{name: "type error after valid field", body: `{"scale_url":"http://127.0.0.1:1/partial","sensor_url":42}`, invalid: true},
		{name: "trailing value", body: `{} {}`, invalid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hardware.json")
			if test.body != "" {
				if err := os.WriteFile(path, []byte(test.body), 0600); err != nil {
					t.Fatal("cannot prepare generated gateway document")
				}
			}
			config, found, err := repository.Load(path)
			if found != test.found || (err != nil) != test.invalid || !test.invalid && config != test.config {
				t.Fatal("typed adapter changed the existing JSON or missing-file contract")
			}
			if test.body != "" {
				after, err := os.ReadFile(path)
				if err != nil || string(after) != test.body {
					t.Fatal("read rewrote its generated input")
				}
			} else if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("missing read created a document")
			}
		})
	}
	path := filepath.Join(t.TempDir(), "new-parent", "NearMitra", "hardware.json")
	config := GatewayConfig{Relays: [4]string{"http://127.0.0.1:1/relay"}, ScaleURL: "http://127.0.0.1:1/scale"}
	if err := repository.Save(path, config); err != nil {
		t.Fatal("file adapter failed to create ordinary parents and publish")
	}
	want := []byte("{\n  \"relays\": [\n    \"http://127.0.0.1:1/relay\",\n    \"\",\n    \"\",\n    \"\"\n  ],\n  \"sensor_url\": \"\",\n  \"nfc_url\": \"\",\n  \"scale_url\": \"http://127.0.0.1:1/scale\"\n}")
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(actual, want) {
		t.Fatal("file adapter changed persisted JSON fields, ordering or indentation")
	}
	if info, err := os.Stat(filepath.Dir(path)); err != nil || !info.IsDir() {
		t.Fatal("file adapter did not preserve first-use parent creation")
	}
	loaded, found, err := repository.Load(path)
	if err != nil || !found || loaded != config {
		t.Fatal("published typed configuration did not round-trip")
	}
}
