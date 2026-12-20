package ui

import (
	"errors"
	"net/http"

	"nearmitra-windows-app/runtime/chat"
)

// Conditional history is opt-in on the existing authenticated state route.
// Legacy callers retain their complete response and existing field set.
func (hs *HTTPServer) addChatState(state map[string]interface{}, r *http.Request) {
	defer hs.addChatNotices(state, r)
	if request, paged, err := parseHistoryPage(r); paged {
		if err == nil {
			err = hs.addPagedChatState(state, request)
		}
		if err != nil {
			state["chat_page"] = historyPageWire{Version: 1, Status: "invalid"}
			delete(state, "chat_messages")
		}
		return
	}
	values, conditional := r.URL.Query()["chat_revision"]
	if !conditional || len(values) != 1 || !validChatRevision(values[0]) {
		hs.addChatSnapshot(state)
		return
	}
	snapshot := hs.chatMgr.SnapshotIfChanged(values[0])
	state["chat_revision"] = snapshot.Revision
	if snapshot.Unchanged {
		delete(state, "chat_messages")
		state["chat_history_unchanged"] = true
	} else {
		state["chat_messages"] = snapshot.Messages
		delete(state, "chat_history_unchanged")
	}
	addChatHistoryHealth(state, snapshot.Err)
}

func addChatHistoryHealth(state map[string]interface{}, err error) {
	if err != nil {
		state["chat_history_error"] = err.Error()
	} else {
		delete(state, "chat_history_error")
	}
	if errors.Is(err, chat.ErrHistorySizeLimit) {
		state["chat_history_limit_exceeded"] = true
	} else {
		delete(state, "chat_history_limit_exceeded")
	}
}

func validChatRevision(revision string) bool {
	if revision == "" {
		return true // Explicit first poll requests a complete snapshot.
	}
	if len(revision) != 64 {
		return false
	}
	for _, ch := range revision {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f') {
			return false
		}
	}
	return true
}
