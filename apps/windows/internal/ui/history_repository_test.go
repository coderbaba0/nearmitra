package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

func TestGuardedHistoryActualHTTPAndCachedSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	hs := &HTTPServer{chatMgr: chat.NewHistoryWithStorage(path, config.NewLocalFileStore(path))}
	body := `{"id":"guarded-ui","peer_id":"fixture-peer","mine":false,"text":"generated","attachment":{"zero":0,"items":[]}}`
	w := httptest.NewRecorder()
	hs.handleChatSend(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
	if w.Code != 200 {
		t.Fatal("guarded cached send failed", w.Code)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	state := map[string]interface{}{}
	hs.addChatSnapshot(state)
	rows := state["chat_messages"].([]models.ChatMessage)
	if len(rows) != 1 || rows[0].ID != "guarded-ui" || state["chat_history_error"] != nil {
		t.Fatal("guarded history changed the healthy HTTP projection")
	}
	rows[0].Attachment.(map[string]interface{})["zero"] = float64(9)
	hs.addChatSnapshot(state)
	if state["chat_messages"].([]models.ChatMessage)[0].Attachment.(map[string]interface{})["zero"] != float64(0) {
		t.Fatal("guarded projection exposed retained attachment graph")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("cached projection rewrote guarded history")
	}
}

func TestGuardedHistoryPendingBlocksHTTPWithoutProviderOrRepair(t *testing.T) {
	for _, exists := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing canonical", true: "existing canonical"}[exists], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			before := []byte(`[{"id":"old","text":"generated previous"}]`)
			if exists {
				if err := os.WriteFile(path, before, 0600); err != nil {
					t.Fatal(err)
				}
			}
			marker := path + ".pending-v1"
			if err := os.WriteFile(marker, []byte("generated recovery marker"), 0600); err != nil {
				t.Fatal(err)
			}
			hs := &HTTPServer{chatMgr: chat.NewHistoryWithStorage(path, config.NewLocalFileStore(path))}
			// Nil discovery/config would expose any accidentally dispatched path.
			w := httptest.NewRecorder()
			hs.handleChatSend(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"mine":true}`)))
			if w.Code != 500 || strings.TrimSpace(w.Body.String()) != chat.ErrHistoryStorage.Error() {
				t.Fatal("recovery barrier did not stop HTTP before providers")
			}
			state := map[string]interface{}{}
			hs.addChatSnapshot(state)
			if state["chat_history_error"] != chat.ErrHistoryStorage.Error() || len(state["chat_messages"].([]models.ChatMessage)) != 0 {
				t.Fatal("unavailable guarded history has misleading projection")
			}
			if exists {
				after, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(before, after) {
					t.Fatal("HTTP failure rewrote existing history")
				}
			} else if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("HTTP failure created missing canonical history")
			}
			if data, err := os.ReadFile(marker); err != nil || string(data) != "generated recovery marker" {
				t.Fatal("HTTP failure removed recovery evidence")
			}
		})
	}
}

type uiHistoryStore struct {
	results []localfile.WriteResult
	writes  int
	saved   []byte
}

func (s *uiHistoryStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{}, nil
}

func (s *uiHistoryStore) Write(body []byte) localfile.WriteResult {
	result := s.results[s.writes]
	s.writes++
	if result.Outcome == localfile.Committed && result.Err == nil {
		s.saved = append([]byte(nil), body...)
	}
	return result
}

func TestGuardedHistorySendPublicationOutcomesDoNotDuplicateDispatch(t *testing.T) {
	privateFault := errors.New("private generated provider error")
	committed := localfile.WriteResult{Outcome: localfile.Committed}
	warning := localfile.WriteResult{Outcome: localfile.Committed, Warning: privateFault}
	for _, tc := range []struct {
		name             string
		results          []localfile.WriteResult
		status, dispatch int
		cachedStatus     string
		unavailable      bool
	}{
		{"initial not committed", []localfile.WriteResult{{Outcome: localfile.NotCommitted, Err: privateFault}}, 500, 0, "", true},
		{"initial unknown", []localfile.WriteResult{{Outcome: localfile.RecoveryRequired, Err: privateFault}}, 500, 0, "", true},
		{"initial committed warning", []localfile.WriteResult{warning}, 500, 1, "Sending", true},
		{"final committed warning", []localfile.WriteResult{committed, warning}, 200, 1, "Sent", true},
		{"final unknown", []localfile.WriteResult{committed, {Outcome: localfile.RecoveryRequired, Err: privateFault}}, 500, 1, "Sending", true},
		{"healthy", []localfile.WriteResult{committed, committed}, 200, 1, "Sent", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &uiHistoryStore{results: tc.results}
			hs := &HTTPServer{chatMgr: chat.NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)}
			calls := 0
			_, status, err := hs.persistChatSend(models.ChatMessage{ID: "send", PeerID: "generated-peer", Mine: true}, func(_ models.ChatMessage) error {
				calls++
				if rows := hs.chatMgr.GetMessages(); len(rows) != 1 || rows[0].Status != "Sending" {
					t.Error("provider ran before known committed Sending cache")
				}
				return nil
			})
			if status != tc.status || calls != tc.dispatch || store.writes != len(tc.results) || (status == 200 && err != nil) || (status == 500 && err != chat.ErrHistoryStorage) {
				t.Fatal("publication result changed dispatch/HTTP outcome", status, calls, store.writes, err)
			}
			state := map[string]interface{}{}
			hs.addChatSnapshot(state)
			rows := state["chat_messages"].([]models.ChatMessage)
			if tc.cachedStatus == "" {
				if len(rows) != 0 {
					t.Fatal("failed initial save advanced cached history")
				}
			} else if len(rows) != 1 || rows[0].Status != tc.cachedStatus {
				t.Fatal("cache did not match latest known committed publication")
			}
			if (state["chat_history_error"] != nil) != tc.unavailable {
				t.Fatal("snapshot lost storage health after publication warning")
			}
			encoded, err := json.Marshal(state)
			if err != nil || bytes.Contains(encoded, []byte("private generated")) {
				t.Fatal("provider error leaked through cached state")
			}
			if tc.cachedStatus != "" {
				var persisted []models.ChatMessage
				if json.Unmarshal(store.saved, &persisted) != nil || len(persisted) != 1 || persisted[0].Status != tc.cachedStatus {
					t.Fatal("known committed cache disagrees with saved bytes")
				}
			}
			if tc.unavailable {
				w := httptest.NewRecorder()
				hs.handleChatClear(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"clear_all":true}`)))
				if w.Code != 500 || calls != tc.dispatch || store.writes != len(tc.results) {
					t.Fatal("later operation retried storage or provider after warning")
				}
			}
		})
	}
}
