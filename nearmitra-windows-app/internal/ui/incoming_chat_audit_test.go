package ui

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/internal/chat"
	"nearmitra-windows-app/internal/models"
)

func TestIncomingChatAuditKeepsPayloadOnlyInHistory(t *testing.T) {
	for _, kind := range []string{"text", "file", "folder"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			hs := &HTTPServer{chatMgr: chat.NewHistory(path)}
			// No tray or configuration: the actual callback must not activate
			// a notification, provider or network service in this test.
			al := &AppLauncher{httpServer: hs, chatMgr: hs.chatMgr}
			msg := models.ChatMessage{
				ID: "private-message-id", PeerID: "private-peer-id", PeerIP: "192.0.2.17",
				Sender: "private-sender\nforged-log-entry", Text: "private-message-body", Kind: kind,
				At: time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC), Status: "Delivered",
				ReplyToID: "private-reply-id", ReplyToSender: "private-reply-sender", ReplyToText: "private-reply-body",
				FileName: "private-file-name", FilePath: "private-file-path", FileSize: 17,
				Attachment: map[string]interface{}{"source": "private-attachment"},
			}
			if err := al.receiveIncomingChat(msg); err != nil {
				t.Fatal("valid message was not saved")
			}
			// Read through a fresh owner to verify persistence as well as RAM.
			rows, err := chat.NewHistory(path).Snapshot()
			if err != nil || len(rows) != 1 || !reflect.DeepEqual(rows[0], msg) {
				t.Fatal("audit redaction changed the stored chat payload")
			}
			if len(hs.logs) != 1 || !strings.HasSuffix(hs.logs[0], "[CHAT] Incoming message saved.") || strings.Count(hs.logs[0], "\n") != 0 {
				t.Fatal("incoming message audit must contain only the static outcome")
			}
			for _, forbidden := range []string{"private-", "192.0.2.17", "forged-log-entry"} {
				if strings.Contains(hs.logs[0], forbidden) {
					t.Fatal("chat payload entered Activity Logs")
				}
			}
		})
	}
}

func TestIncomingChatAuditHasNoSuccessOnStorageFailure(t *testing.T) {
	for _, mode := range []string{"corrupt load", "failed write after success"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			if mode == "corrupt load" {
				if err := os.WriteFile(path, []byte(`[{"text":"private-broken-history",`), 0600); err != nil {
					t.Fatal(err)
				}
			}
			hs := &HTTPServer{chatMgr: chat.NewHistory(path)}
			al := &AppLauncher{httpServer: hs, chatMgr: hs.chatMgr}
			if mode == "failed write after success" {
				if err := al.receiveIncomingChat(models.ChatMessage{ID: "first", PeerID: "peer", Text: "private-first-message"}); err != nil {
					t.Fatal("initial save failed")
				}
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			beforeLogs := append([]string(nil), hs.logs...)
			var release func()
			if mode == "failed write after success" {
				release = shareDenyChat(t, path)
			}
			for i := 0; i < 2; i++ {
				err = al.receiveIncomingChat(models.ChatMessage{ID: "second", PeerID: "private-peer", Sender: "private-sender", Text: "private-new-message"})
				if !errors.Is(err, chat.ErrHistoryStorage) || err.Error() != chat.ErrHistoryStorage.Error() {
					t.Fatal("storage failure did not reach the transfer caller unchanged")
				}
				if !reflect.DeepEqual(beforeLogs, hs.logs) {
					t.Fatal("failed save announced a successful incoming message")
				}
			}
			if release != nil {
				release()
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("failed incoming save changed the protected fixture")
			}
		})
	}
}

func TestIncomingChatAuditPreservesCandidateError(t *testing.T) {
	hs := &HTTPServer{chatMgr: chat.NewHistory(filepath.Join(t.TempDir(), "history.json"))}
	al := &AppLauncher{httpServer: hs, chatMgr: hs.chatMgr}
	err := al.receiveIncomingChat(models.ChatMessage{ID: "bad", Attachment: func() {}})
	if !errors.Is(err, chat.ErrHistoryCandidate) || len(hs.logs) != 0 {
		t.Fatal("unsupported candidate produced success or lost its existing error")
	}
	if err := al.receiveIncomingChat(models.ChatMessage{ID: "good", Text: "private-valid-message"}); err != nil || len(hs.logs) != 1 {
		t.Fatal("candidate error incorrectly disabled later valid messages")
	}
}
