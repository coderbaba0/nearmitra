// Package capabilities combines on-demand Windows observations. It does not
// start capture/inference, schedule work, or grant access to device resources.
package capabilities

import (
	"context"
	"time"

	"nearmitra-windows-app/internal/ai"
	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/resource"
)

type AudioEndpoint = resource.AudioEndpoint
type AudioObservation = resource.AudioObservation
type UnknownObservation = resource.UnknownObservation
type WindowsView = resource.WindowsView

// Discover always includes audio, independently of AI configuration/probe
// failure. Providers are injected to reuse the same view in local consumers.
func Discover(ctx context.Context, audio func(context.Context) AudioObservation, readConfig func() (models.AIConfig, error)) WindowsView {
	return resource.QueryWindowsMetadata(ctx, audio, func(ctx context.Context) resource.LocalOllamaObservation {
		cfg, err := readConfig()
		if err != nil {
			return ai.LocalOllamaObservation{OperationID: ai.LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Status: "unknown", Reason: "Saved My AI configuration could not be read.", ObservedAt: time.Now()}
		}
		return ai.DiscoverLocalOllama(ctx, cfg)
	})
}
