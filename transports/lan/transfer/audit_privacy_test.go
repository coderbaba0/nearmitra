package transfer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

func TestTransferAuditPrivacyActivePaths(t *testing.T) {
	if os.Getenv("NEARMITRA_TRANSFER_AUDIT_CHILD") != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTransferAuditPrivacyActivePaths$", "-test.v")
		cmd.Env = append(os.Environ(), "NEARMITRA_TRANSFER_AUDIT_CHILD=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated audit fixture failed: %v\n%s", err, output)
		}
		return
	}
	// Discovery/configuration singletons must retain one owned profile until all
	// cases finish. No listener, physical peer, model or notification is started.
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	var captured bytes.Buffer
	output, flags, prefix := log.Writer(), log.Flags(), log.Prefix()
	log.SetOutput(&captured)
	log.SetFlags(0)
	log.SetPrefix("")
	defer func() { log.SetOutput(output); log.SetFlags(flags); log.SetPrefix(prefix) }()

	checkAudit := func(t *testing.T, outcome string) {
		t.Helper()
		text := captured.String()
		if strings.Contains(text, "PRIVATE") || strings.Contains(text, "forged-audit") || len(text) > 512 {
			t.Fatal("peer payload or unbounded data entered transfer diagnostics")
		}
		if !strings.Contains(text, "192.0.2.17:50000") || !strings.Contains(text, outcome) {
			t.Fatal("audit lost socket-derived route or bounded outcome evidence")
		}
	}
	wire := func(t *testing.T, header models.WireHeader, payload []byte) *receiveContextConn {
		t.Helper()
		encoded, err := json.Marshal(header)
		if err != nil {
			t.Fatal(err)
		}
		return &receiveContextConn{input: bytes.NewReader(append(append(encoded, '\n'), payload...))}
	}
	ack := func(t *testing.T, conn *receiveContextConn, status, id string) models.WireHeader {
		t.Helper()
		var value models.WireHeader
		if json.Unmarshal(conn.output.Bytes(), &value) != nil || value.Type != "delivery_ack" || value.Status != status || value.MsgID != id || !conn.closed {
			t.Fatal("diagnostic change altered delivery ACK or connection cleanup")
		}
		return value
	}

	t.Run("chat payload and failure ACK remain intact", func(t *testing.T) {
		captured.Reset()
		header := models.WireHeader{Type: "chat", SenderID: "audit-peer", Sender: "PRIVATE-sender\nforged-audit", MsgID: "PRIVATE-message-id", Message: "PRIVATE-chat-body", ReplyToText: "PRIVATE-reply", RequireAck: true}
		conn := wire(t, header, nil)
		calls := 0
		storageErr := errors.New("PRIVATE-callback-error")
		ts := &TransferServer{callbacks: TransferCallbacks{OnIncomingMessage: func(msg models.ChatMessage) error {
			calls++
			if msg.ID != header.MsgID || msg.Sender != header.Sender || msg.Text != header.Message || msg.ReplyToText != header.ReplyToText || msg.PeerID != header.SenderID {
				t.Error("audit redaction changed the actual chat payload")
			}
			return storageErr
		}}}
		ts.handleConnectionContext(context.Background(), conn)
		value := ack(t, conn, "failed", header.MsgID)
		if calls != 1 || value.Error != storageErr.Error() {
			t.Fatal("callback failure no longer reaches the existing ACK contract")
		}
		checkAudit(t, "operation=header_receive result=decoded")
	})

	t.Run("unknown packet type never becomes log content", func(t *testing.T) {
		captured.Reset()
		header := models.WireHeader{Type: "PRIVATE-type\nforged-audit" + strings.Repeat("x", 64*1024), SenderID: "audit-peer", Sender: "PRIVATE-sender", MsgID: "PRIVATE-id", Message: "PRIVATE-body"}
		conn := wire(t, header, nil)
		ts := &TransferServer{callbacks: TransferCallbacks{OnIncomingMessage: func(models.ChatMessage) error { t.Error("unknown packet dispatched chat"); return nil }}}
		ts.handleConnectionContext(context.Background(), conn)
		if conn.output.Len() != 0 || !conn.closed {
			t.Fatal("unknown packet unexpectedly received a response or retained its connection")
		}
		checkAudit(t, "operation=header_receive result=decoded")
	})

	t.Run("invalid JSON preserves route without body", func(t *testing.T) {
		captured.Reset()
		conn := &receiveContextConn{input: bytes.NewReader([]byte("{PRIVATE-invalid-header\n"))}
		(&TransferServer{}).handleConnectionContext(context.Background(), conn)
		if conn.output.Len() != 0 || !conn.closed {
			t.Fatal("invalid JSON changed its no-dispatch behavior")
		}
		checkAudit(t, "Invalid JSON header")
	})

	t.Run("file success preserves bytes and actual route", func(t *testing.T) {
		captured.Reset()
		dir := t.TempDir()
		if config.Get().SetSaveDirectory(dir) != nil {
			t.Fatal("cannot select synthetic receive directory")
		}
		payload := []byte("PRIVATE-file-content")
		header := models.WireHeader{Type: "file", SenderID: "audit-peer", Sender: "PRIVATE-sender", Name: "PRIVATE-success.txt", MsgID: "PRIVATE-file-id\nforged-audit", RequireAck: true, Size: int64(len(payload))}
		conn := wire(t, header, payload)
		var saved models.ChatMessage
		var final models.TransferProgress
		ts := &TransferServer{callbacks: TransferCallbacks{
			OnIncomingMessage:  func(msg models.ChatMessage) error { saved = msg; return nil },
			OnTransferProgress: func(p models.TransferProgress) { final = p },
		}}
		ts.handleConnectionContext(context.Background(), conn)
		ack(t, conn, "delivered", header.MsgID)
		data, err := os.ReadFile(saved.FilePath)
		if err != nil || !bytes.Equal(data, payload) || saved.FileName != header.Name || saved.ID != header.MsgID || !final.Complete || final.Active {
			t.Fatal("file storage/callback/progress changed during audit redaction")
		}
		checkAudit(t, "operation=file_receive local=192.0.2.1:43889 remote=192.0.2.17:50000 result=saved")
	})

	t.Run("archive failure details stay on existing error path", func(t *testing.T) {
		captured.Reset()
		dir := t.TempDir()
		if config.Get().SetSaveDirectory(dir) != nil {
			t.Fatal("cannot select synthetic receive directory")
		}
		payload := archive(t, "../PRIVATE-rejected-entry.txt", "PRIVATE-rejected-content")
		header := models.WireHeader{Type: "file", Folder: true, SenderID: "audit-peer", Sender: "PRIVATE-sender", Name: "PRIVATE-folder.zip", MsgID: "PRIVATE-failure-id", RequireAck: true, Size: int64(len(payload))}
		conn := wire(t, header, payload)
		var final models.TransferProgress
		ts := &TransferServer{callbacks: TransferCallbacks{
			OnIncomingMessage:  func(models.ChatMessage) error { t.Error("rejected archive reached history"); return nil },
			OnTransferProgress: func(p models.TransferProgress) { final = p },
		}}
		ts.handleConnectionContext(context.Background(), conn)
		value := ack(t, conn, "failed", header.MsgID)
		if !strings.Contains(value.Error, "PRIVATE-rejected-entry") || final.Error != value.Error || final.Complete || final.Active {
			t.Fatal("archive error/ACK/progress behavior was altered")
		}
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 0 {
			t.Fatal("failed archive left committed or staging data")
		}
		checkAudit(t, "operation=file_receive result=failed")
	})

	t.Run("cancelled run emits no success or ACK", func(t *testing.T) {
		captured.Reset()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		header := models.WireHeader{Type: "file", SenderID: "audit-peer", Sender: "PRIVATE-sender", Name: "PRIVATE-cancelled.txt", MsgID: "PRIVATE-cancelled-id", RequireAck: true, Size: 1}
		conn := wire(t, header, []byte("x"))
		var final models.TransferProgress
		ts := &TransferServer{callbacks: TransferCallbacks{
			OnIncomingMessage:  func(models.ChatMessage) error { t.Error("cancelled receive reached history"); return nil },
			OnTransferProgress: func(p models.TransferProgress) { final = p; cancel() },
		}}
		ts.handleConnectionContext(ctx, conn)
		if conn.output.Len() != 0 || !conn.closed || final.Complete || final.Active || final.Error != context.Canceled.Error() {
			t.Fatal("cancellation changed completion/ACK/lifecycle behavior")
		}
		checkAudit(t, "operation=file_receive result=failed")
	})
}
