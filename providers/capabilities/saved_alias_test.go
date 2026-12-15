package capabilities

import (
	"testing"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/providers/ai"
)

func TestSavedContractAliasesRemainAssignable(t *testing.T) {
	// Assign across both API names without a conversion. Nested graph fields
	// also have one type; there is no translation that can drop saved state.
	view := savedWorkspaceContractFixture()
	var portable resource.ResourceWorkspace = view
	var legacy ResourceWorkspace = portable
	var ollama ai.LocalOllamaObservation = portable.Ollama
	var audio audioipc.Snapshot = portable.Audio
	var session audioipc.Session = *portable.Audio.Session
	var signal audioipc.Signal = resource.AudioQuiet
	if legacy.Battery.LastSuccess.Percent != 73 || portable.Scale.LastSuccess.WeightKG != 0 || audio.Session.Activity != signal || session.EndpointID != "fixture-endpoint" || !ollama.ModelFound {
		t.Fatal("saved alias graph changed values")
	}
	if PhoneBatterySnapshotID != resource.PhoneBatterySnapshotID || ScaleReadWeightID != resource.ScaleReadWeightID || ScaleFreshFor != resource.ScaleFreshFor || ai.LocalOllamaInferenceID != resource.LocalOllamaInferenceID {
		t.Fatal("stable operation or freshness constants changed")
	}
}
