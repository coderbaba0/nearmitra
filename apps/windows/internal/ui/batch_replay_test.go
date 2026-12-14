package ui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReplayLabUsesEmbeddedAssetsWithoutResourceRequests(t *testing.T) {
	hs := &HTTPServer{}
	for _, asset := range []string{"pilot-replay-inputs.js", "batch-replay.js", "batch-replay-fixtures.js", "replay-experiment.js", "batch-replay-ui.js", "replay-comparison.js", "replay-comparison-ui.js", "replay-publication.js"} {
		out := httptest.NewRecorder()
		serveEmbeddedUI(out, httptest.NewRequest("GET", "/"+asset, nil))
		if out.Code != 200 || !strings.Contains(out.Header().Get("Content-Type"), "javascript") || out.Body.Len() == 0 {
			t.Fatalf("embedded replay asset %s: %d", asset, out.Code)
		}
	}
	out := httptest.NewRecorder()
	serveEmbeddedUI(out, httptest.NewRequest("GET", "/", nil))
	for _, marker := range []string{"Replay mode — Camera + Scale Lab", "runBatchReplay()", "batch-replay-fixtures.js", "importBatchReplayFile(this)", "Export decision report", "replay-experiment.js", "resourceWorkspaceScaleRead", "remoteCctvVideo"} {
		if !strings.Contains(out.Body.String(), marker) {
			t.Fatalf("missing UI path %q", marker)
		}
	}
	if hs.workspace != nil || len(hs.logs) != 0 {
		t.Fatal("replay assets started desktop resource work")
	}
}
