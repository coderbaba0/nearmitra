// Package capabilities combines on-demand Windows observations. It does not
// start capture/inference, schedule work, or grant access to device resources.
package capabilities

import (
	"context"
	"time"

	"nearmitra-windows-app/internal/ai"
	"nearmitra-windows-app/internal/models"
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
	ObservedAt            time.Time                 `json:"observed_at"`
	Audio                 AudioObservation          `json:"audio"`
	Ollama                ai.LocalOllamaObservation `json:"ollama"`
	DesktopCaptureSession UnknownObservation        `json:"desktop_capture_session"`
	Permissions           UnknownObservation        `json:"permissions"`
}

// Discover always includes audio, independently of AI configuration/probe
// failure. Providers are injected to reuse the same view in local consumers.
func Discover(ctx context.Context, audio func(context.Context) AudioObservation, readConfig func() (models.AIConfig, error)) WindowsView {
	view := WindowsView{
		Audio:                 audio(ctx),
		DesktopCaptureSession: UnknownObservation{"unknown", "This process has no authoritative observation of the desktop's capture session."},
		Permissions:           UnknownObservation{"not_evaluated", "Discovery grants no resource access; existing owner and peer authorization checks still apply."},
	}
	cfg, err := readConfig()
	if err != nil {
		view.Ollama = ai.LocalOllamaObservation{OperationID: ai.LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Status: "unknown", Reason: "Saved My AI configuration could not be read.", ObservedAt: time.Now()}
	} else {
		view.Ollama = ai.DiscoverLocalOllama(ctx, cfg)
	}
	view.ObservedAt = time.Now()
	return view
}
