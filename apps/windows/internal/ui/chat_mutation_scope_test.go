package ui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

func TestChatReactionAmbiguityRejectedBeforeTransport(t *testing.T) {
	hs, unchanged := ambiguityChatFixture(t, []models.ChatMessage{
		{ID: "same", PeerID: "first"},
		{ID: "same", PeerID: "second"},
	})
	// This malformed route would produce502 if the transfer path were reached.
	// No listener, DNS lookup or physical peer is used by this regression.
	response := httptest.NewRecorder()
	hs.handleChatReact(response, httptest.NewRequest(http.MethodPost, "/api/chat/react", strings.NewReader(`{"msg_id":"same","emoji":"x","target_ip":"invalid:route"}`)))
	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "ambiguous") {
		t.Fatalf("ambiguous reaction reached transfer or selected a row: %d %s", response.Code, response.Body.String())
	}
	unchanged()
}

func TestChatIncomingReactionRequiresOnePeerContext(t *testing.T) {
	for _, test := range []struct {
		name    string
		rows    []models.ChatMessage
		peer    string
		code    int
		updated int
	}{
		{"different peers", []models.ChatMessage{{ID: "m", PeerID: "a"}, {ID: "m", PeerID: "b"}}, "b", http.StatusOK, 1},
		{"same peer both directions", []models.ChatMessage{{ID: "m", PeerID: "a", Mine: true}, {ID: "m", PeerID: "a"}}, "a", http.StatusNotFound, -1},
		{"different peer claim", []models.ChatMessage{{ID: "m", PeerID: "a", PeerIP: "192.0.2.20"}}, "b", http.StatusNotFound, -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			hs := isolatedChatServer(t)
			for _, row := range test.rows {
				if err := hs.chatMgr.AddMessage(row); err != nil {
					t.Fatal(err)
				}
			}
			before := hs.chatMgr.GetMessages()
			body, _ := json.Marshal(map[string]interface{}{"msg_id": "m", "emoji": "x", "incoming": true, "peer_id": test.peer})
			response := httptest.NewRecorder()
			hs.handleChatReact(response, httptest.NewRequest(http.MethodPost, "/api/chat/react", bytes.NewReader(body)))
			if response.Code != test.code {
				t.Fatalf("status=%d want%d: %s", response.Code, test.code, response.Body.String())
			}
			if test.updated >= 0 {
				before[test.updated].Reaction = "x"
			}
			if got := hs.chatMgr.GetMessages(); !reflect.DeepEqual(got, before) {
				t.Fatalf("reaction mutated another context: %+v", got)
			}
		})
	}
}

func TestChatSavedWANMessagesRefreshOnlyTheirConversation(t *testing.T) {
	hs := isolatedChatServer(t)
	for _, message := range []models.ChatMessage{
		{ID: "same", PeerID: "phone-a", PeerIP: "192.0.2.20", Text: "a", IsWan: true, Status: "Delivered"},
		{ID: "same", PeerID: "phone-b", Text: "b", IsWan: true, Status: "Delivered"},
		{ID: "same", PeerID: "phone-a", PeerIP: "192.0.2.21", Text: "a refreshed", Status: "Delivered"},
	} {
		body, _ := json.Marshal(message)
		response := httptest.NewRecorder()
		hs.handleChatSend(response, httptest.NewRequest(http.MethodPost, "/api/chat/send", bytes.NewReader(body)))
		if response.Code != http.StatusOK {
			t.Fatalf("cached WAN message failed: %d %s", response.Code, response.Body.String())
		}
	}
	rows := hs.chatMgr.GetMessages()
	if len(rows) != 2 || rows[0].PeerID != "phone-a" || rows[0].PeerIP != "192.0.2.21" || rows[0].IsWan || rows[0].Text != "a refreshed" || rows[1].PeerID != "phone-b" || rows[1].Text != "b" {
		t.Fatalf("actual cached message path lost context or route refresh: %+v", rows)
	}
}

func TestChatLocalReactionUniqueIDStillWorks(t *testing.T) {
	hs := isolatedChatServer(t)
	message := models.ChatMessage{ID: "m", PeerID: "phone", Mine: true, Reaction: "remote"}
	if err := hs.chatMgr.AddMessage(message); err != nil {
		t.Fatal(err)
	}
	message = hs.chatMgr.GetMessages()[0]
	response := httptest.NewRecorder()
	hs.handleChatReact(response, httptest.NewRequest(http.MethodPost, "/api/chat/react", strings.NewReader(`{"msg_id":"m","emoji":"local"}`)))
	if response.Code != http.StatusOK {
		t.Fatalf("unique local reaction failed: %d %s", response.Code, response.Body.String())
	}
	message.LocalReaction = "local"
	if got := hs.chatMgr.GetMessages(); len(got) != 1 || !reflect.DeepEqual(got[0], message) {
		t.Fatalf("unique local reaction changed saved context: %+v", got)
	}
}
