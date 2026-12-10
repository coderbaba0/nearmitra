package extensions

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func catalogFixtureRegistration(index int) adapterRegistration {
	manifest := ExternalManifest()
	manifest.ID = fmt.Sprintf("example.numeric-adapter.%d", index)
	manifest.Name = "Catalog fixture"
	manifest.Capabilities[0].OperationID = fmt.Sprintf("example.numeric.%d.read", index)
	return adapterRegistration{manifest: manifest, instancePrefix: "adapter.", sourceSuffix: ".reading"}
}

func catalogFixtureApproved() []adapterRegistration {
	return []adapterRegistration{
		{manifest: ExternalManifest(), instancePrefix: "simulator.", sourceSuffix: ".temperature"},
		{manifest: LabJobManifest(), instancePrefix: "adapter.", sourceSuffix: ".lab-job-status"},
	}
}

func TestAdapterCatalogPreservesOrderedApprovedDeclarations(t *testing.T) {
	entries := catalogFixtureApproved()
	catalog, err := newAdapterCatalog(entries)
	if err != nil {
		t.Fatal("approved registrations refused", err)
	}
	want := []Manifest{ExternalManifest(), LabJobManifest()}
	if !reflect.DeepEqual(catalog.manifests(), want) {
		t.Fatal("catalog changed approved declaration order or metadata")
	}
	for _, entry := range entries {
		got, ok := catalog.lookup(entry.manifest.Capabilities[0].OperationID)
		if !ok || !reflect.DeepEqual(got, entry) || catalog.validate(&entry.manifest) != nil {
			t.Fatal("registered operation lost its exact definition")
		}
	}
	for _, operation := range []string{"", TemperatureReadID, "example.unapproved.read"} {
		if _, ok := catalog.lookup(operation); ok {
			t.Fatal("catalog selected another operation for unknown input")
		}
	}
	if err := catalog.validate(nil); err == nil {
		t.Fatal("missing wire manifest accepted")
	}
}

func TestAdapterCatalogConstructionRejectsInvalidRegistrationBeforePublication(t *testing.T) {
	changes := []struct {
		name   string
		change func(*adapterRegistration)
	}{
		{"schema", func(r *adapterRegistration) { r.manifest.SchemaVersion = 2 }},
		{"extension_identifier", func(r *adapterRegistration) { r.manifest.ID = "../adapter" }},
		{"operation_identifier", func(r *adapterRegistration) { r.manifest.Capabilities[0].OperationID = "../read" }},
		{"name_missing", func(r *adapterRegistration) { r.manifest.Name = " " }},
		{"name_oversize", func(r *adapterRegistration) { r.manifest.Name = strings.Repeat("x", 129) }},
		{"unsupported_release", func(r *adapterRegistration) { r.manifest.Version = "latest" }},
		{"unsupported_host", func(r *adapterRegistration) { r.manifest.SupportedHosts = []string{"android"} }},
		{"extra_host", func(r *adapterRegistration) { r.manifest.SupportedHosts = []string{"windows", "android"} }},
		{"missing_capability", func(r *adapterRegistration) { r.manifest.Capabilities = nil }},
		{"multiple_capabilities", func(r *adapterRegistration) {
			other := r.manifest.Capabilities[0]
			other.OperationID += ".other"
			r.manifest.Capabilities = append(r.manifest.Capabilities, other)
		}},
		{"write_access", func(r *adapterRegistration) { r.manifest.Capabilities[0].Access = "write" }},
		{"unknown_type", func(r *adapterRegistration) { r.manifest.Capabilities[0].ValueType = "arbitrary_json" }},
		{"missing_unit", func(r *adapterRegistration) { r.manifest.Capabilities[0].Unit = "" }},
		{"oversize_unit", func(r *adapterRegistration) { r.manifest.Capabilities[0].Unit = strings.Repeat("x", 33) }},
		{"different_permission", func(r *adapterRegistration) { r.manifest.RequestedPermissions = []string{JobReadPermission} }},
		{"extra_permission", func(r *adapterRegistration) {
			r.manifest.RequestedPermissions = []string{SensorReadPermission, "camera"}
		}},
		{"prefix_missing", func(r *adapterRegistration) { r.instancePrefix = "" }},
		{"prefix_path", func(r *adapterRegistration) { r.instancePrefix = "../adapter." }},
		{"prefix_control", func(r *adapterRegistration) { r.instancePrefix = "adapter.\n" }},
		{"prefix_oversize", func(r *adapterRegistration) { r.instancePrefix = strings.Repeat("x", 256) + "." }},
		{"suffix_missing", func(r *adapterRegistration) { r.sourceSuffix = "" }},
		{"suffix_path", func(r *adapterRegistration) { r.sourceSuffix = "../reading" }},
		{"suffix_control", func(r *adapterRegistration) { r.sourceSuffix = ".reading\n" }},
		{"suffix_oversize", func(r *adapterRegistration) { r.sourceSuffix = "." + strings.Repeat("x", 256) }},
	}
	for _, test := range changes {
		t.Run(test.name, func(t *testing.T) {
			entry := catalogFixtureRegistration(0)
			test.change(&entry)
			catalog, err := newAdapterCatalog([]adapterRegistration{entry})
			if err == nil || catalog != nil {
				t.Fatal("invalid registration produced an executable catalog")
			}
		})
	}
	oversize := catalogFixtureRegistration(0)
	oversize.manifest.Version = strings.Repeat("1", maxAdapterManifestBytes) + ".0.0"
	if err := ValidateManifest(oversize.manifest); err != nil {
		t.Fatal("oversize fixture must isolate catalog byte bound from legacy syntax validation", err)
	}
	if catalog, err := newAdapterCatalog([]adapterRegistration{oversize}); err == nil || catalog != nil {
		t.Fatal("oversized registration metadata was published")
	}
	for _, entries := range [][]adapterRegistration{nil, {}} {
		if catalog, err := newAdapterCatalog(entries); err == nil || catalog != nil {
			t.Fatal("empty registration was accepted")
		}
	}
	tooMany := make([]adapterRegistration, maxAdapterRegistrations+1)
	for i := range tooMany {
		tooMany[i] = catalogFixtureRegistration(i)
	}
	if catalog, err := newAdapterCatalog(tooMany); err == nil || catalog != nil {
		t.Fatal("oversized catalog was accepted")
	}
}

func TestAdapterCatalogNamespaceConflictsAreCatalogLocal(t *testing.T) {
	first := catalogFixtureRegistration(0)
	second := catalogFixtureRegistration(1)
	// General v1 declaration validity does not reserve a process/global namespace.
	second.manifest.Capabilities[0].OperationID = first.manifest.Capabilities[0].OperationID
	if ValidateManifest(first.manifest) != nil || ValidateManifest(second.manifest) != nil {
		t.Fatal("general validator gained catalog state")
	}
	if catalog, err := newAdapterCatalog([]adapterRegistration{first, second}); err == nil || catalog != nil {
		t.Fatal("duplicate operation registration was published")
	}
	second = catalogFixtureRegistration(1)
	second.manifest.ID = first.manifest.ID
	if ValidateManifest(second.manifest) != nil {
		t.Fatal("independent declaration unexpectedly invalid")
	}
	if catalog, err := newAdapterCatalog([]adapterRegistration{first, second}); err == nil || catalog != nil {
		t.Fatal("duplicate extension registration was published")
	}
	second = catalogFixtureRegistration(1)
	// Same display name is not an identity collision.
	if catalog, err := newAdapterCatalog([]adapterRegistration{first, second}); err != nil || catalog == nil {
		t.Fatal("distinct IDs were merged by display name", err)
	}
}

func TestAdapterCatalogInputAndResultSlicesAreDetached(t *testing.T) {
	entries := catalogFixtureApproved()
	catalog, err := newAdapterCatalog(entries)
	if err != nil {
		t.Fatal(err)
	}
	expected := []Manifest{ExternalManifest(), LabJobManifest()}
	entries[0].manifest.ID = "changed.input"
	entries[0].manifest.Capabilities[0].Unit = "changed"
	entries[0].manifest.SupportedHosts[0] = "android"
	entries[0].manifest.RequestedPermissions[0] = "camera"
	got, ok := catalog.lookup(ExternalTemperatureID)
	if !ok {
		t.Fatal("mutated input erased registration")
	}
	got.manifest.Capabilities[0].OperationID = "changed.output"
	got.manifest.SupportedHosts[0] = "android"
	got.manifest.RequestedPermissions[0] = "camera"
	got.instancePrefix = "changed."
	views := catalog.manifests()
	views[0].Capabilities[0].Unit = "changed"
	views[0].SupportedHosts[0] = "android"
	views[1].RequestedPermissions[0] = "camera"
	views[0] = LabJobManifest()
	if !reflect.DeepEqual(catalog.manifests(), expected) {
		t.Fatal("mutating an input/lookup/list changed the authoritative registrations")
	}
	current, ok := catalog.lookup(ExternalTemperatureID)
	if !ok || current.instancePrefix != "simulator." || current.sourceSuffix != ".temperature" {
		t.Fatal("lookup recipe was not detached")
	}
}

func TestAdapterCatalogWireMatchingPreservesCosmeticCompatibilityAndRejectsScopeChanges(t *testing.T) {
	catalog, err := newAdapterCatalog(catalogFixtureApproved())
	if err != nil {
		t.Fatal(err)
	}
	for _, original := range []Manifest{ExternalManifest(), LabJobManifest()} {
		declared := fixedNamespaceManifestCopy(original)
		declared.Name = "Provider-selected display name"
		declared.Version = "9.8.7"
		declared.Capabilities[0].Name = "Provider-selected operation label"
		if err := catalog.validate(&declared); err != nil {
			t.Fatal("existing cosmetic/version compatibility was tightened", err)
		}
		for _, change := range []func(*Manifest){
			func(m *Manifest) { m.ID = "example.another-extension" },
			func(m *Manifest) { m.Category = "device_adapter" },
			func(m *Manifest) { m.Capabilities[0].OperationID = "example.another.read" },
			func(m *Manifest) { m.Capabilities[0].Unit = "another-unit" },
			func(m *Manifest) { m.Capabilities[0].Simulated = !m.Capabilities[0].Simulated },
			func(m *Manifest) { m.RequestedPermissions = []string{"camera"} },
		} {
			changed := fixedNamespaceManifestCopy(original)
			change(&changed)
			if catalog.validate(&changed) == nil {
				t.Fatal("wire metadata broadened its registered operation/type/provenance/permission")
			}
		}
	}
}

func TestAdapterCatalogIsolatedRegistrationDoesNotExpandDefaultApproval(t *testing.T) {
	entry := catalogFixtureRegistration(0)
	catalog, err := newAdapterCatalog([]adapterRegistration{entry})
	if err != nil {
		t.Fatal(err)
	}
	if catalog.validate(&entry.manifest) != nil {
		t.Fatal("isolated valid compatible registration was rejected")
	}
	if _, ok := defaultAdapterCatalog.lookup(entry.manifest.Capabilities[0].OperationID); ok {
		t.Fatal("local catalog mutated the production approval catalog")
	}
	if validateExternalManifest(&entry.manifest) == nil {
		t.Fatal("arbitrary declaration became a default approved adapter")
	}
	if !reflect.DeepEqual(SupportedAdapterManifests(), []Manifest{ExternalManifest(), LabJobManifest()}) {
		t.Fatal("default registration expanded or reordered")
	}
}

func TestAdapterCatalogUnknownDefinitionAndPairFailBeforeExternalWork(t *testing.T) {
	entry := catalogFixtureRegistration(0)
	providerCalls := 0
	definition := AdapterDefinition{Manifest: entry.manifest, Provider: AdapterProviderFunc(func(context.Context) (AdapterValue, error) { providerCalls++; return AdapterValue{}, nil })}
	identityStore := &protectedIdentityFixtureRepository{}
	server, err := newAdapterServerWithIdentityRepository("generated-never-opened", definition, nil, identityStore)
	if err == nil || server != nil || identityStore.loads != 0 || len(identityStore.saved) != 0 || providerCalls != 0 {
		t.Fatal("unknown definition reached identity storage or its provider")
	}
	accesses := &protectedAccessFixtureRepository{}
	manager := &ExternalManager{path: "generated-never-opened", accessStore: accesses, state: ExternalState{State: State{Manifest: ExternalManifest(), Installed: true}}}
	calls := 0
	manager.call = func(context.Context, adapterRequest) (adapterCallResult, error) {
		calls++
		return adapterCallResult{}, nil
	}
	if _, err := manager.PairForOperation(context.Background(), "127.0.0.1", 43917, strings.Repeat("a", 64), strings.Repeat("b", 64), entry.manifest.Capabilities[0].OperationID); err == nil {
		t.Fatal("unknown operation was accepted for pairing")
	}
	if calls != 0 || accesses.loads != 0 || len(accesses.saved) != 0 {
		t.Fatal("unknown operation reached transport or saved-access storage")
	}
}

func TestAdapterCatalogUnknownOperationCannotBindAnEmptyInstance(t *testing.T) {
	config := externalConfig{Version: 1, Host: "127.0.0.1", Port: 43917, Pin: strings.Repeat("a", 64), Token: strings.Repeat("b", 64), OperationID: "example.unapproved.read"}
	request := newAdapterRequest(config, "read", nil)
	// This deliberately forged private test binding is not a real TLS result.
	// Isolate the unsupported empty-instance case from every correlation field.
	result := adapterCallResult{reply: externalReply{Version: 1, InstanceID: ""}, binding: &verifiedAdapterBinding{
		attempt: request.attempt, host: config.Host, port: config.Port, pin: config.Pin, operation: config.OperationID, action: "read", instance: "",
	}}
	reply, err := result.accept(request)
	if !errors.Is(err, errInvalidTransportResult) || err.Error() != "invalid_transport_result" || !reflect.DeepEqual(reply, externalReply{}) {
		t.Fatal("unsupported operation accepted an empty identity binding", err)
	}
}

func TestAdapterCatalogDirectUnknownTransportRejectsBeforeConnection(t *testing.T) {
	var connections, requests atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	defer server.Close()
	host, portText, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	config := externalConfig{Version: 1, Host: host, Port: port, Pin: strings.Repeat("a", 64), Token: strings.Repeat("b", 64), OperationID: "example.unapproved.read"}
	result, err := externalCall(context.Background(), newAdapterRequest(config, "read", nil))
	if err == nil || err.Error() != "Unsupported read-only adapter operation" || result.binding != nil || !reflect.DeepEqual(result.reply, externalReply{}) {
		t.Fatal("unknown transport scope did not fail with static empty-result error", err)
	}
	if connections.Load() != 0 || requests.Load() != 0 {
		t.Fatal("unsupported operation contacted its configured endpoint", connections.Load(), requests.Load())
	}
}
