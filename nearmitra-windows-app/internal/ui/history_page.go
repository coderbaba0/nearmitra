package ui

import (
	"encoding/json"
	"net/http"
	"strconv"

	"nearmitra-windows-app/internal/chat"
	"nearmitra-windows-app/internal/models"
)

type historyPageRequest struct {
	revision  string
	offset    int
	continued bool
}

type historyPageWire struct {
	Version    int                  `json:"version"`
	Status     string               `json:"status"`
	Revision   string               `json:"revision"`
	Offset     int                  `json:"offset"`
	NextOffset int                  `json:"next_offset"`
	Total      int                  `json:"total"`
	Rows       []models.ChatMessage `json:"rows"`
}

func parseHistoryPage(r *http.Request) (historyPageRequest, bool, error) {
	q := r.URL.Query()
	mode, present := q["chat_page"]
	if !present {
		return historyPageRequest{}, false, nil
	}
	request := historyPageRequest{}
	if len(mode) != 1 || mode[0] != "1" {
		return request, true, chat.ErrHistoryPage
	}
	if revisions, ok := q["chat_revision"]; ok {
		if len(revisions) != 1 || !validChatRevision(revisions[0]) {
			return request, true, chat.ErrHistoryPage
		}
		request.revision = revisions[0]
	}
	if offsets, ok := q["chat_offset"]; ok {
		request.continued = true
		if len(offsets) != 1 {
			return request, true, chat.ErrHistoryPage
		}
		n, err := strconv.Atoi(offsets[0])
		if err != nil || n <= 0 || strconv.Itoa(n) != offsets[0] || request.revision == "" {
			return request, true, chat.ErrHistoryPage
		}
		request.offset = n
	}
	return request, true, nil
}

// Continuations project cached history only: no repeated router, peer, model,
// discovery or hardware work for each page. Initial requests retain state data.
func (hs *HTTPServer) handleHistoryContinuation(w http.ResponseWriter, r *http.Request) bool {
	request, paged, err := parseHistoryPage(r)
	if !paged {
		return false
	}
	if err != nil {
		http.Error(w, chat.ErrHistoryPage.Error(), http.StatusBadRequest)
		return true
	}
	if !request.continued {
		return false
	}
	state := make(map[string]interface{})
	if err := hs.addPagedChatState(state, request); err != nil {
		http.Error(w, chat.ErrHistoryPage.Error(), http.StatusBadRequest)
		return true
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(state)
	return true
}

func (hs *HTTPServer) addPagedChatState(state map[string]interface{}, request historyPageRequest) error {
	page := hs.chatMgr.SnapshotPage(request.revision, request.offset)
	if page.RequestErr != nil {
		return page.RequestErr
	}
	status := "page"
	switch {
	case page.Err != nil:
		status = "unavailable"
	case page.Restart:
		status = "restart"
	case page.Unchanged:
		status = "unchanged"
	}
	state["chat_page"] = historyPageWire{1, status, page.Revision, page.Offset, page.NextOffset, page.Total, page.Messages}
	delete(state, "chat_messages") // Partial rows cannot masquerade as a full cache.
	delete(state, "chat_history_unchanged")
	state["chat_revision"] = page.Revision
	addChatHistoryHealth(state, page.Err)
	return nil
}
