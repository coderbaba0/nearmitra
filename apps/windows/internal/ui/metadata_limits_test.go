package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/runtime/chat"
)

type metadataLimitStore struct {
	err           error
	reads, writes int
}

func (s *metadataLimitStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{Data: []byte("[]"), Exists: true}, s.err
}

func (s *metadataLimitStore) Write([]byte) localfile.WriteResult {
	s.writes++
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func TestMetadataLimitStateUsesTypedHealthOnly(t *testing.T) {
	for _, scenario := range []struct {
		name string
		err  error
		flag bool
	}{
		{"healthy", nil, false},
		{"typed size failure", localfile.ErrSizeLimit, true},
		{"wrapped typed size failure", fmt.Errorf("PRIVATE native detail: %w", localfile.ErrSizeLimit), true},
		{"same text is not typed", errors.New(chat.ErrHistorySizeLimit.Error()), false},
		{"generic storage failure", errors.New("PRIVATE filesystem error"), false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			store := &metadataLimitStore{err: scenario.err}
			hs := &HTTPServer{chatMgr: chat.NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)}
			for _, conditional := range []bool{false, true} {
				state := map[string]interface{}{"other": "untouched", "chat_history_limit_exceeded": true}
				if conditional {
					hs.addChatState(state, httptest.NewRequest("GET", "/api/state?chat_revision=", nil))
				} else {
					hs.addChatSnapshot(state)
				}
				value, present := state["chat_history_limit_exceeded"]
				if present != scenario.flag || (present && value != true) || state["other"] != "untouched" {
					t.Fatal("state inferred a size limit from text or retained a stale flag")
				}
				if scenario.err == nil {
					if _, present := state["chat_history_error"]; present || (!conditional && len(state) != 2) {
						t.Fatal("healthy legacy state changed its existing field contract")
					}
				} else {
					want := chat.ErrHistoryStorage.Error()
					if scenario.flag {
						want = chat.ErrHistorySizeLimit.Error()
					}
					if state["chat_history_error"] != want {
						t.Fatal("state lost its static health reason")
					}
				}
				body, err := json.Marshal(state)
				if err != nil || strings.Contains(string(body), "PRIVATE") {
					t.Fatal("state exposed native error details")
				}
			}
			if store.reads != 1 || store.writes != 0 {
				t.Fatal("state projection retried storage or wrote data")
			}
		})
	}
}

func TestMetadataLimitConditionalHealthSurvivesMatchingCursor(t *testing.T) {
	store := &metadataLimitStore{err: localfile.ErrSizeLimit}
	hs := &HTTPServer{chatMgr: chat.NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)}
	state := map[string]interface{}{}
	hs.addChatState(state, httptest.NewRequest("GET", "/api/state?chat_revision=", nil))
	revision, ok := state["chat_revision"].(string)
	if !ok || revision == "" {
		t.Fatal("unavailable state lost its observed cached revision")
	}
	hs.addChatState(state, httptest.NewRequest("GET", "/api/state?chat_revision="+revision, nil))
	if state["chat_history_unchanged"] != true || state["chat_history_limit_exceeded"] != true || state["chat_history_error"] != chat.ErrHistorySizeLimit.Error() {
		t.Fatal("matching content cursor concealed the independent size failure")
	}
	if _, exists := state["chat_messages"]; exists || store.reads != 1 || store.writes != 0 {
		t.Fatal("unchanged size failure copied history or touched storage")
	}
}
