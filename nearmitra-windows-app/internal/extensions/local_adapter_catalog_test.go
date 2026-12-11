package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLocalAdapterCatalogDefaultAndZeroValueBoundaries(t *testing.T) {
	var absent *LocalAdapterCatalog
	if absent.Validate() != nil || !reflect.DeepEqual(absent.Manifests(), SupportedAdapterManifests()) {
		t.Fatal("nil catalog changed the existing two-adapter default")
	}
	zero := &LocalAdapterCatalog{}
	if zero.Validate() == nil || zero.Manifests() != nil {
		t.Fatal("uninitialized non-nil catalog silently selected default authority")
	}
	for _, profiles := range [][]HTTPProfile{nil, {}} {
		catalog, err := NewLocalHTTPProfileCatalog(profiles)
		if err != nil || catalog.Validate() != nil || !reflect.DeepEqual(catalog.Manifests(), SupportedAdapterManifests()) {
			t.Fatal("explicit empty local profile list changed default metadata", err)
		}
	}
}

func TestLocalAdapterCatalogRejectsInvalidDisabledDuplicateAndOversizedProfiles(t *testing.T) {
	profile := httpProfileFixture("http://127.0.0.1:43921/reading")
	invalid, disabled, changed := profile, profile, profile
	invalid.Unit = ""
	disabled.Enabled = false
	changed.Unit = "%" // Different operation digest, same extension namespace.
	for _, test := range []struct {
		name     string
		profiles []HTTPProfile
		want     error
	}{
		{"invalid", []HTTPProfile{invalid}, ErrHTTPProfileInvalid},
		{"disabled", []HTTPProfile{disabled}, ErrHTTPProfileDisabled},
		{"duplicate", []HTTPProfile{profile, profile}, ErrHTTPProfileInvalid},
		{"duplicate_id_changed_scope", []HTTPProfile{profile, changed}, ErrHTTPProfileInvalid},
		{"too_many", make([]HTTPProfile, 31), ErrHTTPProfileInvalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			catalog, err := NewLocalHTTPProfileCatalog(test.profiles)
			if !errors.Is(err, test.want) || catalog != nil {
				t.Fatal("invalid catalog supplied authority", err)
			}
		})
	}
	profiles := make([]HTTPProfile, 30)
	for i := range profiles {
		profiles[i] = profile
		profiles[i].ID = fmt.Sprintf("profile-%d", i)
	}
	catalog, err := NewLocalHTTPProfileCatalog(profiles)
	if err != nil || len(catalog.Manifests()) != 32 {
		t.Fatal("bounded thirty-profile catalog was rejected", err)
	}
}

func TestLocalAdapterCatalogFreezesProfilesAndReturnsOnlyDetachedMetadata(t *testing.T) {
	var connections, requests atomic.Int32
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	upstream.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	upstream.Start()
	defer upstream.Close()
	profiles := []HTTPProfile{httpProfileFixture(upstream.URL)}
	second := profiles[0]
	second.ID, second.Unit = "humidity", "%"
	profiles = append(profiles, second)
	catalog, err := NewLocalHTTPProfileCatalog(profiles)
	if err != nil {
		t.Fatal(err)
	}
	want := catalog.Manifests()
	profiles[0].ValuePath[0] = "changed"
	profiles[0].Name = "changed"
	profiles[1].Endpoint = "http://127.0.0.1:1/changed"
	views := catalog.Manifests()
	views[0].Capabilities[0].Unit = "changed"
	views[2].SupportedHosts[0] = "android"
	views[2].RequestedPermissions[0] = "camera"
	if !reflect.DeepEqual(catalog.Manifests(), want) || len(want) != 4 || !reflect.DeepEqual(want[:2], SupportedAdapterManifests()) {
		t.Fatal("input/output mutation changed registration or defaults")
	}
	encoded, _ := json.Marshal(catalog)
	metadata, _ := json.Marshal(catalog.Manifests())
	if string(encoded) != "{}" || strings.Contains(string(metadata), upstream.URL) || strings.Contains(string(metadata), "value_path") || connections.Load() != 0 || requests.Load() != 0 {
		t.Fatal("catalog exposed configuration or contacted an endpoint")
	}
	if _, err := adapterManifest(want[2].Capabilities[0].OperationID); err == nil {
		t.Fatal("local registration mutated global approval")
	}
}

func TestLocalAdapterCatalogFileLoadingIsBoundedExplicitAndReadOnly(t *testing.T) {
	profile := httpProfileFixture("http://127.0.0.1:43921/reading")
	path := filepath.Join(t.TempDir(), "approved.json")
	data := httpProfileJSON(t, profile)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := LoadLocalHTTPProfileCatalog([]string{path})
	if err != nil || len(catalog.Manifests()) != 3 {
		t.Fatal("explicit regular local profile could not be loaded", err)
	}
	after, _ := os.ReadFile(path)
	if !reflect.DeepEqual(data, after) {
		t.Fatal("loading changed the operator file")
	}
	for _, paths := range [][]string{{""}, {filepath.Dir(path)}, {path, path}, {filepath.Join(t.TempDir(), "absent.json")}, make([]string, 31)} {
		if got, err := LoadLocalHTTPProfileCatalog(paths); err == nil || got != nil {
			t.Fatal("invalid explicit file list produced a catalog")
		}
	}
	if err := os.WriteFile(path, make([]byte, HTTPProfileLimit+1), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadLocalHTTPProfileCatalog([]string{path}); err == nil || got != nil {
		t.Fatal("oversized local file produced a catalog")
	}
}

func TestLocalAdapterCatalogObservationUsesExactScopeAndReportedProvenance(t *testing.T) {
	profile := httpProfileFixture("http://127.0.0.1:43921/reading")
	profile.Simulated = false // A declaration, not independent sensor verification.
	local, err := NewLocalHTTPProfileCatalog([]HTTPProfile{profile})
	if err != nil {
		t.Fatal(err)
	}
	catalog, _ := catalogFromLocal(local)
	manifest := local.Manifests()[2]
	operation := manifest.Capabilities[0].OperationID
	identity := catalog.instanceID(strings.Repeat("a", 64), operation)
	o := Observation{ExtensionID: manifest.ID, OperationID: operation, DeviceID: identity, SourceID: identity + catalog.sourceSuffix(operation), ValueType: "number", Unit: profile.Unit, ObservedAt: time.Now(), Value: 0, SourceKind: "configured_http_report"}
	if err := catalog.validateObservation(manifest, &o, identity); err != nil {
		t.Fatal("valid reported zero rejected", err)
	}
	for name, change := range map[string]func(*Observation){
		"source_kind_missing": func(o *Observation) { o.SourceKind = "" },
		"source_kind_claim":   func(o *Observation) { o.SourceKind = "independently_verified" },
		"source":              func(o *Observation) { o.SourceID += ".another" },
		"operation":           func(o *Observation) { o.OperationID = ExternalTemperatureID },
		"unit":                func(o *Observation) { o.Unit = "%" },
		"simulated":           func(o *Observation) { o.Simulated = true },
		"job":                 func(o *Observation) { o.Job = &JobStatus{JobID: "unexpected"} },
	} {
		t.Run(name, func(t *testing.T) {
			changed := o
			change(&changed)
			if !errors.Is(catalog.validateObservation(manifest, &changed, identity), errInvalidObservation) {
				t.Fatal("foreign payload or provenance accepted")
			}
		})
	}
	if !errors.Is(validateAdapterObservation(manifest, &o, identity), errInvalidObservation) {
		t.Fatal("default validation accepted custom local approval")
	}
}

func TestLocalAdapterCatalogTransportRequiresApprovedScopeAndNumericPresence(t *testing.T) {
	profile := httpProfileFixture("http://127.0.0.1:43921/reading")
	local, err := NewLocalHTTPProfileCatalog([]HTTPProfile{profile})
	if err != nil {
		t.Fatal(err)
	}
	catalog, _ := catalogFromLocal(local)
	definition := httpProfileDefinition(t, profile)
	provider := httpProfileSessionServer(t, filepath.Join(t.TempDir(), "identity.dpapi"), definition)
	manifest := definition.Manifest
	operation := manifest.Capabilities[0].OperationID
	var requests atomic.Int32
	var payload string
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != "GET" || r.URL.Path != externalPrefix+"read" {
			t.Error("transport changed read request semantics")
		}
		_, _ = w.Write([]byte(payload))
	}))
	server.TLS = provider.TLSConfig()
	server.StartTLS()
	defer server.Close()
	host, portText, _ := net.SplitHostPort(server.Listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	config := externalConfig{Version: 1, Host: host, Port: port, Pin: provider.Fingerprint(), Token: strings.Repeat("b", 64), OperationID: operation}
	if result, err := externalCall(context.Background(), newAdapterRequest(config, "read", nil)); err == nil || result.binding != nil || requests.Load() != 0 {
		t.Fatal("unapproved default transport contacted custom profile")
	}
	for _, test := range []struct {
		name, observation string
		valid             bool
	}{
		{"missing_observation", "", false},
		{"null_observation", `,"observation":null`, false},
		{"missing_value", `,"observation":{"value_type":"number"}`, false},
		{"null_value", `,"observation":{"value":null}`, false},
		{"string_value", `,"observation":{"value":"0"}`, false},
		{"valid_zero", `,"observation":{"value":0}`, true},
		{"valid_positive", `,"observation":{"value":22.5}`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			payload = fmt.Sprintf(`{"version":1,"instance_id":%q%s}`, provider.Identity(), test.observation)
			request := newAdapterRequestWithCatalog(config, "read", nil, catalog)
			result, err := externalCall(context.Background(), request)
			if !test.valid {
				want := "invalid_observation"
				if test.name == "string_value" {
					want = "invalid_metadata" // Existing typed DTO rejects strings before number presence.
				}
				if err == nil || err.Error() != want || result.binding != nil {
					t.Fatal("missing or invalid number supplied successful transport evidence", err)
				}
				return
			}
			if err != nil {
				t.Fatal("explicit local registered transport refused number", err)
			}
			if _, err := result.accept(request); err != nil {
				t.Fatal("real pinned result did not match local approved scope", err)
			}
			wrong := request
			wrong.catalog = nil
			if _, err := result.accept(wrong); !errors.Is(err, errInvalidTransportResult) {
				t.Fatal("registered scope evidence accepted by default catalog")
			}
			wrong = newAdapterRequestWithCatalog(config, "read", nil, catalog)
			if _, err := result.accept(wrong); !errors.Is(err, errInvalidTransportResult) {
				t.Fatal("registered scope evidence replayed into another request")
			}
		})
	}
	if requests.Load() != 7 {
		t.Fatal("transport retried or bypassed expected fixture requests", requests.Load())
	}
}
