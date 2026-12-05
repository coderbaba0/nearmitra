package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"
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
	state    State
	epoch    uint64
	busy     bool
	cancel   context.CancelFunc
}
type preferences struct {
	Version int             `json:"version"`
	Enabled map[string]bool `json:"enabled"`
}

func New(path string) *Manager {
	m := newManager(path, Simulator{})
	externalPath := ""
	if path != "" {
		externalPath = filepath.Join(filepath.Dir(path), "external-extension.dpapi")
	}
	m.external = NewExternalManager(externalPath)
	return m
}
func (m *Manager) External() *ExternalManager { return m.external }
func newManager(path string, provider Provider) *Manager {
	m := &Manager{path: path, provider: provider, state: State{Manifest: simulatorManifest(), Installed: true, Connected: "unknown", Availability: "disabled", Device: DeviceIdentity{deviceID, "Generated sample device", true}, Route: Route{"in_process", "builtin:sample-device"}, Mode: "online", Revision: 1, LastCheck: Check{Status: "not_checked", Reason: "No simulated sensor check has been requested."}}}
	if err := ValidateManifest(m.state.Manifest); err != nil {
		panic(err)
	} // compiled manifest programmer error
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return m
	}
	if err == nil {
		defer file.Close()
		var data []byte
		data, err = io.ReadAll(io.LimitReader(file, 8193))
		if err == nil {
			var prefs preferences
			if len(data) > 8192 || json.Unmarshal(data, &prefs) != nil || prefs.Version != 1 {
				err = errors.New("invalid preferences")
			} else {
				m.state.Enabled = prefs.Enabled[SimulatorID]
			}
		}
	}
	if err != nil {
		m.state.PreferenceError = "Saved extension preferences could not be loaded; the extension remains disabled until explicitly enabled."
		m.state.Enabled = false
	}
	if m.state.Enabled {
		m.state.Availability = "unknown"
	}
	return m
}
func (m *Manager) saveLocked(enabled bool) error {
	if m.path == "" {
		return ErrPreference
	}
	if os.MkdirAll(filepath.Dir(m.path), 0700) != nil {
		return ErrPreference
	}
	data, _ := json.MarshalIndent(preferences{Version: 1, Enabled: map[string]bool{SimulatorID: enabled}}, "", "  ")
	temp := m.path + ".tmp"
	if os.WriteFile(temp, data, 0600) != nil || os.Rename(temp, m.path) != nil {
		return ErrPreference
	}
	return nil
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
	if err := m.saveLocked(enabled); err != nil {
		m.state.Revision++
		m.state.PreferenceError = "Preference save failed. Disable takes effect for this desktop session; restart persistence is unavailable."
		if !enabled {
			m.state.Enabled = false
			m.invalidateLocked("Disabled for this desktop session; pending results discarded.")
		}
		return m.snapshotLocked(), err
	}
	m.state.PreferenceError = ""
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
	state.Stale = state.LastObservation != nil && (!state.Enabled || state.LastCheck.Status != "success" || time.Since(state.LastObservation.ObservedAt) > time.Minute)
	if state.Stale && state.Enabled {
		state.Availability = "unknown"
	}
	// Last check can establish current failure even while retaining a stale value.
	if state.Enabled && (state.LastCheck.Status == "offline" || state.LastCheck.Status == "read_error") {
		state.Availability = "unavailable"
	}
	data, _ := json.Marshal(state)
	var copy State
	_ = json.Unmarshal(data, &copy)
	return copy
}
func (m *Manager) Snapshot() State { m.mu.Lock(); defer m.mu.Unlock(); return m.snapshotLocked() }
func (m *Manager) Capabilities() []CapabilityView {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.snapshotLocked()
	var result []CapabilityView
	if s.Enabled {
		result = append(result, CapabilityView{Capability: s.Manifest.Capabilities[0], ExtensionID: s.Manifest.ID, Owner: "simulator", Consumer: "windows", Device: s.Device, Route: s.Route, Connected: s.Connected, Readiness: s.Availability, GrantedPermission: SensorReadPermission, LastObservation: s.LastObservation, Stale: s.Stale})
	}
	if m.external != nil {
		result = append(result, m.external.Capabilities()...)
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
	at := time.Now()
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
	done := time.Now()
	check := &m.state.LastCheck
	check.CompletedAt = &done
	m.state.Revision++
	m.state.Connected = connected
	m.state.Availability = "unavailable"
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
	case observation.ExtensionID != SimulatorID || observation.OperationID != TemperatureReadID || observation.DeviceID != deviceID || observation.SourceID != sourceID || observation.ValueType != "number" || observation.Unit != "degC" || !observation.Simulated || observation.ObservedAt.IsZero() || math.IsNaN(observation.Value) || math.IsInf(observation.Value, 0):
		check.Status = "read_error"
		check.Reason = "Simulator returned invalid typed or simulated provenance data."
	default:
		m.state.LastObservation = &observation
		m.state.Connected = "connected"
		m.state.Availability = "available"
		check.Status = "success"
		check.Reason = "Read succeeded: simulated value only, not physical sensor evidence."
	}
	return m.snapshotLocked(), nil
}
