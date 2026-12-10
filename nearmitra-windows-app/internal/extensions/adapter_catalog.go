package extensions

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"nearmitra-windows-app/internal/resource"
)

const maxAdapterRegistrations = 32
const maxAdapterManifestBytes = 16384 // Existing external reply byte ceiling.

// Compiled, approved metadata only. These records contain no executable entry
// point, endpoint, credential or grant. Adding an untrusted manifest cannot
// register it; no runtime mutable global registry or second authority exists.
type adapterRegistration struct {
	manifest       Manifest
	instancePrefix string
	sourceSuffix   string
	sourceKind     string
}
type adapterCatalog struct {
	entries     []adapterRegistration
	byOperation map[string]int
}

func newAdapterCatalog(entries []adapterRegistration) (*adapterCatalog, error) {
	if len(entries) == 0 || len(entries) > maxAdapterRegistrations {
		return nil, errors.New("declare 1 to 32 approved adapter registrations")
	}
	c := &adapterCatalog{byOperation: make(map[string]int, len(entries))}
	extensionIDs := make(map[string]bool, len(entries))
	for i, entry := range entries {
		m := entry.manifest
		if err := ValidateManifest(m); err != nil {
			return nil, fmt.Errorf("adapter registration %d: %w", i, err)
		}
		if len(m.Capabilities) != 1 {
			return nil, errors.New("adapter registration requires exactly one read-only capability")
		}
		data, err := json.Marshal(m)
		if err != nil || len(data) > maxAdapterManifestBytes {
			return nil, errors.New("adapter registration metadata exceeds the external v1 byte limit")
		}
		if !strings.HasSuffix(entry.instancePrefix, ".") || !resource.ValidExtensionIdentifier(strings.TrimSuffix(entry.instancePrefix, ".")) || !strings.HasPrefix(entry.sourceSuffix, ".") || !resource.ValidExtensionIdentifier(strings.TrimPrefix(entry.sourceSuffix, ".")) {
			return nil, errors.New("invalid adapter identity or source recipe")
		}
		if entry.sourceKind != "" && !(m.Capabilities[0].ValueType == "number" && entry.sourceKind == "configured_http_report") && !(m.Capabilities[0].ValueType == "job_status" && entry.sourceKind == "operator_status_file") {
			return nil, errors.New("invalid adapter source provenance")
		}
		operation := m.Capabilities[0].OperationID
		if _, duplicate := c.byOperation[operation]; duplicate || extensionIDs[m.ID] {
			return nil, errors.New("duplicate adapter extension or operation namespace")
		}
		extensionIDs[m.ID] = true
		c.byOperation[operation] = i
		entry.manifest = resource.CloneExtensionManifest(m)
		c.entries = append(c.entries, entry)
	}
	return c, nil
}
func (c *adapterCatalog) lookup(operation string) (adapterRegistration, bool) {
	if c == nil {
		return adapterRegistration{}, false
	}
	index, ok := c.byOperation[operation]
	if !ok {
		return adapterRegistration{}, false
	}
	entry := c.entries[index]
	entry.manifest = resource.CloneExtensionManifest(entry.manifest)
	return entry, true
}

// recipe returns only immutable scalars; frequent identity/source checks do
// not need to allocate detached declaration slices.
func (c *adapterCatalog) recipe(operation string) (prefix, suffix string, ok bool) {
	if c == nil {
		return "", "", false
	}
	index, ok := c.byOperation[operation]
	if !ok {
		return "", "", false
	}
	entry := c.entries[index]
	return entry.instancePrefix, entry.sourceSuffix, true
}
func (c *adapterCatalog) manifests() []Manifest {
	if c == nil {
		return nil
	}
	result := make([]Manifest, len(c.entries))
	for i, entry := range c.entries {
		result[i] = resource.CloneExtensionManifest(entry.manifest)
	}
	return result
}
func (c *adapterCatalog) validate(m *Manifest) error {
	if m == nil || ValidateManifest(*m) != nil || len(m.Capabilities) != 1 {
		return errors.New("Unsupported external adapter manifest")
	}
	entry, ok := c.lookup(m.Capabilities[0].OperationID)
	if !ok {
		return errors.New("Unsupported read-only adapter operation")
	}
	expected := entry.manifest
	capability, want := m.Capabilities[0], expected.Capabilities[0]
	// Existing v1 wire matching: cosmetic names/release versions do not expand
	// authority. Exact approved type/unit/provenance/access scope remains fixed.
	if m.ID != expected.ID || m.Category != expected.Category || capability.ValueType != want.ValueType || capability.Unit != want.Unit || capability.Simulated != want.Simulated || m.RequestedPermissions[0] != expected.RequestedPermissions[0] {
		return errors.New("Manifest does not match the approved adapter capability")
	}
	return nil
}

// Immutable metadata assembled at composition from the same two approved v1
// declarations. No config file or remote input can append to this catalog.
var defaultAdapterCatalog = func() *adapterCatalog {
	c, err := newAdapterCatalog([]adapterRegistration{
		{manifest: ExternalManifest(), instancePrefix: "simulator.", sourceSuffix: ".temperature"},
		{manifest: LabJobManifest(), instancePrefix: "adapter.", sourceSuffix: ".lab-job-status"},
	})
	if err != nil {
		panic("invalid compiled adapter registration")
	}
	return c
}()

func catalogForAdapterDefinition(d AdapterDefinition) (*adapterCatalog, error) {
	if d.registration == nil {
		return defaultAdapterCatalog, nil
	}
	// Only installed Go factories populate this private field. A remote manifest
	// or discovery record cannot self-register.
	return newAdapterCatalog([]adapterRegistration{*d.registration})
}
func (s *AdapterServer) catalog() *adapterCatalog {
	if s.registeredCatalog != nil {
		return s.registeredCatalog
	}
	return defaultAdapterCatalog
}
func (s *AdapterServer) sourceSuffix(operation string) string {
	_, suffix, ok := s.catalog().recipe(operation)
	if !ok {
		return ""
	}
	return suffix
}
func (s *AdapterServer) sourceKind() string {
	entry, ok := s.catalog().lookup(s.definition.Manifest.Capabilities[0].OperationID)
	if !ok {
		return ""
	}
	if entry.sourceKind != "" {
		return entry.sourceKind
	}
	if entry.manifest.Capabilities[0].ValueType == "job_status" {
		return "operator_status_file"
	}
	return ""
}
