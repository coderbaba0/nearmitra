package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

func chatNoticeFixture(t *testing.T, count int) (*HTTPServer, *pollFixtureStore) {
	t.Helper()
	rows := make([]models.ChatMessage, count)
	for i := range rows {
		rows[i] = models.ChatMessage{
			ID: fmt.Sprintf("incoming-%03d", i), PeerID: "peer", PeerIP: "192.0.2.1", Sender: "Device",
			Text: "PRIVATE-BODY", FileName: "PRIVATE-NAME", FilePath: "PRIVATE-PATH",
			Attachment: map[string]interface{}{"private": "PRIVATE-ATTACHMENT"},
			At:         time.Date(2026, 12, 17, 1, 0, i, 0, time.UTC),
		}
	}
	body, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	store := &pollFixtureStore{data: body, result: localfile.WriteResult{Outcome: localfile.Committed}}
	return &HTTPServer{chatMgr: chat.NewHistoryWithStorage("not-accessed.json", store)}, store
}

func chatNoticeWire(t *testing.T, state map[string]interface{}) map[string]interface{} {
	t.Helper()
	wire, ok := state["chat_notices"].(map[string]interface{})
	if !ok || len(wire) != 6 || wire["version"] != float64(1) || wire["limit"] != float64(64) {
		t.Fatal("missing bounded versioned notification metadata")
	}
	return wire
}

func TestChatNoticesDefaultLegacyFieldsAndOptInPrivacy(t *testing.T) {
	hs, store := chatNoticeFixture(t, 2)
	legacy := pollState(t, hs, "")
	for _, query := range []string{"?chat_notice_revision=", "?chat_notice_revision=bad"} {
		if got := pollState(t, hs, query); !reflect.DeepEqual(got, legacy) {
			t.Fatal("metadata revision without opt-in changed the old response")
		}
	}
	state := pollState(t, hs, "?chat_notice=1")
	wire := chatNoticeWire(t, state)
	delete(state, "chat_notices")
	if !reflect.DeepEqual(state, legacy) || wire["status"] != "page" || wire["truncated"] != false {
		t.Fatal("metadata opt-in changed old history semantics")
	}
	rows := wire["rows"].([]interface{})
	if len(rows) != 2 {
		t.Fatal("incoming observations missing")
	}
	for _, item := range rows {
		row := item.(map[string]interface{})
		if len(row) != 6 || row["id"] == "" || row["peer_id"] != "peer" || row["is_wan"] != false {
			t.Fatal("unexpected metadata row shape")
		}
	}
	body, _ := json.Marshal(wire)
	if strings.Contains(string(body), "PRIVATE") || store.reads != 1 || store.writes != 0 {
		t.Fatal("metadata leaked private graphs or queried storage")
	}
}

func TestChatNoticesLatestMetadataIndependentOfOldestHistoryPage(t *testing.T) {
	hs, store := chatNoticeFixture(t, 260)
	state := pollState(t, hs, "?chat_page=1&chat_notice=1")
	page := state["chat_page"].(map[string]interface{})
	if page["next_offset"] != float64(128) || len(page["rows"].([]interface{})) != 128 {
		t.Fatal("existing bounded history page changed")
	}
	wire := chatNoticeWire(t, state)
	rows := wire["rows"].([]interface{})
	if wire["status"] != "page" || wire["truncated"] != true || len(rows) != 64 || rows[0].(map[string]interface{})["id"] != "incoming-196" || rows[63].(map[string]interface{})["id"] != "incoming-259" {
		t.Fatal("large history still hides the newest incoming observations")
	}
	revision := wire["revision"].(string)
	quiet := pollState(t, hs, "?chat_page=1&chat_revision="+revision+"&chat_notice=1&chat_notice_revision="+revision)
	notices := chatNoticeWire(t, quiet)
	if notices["status"] != "unchanged" || notices["rows"] != nil || notices["truncated"] != false || notices["revision"] != revision || quiet["chat_page"].(map[string]interface{})["status"] != "unchanged" {
		t.Fatal("independent matching revisions did not produce the no-copy sentinel")
	}
	body, _ := json.Marshal(quiet)
	if strings.Contains(string(body), "PRIVATE") || store.reads != 1 || store.writes != 0 {
		t.Fatal("matching observation fetched storage or exposed body/attachment data")
	}
	// Continuations retain their history-only contract even if a caller sends
	// the optional notice query again. They must not multiply observations.
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/state?chat_page=1&chat_revision="+revision+"&chat_offset=128&chat_notice=1", nil)
	if !hs.handleHistoryContinuation(w, r) || w.Code != 200 {
		t.Fatal("existing history continuation failed")
	}
	var continued map[string]interface{}
	if json.Unmarshal(w.Body.Bytes(), &continued) != nil || continued["chat_notices"] != nil || continued["chat_page"].(map[string]interface{})["offset"] != float64(128) {
		t.Fatal("optional notifications altered history-only continuations")
	}
}

func TestChatNoticesInvalidQueriesFailClosedWithoutChangingHistory(t *testing.T) {
	hs, store := chatNoticeFixture(t, 1)
	for _, query := range []string{
		"?chat_notice=", "?chat_notice=0", "?chat_notice=1&chat_notice=1",
		"?chat_notice=1&chat_notice_revision=bad", "?chat_notice=1&chat_notice_revision=" + strings.Repeat("A", 64),
		"?chat_notice=1&chat_notice_revision=a&chat_notice_revision=b",
	} {
		state := pollState(t, hs, query)
		wire := chatNoticeWire(t, state)
		if wire["status"] != "unavailable" || wire["rows"] != nil || wire["revision"] != "" || wire["truncated"] != false || len(state["chat_messages"].([]interface{})) != 1 {
			t.Fatal("invalid opt-in used another cursor or changed old fields")
		}
	}
	if store.reads != 1 || store.writes != 0 {
		t.Fatal("invalid metadata query accessed storage")
	}
}

func TestChatNoticesCommittedChangesAndUnavailableHealth(t *testing.T) {
	hs, store := chatNoticeFixture(t, 1)
	first := chatNoticeWire(t, pollState(t, hs, "?chat_notice=1"))
	revision := first["revision"].(string)
	if err := hs.chatMgr.AddMessage(models.ChatMessage{ID: "next", PeerID: "peer", At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	second := chatNoticeWire(t, pollState(t, hs, "?chat_notice=1&chat_notice_revision="+revision))
	if second["status"] != "page" || second["revision"] == revision || len(second["rows"].([]interface{})) != 2 {
		t.Fatal("committed message did not invalidate metadata independently")
	}
	// First valid page baseline/notification deduplication is the consumer's
	// responsibility. This read-only projection does not consume another UI.
	independent := chatNoticeWire(t, pollState(t, hs, "?chat_notice=1"))
	if !reflect.DeepEqual(independent, second) {
		t.Fatal("one observer consumed another observer's cached metadata")
	}
	store.result = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("PRIVATE-store-fault")}
	if err := hs.chatMgr.ClearAllChat(); err == nil {
		t.Fatal("synthetic store failure not established")
	}
	state := pollState(t, hs, "?chat_page=1&chat_notice=1&chat_notice_revision="+second["revision"].(string))
	failed := chatNoticeWire(t, state)
	if failed["status"] != "unavailable" || failed["rows"] != nil || failed["revision"] != "" || state["chat_page"].(map[string]interface{})["status"] != "unavailable" {
		t.Fatal("failed storage presented stale notification rows as fresh")
	}
	body, _ := json.Marshal(state)
	if strings.Contains(string(body), "PRIVATE") || store.reads != 1 || store.writes != 2 {
		t.Fatal("unavailable notification projection leaked or retried storage")
	}
}
