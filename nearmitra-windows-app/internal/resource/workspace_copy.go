package resource

import "time"

// CloneWorkspace detaches saved data without executing a provider or changing
// policy, freshness or session state. It preserves valid legacy JSON-copy
// semantics, including omitted empty capabilities and structured numeric absence.
// Invalid internal values remain invalid; copying must not invent a valid zero
// reading or silently erase the whole snapshot after a serialization error.
func CloneWorkspace(value ResourceWorkspace) ResourceWorkspace {
	copy := value
	copy.ObservedAt = copy.ObservedAt.Round(0)
	if value.SelectedPeer != nil {
		peer := *value.SelectedPeer
		copy.SelectedPeer = &peer
	}
	copy.Battery = cloneBatterySnapshot(value.Battery)
	copy.Scale = cloneScaleSnapshot(value.Scale)
	copy.Audio.ObservedAt = copy.Audio.ObservedAt.Round(0)
	if value.Audio.Session != nil {
		session := *value.Audio.Session
		session.StartedAt = session.StartedAt.Round(0)
		session.LatestTransitionAt = cloneSnapshotTime(session.LatestTransitionAt)
		copy.Audio.Session = &session
	}
	copy.Ollama.ObservedAt = copy.Ollama.ObservedAt.Round(0)
	if value.Workflow != nil {
		workflow := *value.Workflow
		workflow.StartedAt = workflow.StartedAt.Round(0)
		workflow.CompletedAt = cloneSnapshotTime(workflow.CompletedAt)
		workflow.Ollama.ObservedAt = workflow.Ollama.ObservedAt.Round(0)
		workflow.Battery = cloneBatterySnapshot(workflow.Battery)
		copy.Workflow = &workflow
	}
	// JSON omitempty previously canonicalized both nil and empty to nil. Allocate
	// each present observation independently, even when the input shared pointers.
	copy.ExtensionCapabilities = nil
	if len(value.ExtensionCapabilities) > 0 {
		copy.ExtensionCapabilities = make([]CapabilityView, len(value.ExtensionCapabilities))
		for i, capability := range value.ExtensionCapabilities {
			capability.LastObservation = CloneObservation(capability.LastObservation)
			copy.ExtensionCapabilities[i] = capability
		}
	}
	return copy
}

func cloneBatterySnapshot(value PhoneBatteryResource) PhoneBatteryResource {
	if value.LastSuccess != nil {
		reading := *value.LastSuccess
		reading.ObservedAt = reading.ObservedAt.Round(0)
		value.LastSuccess = &reading
	}
	value.LatestAttempt.StartedAt = value.LatestAttempt.StartedAt.Round(0)
	value.LatestAttempt.CompletedAt = cloneSnapshotTime(value.LatestAttempt.CompletedAt)
	return value
}

func cloneScaleSnapshot(value ScaleResource) ScaleResource {
	if value.LastSuccess != nil {
		reading := *value.LastSuccess
		reading.ReceivedAt = reading.ReceivedAt.Round(0)
		value.LastSuccess = &reading
	}
	value.LatestAttempt.StartedAt = cloneSnapshotTime(value.LatestAttempt.StartedAt)
	value.LatestAttempt.CompletedAt = cloneSnapshotTime(value.LatestAttempt.CompletedAt)
	return value
}

func cloneSnapshotTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	at := value.Round(0)
	return &at
}
