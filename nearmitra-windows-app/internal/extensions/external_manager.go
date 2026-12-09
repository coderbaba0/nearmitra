package extensions

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"nearmitra-windows-app/internal/resource"
)

type externalConfig struct {
	Version     int
	Host        string
	Port        int
	Pin         string
	OperationID string
	Token       string
}
type ExternalState struct {
	State
	Pairing          string `json:"pairing"`
	VerifiedIdentity string `json:"verified_identity,omitempty"`
	Host             string `json:"host,omitempty"` // local settings response only, never CapabilityView
	Port             int    `json:"port,omitempty"`
}
type ExternalManager struct {
	mu          sync.Mutex
	path        string
	config      externalConfig
	state       ExternalState
	epoch       uint64
	cancel      context.CancelFunc
	readValid   bool
	call        func(context.Context, adapterRequest) (adapterCallResult, error)
	approval    *JobReadApproval
	now         func() time.Time
	accessStore externalAccessRepository
}

func (m *ExternalManager) timeNow() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

func NewExternalManager(path string) *ExternalManager {
	return newExternalManagerWithAccessRepository(path, nil)
}

func newExternalManagerWithAccessRepository(path string, repository externalAccessRepository) *ExternalManager {
	m := &ExternalManager{path: path, accessStore: repository, call: externalCall, state: ExternalState{State: State{Manifest: ExternalManifest(), Installed: true, Connected: "unknown", Availability: "disabled", Revision: 1, LastCheck: Check{Status: "not_checked", Reason: "Pair explicitly using the identity fingerprint and one-time secret from the trusted simulator console."}}, Pairing: "unpaired"}}
	loaded, err := m.accessRepository().Load()
	if err == nil {
		m.config = loaded
	} // An error, including absence, cannot supply a saved grant.
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		m.state.PreferenceError = "Protected external access could not be loaded; network reads remain disabled."
		if _, guarded := repository.(*guardedExternalAccess); guarded {
			m.state.PreferenceError = guardedAccessFailure
		}
		m.config = externalConfig{}
	}
	if m.config.Version == 1 && validateEndpoint(m.config.Host, m.config.Port) == nil && validPin(m.config.Pin) && validSecret(m.config.Token) {
		manifest, manifestErr := adapterManifest(selectedOperation(m.config))
		if manifestErr != nil {
			m.config = externalConfig{}
			m.state.PreferenceError = "Saved adapter scope is unsupported; reads remain disabled."
			return m
		}
		m.state.Manifest = manifest
		m.state.Enabled = true
		m.state.Pairing = "paired"
		m.state.Availability = "unknown"
		m.state.Host = m.config.Host
		m.state.Port = m.config.Port
		m.state.VerifiedIdentity = adapterInstanceID(m.config.Pin, selectedOperation(m.config))
	} else {
		m.config = externalConfig{}
	}
	return m
}
func (m *ExternalManager) snapshotLocked() ExternalState {
	s := m.state
	s.Device = DeviceIdentity{ID: s.VerifiedIdentity, Name: s.Manifest.Name, Simulated: s.Manifest.Capabilities[0].Simulated}
	if s.Manifest.ID == ExternalSimulatorID {
		s.Device.Name = "External generated temperature"
	}
	s.Route = Route{Kind: "authenticated_https", ID: "paired:" + s.VerifiedIdentity}
	fresh := s.LastObservationReceivedAt != nil && resource.ReceiptFresh(m.timeNow(), *s.LastObservationReceivedAt, time.Minute)
	s.Stale = s.LastObservation != nil && (!m.readValid || !s.Enabled || !fresh)
	if s.Enabled && s.Stale && s.Availability == "available" {
		s.Availability = "unknown"
	}
	s.State = cloneExtensionState(s.State)
	return s
}
func (m *ExternalManager) Snapshot() ExternalState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}
func (m *ExternalManager) Capabilities() []CapabilityView {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.snapshotLocked()
	if !s.Enabled || s.Pairing != "paired" {
		return nil
	}
	owner := "external_adapter"
	if s.Manifest.ID == ExternalSimulatorID {
		owner = "external_simulator"
	}
	return []CapabilityView{{Capability: s.Manifest.Capabilities[0], ExtensionID: s.Manifest.ID, Owner: owner, Consumer: "windows", Device: s.Device, Route: s.Route, Connected: s.Connected, Readiness: s.Availability, GrantedPermission: s.Manifest.RequestedPermissions[0], LastObservation: s.LastObservation, Stale: s.Stale}}
}
func (m *ExternalManager) Pair(ctx context.Context, host string, port int, pin, code string) (ExternalState, error) {
	return m.PairForOperation(ctx, host, port, pin, code, ExternalTemperatureID)
}
func (m *ExternalManager) PairForOperation(ctx context.Context, host string, port int, pin, code, operation string) (ExternalState, error) {
	if operation == "" {
		operation = ExternalTemperatureID
	}
	if _, err := adapterManifest(operation); err != nil {
		return m.Snapshot(), err
	}

	if m.path == "" {
		return m.Snapshot(), ErrPreference
	}
	if err := validateEndpoint(host, port); err != nil {
		return m.Snapshot(), err
	}
	if !validPin(pin) || !validSecret(code) {
		return m.Snapshot(), errors.New("Copy the complete 64-character fingerprint and one-time pairing secret from the trusted console")
	}
	return m.run(ctx, "pair", externalConfig{Version: 1, Host: host, Port: port, Pin: pin, OperationID: operation}, pairRequest{Version: 1, OperationID: operation, PairingCode: code})
}
func (m *ExternalManager) Test(ctx context.Context) (ExternalState, error) {
	return m.run(ctx, "manifest", externalConfig{}, nil)
}
func (m *ExternalManager) Read(ctx context.Context) (ExternalState, error) {
	return m.run(ctx, "read", externalConfig{}, nil)
}
func (m *ExternalManager) run(ctx context.Context, action string, c externalConfig, body any) (ExternalState, error) {
	m.mu.Lock()
	if action == "approved_read" {
		a := m.approval
		m.approval = nil // consume before any attempt, including busy/expired attempts
		id, _ := body.(string)
		if a == nil || a.ID != id || !time.Now().Before(a.ExpiresAt) || a.epoch != m.epoch || a.Identity != m.state.VerifiedIdentity || selectedOperation(m.config) != LabJobReadID || !m.state.Enabled || m.state.Pairing != "paired" || ctx.Err() != nil {
			s := m.snapshotLocked()
			m.mu.Unlock()
			return s, errors.New("Fresh read approval is missing, expired, cancelled or no longer matches the granted extension. Review and approve again.")
		}
		action, body = "read", nil
	}
	if m.state.Busy {
		s := m.snapshotLocked()
		m.mu.Unlock()
		return s, ErrBusy
	}
	if action == "pair" && m.state.Enabled {
		s := m.snapshotLocked()
		m.mu.Unlock()
		return s, errors.New("Remove existing access before pairing another instance")
	}
	if action != "pair" {
		if !m.state.Enabled || m.state.Pairing != "paired" {
			s := m.snapshotLocked()
			m.mu.Unlock()
			return s, ErrDisabled
		}
		c = m.config
	}
	epoch := m.epoch
	ctx, cancel := context.WithTimeout(ctx, externalTimeout)
	m.cancel = cancel
	m.state.Busy = true
	at := m.timeNow()
	m.state.LastCheck = Check{Status: "pending", Reason: "Explicit authenticated extension " + action + " in progress.", StartedAt: &at}
	m.state.Revision++
	m.mu.Unlock()
	request := newAdapterRequest(c, action, body)
	result, err := m.call(ctx, request)
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	var reply externalReply
	if err == nil {
		reply, err = result.accept(request)
	}
	if err == nil && action != "read" {
		err = validateExternalManifest(reply.Manifest)
		if err == nil && (reply.OperationID != selectedOperation(c) || reply.Manifest.Capabilities[0].OperationID != selectedOperation(c)) {
			err = errors.New("invalid_metadata")
		}
	}
	if err == nil && action == "pair" && !validSecret(reply.GrantToken) {
		err = errors.New("invalid_metadata")
	}
	if err == nil && action == "read" {
		manifest, manifestErr := adapterManifest(selectedOperation(c))
		if manifestErr != nil {
			err = errInvalidObservation
		} else {
			err = validateAdapterObservation(manifest, reply.Observation, adapterInstanceID(c.Pin, selectedOperation(c)))
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	defer cancel()
	m.state.Busy = false
	m.cancel = nil
	m.state.Revision++
	if epoch != m.epoch {
		return m.snapshotLocked(), nil
	}
	done := m.timeNow()
	m.state.LastCheck.CompletedAt = &done
	if err != nil {
		m.readValid = false
		m.state.Connected = "unknown"
		m.state.Availability = "unknown"
		m.state.LastCheck.Status = "failed"
		m.state.LastCheck.Reason = "External check failed; no new reading accepted."
		switch err.Error() {
		case "identity_mismatch":
			m.state.Pairing = "identity_mismatch"
			m.state.LastCheck.Reason = "Identity mismatch. Access is blocked; remove access and explicitly pair the replacement."
		case "access_rejected":
			m.state.Pairing = "access_rejected"
			m.state.LastCheck.Reason = "Simulator rejected the saved grant; pair again explicitly."
		case "offline":
			m.state.Connected = "offline"
			m.state.Availability = "unavailable"
			m.state.LastCheck.Status = "offline"
			m.state.LastCheck.Reason = "Simulator unreachable/offline; prior reading is stale."
		case "read_error":
			m.state.Connected = "connected"
			m.state.Availability = "unavailable"
			m.state.LastCheck.Status = "read_error"
			m.state.LastCheck.Reason = "Authenticated adapter could not provide a valid reading; prior observation is stale."
		case "redirect_refused":
			m.state.LastCheck.Reason = "Redirect refused; no credentials forwarded."
		default:
			if errors.Is(err, context.DeadlineExceeded) {
				m.state.LastCheck.Status = "timeout"
				m.state.LastCheck.Reason = "External check timed out; prior reading is stale."
			}
		}
		return m.snapshotLocked(), nil // check outcome is structured, not a raw provider error
	}
	storageWarning := false
	if action == "pair" {
		c.Token = reply.GrantToken
		saveErr := m.accessRepository().Save(c)
		if saveErr != nil && saveErr != errAccessCommittedWarning {
			m.state.LastCheck.Status = "failed"
			m.state.LastCheck.Reason = "Cannot save protected access; remote reads remain disabled."
			if _, guarded := m.accessStore.(*guardedExternalAccess); guarded {
				m.state.PreferenceError = guardedAccessFailure
			}
			return m.snapshotLocked(), ErrPreference
		}
		storageWarning = saveErr == errAccessCommittedWarning
		if storageWarning {
			m.state.PreferenceError = accessCleanupWarning
		} else if _, guarded := m.accessStore.(*guardedExternalAccess); guarded {
			m.state.PreferenceError = ""
		}
		if m.state.VerifiedIdentity != reply.InstanceID {
			m.state.LastObservation = nil
			m.state.LastObservationReceivedAt = nil
			m.readValid = false
		}
		m.config = c
		m.state.Manifest = *reply.Manifest
		m.state.Enabled = true
		m.state.Pairing = "paired"
		m.state.Host = c.Host
		m.state.Port = c.Port
		m.state.VerifiedIdentity = reply.InstanceID
		m.state.Availability = "unknown"
	}
	m.state.Connected = "connected"
	m.state.LastCheck.Status = "success"
	m.state.LastCheck.Reason = "Authenticated identity/manifest check passed. No sensor read was performed."
	if storageWarning {
		m.state.LastCheck.Reason += " Protected access was saved with a storage cleanup warning."
	}
	if action == "read" {
		m.state.LastObservation = reply.Observation
		received := done
		m.state.LastObservationReceivedAt = &received
		m.readValid = true
		m.state.Availability = "available"
		m.state.LastCheck.Reason = "Read accepted from the authenticated adapter; inspect source, type and timestamps."
	}
	return m.snapshotLocked(), nil
}
func (m *ExternalManager) Remove(ctx context.Context) (ExternalState, error) {
	m.mu.Lock()
	c := m.config
	m.epoch++
	m.approval = nil
	epoch := m.epoch
	if m.cancel != nil {
		m.cancel()
	}
	m.config = externalConfig{}
	m.state.Enabled = false
	m.state.Pairing = "unpaired"
	m.state.Connected = "unknown"
	m.state.Availability = "disabled"
	m.readValid = false
	m.state.Revision++
	m.state.LastCheck = Check{Status: "removed", Reason: "Local access removed; future reads blocked and pending results discarded."}
	err := m.accessRepository().Save(externalConfig{Version: 1})
	if err == errAccessCommittedWarning {
		m.state.PreferenceError = accessCleanupWarning
		m.state.LastCheck.Reason += " Cleared access was saved with a storage cleanup warning."
		err = nil
	} else if err != nil {
		m.state.PreferenceError = "Access removed for this session; protected preference could not be saved."
		if _, guarded := m.accessStore.(*guardedExternalAccess); guarded {
			m.state.PreferenceError = guardedAccessFailure
		}
	} else if _, guarded := m.accessStore.(*guardedExternalAccess); guarded {
		m.state.PreferenceError = ""
	}
	m.mu.Unlock()
	if validSecret(c.Token) {
		ctx, cancel := context.WithTimeout(ctx, externalTimeout)
		request := newAdapterRequest(c, "revoke", struct{}{})
		result, revokeErr := m.call(ctx, request)
		if revokeErr == nil {
			_, revokeErr = result.accept(request)
		}
		cancel()
		if revokeErr != nil {
			m.mu.Lock()
			if m.epoch == epoch && !m.state.Enabled {
				m.state.LastCheck.Reason = "Local access removed. Remote revocation could not be confirmed; simulator owner can use --reset-access."
			}
			m.mu.Unlock()
		}
	}
	return m.Snapshot(), err
}
