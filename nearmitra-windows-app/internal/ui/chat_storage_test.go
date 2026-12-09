package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/internal/chat"
	"nearmitra-windows-app/internal/models"
)

func TestChatBadHistoryGuardsActiveHandlers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	before := []byte(`[{"text":"fixture-private-history",`)
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	hs := &HTTPServer{chatMgr: chat.NewHistory(path)}
	// Nil discovery/config/providers are intentional: reaching a dialog,
	// routing, attachment storage or transport is an immediate regression.
	for _, tc := range []struct {
		name, method, body string
		handler            func(http.ResponseWriter, *http.Request)
	}{
		{"send", "POST", `{"mine":true}`, hs.handleChatSend},
		{"reaction", "POST", `{"msg_id":"m","target_ip":"invalid:route"}`, hs.handleChatReact},
		{"clear", "POST", `{}`, hs.handleChatClear},
		{"clear all", "POST", `{"clear_all":true}`, hs.handleChatClear},
		{"picker", "GET", ``, hs.handleSendFile},
		{"folder picker", "GET", ``, hs.handleSendFolder},
		{"folder archive", "GET", ``, hs.handleChatFolderArchive},
		{"upload", "POST", ``, hs.handleSendFileUpload},
		{"receive", "POST", ``, hs.handleChatReceiveFile},
		{"cache", "POST", ``, hs.handleChatCacheAttachment},
		{"forward", "POST", `{}`, hs.handleChatForward},
		{"forward bytes", "GET", ``, hs.handleChatForwardFile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.handler(w, httptest.NewRequest(tc.method, "/?ip=invalid:route", strings.NewReader(tc.body)))
			if w.Code != 500 || strings.TrimSpace(w.Body.String()) != chat.ErrHistoryStorage.Error() || strings.Contains(w.Body.String(), "fixture-private") {
				t.Fatal("unavailable history did not stop operation with a redacted failure")
			}
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, before) || len(hs.logs) != 0 {
				t.Fatal("failed operation rewrote history or announced success")
			}
		})
	}
}

func shareDenyChat(t *testing.T, path string) func() {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal("could not lock temporary fixture")
	}
	close := func() {
		if handle != windows.InvalidHandle {
			_ = windows.CloseHandle(handle)
			handle = windows.InvalidHandle
		}
	}
	t.Cleanup(close)
	return close
}

func storedChatFixture(t *testing.T) (*HTTPServer, string, []byte) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history.json")
	hm := chat.NewHistory(path)
	if err := hm.AddMessage(models.ChatMessage{ID: "m", PeerID: "p", Text: "synthetic saved history", Mine: true, Status: "Sent"}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	return &HTTPServer{chatMgr: hm}, path, before
}

func TestChatMutationWriteFailureDoesNotClaimSuccess(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		handler    func(*HTTPServer, http.ResponseWriter, *http.Request)
	}{
		{"clear", `{"peer_id":"p"}`, (*HTTPServer).handleChatClear},
		{"clear all", `{"clear_all":true}`, (*HTTPServer).handleChatClear},
		{"incoming reaction", `{"incoming":true,"peer_id":"p","msg_id":"m","emoji":"x"}`, (*HTTPServer).handleChatReact},
		{"outgoing reaction before transport", `{"msg_id":"m","emoji":"x","target_ip":"invalid:route"}`, (*HTTPServer).handleChatReact},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hs, path, before := storedChatFixture(t)
			old := hs.chatMgr.GetMessages()
			unlock := shareDenyChat(t, path)
			w := httptest.NewRecorder()
			tc.handler(hs, w, httptest.NewRequest("POST", "/", strings.NewReader(tc.body)))
			unlock()
			if w.Code != 500 || !reflect.DeepEqual(old, hs.chatMgr.GetMessages()) || hs.chatMgr.StorageError() != chat.ErrHistoryStorage || len(hs.logs) != 0 {
				t.Fatal("failed mutation published success or changed cached rows")
			}
			got, _ := os.ReadFile(path)
			if !bytes.Equal(got, before) {
				t.Fatal("sharing-denied fixture bytes changed")
			}
		})
	}
}

func TestChatSendPersistsBeforeProviderAndReportsFinalUncertainty(t *testing.T) {
	for _, phase := range []string{"initial failure", "final failure", "success", "network failure"} {
		t.Run(phase, func(t *testing.T) {
			hs, path, _ := storedChatFixture(t)
			msg := models.ChatMessage{ID: "new", PeerID: "p", Mine: true, Text: "fixture"}
			unlock := func() {}
			if phase == "initial failure" {
				unlock = shareDenyChat(t, path)
			}
			calls := 0
			_, status, err := hs.persistChatSend(msg, func(pending models.ChatMessage) error {
				calls++
				rows := hs.chatMgr.GetMessages()
				if len(rows) != 2 || rows[1].Status != "Sending" || pending.Status != "Sending" {
					t.Error("provider started before saved Sending record")
				}
				if phase == "final failure" {
					unlock = shareDenyChat(t, path)
				}
				if phase == "network failure" {
					return errors.New("synthetic transport failure")
				}
				return nil
			})
			unlock()
			if phase == "initial failure" {
				if calls != 0 || status != 500 || err != chat.ErrHistoryStorage || len(hs.chatMgr.GetMessages()) != 1 {
					t.Fatal("failed initial save reached provider")
				}
			} else if phase == "final failure" {
				if calls != 1 || status != 500 || err != chat.ErrHistoryStorage || hs.chatMgr.GetMessages()[1].Status != "Sending" {
					t.Fatal("final save failure claimed durable Sent or repeated provider")
				}
			} else if phase == "success" {
				if calls != 1 || status != 200 || err != nil || hs.chatMgr.GetMessages()[1].Status != "Sent" {
					t.Fatal("successful send compatibility failed")
				}
			} else if calls != 1 || status != 502 || err == nil || hs.chatMgr.GetMessages()[1].Status != "Queued" {
				t.Fatal("legacy transport failure behavior changed")
			}
		})
	}
}

func TestChatStateProjectsHealthWithoutProviders(t *testing.T) {
	hs, path, _ := storedChatFixture(t)
	state := map[string]interface{}{"other": "untouched"}
	hs.addChatSnapshot(state)
	if _, ok := state["chat_history_error"]; ok {
		t.Fatal("healthy state response contract gained error")
	}
	unlock := shareDenyChat(t, path)
	_ = hs.chatMgr.ClearAllChat()
	hs.addChatSnapshot(state)
	unlock()
	if state["chat_history_error"] != chat.ErrHistoryStorage.Error() || len(state["chat_messages"].([]models.ChatMessage)) != 1 || state["other"] != "untouched" {
		t.Fatal("state lost last-success rows or failed to expose unavailability")
	}
	encoded, err := json.Marshal(state)
	if err != nil || bytes.Contains(encoded, []byte(path)) {
		t.Fatal("state diagnostic disclosed path or invalid JSON")
	}
}

func TestChatWANCachePreservesPendingThenFinalizesWithoutAnotherUpload(t *testing.T) {
	for _, pending := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy default", true: "pre-send pending"}[pending], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			hs := &HTTPServer{chatMgr: chat.NewHistory(path)}
			msg := models.ChatMessage{ID: "file", PeerID: "phone", FileName: "fixture.bin", Kind: "file", FileSize: 5}
			want := "Sent"
			if pending {
				msg.Status = "Sending"
				want = "Sending"
			}
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			meta, _ := json.Marshal(msg)
			_ = form.WriteField("message", string(meta))
			part, _ := form.CreateFormFile("file", "fixture.bin")
			_, _ = part.Write([]byte("hello"))
			_ = form.Close()
			request := httptest.NewRequest("POST", "/api/chat/cache-attachment", &body)
			request.Header.Set("Content-Type", form.FormDataContentType())
			response := httptest.NewRecorder()
			hs.handleChatCacheAttachment(response, request)
			var saved models.ChatMessage
			if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &saved) != nil || saved.Status != want || !saved.IsWan || !saved.Mine {
				t.Fatal("cache response changed pending/legacy contract")
			}
			data, err := os.ReadFile(saved.FilePath)
			if err != nil || string(data) != "hello" {
				t.Fatal("cached fixture bytes changed")
			}
			saved.Status = "Sent"
			final, _ := json.Marshal(saved)
			w := httptest.NewRecorder()
			hs.handleChatSend(w, httptest.NewRequest("POST", "/api/chat/send", bytes.NewReader(final)))
			entries, _ := os.ReadDir(hs.chatMgr.AttachmentDirectory())
			if w.Code != 200 || len(entries) != 1 || len(hs.chatMgr.GetMessages()) != 1 || hs.chatMgr.GetMessages()[0].Status != "Sent" {
				t.Fatal("final metadata update repeated upload or lost saved row")
			}
		})
	}
}
