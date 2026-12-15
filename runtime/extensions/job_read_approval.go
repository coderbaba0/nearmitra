package extensions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
)

// JobReadApproval is ephemeral, single-use and scoped to this pairing epoch.
// Preparing/cancelling it never contacts the adapter. It grants no new permission.
type JobReadApproval struct {
	ID          string    `json:"approval_id"`
	Extension   string    `json:"extension"`
	Identity    string    `json:"identity"`
	OperationID string    `json:"operation_id"`
	Returns     string    `json:"returns"`
	ExpiresAt   time.Time `json:"expires_at"`
	epoch       uint64
}

func (m *ExternalManager) PrepareJobRead(identity string) (JobReadApproval, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.approval = nil
	if !m.state.Enabled || m.state.Pairing != "paired" || selectedOperation(m.config) != LabJobReadID || identity != m.state.VerifiedIdentity || m.state.Busy {
		return JobReadApproval{}, errors.New("Select the currently paired, enabled Lab Job Status extension. Access must still be granted and idle.")
	}
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		return JobReadApproval{}, errors.New("Cannot create read approval")
	}
	a := JobReadApproval{ID: hex.EncodeToString(token[:]), Extension: m.state.Manifest.Name, Identity: identity, OperationID: LabJobReadID, Returns: "Job ID, reported status, source timestamp and adapter observation time from the operator-configured file. No job control, commands or model request.", ExpiresAt: time.Now().Add(time.Minute), epoch: m.epoch}
	m.approval = &a
	return a, nil
}

func (m *ExternalManager) CancelJobRead(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.approval != nil && m.approval.ID == id {
		m.approval = nil
	}
}

func (m *ExternalManager) ReadApprovedJob(ctx context.Context, id string) (ExternalState, error) {
	return m.run(ctx, "approved_read", externalConfig{}, id)
}
