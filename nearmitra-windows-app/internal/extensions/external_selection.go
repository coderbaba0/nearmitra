package extensions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"nearmitra-windows-app/internal/resource"
)

var ErrSelectionChanged = errors.New("selected extension changed; select the currently paired extension again")
var ErrReadApprovalRequired = errors.New("selected extension requires an explicit read approval")

// ExternalSelection correlates an explicit action with this owner's current
// pairing. It conveys no permission, authentication, grant or endpoint. The
// incarnation and generation are ephemeral and never enter the access store.
type ExternalSelection struct {
	Operation         resource.OperationRef `json:"operation"`
	Incarnation       string                `json:"incarnation"`
	PairingGeneration uint64                `json:"pairing_generation"`
}

// Selection samples only current pairing metadata; it performs no provider or
// transport call. A reconstructed owner issues a different incarnation even
// when its protected saved grant and complete operation reference are the same.
func (m *ExternalManager) Selection() (ExternalSelection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	operation, ok := m.selectionOperationLocked()
	if !ok {
		return ExternalSelection{}, ErrSelectionChanged
	}
	if m.selectionIncarnation == "" {
		var token [32]byte
		if _, err := rand.Read(token[:]); err != nil {
			return ExternalSelection{}, ErrSelectionChanged
		}
		m.selectionIncarnation = hex.EncodeToString(token[:])
	}
	return ExternalSelection{Operation: operation, Incarnation: m.selectionIncarnation, PairingGeneration: m.epoch}, nil
}

// ReadSelected validates the complete selection in the same critical section
// that admits the read. Existing Lab Job review remains a separate requirement;
// this entry point cannot consume or bypass an approval.
func (m *ExternalManager) ReadSelected(ctx context.Context, expected ExternalSelection) (ExternalState, error) {
	return m.runSelected(ctx, "read", externalConfig{}, nil, &expected)
}

// RemoveSelected validates before cancelling pending work, clearing local
// access, saving preferences or attempting remote revocation.
func (m *ExternalManager) RemoveSelected(ctx context.Context, expected ExternalSelection) (ExternalState, error) {
	return m.removeSelected(ctx, &expected)
}

func (m *ExternalManager) selectionMatchesLocked(expected ExternalSelection) bool {
	operation, ok := m.selectionOperationLocked()
	return ok && m.selectionIncarnation != "" && expected.Incarnation == m.selectionIncarnation &&
		expected.PairingGeneration == m.epoch && expected.Operation == operation
}

func (m *ExternalManager) selectionOperationLocked() (resource.OperationRef, bool) {
	if !m.state.Enabled || m.state.Pairing != "paired" {
		return resource.OperationRef{}, false
	}
	operation := selectedOperation(m.config)
	entry, ok := m.approvedCatalog().lookup(operation)
	identity := m.approvedCatalog().instanceID(m.config.Pin, operation)
	if !ok || identity == "" || identity != m.state.VerifiedIdentity || m.state.Manifest.ID != entry.manifest.ID ||
		len(m.state.Manifest.Capabilities) != 1 || m.state.Manifest.Capabilities[0].OperationID != operation {
		return resource.OperationRef{}, false
	}
	return resource.OperationRef{ExtensionID: entry.manifest.ID, OperationID: operation,
		DeviceID: identity, SourceID: identity + entry.sourceSuffix}, true
}
