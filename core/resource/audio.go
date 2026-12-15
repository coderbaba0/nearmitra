package resource

import "time"

// AudioSignal is a measured session observation, not a resource permission or
// proof of speech, audible output, or future capture readiness.
type AudioSignal string

const (
	AudioUnknown AudioSignal = "unknown"
	AudioQuiet   AudioSignal = "quiet"
	AudioActive  AudioSignal = "active"
)

type AudioSession struct {
	EndpointID         string      `json:"endpoint_id"`
	StartedAt          time.Time   `json:"started_at"`
	Activity           AudioSignal `json:"activity"`
	LatestTransitionAt *time.Time  `json:"latest_transition_at,omitempty"`
}

// AudioSnapshot is data only. The desktop's existing State remains the sole
// owner of capture tokens, transitions and cleanup; reading this starts nothing.
type AudioSnapshot struct {
	Version    int           `json:"version"`
	Available  bool          `json:"available"`
	Active     bool          `json:"active"`
	Session    *AudioSession `json:"session,omitempty"`
	ObservedAt time.Time     `json:"observed_at"`
	Reason     string        `json:"reason,omitempty"`
}
