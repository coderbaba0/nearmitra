package resource

import (
	"encoding/json"
	"testing"
	"time"
)

// This portable consumer runs without importing any provider, IPC or UI.
// Complete legacy JSON and MCP schemas are checked in their real consumers.
func TestPortableWorkspaceRoundTripKeepsSeparateSavedStates(t *testing.T) {
	const saved = `{"version":1,"available":true,"observed_at":"2026-12-06T12:00:00Z","battery":{"last_success":{"percent":0},"latest_attempt":{"status":"denied"},"stale":true},"scale":{"last_success":{"weight_kg":0,"received_at":"2026-12-06T11:59:00Z"},"latest_attempt":{"status":"timeout"},"stale":true},"audio":{"version":1,"available":true,"active":true,"session":{"endpoint_id":"resolved-id","started_at":"2026-12-06T11:59:00Z","activity":"unknown"}},"ollama":{"status":"available","model_found":true}}`
	var view ResourceWorkspace
	if err := json.Unmarshal([]byte(saved), &view); err != nil {
		t.Fatal(err)
	}
	if view.Battery.LastSuccess == nil || view.Battery.LastSuccess.Percent != 0 || !view.Battery.Stale || view.Battery.LatestAttempt.Status != "denied" || view.Scale.LastSuccess == nil || view.Scale.LastSuccess.WeightKG != 0 || view.Scale.LatestAttempt.Status != "timeout" {
		t.Fatal("prior success/zero was lost or latest failure became a reading")
	}
	if view.Audio.Session == nil || view.Audio.Session.Activity != AudioUnknown || !view.Audio.Active || !view.Ollama.ModelFound || view.Audio.Session.EndpointID != "resolved-id" {
		t.Fatal("session observation or metadata readiness changed")
	}
	if !view.Scale.LastSuccess.ReceivedAt.Equal(time.Date(2026, 12, 6, 11, 59, 0, 0, time.UTC)) {
		t.Fatal("local receipt changed")
	}
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var again ResourceWorkspace
	if err := json.Unmarshal(data, &again); err != nil || again.Audio.Session.EndpointID != view.Audio.Session.EndpointID || !again.Scale.Stale || again.Scale.LastSuccess.WeightKG != 0 {
		t.Fatal("portable round trip changed the saved contract", err)
	}
}
