package extensions

import "nearmitra-windows-app/internal/resource"

// cloneExtensionState detaches the existing owner's saved projection. Keep nil
// versus empty slices and all fields intact; no second state owner is created.
func cloneExtensionState(state State) State {
	state.Manifest.SupportedHosts = append(state.Manifest.SupportedHosts[:0:0], state.Manifest.SupportedHosts...)
	state.Manifest.Capabilities = append(state.Manifest.Capabilities[:0:0], state.Manifest.Capabilities...)
	state.Manifest.RequestedPermissions = append(state.Manifest.RequestedPermissions[:0:0], state.Manifest.RequestedPermissions...)
	if state.LastCheck.StartedAt != nil {
		at := state.LastCheck.StartedAt.Round(0)
		state.LastCheck.StartedAt = &at
	}
	if state.LastCheck.CompletedAt != nil {
		at := state.LastCheck.CompletedAt.Round(0)
		state.LastCheck.CompletedAt = &at
	}
	if state.LastObservationReceivedAt != nil {
		at := state.LastObservationReceivedAt.Round(0)
		state.LastObservationReceivedAt = &at
	}
	state.LastObservation = resource.CloneObservation(state.LastObservation)
	return state
}
