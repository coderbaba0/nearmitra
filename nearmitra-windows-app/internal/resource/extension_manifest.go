package resource

import (
	"errors"
	"regexp"
	"strings"
)

// Existing permission declarations remain operation-specific. Validation
// never creates a grant.
const ExtensionSensorReadPermission = "sensor.read"
const ExtensionJobReadPermission = "software.status.read"

// ExtensionManifest preserves the existing v1 wire declaration.
type ExtensionManifest struct {
	SchemaVersion        int          `json:"schema_version"`
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	Version              string       `json:"version"`
	Category             string       `json:"category"`
	SupportedHosts       []string     `json:"supported_hosts"`
	Capabilities         []Capability `json:"capabilities"`
	RequestedPermissions []string     `json:"requested_permissions"`
}

var extensionIdentifier = regexp.MustCompile(`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`)
var extensionReleaseVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// ValidExtensionIdentifier validates syntax only, never a reserved namespace.
func ValidExtensionIdentifier(s string) bool {
	return len(s) > 0 && len(s) <= 128 && extensionIdentifier.MatchString(s)
}
func ValidateExtensionManifest(m ExtensionManifest) error {
	if m.SchemaVersion != 1 {
		return errors.New("unsupported extension schema version; use 1")
	}
	if !ValidExtensionIdentifier(m.ID) {
		return errors.New("extension ID must be a stable lowercase identifier, maximum 128 characters")
	}
	if strings.TrimSpace(m.Name) == "" || len(m.Name) > 128 || !extensionReleaseVersion.MatchString(m.Version) {
		return errors.New("extension requires a name and release version major.minor.patch")
	}
	if m.Category != "simulator" && m.Category != "device_adapter" && m.Category != "software_adapter" {
		return errors.New("unsupported extension category")
	}
	if len(m.SupportedHosts) != 1 || m.SupportedHosts[0] != "windows" {
		return errors.New("v1 host must be windows; other platforms are not implemented")
	}
	if len(m.Capabilities) == 0 || len(m.Capabilities) > 8 {
		return errors.New("declare 1 to 8 read-only capabilities")
	}
	seen := map[string]bool{}
	for _, c := range m.Capabilities {
		if !ValidExtensionIdentifier(c.OperationID) || seen[c.OperationID] || strings.TrimSpace(c.Name) == "" || len(c.Name) > 128 || c.Access != "read" || (c.ValueType != "number" && c.ValueType != "job_status") || strings.TrimSpace(c.Unit) == "" || len(c.Unit) > 32 {
			return errors.New("invalid or duplicate typed read-only capability")
		}
		seen[c.OperationID] = true
	}
	permission := ExtensionSensorReadPermission
	if len(m.Capabilities) == 1 && m.Capabilities[0].ValueType == "job_status" {
		permission = ExtensionJobReadPermission
	}
	if len(m.RequestedPermissions) != 1 || m.RequestedPermissions[0] != permission {
		return errors.New("v1 requires only the scoped " + permission + " permission")
	}
	return nil
}

// CloneExtensionManifest detaches all declaration slices, preserving nil versus
// non-nil empty slices for existing JSON projections.
func CloneExtensionManifest(m ExtensionManifest) ExtensionManifest {
	m.SupportedHosts = append(m.SupportedHosts[:0:0], m.SupportedHosts...)
	m.Capabilities = append(m.Capabilities[:0:0], m.Capabilities...)
	m.RequestedPermissions = append(m.RequestedPermissions[:0:0], m.RequestedPermissions...)
	return m
}
