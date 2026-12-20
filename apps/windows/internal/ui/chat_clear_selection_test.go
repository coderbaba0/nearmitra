package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

// Generated memory-only history; no native user store, discovery or provider.
type clearSelectionStore struct {
	data   []byte
	writes int
	fail   bool
}

func (s *clearSelectionStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{Data: append([]byte(nil), s.data...), Exists: true}, nil
}
func (s *clearSelectionStore) Write(data []byte) localfile.WriteResult {
	s.writes++
	if s.fail {
		return localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("synthetic private storage failure")}
	}
	s.data = append([]byte(nil), data...)
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func clearSelectionFixture(t *testing.T) (*HTTPServer, *clearSelectionStore) {
	t.Helper()
	rows := []models.ChatMessage{
		{ID: "a1", PeerID: "alpha", PeerIP: "192.0.2.1", Sender: "Same display name", Text: "generated A"},
		{ID: "a2", PeerID: "alpha", PeerIP: "192.0.2.2", Sender: "Same display name", Text: "generated A moved"},
		{ID: "b", PeerID: "beta", PeerIP: "192.0.2.1", Sender: "Same display name", Text: "generated B"},
		{ID: "legacy", PeerIP: "192.0.2.1", Sender: "Same display name", Text: "generated legacy"},
		{ID: "address-id", PeerID: "192.0.2.1", PeerIP: "192.0.2.3", Sender: "Same display name", Text: "generated address-only ID"},
	}
	data, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	store := &clearSelectionStore{data: data}
	return &HTTPServer{chatMgr: chat.NewHistoryWithStorage("not-accessed-clear-selection.json", store)}, store
}

func TestChatClearRejectsInvalidSelectorsBeforePersistence(t *testing.T) {
	for name, body := range map[string]string{
		"empty body": "", "empty object": `{}`, "null": `null`, "array": `[]`,
		"sender is not a selector": `{"sender":"Same display name"}`,
		"false is not clear all":   `{"clear_all":false}`,
		"null peer":                `{"peer_id":null,"peer_ip":"192.0.2.1"}`,
		"null clear all":           `{"clear_all":null}`,
		"wrong peer type":          `{"peer_id":7}`, "wrong clear type": `{"clear_all":"true"}`,
		"whitespace peer": `{"peer_id":"  "}`, "whitespace address": `{"peer_ip":"\t"}`,
		"unknown field":          `{"peer_id":"alpha","all":true}`,
		"duplicate selector":     `{"peer_id":"alpha","peer_id":"beta"}`,
		"duplicate all":          `{"clear_all":false,"clear_all":true}`,
		"mixed selected and all": `{"clear_all":true,"peer_id":"alpha"}`,
		"mixed address and all":  `{"clear_all":true,"peer_ip":"192.0.2.1"}`,
		"trailing object":        `{"peer_id":"alpha"}{"clear_all":true}`,
		"malformed suffix":       `{"peer_id":"alpha"}x`,
		"oversized request":      `{"peer_id":"` + strings.Repeat("a", 8192) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			hs, store := clearSelectionFixture(t)
			before := append([]byte(nil), store.data...)
			rows := hs.chatMgr.GetMessages()
			w := httptest.NewRecorder()
			hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
			if w.Code != http.StatusBadRequest || store.writes != 0 || len(hs.logs) != 0 || !bytes.Equal(before, store.data) || !reflect.DeepEqual(rows, hs.chatMgr.GetMessages()) {
				t.Fatalf("invalid input changed history or announced success: status=%d writes=%d", w.Code, store.writes)
			}
		})
	}
}

func TestChatClearPreservesExactLegacySelectionPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"declared ID wins over reused address and sender", `{"peer_id":"alpha","peer_ip":"192.0.2.1","sender":"Same display name"}`, []string{"b", "legacy", "address-id"}},
		{"explicit false preserves selected form", `{"peer_id":"alpha","clear_all":false}`, []string{"b", "legacy", "address-id"}},
		{"address-only compatibility scope", `{"peer_id":"","peer_ip":"192.0.2.1","sender":"Same display name"}`, []string{"a1", "a2", "b"}},
		{"explicit all", `{"clear_all":true}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hs, store := clearSelectionFixture(t)
			w := httptest.NewRecorder()
			hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(tc.body)))
			if w.Code != http.StatusOK || store.writes != 1 || len(hs.logs) != 1 {
				t.Fatalf("valid legacy clear failed: status=%d writes=%d", w.Code, store.writes)
			}
			var got []string
			for _, row := range hs.chatMgr.GetMessages() {
				got = append(got, row.ID)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("unrelated declared history changed: got=%v want=%v", got, tc.want)
			}
		})
	}
}

func TestChatClearFailedPersistenceAndCancellationKeepHistory(t *testing.T) {
	for _, mode := range []string{"selected write fails", "all write fails", "already cancelled"} {
		t.Run(mode, func(t *testing.T) {
			hs, store := clearSelectionFixture(t)
			before := append([]byte(nil), store.data...)
			rows := hs.chatMgr.GetMessages()
			body := `{"peer_id":"alpha"}`
			if mode == "all write fails" {
				body = `{"clear_all":true}`
			}
			r := httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body))
			if mode == "already cancelled" {
				ctx, cancel := context.WithCancel(r.Context())
				cancel()
				r = r.WithContext(ctx)
			} else {
				store.fail = true
			}
			w := httptest.NewRecorder()
			hs.handleChatClear(w, r)
			if w.Code != http.StatusInternalServerError || len(hs.logs) != 0 || !bytes.Equal(before, store.data) || !reflect.DeepEqual(rows, hs.chatMgr.GetMessages()) || strings.Contains(w.Body.String(), "synthetic private") {
				t.Fatalf("failed clear changed data or claimed success: status=%d", w.Code)
			}
			if mode == "already cancelled" && store.writes != 0 {
				t.Fatal("cancelled request entered persistence")
			}
		})
	}
}

func TestChatClearExplicitIDsIsOneExactAtomicScope(t *testing.T) {
	hs, store := clearSelectionFixture(t)
	w := httptest.NewRecorder()
	body := `{"peer_ids":["alpha","beta"],"expected_revision":"` + hs.chatMgr.SnapshotIfChanged("").Revision + `"}`
	hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
	if w.Code != http.StatusOK || store.writes != 1 || len(hs.logs) != 1 {
		t.Fatalf("explicit selected identities did not commit together: status=%d writes=%d", w.Code, store.writes)
	}
	var got []string
	for _, row := range hs.chatMgr.GetMessages() {
		got = append(got, row.ID)
	}
	if !reflect.DeepEqual(got, []string{"legacy", "address-id"}) {
		t.Fatalf("explicit IDs broadened into unrelated address-only rows: %v", got)
	}
}

func TestChatClearExplicitIDsRejectInvalidAndMixedIntent(t *testing.T) {
	for name, body := range map[string]string{
		"empty": `{"peer_ids":[]}`, "null": `{"peer_ids":null}`,
		"wrong type": `{"peer_ids":"alpha"}`, "wrong item": `{"peer_ids":[1]}`,
		"null item": `{"peer_ids":[null]}`, "empty item": `{"peer_ids":[""]}`,
		"duplicate": `{"peer_ids":["alpha","alpha"]}`, "whitespace": `{"peer_ids":[" "]}`,
		"too long":                       `{"peer_ids":["` + strings.Repeat("a", 513) + `"]}`,
		"selected ID also present":       `{"peer_ids":["alpha"],"peer_id":"beta"}`,
		"empty selected ID also present": `{"peer_ids":["alpha"],"peer_id":""}`,
		"address also present":           `{"peer_ids":["alpha"],"peer_ip":"192.0.2.1"}`,
		"all true also present":          `{"peer_ids":["alpha"],"clear_all":true}`,
		"all false also present":         `{"peer_ids":["alpha"],"clear_all":false}`,
	} {
		t.Run(name, func(t *testing.T) {
			hs, store := clearSelectionFixture(t)
			body = strings.TrimSuffix(body, "}") + `,"expected_revision":"` + hs.chatMgr.SnapshotIfChanged("").Revision + `"}`
			before := append([]byte(nil), store.data...)
			rows := hs.chatMgr.GetMessages()
			w := httptest.NewRecorder()
			hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
			if w.Code != http.StatusBadRequest || store.writes != 0 || len(hs.logs) != 0 || !bytes.Equal(before, store.data) || !reflect.DeepEqual(rows, hs.chatMgr.GetMessages()) {
				t.Fatal("invalid identity set changed history or claimed success", w.Code)
			}
		})
	}
}

func TestChatClearExplicitIDsFailedWriteKeepsWholeSet(t *testing.T) {
	hs, store := clearSelectionFixture(t)
	before := append([]byte(nil), store.data...)
	rows := hs.chatMgr.GetMessages()
	store.fail = true
	w := httptest.NewRecorder()
	body := `{"peer_ids":["alpha","beta"],"expected_revision":"` + hs.chatMgr.SnapshotIfChanged("").Revision + `"}`
	hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
	if w.Code != http.StatusInternalServerError || store.writes != 1 || len(hs.logs) != 0 || !bytes.Equal(before, store.data) || !reflect.DeepEqual(rows, hs.chatMgr.GetMessages()) {
		t.Fatalf("failed set clear was partial or falsely successful: status=%d writes=%d", w.Code, store.writes)
	}
}

func TestChatClearExpectedRevisionRejectsReplayAfterNewArrival(t *testing.T) {
	hs, store := clearSelectionFixture(t)
	revision := hs.chatMgr.SnapshotIfChanged("").Revision
	body := `{"peer_ids":["alpha","beta"],"expected_revision":"` + revision + `"}`
	w := httptest.NewRecorder()
	hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
	if w.Code != http.StatusOK || store.writes != 1 {
		t.Fatalf("matching accepted revision did not clear: status=%d writes=%d", w.Code, store.writes)
	}
	if err := hs.chatMgr.AddMessage(models.ChatMessage{ID: "fresh", PeerID: "alpha", Text: "generated new arrival"}); err != nil {
		t.Fatal(err)
	}
	before := bytes.Clone(store.data)
	rows := hs.chatMgr.GetMessages()
	w = httptest.NewRecorder()
	hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
	if w.Code != http.StatusConflict || store.writes != 2 || len(hs.logs) != 1 || !bytes.Equal(before, store.data) || !reflect.DeepEqual(rows, hs.chatMgr.GetMessages()) {
		t.Fatalf("same accepted revision replay erased fresh history: status=%d writes=%d", w.Code, store.writes)
	}
}

func TestChatClearExpectedRevisionMalformedAndMixedFormsDoNotWrite(t *testing.T) {
	for _, body := range []string{
		`{"peer_ids":["alpha"]}`,
		`{"peer_ids":["alpha"],"expected_revision":""}`,
		`{"peer_ids":["alpha"],"expected_revision":"ABC"}`,
		`{"peer_ids":["alpha"],"expected_revision":null}`,
		`{"peer_ids":["alpha"],"expected_revision":"` + strings.Repeat("g", 64) + `"}`,
		`{"peer_id":"alpha","expected_revision":"` + strings.Repeat("a", 64) + `"}`,
		`{"clear_all":true,"expected_revision":"` + strings.Repeat("a", 64) + `"}`,
	} {
		hs, store := clearSelectionFixture(t)
		before := bytes.Clone(store.data)
		w := httptest.NewRecorder()
		hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest || store.writes != 0 || len(hs.logs) != 0 || !bytes.Equal(before, store.data) {
			t.Fatal("malformed/mixed revision changed history", w.Code)
		}
	}
}

func TestChatClearExpectedRevisionFailedNativeWriteIsNotSuccess(t *testing.T) {
	hs, store := clearSelectionFixture(t)
	revision := hs.chatMgr.SnapshotIfChanged("").Revision
	before := bytes.Clone(store.data)
	rows := hs.chatMgr.GetMessages()
	store.fail = true
	w := httptest.NewRecorder()
	body := `{"peer_ids":["alpha","beta"],"expected_revision":"` + revision + `"}`
	hs.handleChatClear(w, httptest.NewRequest(http.MethodPost, "/api/chat/clear", strings.NewReader(body)))
	if w.Code != http.StatusInternalServerError || store.writes != 1 || len(hs.logs) != 0 || !bytes.Equal(before, store.data) || !reflect.DeepEqual(rows, hs.chatMgr.GetMessages()) {
		t.Fatalf("failed guarded clear changed data or claimed success: status=%d writes=%d", w.Code, store.writes)
	}
}
