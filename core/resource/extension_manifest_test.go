package resource

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func extensionManifestFixture() ExtensionManifest {
	return ExtensionManifest{
		SchemaVersion: 1, ID: "example.temperature", Name: "Temperature", Version: "1.0.0", Category: "device_adapter",
		SupportedHosts:       []string{"windows"},
		Capabilities:         []Capability{{OperationID: "example.temperature.read", Name: "Read temperature", Access: "read", ValueType: "number", Unit: "degC", Simulated: false}},
		RequestedPermissions: []string{ExtensionSensorReadPermission},
	}
}

func TestExtensionManifestV1JSONFieldsAndRoundTrip(t *testing.T) {
	zero, err := json.Marshal(ExtensionManifest{})
	if err != nil || string(zero) != `{"schema_version":0,"id":"","name":"","version":"","category":"","supported_hosts":null,"capabilities":null,"requested_permissions":null}` {
		t.Fatal("zero declaration changed its existing field names or null slices", string(zero), err)
	}
	manifest := extensionManifestFixture()
	data, err := json.Marshal(manifest)
	want := `{"schema_version":1,"id":"example.temperature","name":"Temperature","version":"1.0.0","category":"device_adapter","supported_hosts":["windows"],"capabilities":[{"operation_id":"example.temperature.read","name":"Read temperature","access":"read","value_type":"number","unit":"degC","simulated":false}],"requested_permissions":["sensor.read"]}`
	if err != nil || string(data) != want {
		t.Fatal("v1 declaration JSON changed", string(data), err)
	}
	var decoded ExtensionManifest
	if err := json.Unmarshal(data, &decoded); err != nil || !reflect.DeepEqual(decoded, manifest) {
		t.Fatal("v1 declaration did not round-trip exactly", decoded, err)
	}
	capability, err := json.Marshal(Capability{})
	if err != nil || string(capability) != `{"operation_id":"","name":"","access":"","value_type":"","unit":"","simulated":false}` {
		t.Fatal("zero capability fields or explicit simulated=false disappeared", string(capability), err)
	}
}

func TestExtensionManifestAcceptsExistingV1DeclarationsAndBoundaries(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*ExtensionManifest)
	}{
		{"temperature", func(m *ExtensionManifest) { m.Category = "simulator"; m.Capabilities[0].Simulated = true }},
		{"device_adapter", func(*ExtensionManifest) {}},
		{"job", func(m *ExtensionManifest) {
			m.Category = "software_adapter"
			m.Capabilities[0].ValueType, m.Capabilities[0].Unit = "job_status", "status"
			m.RequestedPermissions = []string{ExtensionJobReadPermission}
		}},
		{"eight_numeric_operations", func(m *ExtensionManifest) {
			for n := 1; n < 8; n++ {
				capability := m.Capabilities[0]
				capability.OperationID = fmt.Sprintf("example.sensor-%d.read", n)
				m.Capabilities = append(m.Capabilities, capability)
			}
		}},
		{"identifier_name_unit_byte_limits", func(m *ExtensionManifest) {
			m.ID, m.Name = strings.Repeat("a", 128), strings.Repeat("n", 128)
			m.Capabilities[0].OperationID = strings.Repeat("b", 128)
			m.Capabilities[0].Name, m.Capabilities[0].Unit = strings.Repeat("c", 128), strings.Repeat("u", 32)
		}},
		{"unicode_display_names_use_existing_byte_limits", func(m *ExtensionManifest) {
			m.Name, m.Capabilities[0].Name = strings.Repeat("界", 42), strings.Repeat("界", 42)
		}},
		// Preserve the old structural validator's literal semantics. This does
		// not register an adapter, normalize metadata or grant any permission.
		{"leading_zero_release_and_display_whitespace", func(m *ExtensionManifest) {
			m.Version, m.Name, m.Capabilities[0].Unit = "01.002.0003", " Temperature ", " degC "
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			manifest := extensionManifestFixture()
			test.change(&manifest)
			if err := ValidateExtensionManifest(manifest); err != nil {
				t.Fatal("existing supported v1 shape rejected", err)
			}
		})
	}
}

func TestExtensionManifestRejectsMalformedDeclarationsWithExistingErrors(t *testing.T) {
	const schemaError = "unsupported extension schema version; use 1"
	const idError = "extension ID must be a stable lowercase identifier, maximum 128 characters"
	const releaseError = "extension requires a name and release version major.minor.patch"
	const categoryError = "unsupported extension category"
	const hostError = "v1 host must be windows; other platforms are not implemented"
	const countError = "declare 1 to 8 read-only capabilities"
	const capabilityError = "invalid or duplicate typed read-only capability"
	for _, test := range []struct {
		name, reason string
		change       func(*ExtensionManifest)
	}{
		{"missing_schema", schemaError, func(m *ExtensionManifest) { m.SchemaVersion = 0 }},
		{"future_schema", schemaError, func(m *ExtensionManifest) { m.SchemaVersion = 2 }},
		{"missing_id", idError, func(m *ExtensionManifest) { m.ID = "" }},
		{"path_id", idError, func(m *ExtensionManifest) { m.ID = "../adapter" }},
		{"uppercase_id", idError, func(m *ExtensionManifest) { m.ID = "Example.temperature" }},
		{"id_separator_gap", idError, func(m *ExtensionManifest) { m.ID = "example..temperature" }},
		{"oversized_id", idError, func(m *ExtensionManifest) { m.ID = strings.Repeat("a", 129) }},
		{"empty_name", releaseError, func(m *ExtensionManifest) { m.Name = "" }},
		{"blank_name", releaseError, func(m *ExtensionManifest) { m.Name = " \t\n" }},
		{"oversized_name_bytes", releaseError, func(m *ExtensionManifest) { m.Name = strings.Repeat("界", 43) }},
		{"missing_release", releaseError, func(m *ExtensionManifest) { m.Version = "" }},
		{"partial_release", releaseError, func(m *ExtensionManifest) { m.Version = "1.0" }},
		{"prerelease", releaseError, func(m *ExtensionManifest) { m.Version = "1.0.0-beta" }},
		{"category", categoryError, func(m *ExtensionManifest) { m.Category = "arbitrary_plugin" }},
		{"missing_host", hostError, func(m *ExtensionManifest) { m.SupportedHosts = nil }},
		{"android_host", hostError, func(m *ExtensionManifest) { m.SupportedHosts = []string{"android"} }},
		{"host_case", hostError, func(m *ExtensionManifest) { m.SupportedHosts = []string{"Windows"} }},
		{"extra_host", hostError, func(m *ExtensionManifest) { m.SupportedHosts = []string{"windows", "windows"} }},
		{"missing_operations", countError, func(m *ExtensionManifest) { m.Capabilities = nil }},
		{"too_many_operations", countError, func(m *ExtensionManifest) {
			for n := 1; n < 9; n++ {
				c := m.Capabilities[0]
				c.OperationID = fmt.Sprintf("example.sensor-%d.read", n)
				m.Capabilities = append(m.Capabilities, c)
			}
		}},
		{"operation_id", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].OperationID = "bad/read" }},
		{"oversized_operation", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].OperationID = strings.Repeat("a", 129) }},
		{"blank_operation_name", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].Name = " \t" }},
		{"oversized_operation_name", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].Name = strings.Repeat("n", 129) }},
		{"write_access", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].Access = "write" }},
		{"execute_access", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].Access = "execute" }},
		{"unknown_value_type", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].ValueType = "raw_json" }},
		{"blank_unit", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].Unit = " \t" }},
		{"oversized_unit", capabilityError, func(m *ExtensionManifest) { m.Capabilities[0].Unit = strings.Repeat("u", 33) }},
		{"duplicate_operation_despite_other_metadata", capabilityError, func(m *ExtensionManifest) {
			c := m.Capabilities[0]
			c.Name, c.Unit = "Another name", "another_unit"
			m.Capabilities = append(m.Capabilities, c)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			manifest := extensionManifestFixture()
			test.change(&manifest)
			err := ValidateExtensionManifest(manifest)
			if err == nil || err.Error() != test.reason {
				t.Fatal("invalid declaration changed its error contract", err)
			}
		})
	}
}

func TestExtensionManifestPermissionChecksRemainScoped(t *testing.T) {
	for _, valueType := range []string{"number", "job_status"} {
		want := ExtensionSensorReadPermission
		if valueType == "job_status" {
			want = ExtensionJobReadPermission
		}
		wrongScope := ExtensionJobReadPermission
		if valueType == "job_status" {
			wrongScope = ExtensionSensorReadPermission
		}
		for _, permission := range [][]string{nil, {}, {"*"}, {"camera"}, {wrongScope}, {want, want}, {ExtensionSensorReadPermission, ExtensionJobReadPermission}} {
			manifest := extensionManifestFixture()
			manifest.Capabilities[0].ValueType = valueType
			manifest.RequestedPermissions = permission
			err := ValidateExtensionManifest(manifest)
			if err == nil || err.Error() != "v1 requires only the scoped "+want+" permission" {
				t.Fatalf("%s accepted a different scope or changed its error: %v", valueType, err)
			}
		}
	}
}

func TestCloneExtensionManifestPreservesNilAndNonNilEmptySlices(t *testing.T) {
	for _, source := range []ExtensionManifest{
		{},
		{SupportedHosts: []string{}, Capabilities: []Capability{}, RequestedPermissions: []string{}},
		{SupportedHosts: make([]string, 0, 4), Capabilities: make([]Capability, 0, 4), RequestedPermissions: make([]string, 0, 4)},
		{SchemaVersion: 99, Name: "invalid declaration remains unchanged", Capabilities: []Capability{{ValueType: "unknown"}}},
	} {
		copy := CloneExtensionManifest(source)
		before, err := json.Marshal(source)
		if err != nil {
			t.Fatal(err)
		}
		after, err := json.Marshal(copy)
		if err != nil || string(before) != string(after) || !reflect.DeepEqual(source, copy) {
			t.Fatal("clone normalized nil/empty/invalid declaration", string(before), string(after), err)
		}
		copy.SupportedHosts = append(copy.SupportedHosts, "copy-host")
		copy.Capabilities = append(copy.Capabilities, Capability{Name: "copy-capability"})
		copy.RequestedPermissions = append(copy.RequestedPermissions, "copy-permission")
		// JSON cannot reveal a write beyond a zero-length source slice. Check
		// its reserved capacity as well so a shallow empty copy cannot pass.
		if len(source.SupportedHosts) == 0 && cap(source.SupportedHosts) > 0 && source.SupportedHosts[:1][0] != "" {
			t.Fatal("append to empty host copy overwrote source backing storage")
		}
		if len(source.Capabilities) == 0 && cap(source.Capabilities) > 0 && source.Capabilities[:1][0] != (Capability{}) {
			t.Fatal("append to empty capability copy overwrote source backing storage")
		}
		if len(source.RequestedPermissions) == 0 && cap(source.RequestedPermissions) > 0 && source.RequestedPermissions[:1][0] != "" {
			t.Fatal("append to empty permission copy overwrote source backing storage")
		}
		unchanged, _ := json.Marshal(source)
		if string(unchanged) != string(before) {
			t.Fatal("append to copied empty declaration modified source")
		}
	}
}

func TestCloneExtensionManifestDetachesAllDeclarationSlices(t *testing.T) {
	source := extensionManifestFixture()
	copy := CloneExtensionManifest(source)
	if !reflect.DeepEqual(source, copy) {
		t.Fatal("clone changed a valid declaration")
	}
	copy.SupportedHosts[0] = "copy-host"
	copy.Capabilities[0].OperationID = "copy.operation"
	copy.Capabilities[0].Unit = "copy-unit"
	copy.RequestedPermissions[0] = "copy.permission"
	if source.SupportedHosts[0] != "windows" || source.Capabilities[0].OperationID != "example.temperature.read" || source.Capabilities[0].Unit != "degC" || source.RequestedPermissions[0] != ExtensionSensorReadPermission {
		t.Fatal("copy's declaration slices alias source")
	}
	second := CloneExtensionManifest(source)
	source.SupportedHosts[0], source.Capabilities[0].Name, source.RequestedPermissions[0] = "changed-host", "changed-name", "changed-permission"
	if second.SupportedHosts[0] != "windows" || second.Capabilities[0].Name != "Read temperature" || second.RequestedPermissions[0] != ExtensionSensorReadPermission {
		t.Fatal("source mutations changed an already returned declaration")
	}
}

func TestExtensionManifestValidationIsPureAndDoesNotReserveNamespaces(t *testing.T) {
	first := extensionManifestFixture()
	sameNamespace := extensionManifestFixture()
	sameNamespace.Name, sameNamespace.Version = "Another declaration", "2.0.0"
	otherNamespace := extensionManifestFixture()
	otherNamespace.ID = "another.device"
	for n := 0; n < 3; n++ {
		for _, declaration := range []ExtensionManifest{first, sameNamespace, otherNamespace, first} {
			before, _ := json.Marshal(declaration)
			if err := ValidateExtensionManifest(declaration); err != nil {
				t.Fatal("validation created a global namespace reservation", err)
			}
			after, _ := json.Marshal(declaration)
			if string(before) != string(after) {
				t.Fatal("validation changed caller-owned metadata")
			}
		}
	}
}

func TestValidExtensionIdentifierPreservesV1NamespaceGrammar(t *testing.T) {
	for _, value := range []string{"a", "0", "a.b-c_d", strings.Repeat("a", 128)} {
		if !ValidExtensionIdentifier(value) {
			t.Fatal("valid v1 identifier rejected", value)
		}
	}
	for _, value := range []string{"", ".a", "a.", "a..b", "a._b", "A", "a/b", "a:b", "界", " a", strings.Repeat("a", 129)} {
		if ValidExtensionIdentifier(value) {
			t.Fatal("invalid v1 identifier accepted", value)
		}
	}
}
