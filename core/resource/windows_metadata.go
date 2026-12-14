package resource

import (
	"context"
	"time"
)

type AudioEndpoint struct {
	OperationID      string    `json:"operation_id"`
	Owner            string    `json:"owner"`
	Provider         string    `json:"provider"`
	ResourceID       string    `json:"resource_id"`
	DisplayName      string    `json:"display_name"`
	DefaultOutput    bool      `json:"default_output"`
	ObservedAt       time.Time `json:"observed_at"`
	Presence         string    `json:"presence"`
	CaptureReadiness string    `json:"capture_readiness"`
}

type AudioObservation struct {
	Status     string          `json:"status"`
	Reason     string          `json:"reason,omitempty"`
	ObservedAt time.Time       `json:"observed_at"`
	Endpoints  []AudioEndpoint `json:"endpoints"`
}

type UnknownObservation struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type WindowsView struct {
	ObservedAt            time.Time              `json:"observed_at"`
	Audio                 AudioObservation       `json:"audio"`
	Ollama                LocalOllamaObservation `json:"ollama"`
	DesktopCaptureSession UnknownObservation     `json:"desktop_capture_session"`
	Permissions           UnknownObservation     `json:"permissions"`
}

// These ports return on-demand metadata only. Implementations must not start
// capture/inference, load a model or grant resource access. They own their I/O
// deadlines and local-boundary checks; this query stores no result or session.
type AudioMetadataProvider func(context.Context) AudioObservation
type OllamaMetadataProvider func(context.Context) LocalOllamaObservation

// QueryWindowsMetadata preserves the existing sequential metadata operation.
// It is separate from cached SnapshotQuery: calling it is an explicit probe.
// Audio is retained independently of the configured runtime's readiness.
func QueryWindowsMetadata(ctx context.Context, audio AudioMetadataProvider, ollama OllamaMetadataProvider) WindowsView {
	view := WindowsView{
		Audio:                 audio(ctx),
		DesktopCaptureSession: UnknownObservation{"unknown", "This process has no authoritative observation of the desktop's capture session."},
		Permissions:           UnknownObservation{"not_evaluated", "Discovery grants no resource access; existing owner and peer authorization checks still apply."},
	}
	view.Ollama = ollama(ctx)
	view.ObservedAt = time.Now()
	return view
}
