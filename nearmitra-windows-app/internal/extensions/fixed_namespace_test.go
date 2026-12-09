package extensions

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func fixedNamespaceManifestCopy(value Manifest) Manifest {
	value.Capabilities = append([]Capability(nil), value.Capabilities...)
	value.SupportedHosts = append([]string(nil), value.SupportedHosts...)
	value.RequestedPermissions = append([]string(nil), value.RequestedPermissions...)
	return value
}

func TestFixedNamespaceSupportedCatalogAndProfileLiterals(t *testing.T) {
	for _, test := range []struct {
		name, id, operation, category, valueType, unit, permission string
		manifest                                                   Manifest
		simulated                                                  bool
	}{
		{"bundled", "nearmitra.sample-device-simulator", "simulator.sensor.temperature.read", "simulator", "number", "degC", "sensor.read", simulatorManifest(), true},
		{"external_temperature", "nearmitra.external-temperature-simulator", "simulator.external.temperature.read", "simulator", "number", "degC", "sensor.read", ExternalManifest(), true},
		{"external_job", "nearmitra.lab-job-status", "software.lab-job.status.read", "software_adapter", "job_status", "status", "software.status.read", LabJobManifest(), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			manifest := test.manifest
			if err := ValidateManifest(manifest); err != nil {
				t.Fatal("existing fixed declaration was rejected", err)
			}
			if manifest.ID != test.id || manifest.SchemaVersion != 1 || manifest.Version != "1.0.0" || manifest.Category != test.category || !reflect.DeepEqual(manifest.SupportedHosts, []string{"windows"}) || !reflect.DeepEqual(manifest.RequestedPermissions, []string{test.permission}) || len(manifest.Capabilities) != 1 {
				t.Fatal("fixed declaration identity, support or scope changed")
			}
			capability := manifest.Capabilities[0]
			if capability.OperationID != test.operation || capability.Access != "read" || capability.ValueType != test.valueType || capability.Unit != test.unit || capability.Simulated != test.simulated {
				t.Fatal("fixed operation identity, typed payload or provenance changed")
			}
		})
	}
	// This characterizes the current catalog, not a global reservation rule.
	catalog := SupportedAdapterManifests()
	want := []Manifest{ExternalManifest(), LabJobManifest()}
	if !reflect.DeepEqual(catalog, want) {
		t.Fatal("approved external catalog expanded, reordered or changed profiles")
	}
	for _, manifest := range catalog {
		found, err := adapterManifest(manifest.Capabilities[0].OperationID)
		if err != nil || !reflect.DeepEqual(found, manifest) || validateExternalManifest(&found) != nil {
			t.Fatal("approved operation no longer resolves its exact fixed profile", err)
		}
	}
	for _, operation := range []string{"", TemperatureReadID, "example.unapproved.read"} {
		if _, err := adapterManifest(operation); err == nil {
			t.Fatal("unknown or bundled operation became an external adapter profile")
		}
	}
	if selectedOperation(externalConfig{}) != ExternalTemperatureID {
		t.Fatal("legacy empty saved operation changed its temperature-only scope")
	}
	for _, test := range []struct {
		operation, prefix, suffix string
	}{
		{ExternalTemperatureID, "simulator.", ".temperature"},
		{LabJobReadID, "adapter.", ".lab-job-status"},
	} {
		for _, pin := range []string{strings.Repeat("a", 64), strings.Repeat("b", 64)} {
			if adapterInstanceID(pin, test.operation) != test.prefix+pin || adapterSourceSuffix(test.operation) != test.suffix {
				t.Fatal("existing instance/source recipe changed for an approved operation")
			}
		}
	}
}

func TestFixedNamespaceManifestDuplicateScopeIsLocal(t *testing.T) {
	duplicate := simulatorManifest()
	otherMetadata := duplicate.Capabilities[0]
	otherMetadata.Name, otherMetadata.Unit = "Another display name", "another_unit"
	duplicate.Capabilities = append(duplicate.Capabilities, otherMetadata)
	if ValidateManifest(duplicate) == nil {
		t.Fatal("duplicate operation in one declaration was hidden by different metadata")
	}
	uniqueOperations := simulatorManifest()
	anotherOperation := uniqueOperations.Capabilities[0]
	anotherOperation.OperationID = "simulator.sensor.another.read"
	uniqueOperations.Capabilities = append(uniqueOperations.Capabilities, anotherOperation)
	if err := ValidateManifest(uniqueOperations); err != nil {
		t.Fatal("display names were treated as namespace keys", err)
	}
	// Validation is stateless and local to a declaration. It neither reserves a
	// process-wide name nor installs another executable provider.
	first, sameNamespace, otherNamespace := simulatorManifest(), simulatorManifest(), simulatorManifest()
	sameNamespace.Name, sameNamespace.Version = "Another declaration", "2.0.0"
	otherNamespace.ID = "example.another-namespace"
	for _, manifest := range []Manifest{first, sameNamespace, otherNamespace, first} {
		if err := ValidateManifest(manifest); err != nil {
			t.Fatal("declaration validation acquired a global reservation policy", err)
		}
	}
	calls := 0
	manager := snapshotContractBundled(&calls)
	if capabilities := manager.Capabilities(); len(capabilities) != 1 || capabilities[0].ExtensionID != SimulatorID || calls != 0 {
		t.Fatal("validating a separate declaration changed the fixed saved composition or called a provider")
	}
}

func TestFixedNamespaceExternalProfilesRejectSpoofingAndExtraOperations(t *testing.T) {
	if validateExternalManifest(nil) == nil {
		t.Fatal("missing external profile was accepted")
	}
	bundled := simulatorManifest()
	if validateExternalManifest(&bundled) == nil {
		t.Fatal("bundled declaration became an external profile")
	}
	for _, profile := range []Manifest{ExternalManifest(), LabJobManifest()} {
		t.Run(profile.ID, func(t *testing.T) {
			for _, test := range []struct {
				name   string
				change func(*Manifest)
			}{
				{"other_extension_namespace", func(m *Manifest) { m.ID = "example.another-namespace" }},
				{"spoofed_bundled_namespace", func(m *Manifest) { m.ID = SimulatorID }},
				{"unknown_operation", func(m *Manifest) { m.Capabilities[0].OperationID = "example.unapproved.read" }},
				{"other_approved_operation", func(m *Manifest) {
					m.Capabilities[0].OperationID = ExternalTemperatureID
					if profile.ID == ExternalSimulatorID {
						m.Capabilities[0].OperationID = LabJobReadID
					}
				}},
				{"different_category", func(m *Manifest) { m.Category = "device_adapter" }},
				{"different_unit", func(m *Manifest) { m.Capabilities[0].Unit = "another_unit" }},
				{"different_provenance", func(m *Manifest) { m.Capabilities[0].Simulated = !m.Capabilities[0].Simulated }},
				{"extra_unique_operation", func(m *Manifest) {
					additional := m.Capabilities[0]
					additional.OperationID += ".extra"
					m.Capabilities = append(m.Capabilities, additional)
					m.RequestedPermissions = []string{SensorReadPermission}
				}},
			} {
				t.Run(test.name, func(t *testing.T) {
					manifest := fixedNamespaceManifestCopy(profile)
					test.change(&manifest)
					if err := ValidateManifest(manifest); err != nil {
						t.Fatal("fixture is not a syntactically valid declaration", err)
					}
					if validateExternalManifest(&manifest) == nil {
						t.Fatal("well-formed unsupported profile broadened executable adapter support")
					}
				})
			}
		})
	}
}

// These are saved-state fixtures with failing provider traps, not new providers
// or registrations. The same fake owner helpers already characterize v1 JSON.
func fixedNamespaceSavedComposition(calls *int, profile Manifest) (*Manager, []resource.OperationRef) {
	manager := snapshotContractBundled(calls)
	external := snapshotContractExternal(calls)
	pin := strings.Repeat("a", 64)
	prefix, suffix := "simulator.", ".temperature"
	if profile.ID == LabJobID {
		prefix, suffix = "adapter.", ".lab-job-status"
	}
	identity := prefix + pin
	capability := profile.Capabilities[0]
	observation := &Observation{ExtensionID: profile.ID, OperationID: capability.OperationID, DeviceID: identity, SourceID: identity + suffix, ValueType: capability.ValueType, Unit: capability.Unit, ObservedAt: snapshotContractTime, Simulated: capability.Simulated}
	if capability.ValueType == "job_status" {
		observation.Job = &JobStatus{JobID: "namespace-job", Status: "completed", SourceTimestamp: snapshotContractTime.Add(-time.Second)}
		observation.SourceKind = "operator_status_file"
	}
	external.config.Pin, external.config.OperationID = pin, capability.OperationID
	external.state.Manifest = profile
	external.state.VerifiedIdentity = identity
	external.state.LastObservation = observation
	manager.external = external
	return manager, []resource.OperationRef{
		{ExtensionID: "nearmitra.sample-device-simulator", OperationID: "simulator.sensor.temperature.read", DeviceID: "simulator.device-001", SourceID: "simulator.temperature.sensor-001"},
		{ExtensionID: profile.ID, OperationID: capability.OperationID, DeviceID: identity, SourceID: identity + suffix},
	}
}

func TestFixedNamespaceSavedCompositionKeepsExactObservedReferences(t *testing.T) {
	for _, profile := range []Manifest{ExternalManifest(), LabJobManifest()} {
		t.Run(profile.ID, func(t *testing.T) {
			calls := 0
			manager, expected := fixedNamespaceSavedComposition(&calls, profile)
			for query := 0; query < 3; query++ {
				capabilities := manager.Capabilities()
				if len(capabilities) != 2 {
					t.Fatal("fixed composition no longer has one bundled and one external saved descriptor")
				}
				seen := map[resource.OperationRef]bool{}
				for i, capability := range capabilities {
					want := expected[i]
					if capability.ExtensionID != want.ExtensionID || capability.OperationID != want.OperationID || capability.Device.ID != want.DeviceID || capability.LastObservation == nil || capability.LastObservation.OperationRef() != want || resource.ValidateObservationReference(want, capability.LastObservation) != nil {
						t.Fatal("bundled-to-external order or exact reported reference tuple changed")
					}
					if seen[want] {
						t.Fatal("current fixed composition contains a colliding observed reference")
					}
					seen[want] = true
				}
				wantOwner := "external_adapter"
				if profile.ID == ExternalSimulatorID {
					wantOwner = "external_simulator"
					if capabilities[1].LastObservation.Value != 0 || capabilities[1].LastObservation.ValueType != "number" {
						t.Fatal("saved external numeric zero was lost")
					}
				}
				if capabilities[0].Owner != "simulator" || capabilities[1].Owner != wantOwner || capabilities[1].GrantedPermission != profile.RequestedPermissions[0] {
					t.Fatal("fixed composition changed its declared owner or permission projection")
				}
				// Returned edits must not rewrite the namespace in its real owner.
				capabilities[1].LastObservation.SourceID = "caller.edited.source"
				capabilities[0].Device.ID = "caller.edited.device"
			}
			if calls != 0 {
				t.Fatal("cached namespace inspection invoked a provider or adapter", calls)
			}
		})
	}
}

func TestFixedNamespaceUnobservedDescriptorsDoNotInventSourceIdentity(t *testing.T) {
	for _, profile := range []Manifest{ExternalManifest(), LabJobManifest()} {
		t.Run(profile.ID, func(t *testing.T) {
			calls := 0
			manager, expected := fixedNamespaceSavedComposition(&calls, profile)
			manager.state.LastObservation, manager.state.LastObservationReceivedAt = nil, nil
			manager.state.Availability = "unknown"
			manager.external.state.LastObservation, manager.external.state.LastObservationReceivedAt = nil, nil
			manager.external.state.Availability = "unknown"
			manager.external.readValid = false
			for query := 0; query < 3; query++ {
				capabilities := manager.Capabilities()
				if len(capabilities) != 2 {
					t.Fatal("unobserved enabled descriptors disappeared")
				}
				for i, capability := range capabilities {
					if capability.ExtensionID != expected[i].ExtensionID || capability.OperationID != expected[i].OperationID || capability.Device.ID != expected[i].DeviceID || capability.LastObservation != nil || capability.Readiness != "unknown" {
						t.Fatal("unobserved descriptor changed its existing scope or invented a reading")
					}
				}
				data, err := json.Marshal(capabilities)
				if err != nil || strings.Contains(string(data), `"last_observation"`) || strings.Contains(string(data), `"source_id"`) || strings.Contains(string(data), `"resource_id"`) {
					t.Fatal("unobserved descriptors acquired a synthetic observation or standalone source identity", err)
				}
			}
			if calls != 0 {
				t.Fatal("describing an unobserved saved resource initiated a read", calls)
			}
		})
	}
}

func TestFixedNamespaceCompositionRetainsExistingEnabledAndPairingFilters(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Manager)
		want   []string
	}{
		{"both_enabled", func(*Manager) {}, []string{SimulatorID, LabJobID}},
		{"bundled_disabled", func(m *Manager) { m.state.Enabled = false }, []string{LabJobID}},
		{"external_disabled", func(m *Manager) { m.external.state.Enabled = false }, []string{SimulatorID}},
		{"external_unpaired", func(m *Manager) { m.external.state.Pairing = "unpaired" }, []string{SimulatorID}},
		{"external_identity_mismatch", func(m *Manager) { m.external.state.Pairing = "identity_mismatch" }, []string{SimulatorID}},
		{"external_access_rejected", func(m *Manager) { m.external.state.Pairing = "access_rejected" }, []string{SimulatorID}},
		{"both_disabled", func(m *Manager) { m.state.Enabled, m.external.state.Enabled = false, false }, nil},
		{"no_external_slot", func(m *Manager) { m.external = nil }, []string{SimulatorID}},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			manager, _ := fixedNamespaceSavedComposition(&calls, LabJobManifest())
			test.change(manager)
			var got []string
			for _, capability := range manager.Capabilities() {
				got = append(got, capability.ExtensionID)
			}
			if !reflect.DeepEqual(got, test.want) || calls != 0 {
				t.Fatal("fixed saved composition reordered, promoted an inactive slot or invoked a provider", got, calls)
			}
		})
	}
}
