package ui

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

type pollFixtureStore struct {
	data          []byte
	reads, writes int
	result        localfile.WriteResult
}

func (s *pollFixtureStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{Data: s.data, Exists: true}, nil
}
func (s *pollFixtureStore) Write(data []byte) localfile.WriteResult {
	s.writes++
	if s.result.Outcome == localfile.Committed && s.result.Err == nil {
		s.data = append([]byte(nil), data...)
	}
	return s.result
}

func pollFixture(t *testing.T) (*HTTPServer, *pollFixtureStore) {
	t.Helper()
	s := &pollFixtureStore{data: []byte(`[{"id":"saved","text":"private saved text","peer_id":"peer"}]`), result: localfile.WriteResult{Outcome: localfile.Committed}}
	hs := &HTTPServer{chatMgr: chat.NewHistoryWithStorage("not-accessed.json", s)}
	if hs.chatMgr.StorageError() != nil {
		t.Fatal("cannot load synthetic history")
	}
	return hs, s
}
func pollState(t *testing.T, hs *HTTPServer, query string) map[string]interface{} {
	t.Helper()
	state := map[string]interface{}{"other": "preserved"}
	r := httptest.NewRequest("GET", "/api/state"+query, nil)
	hs.addChatState(state, r)
	w := httptest.NewRecorder()
	if err := json.NewEncoder(w).Encode(state); err != nil {
		t.Fatal(err)
	}
	var result map[string]interface{}
	if json.Unmarshal(w.Body.Bytes(), &result) != nil {
		t.Fatal("invalid state JSON")
	}
	return result
}

func TestHistoryPollLegacyAndNegotiatedResponses(t *testing.T) {
	hs, s := pollFixture(t)
	for _, query := range []string{"", "?chat_revision=bad", "?chat_revision=" + strings.Repeat("A", 64), "?chat_revision=a&chat_revision=b", "?chat_revision=%20"} {
		value := pollState(t, hs, query)
		if len(value) != 2 || len(value["chat_messages"].([]interface{})) != 1 || value["other"] != "preserved" {
			t.Fatalf("legacy response changed: %v", value)
		}
	}
	full := pollState(t, hs, "?chat_revision=")
	revision, ok := full["chat_revision"].(string)
	if !ok || len(revision) != 64 || len(full) != 3 {
		t.Fatalf("missing revision: %v", full)
	}
	for range 3 {
		unchanged := pollState(t, hs, "?chat_revision="+revision)
		if len(unchanged) != 3 || unchanged["chat_history_unchanged"] != true || unchanged["chat_revision"] != revision {
			t.Fatalf("invalid unchanged response: %v", unchanged)
		}
		if _, exists := unchanged["chat_messages"]; exists {
			t.Fatal("unchanged response copied rows")
		}
	}
	if s.reads != 1 || s.writes != 0 {
		t.Fatal("polling called storage")
	}
}

func TestHistoryPollChangedRowsAndIndependentClients(t *testing.T) {
	hs, s := pollFixture(t)
	old := pollState(t, hs, "?chat_revision=")["chat_revision"].(string)
	if err := hs.chatMgr.AddMessage(models.ChatMessage{ID: "next", PeerID: "peer", Text: "next"}); err != nil {
		t.Fatal(err)
	}
	changed := pollState(t, hs, "?chat_revision="+old)
	revision := changed["chat_revision"].(string)
	if revision == old || len(changed["chat_messages"].([]interface{})) != 2 {
		t.Fatal("published rows did not invalidate revision")
	}
	if pollState(t, hs, "?chat_revision="+revision)["chat_history_unchanged"] != true {
		t.Fatal("latest client did not reuse snapshot")
	}
	if _, ok := pollState(t, hs, "?chat_revision="+old)["chat_messages"]; !ok {
		t.Fatal("one client consumed another client's update")
	}
	if s.reads != 1 || s.writes != 1 {
		t.Fatal("polling performed extra storage work")
	}
}

func TestHistoryPollFailedWriteStillReportsHealthOnMatchingRevision(t *testing.T) {
	hs, s := pollFixture(t)
	old := pollState(t, hs, "?chat_revision=")["chat_revision"].(string)
	s.result = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("private filesystem detail")}
	if hs.chatMgr.ClearAllChat() == nil {
		t.Fatal("synthetic write unexpectedly succeeded")
	}
	state := pollState(t, hs, "?chat_revision="+old)
	if state["chat_revision"] != old || state["chat_history_unchanged"] != true || state["chat_history_error"] != chat.ErrHistoryStorage.Error() {
		t.Fatalf("health hidden by unchanged rows: %v", state)
	}
	encoded, _ := json.Marshal(state)
	if strings.Contains(string(encoded), "private") {
		t.Fatal("error exposed private content")
	}
	if s.reads != 1 || s.writes != 1 {
		t.Fatal("health query retried storage")
	}
}
