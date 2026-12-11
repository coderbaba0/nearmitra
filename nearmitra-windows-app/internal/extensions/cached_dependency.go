package extensions

import (
	"errors"
	"time"
)

var errCachedDependencyChanged = errors.New("cached_composite_input_unavailable")

type cachedDependencyState struct {
	revision uint64
	input    *Observation
	ready    bool
}

// This is an owner-scoped cached port, not a grant store or another source
// registry. It samples only the existing bundled source and never reads it.
func (m *Manager) cachedCompositeDependency() cachedDependencyState {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.snapshotLocked()
	capabilities := bundledCapabilities(s)
	input, ready := SelectCachedCompositeInput(capabilities, m.timeNow())
	return cachedDependencyState{revision: s.Revision, input: input, ready: ready}
}

func bundledCapabilities(s State) []CapabilityView {
	if !s.Enabled {
		return nil
	}
	return []CapabilityView{{Capability: s.Manifest.Capabilities[0], ExtensionID: s.Manifest.ID, Owner: "simulator", Consumer: "windows", Device: s.Device, Route: s.Route, Connected: s.Connected, Readiness: s.Availability, GrantedPermission: SensorReadPermission, LastObservation: s.LastObservation, Stale: s.Stale}}
}

func (m *ExternalManager) cachedDependency() cachedDependencyState {
	if m.cachedSource == nil {
		return cachedDependencyState{}
	}
	return m.cachedSource()
}

func (m *ExternalManager) cachedOperation(operation string) bool {
	return m.approvedCatalog().requiresCachedInput(operation)
}

func cachedObservationFresh(now time.Time, input *Observation) bool {
	if now.IsZero() || input == nil || input.ObservedAt.IsZero() {
		return false
	}
	age := now.Sub(input.ObservedAt)
	return age >= 0 && age < time.Minute
}

func (m *ExternalManager) applyCachedDependency(s *ExternalState, supplied *cachedDependencyState) {
	if !m.cachedOperation(s.Manifest.Capabilities[0].OperationID) {
		return
	}
	dep := cachedDependencyState{}
	if supplied != nil {
		dep = *supplied
	} else {
		dep = m.cachedDependency()
	}
	if s.LastObservation != nil {
		s.Stale = s.Stale || !dep.ready || dep.revision != m.derivedRevision || !cachedObservationFresh(m.timeNow(), s.LastObservation)
	}
	if s.Enabled && s.Pairing == "paired" {
		if !dep.ready {
			s.Availability = "unavailable"
		} else if s.Stale && s.Availability == "available" {
			s.Availability = "unknown"
		}
	}
}

func (m *ExternalManager) rejectCachedInputLocked() ExternalState {
	m.readValid = false
	m.state.Availability = "unavailable"
	m.state.Revision++
	now := m.timeNow()
	m.state.LastCheck = Check{Status: "read_error", Reason: "Saved composite input is unavailable, stale or changed; no new derived value accepted.", StartedAt: &now, CompletedAt: &now}
	return m.snapshotLocked()
}
