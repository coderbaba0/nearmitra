package ui

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReplayPublicationIsGuardedCachedAndCompact(t *testing.T) {
	hs := &HTTPServer{}
	result := map[string]any{"schema_version": 1, "mode": "replay", "batch_id": "batch", "outcome": "INCONCLUSIVE", "reason": "camera result unverified", "source": "imported_file", "camera_declared_verified": false, "run_time": time.Now(), "local_file_path": "PRIVATE_PATH", "events": []any{"PRIVATE_EVENT"}}
	body, _ := json.Marshal(map[string]any{"publisher": "test", "sequence": 1, "result": result})
	for _, header := range []string{"", "user-action"} {
		r := httptest.NewRequest("POST", "/api/resources/replay-result", strings.NewReader(string(body)))
		r.Header.Set("X-NearMitra-Workspace", header)
		out := httptest.NewRecorder()
		hs.handleReplayResult(out, r)
		want := 403
		if header != "" {
			want = 204
		}
		if out.Code != want {
			t.Fatal(out.Code)
		}
	}
	for i := 0; i < 5; i++ {
		data, _ := json.Marshal(hs.replayState.Snapshot())
		if strings.Contains(string(data), "PRIVATE") || hs.workspace != nil || len(hs.logs) != 0 {
			t.Fatal("snapshot leaked payload or touched live providers")
		}
	}
	bad := httptest.NewRequest("POST", "/api/resources/replay-result", strings.NewReader(string(body)))
	bad.Header.Set("X-NearMitra-Workspace", "user-action")
	bad.Header.Set("Origin", "http://other")
	out := httptest.NewRecorder()
	hs.handleReplayResult(out, bad)
	if out.Code != 403 {
		t.Fatal("foreign origin accepted")
	}
}
