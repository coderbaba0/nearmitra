package ui

import (
	"context"
	"testing"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/capabilities"
)

func TestSharedViewReusesWASAPIProviderWhenAIIsUnconfigured(t *testing.T) {
	original := enumerateSystemAudioEndpoints
	t.Cleanup(func() { enumerateSystemAudioEndpoints = original })
	calls := 0
	enumerateSystemAudioEndpoints = func() ([]renderDevice, error) {
		calls++
		return []renderDevice{{ID: "actual-endpoint-id", Name: "USB Audio", Default: true}}, nil
	}
	view := capabilities.Discover(context.Background(), DiscoverWindowsAudio, func() (models.AIConfig, error) { return models.AIConfig{}, nil })
	if calls != 1 || view.Ollama.Status != "unavailable" || view.Audio.Status != "endpoints_present" || len(view.Audio.Endpoints) != 1 {
		t.Fatalf("provider not reused: %+v calls=%d", view, calls)
	}
	endpoint := view.Audio.Endpoints[0]
	if endpoint.ResourceID != "actual-endpoint-id" || endpoint.DisplayName != "USB Audio" || !endpoint.DefaultOutput || endpoint.OperationID != systemAudioCaptureID || endpoint.CaptureReadiness != "unknown" || endpoint.Presence != "present" || endpoint.ObservedAt.IsZero() {
		t.Fatalf("WASAPI observation changed: %+v", endpoint)
	}
}
