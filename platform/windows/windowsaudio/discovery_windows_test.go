package windowsaudio

import (
	"context"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/resource"
)

func TestDiscoveryMetadataKeepsEndpointIdentityAndMutableDefault(t *testing.T) {
	if SystemAudioCaptureID != "windows.wasapi.system_audio.capture" {
		t.Fatal("stable system audio operation ID changed")
	}
	devices := []RenderDevice{{ID: "endpoint-a", Name: "Speakers", Default: true}, {ID: "endpoint-b", Name: "USB Headphones"}}
	calls := 0
	before := time.Now()
	got := Discover(func() ([]RenderDevice, error) { calls++; return devices, nil })
	if calls != 1 || got.Status != EndpointsPresent || got.Err != nil || len(got.Endpoints) != 2 || got.ObservedAt.Before(before) || got.ObservedAt.After(time.Now()) {
		t.Fatal("metadata discovery changed enumeration count, status or time", calls, got)
	}
	for i, endpoint := range got.Endpoints {
		if endpoint.ResourceID != devices[i].ID || endpoint.DisplayName != devices[i].Name || endpoint.DefaultOutput != devices[i].Default || !endpoint.ObservedAt.Equal(got.ObservedAt) {
			t.Fatal("metadata did not preserve actual endpoint identity and shared observation time", endpoint)
		}
		if endpoint.OperationID != SystemAudioCaptureID || endpoint.Owner != "windows" || endpoint.Provider != "wasapi" || endpoint.Presence != "present" || endpoint.CaptureReadiness != "unknown" {
			t.Fatal("endpoint presence was promoted into capture readiness or permission", endpoint)
		}
	}
	if !reflect.DeepEqual(got.LegacyDevices(), devices) {
		t.Fatal("legacy device projection changed", got.LegacyDevices())
	}
	data, err := json.Marshal(got.LegacyDevices())
	if err != nil || string(data) != `[{"id":"endpoint-a","name":"Speakers","is_default":true},{"id":"endpoint-b","name":"USB Headphones","is_default":false}]` {
		t.Fatal("legacy render endpoint JSON contract changed", string(data), err)
	}
	devices[0].Default, devices[1].Default = false, true
	next := Discover(func() ([]RenderDevice, error) { return devices, nil })
	for i := range got.Endpoints {
		if next.Endpoints[i].ResourceID != got.Endpoints[i].ResourceID || next.Endpoints[i].DefaultOutput == got.Endpoints[i].DefaultOutput || got.Endpoints[i].CaptureReadiness != "unknown" {
			t.Fatal("default change relabeled a resource or mutated the previous observation")
		}
	}
	legacy := got.LegacyDevices()
	legacy[0].ID = "caller-modified"
	if got.Endpoints[0].ResourceID != "endpoint-a" {
		t.Fatal("legacy projection shared mutable endpoint storage")
	}
}

func TestDiscoveryEmptyAndFailureRemainDistinct(t *testing.T) {
	for _, devices := range [][]RenderDevice{nil, {}} {
		calls := 0
		got := Discover(func() ([]RenderDevice, error) { calls++; return devices, nil })
		if calls != 1 || got.Status != EndpointsEmpty || got.Err != nil || got.ObservedAt.IsZero() || got.Endpoints == nil || len(got.Endpoints) != 0 || got.LegacyDevices() == nil {
			t.Fatal("successful zero-endpoint enumeration became unavailable or null", got)
		}
		if data, err := json.Marshal(got.LegacyDevices()); err != nil || string(data) != "[]" {
			t.Fatal("legacy empty enumeration changed from []", string(data), err)
		}
	}
	failure := errors.New("PRIVATE-NATIVE-DIAGNOSTIC")
	calls := 0
	got := Discover(func() ([]RenderDevice, error) {
		calls++
		return []RenderDevice{{ID: "partial", Name: "PRIVATE-ENDPOINT"}}, failure
	})
	if calls != 1 || got.Status != EnumerationFailed || got.Err != failure || got.ObservedAt.IsZero() || len(got.Endpoints) != 0 || len(got.LegacyDevices()) != 0 {
		t.Fatal("enumeration failure lost its internal error or published a partial endpoint", got)
	}
}

func TestObserveWithEnumeratorHonorsPreCancellationWithoutNativeEntry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	before := time.Now()
	got := ObserveWithEnumerator(ctx, func() ([]RenderDevice, error) {
		calls++
		return []RenderDevice{{ID: "must-not-be-observed"}}, nil
	})
	if calls != 0 || got.Status != "unknown" || got.Reason != "Audio discovery was cancelled." || got.ObservedAt.Before(before) || got.Endpoints == nil || len(got.Endpoints) != 0 {
		t.Fatal("cancelled metadata request entered its enumerator or invented endpoint presence", calls, got)
	}
}

func TestObserveWithEnumeratorUsesOneMetadataObservationAndRedactsFailure(t *testing.T) {
	for _, scenario := range []string{"multiple", "empty_nil", "empty_slice", "failure", "partial_failure"} {
		t.Run(scenario, func(t *testing.T) {
			calls := 0
			before := time.Now()
			got := ObserveWithEnumerator(context.Background(), func() ([]RenderDevice, error) {
				calls++
				switch scenario {
				case "multiple":
					return []RenderDevice{{ID: "one", Name: "Output One", Default: true}, {ID: "two", Name: "Output Two"}}, nil
				case "empty_nil":
					return nil, nil
				case "empty_slice":
					return []RenderDevice{}, nil
				case "partial_failure":
					return []RenderDevice{{ID: "PRIVATE-PARTIAL-ENDPOINT"}}, errors.New("PRIVATE-ERROR-BODY")
				default:
					return nil, errors.New("PRIVATE-ERROR-BODY")
				}
			})
			if calls != 1 || got.ObservedAt.Before(before) || got.ObservedAt.After(time.Now()) || got.Endpoints == nil {
				t.Fatal("shared metadata adapter changed enumeration count, time or list shape", calls, got)
			}
			want := "no_active_endpoints"
			if scenario == "multiple" {
				want = "endpoints_present"
				if len(got.Endpoints) != 2 || got.Endpoints[0].ResourceID != "one" || !got.Endpoints[0].DefaultOutput || got.Endpoints[1].DefaultOutput {
					t.Fatal("metadata adapter changed endpoint identity/default selection", got)
				}
				for _, endpoint := range got.Endpoints {
					if endpoint.CaptureReadiness != "unknown" || endpoint.Presence != "present" || !endpoint.ObservedAt.Equal(got.ObservedAt) {
						t.Fatal("metadata adapter promoted readiness or mixed observation instants", endpoint)
					}
				}
			} else if strings.Contains(scenario, "failure") {
				want = "enumeration_failed"
				if got.Reason != "Windows audio endpoint enumeration failed." || len(got.Endpoints) != 0 {
					t.Fatal("public failure reason changed or partial endpoints escaped", got)
				}
			} else if len(got.Endpoints) != 0 || got.Reason != "" {
				t.Fatal("successful empty enumeration was labeled failed", got)
			}
			if got.Status != want {
				t.Fatal("metadata observation status changed", got.Status, want)
			}
			data, err := json.Marshal(got)
			if err != nil || strings.Contains(string(data), "PRIVATE-") {
				t.Fatal("public audio metadata exposed native error or unaccepted endpoint data", string(data), err)
			}
			var _ resource.AudioObservation = got
		})
	}
}

func TestWindowsAudioProviderImportBoundary(t *testing.T) {
	files, err := parser.ParseDir(token.NewFileSet(), ".", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	production := 0
	for _, pkg := range files {
		for name, file := range pkg.Files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			production++
			for _, item := range file.Imports {
				path, err := strconv.Unquote(item.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(path, "nearmitra-windows-app/") && path != "nearmitra-windows-app/core/resource" {
					t.Errorf("native metadata provider imports application/runtime owner %q in %s", path, filepath.Base(name))
				}
			}
		}
	}
	if production == 0 {
		t.Fatal("no production provider files were inspected")
	}
}

func TestMCPDependencyGraphDoesNotImportDesktopUI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "list", "-deps", "../../../integrations/mcp")
	command.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local", "GOTELEMETRY=off")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("offline MCP import-graph inspection failed: %v\n%s", err, output)
	}
	providerFound := false
	for _, path := range strings.Fields(string(output)) {
		if path == "nearmitra-windows-app/apps/windows/internal/ui" {
			t.Fatal("MCP still imports the desktop UI for metadata discovery")
		}
		providerFound = providerFound || path == "nearmitra-windows-app/platform/windows/windowsaudio"
	}
	if !providerFound {
		t.Fatal("actual MCP entry point does not use the shared Windows audio provider")
	}
}
