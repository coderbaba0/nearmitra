package ui

import (
	"context"
	"testing"
)

// Full graph, clone benchmark and seeded-owner tests moved to resource. The UI
// consumer still returns detached saved state without another provider read.
func TestWorkspacePublishedReadingIsDetached(t *testing.T) {
	w, source := workspaceFixture()
	reads := 0
	source.phoneSource = func(context.Context, string) (map[string]interface{}, error) { reads++; return batteryFixture(), nil }
	if err := w.SelectPeer("phone-a"); err != nil {
		t.Fatal(err)
	}
	first := completeWorkspaceCheck(t, w)
	at := first.Battery.LastSuccess.ObservedAt
	first.Battery.LastSuccess.Percent = 1
	first.SelectedPeer.Name = "changed"
	first.Workflow.Battery.LastSuccess.Percent = 2
	again := w.Snapshot()
	if reads != 1 || again.Battery.LastSuccess.Percent != 73 || !again.Battery.LastSuccess.ObservedAt.Equal(at) || again.SelectedPeer.Name != "Phone A" || again.Workflow.Battery.LastSuccess.Percent != 73 {
		t.Fatal("UI snapshot changed private saved state or queried phone again")
	}
}
