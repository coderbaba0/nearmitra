package extensions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"sync"
	"time"

	"nearmitra-windows-app/internal/localfile"
	"nearmitra-windows-app/internal/resource"
)

var ErrDisabled = errors.New("enable the extension before reading its simulated sensor")
var ErrBusy = errors.New("an extension check is already in progress")
var ErrNotFound = errors.New("unknown bundled extension")
var ErrPreference = errors.New("extension preference could not be saved")

const checkTimeout = 2 * time.Second
const deviceID = "simulator.device-001"
const sourceID = "simulator.temperature.sensor-001"

type Provider interface {
	Read(context.Context, string) (Observation, string, error)
}

// Simulator is compiled in. Mode is explicit test behavior, never a discovery
// claim about any nearby device. It opens no socket, file or hardware resource.
type Simulator struct{}

func (Simulator) Read(ctx context.Context, mode string) (Observation, string, error) {
	timer := time.NewTimer(250 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return Observation{}, "unknown", ctx.Err()
	case <-timer.C:
	}
	if mode == "offline" {
		return Observation{}, "offline", errors.New("simulated device is offline")
	}
	if mode == "read_error" {
		return Observation{}, "connected", errors.New("simulated sensor read error")
	}
	return Observation{ExtensionID: SimulatorID, OperationID: TemperatureReadID, DeviceID: deviceID, SourceID: sourceID, ValueType: "number", Value: 22.5, Unit: "degC", ObservedAt: time.Now(), Simulated: true}, "connected", nil
}

type Manager struct {
	external *ExternalManager
	mu       sync.Mutex
	path     string
	provider Provider
	// Nil selects the existing file adapter using the current m.path on each
	// operation. The injected port stores preferences, never runtime authority.
	preferenceStore bundledPreferenceRepository
	state           State
	epoch           uint64
	busy            bool
	cancel          context.CancelFunc
	now             func() time.Time
}

func (m *Manager) timeNow() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

func New(path string) *Manager {
	return newWithPreferenceRepository(path, nil)
}

// NewWithPreferenceStore injects only the bundled enabled preference storage.
// The factory must supply one owner-scoped store with an 8 KiB byte ceiling.
// Nil fails closed; it never selects the legacy file adapter. The separately
// protected external-access sidecar retains its existing initialization.
func NewWithPreferenceStore(path string, factory localfile.Factory) *Manager {
	return newWithPreferenceRepository(path, &guardedBundledPreferences{path: path, factory: factory})
}

// NewWithStores composes the two separately scoped desktop file owners once.
// The bundled factory retains its 8 KiB role; the access factory supplies the
// existing 64 KiB ciphertext role. Nil factories fail closed, never fall back.
func NewWithStores(path string, preferenceFactory localfile.Factory, accessFactory AccessStoreFactory) *Manager {
	return newWithRepositories(path,
		&guardedBundledPreferences{path: path, factory: preferenceFactory},
		&guardedExternalAccess{path: externalAccessPath(path), factory: accessFactory})
}

// NewWithStoresAndCatalog adds only explicitly configured local declarations.
// Catalog construction grants no access: the existing single pinned identity,
// explicit pairing and protected v1 record remain the authority for reads.
func NewWithStoresAndCatalog(path string, preferenceFactory localfile.Factory, accessFactory AccessStoreFactory, approved *LocalAdapterCatalog) (*Manager, error) {
	catalog, err := catalogFromLocal(approved)
	if err != nil {
		return nil, err
	}
	m := newManagerWithPreferenceStore(path, Simulator{}, &guardedBundledPreferences{path: path, factory: preferenceFactory})
	m.external = newExternalManagerWithCatalog(externalAccessPath(path),
		&guardedExternalAccess{path: externalAccessPath(path), factory: accessFactory, catalog: catalog}, catalog)
	m.external.cachedSource = m.cachedCompositeDependency
	return m, nil
}

func newWithPreferenceRepository(path string, repository bundledPreferenceRepository) *Manager {
	return newWithRepositories(path, repository, nil)
}

func newWithRepositories(path string, repository bundledPreferenceRepository, accessRepository externalAccessRepository) *Manager {
	m := newManagerWithPreferenceStore(path, Simulator{}, repository)
	m.external = newExternalManagerWithAccessRepository(externalAccessPath(path), accessRepository)
	m.external.cachedSource = m.cachedCompositeDependency
	return m
}

func externalAccessPath(path string) string {
	if path == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(path), "external-extension.dpapi")
}

func (m *Manager) External() *ExternalManager { return m.external }
func newManager(path string, provider Provider) *Manager {
	return newManagerWithPreferenceStore(path, provider, nil)
}

func newManagerWithPreferenceStore(path string, provider Provider, store bundledPreferenceRepository) *Manager {
	m := &Manager{path: path, provider: provider, preferenceStore: store, state: State{Manifest: simulatorManifest(), Installed: true, Connected: "unknown", Availability: "disabled", Device: DeviceIdentity{ID: deviceID, Name: "Generated sample device", Simulated: true}, Route: Route{Kind: "in_process", ID: "builtin:sample-device"}, Mode: "online", Revision: 1, LastCheck: Check{Status: "not_checked", Reason: "No simulated sensor check has been requested."}}}
	if err := ValidateManifest(m.state.Manifest); err != nil {
		panic(err)
	} // compiled manifest programmer error
	repository := m.preferencesRepository()
	enabled, err := repository.Load()
	if err != nil {
		m.state.PreferenceError = "Saved extension preferences could not be loaded; the extension remains disabled until explicitly enabled."
		if guarded, ok := repository.(*guardedBundledPreferences); ok && guarded.blocked {
			m.state.PreferenceError = guardedPreferenceFailure
		}
		m.state.Enabled = false
	} else {
		m.state.Enabled = enabled
	}
	if m.state.Enabled {
		m.state.Availability = "unknown"
	}
	return m
}
func (m *Manager) saveLocked(enabled bool) error {
	err := m.preferencesRepository().Save(enabled)
	if err == errPreferenceCommittedWarning {
		return err
	}
	if err != nil {
		return ErrPreference
	}
	return nil
}

func (m *Manager) preferencesRepository() bundledPreferenceRepository {
	if m.preferenceStore != nil {
		return m.preferenceStore
	}
	return bundledPreferencesFile{path: m.path}
}
func (m *Manager) invalidateLocked(reason string) {
	m.epoch++
	if m.cancel != nil {
		m.cancel()
	}
	m.state.Revision++
	m.state.Connected = "unknown"
	m.state.Availability = "unknown"
	if !m.state.Enabled {
		m.state.Availability = "disabled"
	}
	m.state.LastCheck = Check{Status: "not_checked", Reason: reason}
}
func (m *Manager) SetEnabled(id string, enabled bool) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id != SimulatorID {
		return m.snapshotLocked(), ErrNotFound
	}
	saveErr := m.saveLocked(enabled)
	if saveErr != nil && saveErr != errPreferenceCommittedWarning {
		m.state.Revision++
		m.state.PreferenceError = "Preference save failed. Disable takes effect for this desktop session; restart persistence is unavailable."
		if _, ok := m.preferenceStore.(*guardedBundledPreferences); ok {
			m.state.PreferenceError = guardedPreferenceFailure
		}
		if !enabled {
			m.state.Enabled = false
			m.invalidateLocked("Disabled for this desktop session; pending results discarded.")
		}
		return m.snapshotLocked(), saveErr
	}
	m.state.PreferenceError = ""
	if saveErr == errPreferenceCommittedWarning {
		m.state.PreferenceError = "Preference was saved, but storage cleanup requires review; further saves are unavailable until recovery is reviewed."
	}
	m.state.Enabled = enabled
	m.invalidateLocked("Enabled preference changed; connection and sensor readiness require an explicit test.")
	return m.snapshotLocked(), nil
}
func (m *Manager) SetMode(id, mode string) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id != SimulatorID {
		return m.snapshotLocked(), ErrNotFound
	}
	if mode != "online" && mode != "offline" && mode != "read_error" {
		return m.snapshotLocked(), fmt.Errorf("choose online, offline or read_error")
	}
	m.state.Mode = mode
	m.invalidateLocked("Simulator case changed; previous readings are historical. Run Test Connection again.")
	return m.snapshotLocked(), nil
}
func (m *Manager) snapshotLocked() State {
	state := m.state
	state.Busy = m.busy
	fresh := state.LastObservationReceivedAt != nil && resource.ReceiptFresh(m.timeNow(), *state.LastObservationReceivedAt, time.Minute)
	state.Stale = state.LastObservation != nil && (!state.Enabled || state.LastCheck.Status != "success" || !fresh)
	if state.Stale && state.Enabled {
		state.Availability = "unknown"
	}
	// Last check can establish current failure even while retaining a stale value.
	if state.Enabled && (state.LastCheck.Status == "offline" || state.LastCheck.Status == "read_error") {
		state.Availability = "unavailable"
	}
	return cloneExtensionState(state)
}
func (m *Manager) Snapshot() State { m.mu.Lock(); defer m.mu.Unlock(); return m.snapshotLocked() }
func (m *Manager) Capabilities() []CapabilityView {
	m.mu.Lock()
	s := m.snapshotLocked()
	result := bundledCapabilities(s)
	input, ready := SelectCachedCompositeInput(result, m.timeNow())
	dependency := cachedDependencyState{revision: s.Revision, input: input, ready: ready}
	m.mu.Unlock()
	// External derived snapshots can sample the bundled dependency. Never hold
	// the parent mutex while entering that owner (external -> parent order).
	if m.external != nil {
		// Both source and derived eligibility use this same parent observation.
		// A later external result with another source revision stays stale.
		result = append(result, m.external.capabilitiesWithDependency(&dependency)...)
	}
	return result
}
func (m *Manager) Test(ctx context.Context, id string) (State, error) {
	m.mu.Lock()
	if id != SimulatorID {
		s := m.snapshotLocked()
		m.mu.Unlock()
		return s, ErrNotFound
	}
	if !m.state.Enabled {
		s := m.snapshotLocked()
		m.mu.Unlock()
		return s, ErrDisabled
	}
	if m.busy {
		s := m.snapshotLocked()
		m.mu.Unlock()
		return s, ErrBusy
	}
	m.busy = true
	epoch, mode := m.epoch, m.state.Mode
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	m.cancel = cancel
	at := m.timeNow()
	m.state.LastCheck = Check{Status: "pending", Reason: "Testing the bundled simulated sensor; no hardware is accessed.", StartedAt: &at}
	m.state.Availability = "unknown"
	m.state.Revision++
	m.mu.Unlock()
	observation, connected, err := m.provider.Read(ctx, mode)
	m.mu.Lock()
	defer m.mu.Unlock()
	defer cancel()
	m.busy = false
	m.cancel = nil
	m.state.Revision++
	if epoch != m.epoch || !m.state.Enabled {
		return m.snapshotLocked(), nil
	}
	done := m.timeNow()
	check := &m.state.LastCheck
	check.CompletedAt = &done
	m.state.Revision++
	m.state.Connected = connected
	m.state.Availability = "unavailable"
	expectedRef := resource.OperationRef{
		ExtensionID: SimulatorID, OperationID: TemperatureReadID,
		DeviceID: deviceID, SourceID: sourceID,
	}
	switch {
	case ctx.Err() != nil:
		check.Status = "cancelled"
		check.Reason = "Simulated sensor check was cancelled; no new value accepted."
		m.state.Connected = "unknown"
		m.state.Availability = "unknown"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			check.Status = "timeout"
			check.Reason = "Simulated sensor check timed out; no new value accepted."
		}
	case err != nil:
		check.Status = "read_error"
		check.Reason = "Simulated sensor read failed; previous values remain stale."
		if connected == "offline" {
			check.Status = "offline"
			check.Reason = "Simulated device is offline; no new value accepted."
		}
	case resource.ValidateObservationReference(expectedRef, &observation) != nil || observation.ValueType != "number" || observation.Unit != "degC" || !observation.Simulated || observation.ObservedAt.IsZero() || math.IsNaN(observation.Value) || math.IsInf(observation.Value, 0):
		check.Status = "read_error"
		check.Reason = "Simulator returned invalid typed or simulated provenance data."
	default:
		m.state.LastObservation = &observation
		received := done
		m.state.LastObservationReceivedAt = &received
		m.state.Connected = "connected"
		m.state.Availability = "available"
		check.Status = "success"
		check.Reason = "Read succeeded: simulated value only, not physical sensor evidence."
	}
	return m.snapshotLocked(), nil
}
