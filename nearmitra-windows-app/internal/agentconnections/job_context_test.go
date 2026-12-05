package agentconnections

import (
	"encoding/json"
	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/extensions"
	"strings"
	"testing"
	"time"
)

func TestSavedJobContextIsTypedAndStaleValuesAreNotCurrent(t *testing.T) {
	view := capabilities.ResourceWorkspace{ExtensionCapabilities: []extensions.CapabilityView{{Capability: extensions.LabJobManifest().Capabilities[0], ExtensionID: extensions.LabJobID, Readiness: "available", LastObservation: &extensions.Observation{ValueType: "job_status", Job: &extensions.JobStatus{JobID: "job", Status: "completed", SourceTimestamp: time.Now()}, SourceKind: "operator_status_file", ObservedAt: time.Now()}}}}
	c := Project(view, Selection{Extensions: true})
	if c.Extensions[0].Job == nil || c.Extensions[0].Value != nil || c.Extensions[0].Job.Status != "completed" {
		t.Fatal(c)
	}
	data, _ := json.Marshal(c)
	if strings.Contains(string(data), `"value":`) {
		t.Fatal("job status became numeric zero")
	}
	view.ExtensionCapabilities[0].Stale = true
	c = Project(view, Selection{Extensions: true})
	if c.Extensions[0].Job != nil || c.Extensions[0].Value != nil {
		t.Fatal("stale job presented as current")
	}
}
