package ui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/network"
)

func ambiguityChatFixture(t *testing.T, messages []models.ChatMessage) (*HTTPServer, func()) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "seeded-history.json")
	seed, err := json.MarshalIndent(messages, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	// Seed persisted duplicates directly. AddMessage updates an existing ID and
	// cannot represent the imported/legacy ambiguity this regression exercises.
	if err := os.WriteFile(path, seed, 0600); err != nil {
		t.Fatal(err)
	}
	hs := &HTTPServer{chatMgr: chat.NewHistory(path), discovery: &network.DiscoveryService{}}
	before := hs.chatMgr.GetMessages()
	unchanged := func() {
		t.Helper()
		actual, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(actual, seed) {
			t.Error("read-only or rejected lookup rewrote the persisted history")
		}
		if !reflect.DeepEqual(hs.chatMgr.GetMessages(), before) {
			t.Error("read-only or rejected lookup appended/changed saved messages")
		}
	}
	t.Cleanup(unchanged)
	return hs, unchanged
}

func ambiguityAttachmentMessages(t *testing.T, identical bool) ([]models.ChatMessage, []byte, []byte) {
	t.Helper()
	dir := t.TempDir()
	first, second := []byte("TEMP_ATTACHMENT_A_ONLY_BYTES"), []byte("TEMP_ATTACHMENT_B_DISTINCT_BYTES")
	pathA, pathB := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	if err := os.WriteFile(pathA, first, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pathB, second, 0600); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	a := models.ChatMessage{ID: "shared-message-id", PeerID: "phone-a", PeerIP: "192.0.2.4", Sender: "Phone A", Kind: "file", FileName: "a.txt", FilePath: pathA, FileSize: int64(len(first)), At: at}
	b := models.ChatMessage{ID: a.ID, PeerID: "phone-b", PeerIP: "192.0.2.5", Sender: "Phone B", Kind: "file", FileName: "b.txt", FilePath: pathB, FileSize: int64(len(second)), At: at.Add(time.Second)}
	if identical {
		b = a
	}
	return []models.ChatMessage{a, b}, first, second
}

func TestChatLookupAmbiguityRejectsEveryDuplicateWithoutChoosingARecord(t *testing.T) {
	for _, identical := range []bool{false, true} {
		name := "different conversations and attachments"
		if identical {
			name = "identical duplicate records"
		}
		t.Run(name, func(t *testing.T) {
			messages, _, _ := ambiguityAttachmentMessages(t, identical)
			hs, unchanged := ambiguityChatFixture(t, messages)
			for i := 0; i < 3; i++ {
				message, found := hs.storedChatMessage(messages[0].ID)
				if found || !reflect.DeepEqual(message, models.ChatMessage{}) {
					t.Error("ambiguous saved ID selected a record instead of returning zero,false")
				}
			}
			unchanged()
		})
	}
}

func TestChatLookupAmbiguityAttachmentRouteReturnsNoCandidateBytes(t *testing.T) {
	for _, identical := range []bool{false, true} {
		name := "different records"
		if identical {
			name = "identical records"
		}
		t.Run(name, func(t *testing.T) {
			messages, first, second := ambiguityAttachmentMessages(t, identical)
			hs, unchanged := ambiguityChatFixture(t, messages)
			response := httptest.NewRecorder()
			hs.handleChatForwardFile(response, httptest.NewRequest(http.MethodGet, "/api/chat/forward-file?id="+url.QueryEscape(messages[0].ID), nil))
			if response.Code != http.StatusNotFound {
				t.Errorf("ambiguous attachment status=%d, want404", response.Code)
			}
			if bytes.Contains(response.Body.Bytes(), first) || bytes.Contains(response.Body.Bytes(), second) {
				t.Error("ambiguous attachment route returned one candidate's file contents")
			}
			unchanged()
		})
	}
}

func TestChatLookupAmbiguityForwardFailsBeforeRecipientOrTransfer(t *testing.T) {
	for _, identical := range []bool{false, true} {
		name := "different records"
		if identical {
			name = "identical records"
		}
		t.Run(name, func(t *testing.T) {
			messages, _, _ := ambiguityAttachmentMessages(t, identical)
			hs, unchanged := ambiguityChatFixture(t, messages)
			// Empty discovery cannot select a route or reach a transfer function.
			// The desired404 occurs before that later503 unavailable-recipient path.
			response := httptest.NewRecorder()
			hs.handleChatForward(response, httptest.NewRequest(http.MethodPost, "/api/chat/forward", strings.NewReader(`{"id":"shared-message-id","peer_id":"absent-recipient"}`)))
			if response.Code != http.StatusNotFound {
				t.Errorf("ambiguous forward status=%d, want404 before recipient lookup", response.Code)
			}
			unchanged()
		})
	}
}

func TestChatLookupAmbiguityPreservesUniqueMissingAndLegacyEmptyID(t *testing.T) {
	for _, tc := range []struct {
		name, requested string
		messages        []models.ChatMessage
		found           bool
	}{
		{name: "unique", requested: "unique", messages: []models.ChatMessage{{ID: "unique", PeerID: "phone-a", Text: "temporary test text"}}, found: true},
		{name: "missing", requested: "missing", messages: []models.ChatMessage{{ID: "unique", PeerID: "phone-a", Text: "temporary test text"}}},
		{name: "unique empty legacy ID", messages: []models.ChatMessage{{PeerID: "phone-a", Text: "temporary legacy text"}}, found: true},
		{name: "IDs remain exact case", requested: "Case-ID", messages: []models.ChatMessage{{ID: "Case-ID", PeerID: "phone-a"}, {ID: "case-id", PeerID: "phone-b"}}, found: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hs, unchanged := ambiguityChatFixture(t, tc.messages)
			message, found := hs.storedChatMessage(tc.requested)
			if found != tc.found {
				t.Fatalf("lookup found=%v want%v", found, tc.found)
			}
			if tc.found && !reflect.DeepEqual(message, tc.messages[0]) || !tc.found && !reflect.DeepEqual(message, models.ChatMessage{}) {
				t.Error("unique/missing lookup returned changed fields")
			}
			unchanged()
		})
	}
	// The real unique attachment handler still returns exactly its stored bytes.
	messages, first, _ := ambiguityAttachmentMessages(t, false)
	hs, unchanged := ambiguityChatFixture(t, messages[:1])
	response := httptest.NewRecorder()
	hs.handleChatForwardFile(response, httptest.NewRequest(http.MethodGet, "/api/chat/forward-file?id=shared-message-id", nil))
	if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), first) {
		t.Error("unique saved attachment stopped serving its original bytes")
	}
	missing := httptest.NewRecorder()
	hs.handleChatForwardFile(missing, httptest.NewRequest(http.MethodGet, "/api/chat/forward-file?id=missing", nil))
	if missing.Code != http.StatusNotFound || bytes.Contains(missing.Body.Bytes(), first) {
		t.Error("missing attachment route did not remain404 without bytes")
	}
	for _, tc := range []struct {
		id     string
		status int
	}{{"shared-message-id", http.StatusServiceUnavailable}, {"missing", http.StatusNotFound}} {
		forward := httptest.NewRecorder()
		body, _ := json.Marshal(map[string]string{"id": tc.id, "peer_id": "absent-recipient"})
		hs.handleChatForward(forward, httptest.NewRequest(http.MethodPost, "/api/chat/forward", bytes.NewReader(body)))
		if forward.Code != tc.status {
			t.Errorf("existing unique/missing forward status=%d want%d", forward.Code, tc.status)
		}
	}
	unchanged()
}
