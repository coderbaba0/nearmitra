package network

import (
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"testing"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

// These tests call the actual beacon builder without opening a socket, probing
// a model or loading the settings singleton. They preserve the legacy wire
// fields outside compute_info, including Model's existing Gemini-only mapping.
func TestDiscoveryAdvertisementPreservesLegacyWireFields(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "ollama", "custom"} {
		for _, enabled := range []bool{false, true} {
			for _, share := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/enabled=%t/share=%t", provider, enabled, share), func(t *testing.T) {
					cfg := config.AppConfig{
						DeviceID: "fixture-device", DeviceName: "Fixture Windows", AvatarEmoji: "fixture-avatar",
						AIConfig: models.AIConfig{Enabled: enabled, ShareAI: share, Provider: provider,
							GeminiModel: "configured-gemini", OpenAIModel: "configured-openai", OllamaModel: "configured-ollama"},
					}
					wire := advertisementWire(t, discoveryBeaconHeader(cfg))
					delete(wire, "compute_info")
					want := map[string]any{
						"id": "fixture-device", "internet_device_id": "fixture-device", "delivery_ack": true,
						"name": "Fixture Windows", "type": "discover", "sender": "Fixture Windows", "sender_id": "fixture-device",
						"avatar_emoji": "fixture-avatar", "emoji": "fixture-avatar", "avatar": "fixture-avatar",
						"provider": provider, "model": "configured-gemini",
					}
					if enabled && share {
						want["ai_host"] = true
					}
					if !reflect.DeepEqual(wire, want) {
						t.Fatalf("legacy non-compute wire fields changed: got=%v want=%v", wire, want)
					}
				})
			}
		}
	}
	t.Run("empty configuration keeps optional omissions", func(t *testing.T) {
		wire := advertisementWire(t, discoveryBeaconHeader(config.AppConfig{}))
		delete(wire, "compute_info")
		if !reflect.DeepEqual(wire, map[string]any{"type": "discover", "delivery_ack": true}) {
			t.Fatal("empty configuration changed legacy optional wire fields", wire)
		}
	})
}

func TestDiscoveryAdvertisementOmitsUnobservedComputeClaims(t *testing.T) {
	for _, provider := range []string{"", "gemini", "openai", "ollama", "custom"} {
		for _, enabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/enabled=%t", provider, enabled), func(t *testing.T) {
				cfg := config.AppConfig{AIConfig: models.AIConfig{
					Enabled: enabled, ShareAI: true, Provider: provider,
					GeminiModel: "configured-gemini", OpenAIModel: "configured-openai", OllamaModel: "configured-ollama",
				}}
				wire := advertisementWire(t, discoveryBeaconHeader(cfg))
				compute, ok := wire["compute_info"].(map[string]any)
				want := map[string]any{"device": "Windows " + runtime.GOARCH}
				if !ok || !reflect.DeepEqual(compute, want) {
					t.Fatalf("beacon contains unobserved compute/readiness claims: got=%v want=%v", compute, want)
				}
			})
		}
	}
}

func advertisementWire(t *testing.T, header models.WireHeader) map[string]any {
	t.Helper()
	data, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	return wire
}
