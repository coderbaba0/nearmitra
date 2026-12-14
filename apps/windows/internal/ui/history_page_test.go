package ui

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

func pageHTTPFixture(t *testing.T) (*HTTPServer, *pollFixtureStore) {
	t.Helper()
	rows := make([]models.ChatMessage, 300)
	for i := range rows {
		rows[i].ID = fmt.Sprint(i)
	}
	body, _ := json.Marshal(rows)
	s := &pollFixtureStore{data: body, result: localfile.WriteResult{Outcome: localfile.Committed}}
	return &HTTPServer{chatMgr: chat.NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), s)}, s
}

func TestHistoryPageHTTPContinuationUsesCacheOnly(t *testing.T) {
	hs, s := pageHTTPFixture(t)
	state := map[string]interface{}{"other": "kept"}
	hs.addChatState(state, httptest.NewRequest("GET", "/api/state?chat_page=1&chat_revision=", nil))
	p := state["chat_page"].(historyPageWire)
	if p.Status != "page" || len(p.Rows) != 128 || p.NextOffset != 128 || p.Total != 300 || state["other"] != "kept" {
		t.Fatal("initial page changed")
	}
	if _, ok := state["chat_messages"]; ok {
		t.Fatal("partial page impersonated a full cache")
	}
	// All other providers are nil: actual handleState must return before them.
	w := httptest.NewRecorder()
	hs.handleState(w, httptest.NewRequest("GET", "/api/state?chat_page=1&chat_revision="+p.Revision+"&chat_offset=128", nil))
	var response struct {
		Page historyPageWire `json:"chat_page"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Page.Offset != 128 || len(response.Page.Rows) != 128 {
		t.Fatal("actual continuation handler failed")
	}
	var raw map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &raw)
	if len(raw) != 2 || s.reads != 1 || s.writes != 0 {
		t.Fatal("continuation projected other state or called storage")
	}
	legacy := map[string]interface{}{}
	hs.addChatState(legacy, httptest.NewRequest("GET", "/api/state", nil))
	if len(legacy) != 1 || len(legacy["chat_messages"].([]models.ChatMessage)) != 300 {
		t.Fatal("legacy full response changed")
	}
}

func TestHistoryPageHTTPRejectsMalformedBeforeProviders(t *testing.T) {
	for _, query := range []string{"chat_page=0", "chat_page=1&chat_page=1", "chat_page=1&chat_revision=x", "chat_page=1&chat_revision=&chat_offset=1", "chat_page=1&chat_revision=" + stringRepeat('a', 64) + "&chat_offset=-1", "chat_page=1&chat_revision=" + stringRepeat('a', 64) + "&chat_offset=01", "chat_page=1&chat_revision=" + stringRepeat('a', 64) + "&chat_offset=999999999999999999999999999"} {
		w := httptest.NewRecorder()
		(&HTTPServer{}).handleState(w, httptest.NewRequest("GET", "/api/state?"+query, nil))
		if w.Code != 400 {
			t.Fatal("invalid page reached other providers")
		}
	}
}

func stringRepeat(b byte, n int) string {
	data := make([]byte, n)
	for i := range data {
		data[i] = b
	}
	return string(data)
}

func TestHistoryPageHTTPRestartAndTypedHealth(t *testing.T) {
	hs, s := pageHTTPFixture(t)
	first := hs.chatMgr.SnapshotPage("", 0)
	if hs.chatMgr.ClearAllChat() != nil {
		t.Fatal("clear failed")
	}
	w := httptest.NewRecorder()
	hs.handleState(w, httptest.NewRequest("GET", "/api/state?chat_page=1&chat_revision="+first.Revision+"&chat_offset=128", nil))
	var data map[string]json.RawMessage
	_ = json.Unmarshal(w.Body.Bytes(), &data)
	var page historyPageWire
	_ = json.Unmarshal(data["chat_page"], &page)
	if w.Code != 200 || page.Status != "restart" || page.Rows != nil {
		t.Fatal("clear mixed old/new rows")
	}
	s.result = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: localfile.ErrSizeLimit}
	if hs.chatMgr.AddMessage(models.ChatMessage{ID: "no"}) == nil {
		t.Fatal("fault failed")
	}
	state := map[string]interface{}{}
	hs.addChatState(state, httptest.NewRequest("GET", "/api/state?chat_page=1", nil))
	page = state["chat_page"].(historyPageWire)
	if page.Status != "unavailable" || page.Rows != nil || state["chat_history_limit_exceeded"] != true {
		t.Fatal("page hid typed storage health")
	}
}
