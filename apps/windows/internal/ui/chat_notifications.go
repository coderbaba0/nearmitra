package ui

import (
	"net/http"

	"nearmitra-windows-app/runtime/chat"
)

type chatNoticesWire struct {
	Version   int                        `json:"version"`
	Status    string                     `json:"status"`
	Revision  string                     `json:"revision"`
	Rows      []chat.NotificationMessage `json:"rows"`
	Limit     int                        `json:"limit"`
	Truncated bool                       `json:"truncated"`
}

// Optional metadata rides the existing authenticated state observation. It has
// no separate poll, store, provider or permission. History continuations bypass
// addChatState and retain their old history-only response.
func (hs *HTTPServer) addChatNotices(state map[string]interface{}, r *http.Request) {
	q := r.URL.Query()
	mode, requested := q["chat_notice"]
	if !requested {
		return
	}
	wire := chatNoticesWire{Version: 1, Status: "unavailable", Limit: chat.NotificationRows}
	state["chat_notices"] = wire
	if len(mode) != 1 || mode[0] != "1" {
		return
	}
	previous := ""
	if values, ok := q["chat_notice_revision"]; ok {
		if len(values) != 1 || !validChatRevision(values[0]) {
			return
		}
		previous = values[0]
	}
	snapshot := hs.chatMgr.NotificationSnapshot(previous)
	if snapshot.Err != nil {
		return
	}
	wire.Status = "page"
	if snapshot.Unchanged {
		wire.Status = "unchanged"
	}
	wire.Revision = snapshot.Revision
	wire.Rows = snapshot.Rows
	wire.Truncated = snapshot.Truncated
	state["chat_notices"] = wire
}
