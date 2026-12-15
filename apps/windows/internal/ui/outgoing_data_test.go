package ui

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/transfer"
)

type outgoingDataStore struct {
	data             []byte
	writes           int
	cancelAt, failAt int
	cancel           context.CancelFunc
	blockAt          int
	entered, release chan struct{}
}

func (s *outgoingDataStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{Exists: s.data != nil, Data: append([]byte(nil), s.data...)}, nil
}

func (s *outgoingDataStore) Write(data []byte) localfile.WriteResult {
	s.writes++
	if s.writes == s.cancelAt && s.cancel != nil {
		s.cancel()
	}
	if s.writes == s.blockAt {
		close(s.entered)
		<-s.release
	}
	if s.writes == s.failAt {
		return localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("private synthetic history failure")}
	}
	s.data = append(s.data[:0], data...)
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func outgoingDataHistory(t *testing.T, store *outgoingDataStore) *HTTPServer {
	t.Helper()
	return &HTTPServer{chatMgr: chat.NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)}
}

func TestOutgoingDataUIPersistenceClassifiesCancellationAndDelivery(t *testing.T) {
	for _, tc := range []struct {
		name, wantState string
		status          int
		cancelAt        int
		cancelInSend    bool
		sendErr         error
	}{
		{"success", "Sent", 200, 0, false, nil},
		{"ordinary dial failure", "Queued", 502, 0, false, errors.New("synthetic dial failure")},
		{"ordinary phase timeout", "Queued", 502, 0, false, context.DeadlineExceeded},
		{"not admitted", "Failed", 500, 0, false, errors.Join(transfer.ErrSendCancelled, errors.New("capacity occupied"))},
		{"uncertain write", "Delivery uncertain", 500, 0, false, errors.Join(transfer.ErrDeliveryUncertain, io.ErrUnexpectedEOF)},
		{"confirmed ACK cleanup failure", "Sent", 500, 0, false, errors.Join(transfer.ErrDeliveryConfirmed, transfer.ErrDeliveryUncertain, context.Canceled)},
		{"confirmed delivery marker", "Sent", 500, 0, false, transfer.ErrDeliveryConfirmed},
		{"cancel after initial save", "Failed", 500, 1, false, nil},
		{"cancel during provider failure", "Failed", 500, 0, true, context.Canceled},
		{"successful provider then cancel", "Sent", 500, 0, true, nil},
		{"cancel during final save", "Sent", 500, 2, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			store := &outgoingDataStore{cancelAt: tc.cancelAt, cancel: cancel}
			hs := outgoingDataHistory(t, store)
			calls := 0
			msg := models.ChatMessage{ID: "selected-message", PeerID: "selected-peer", Mine: true, Text: "synthetic"}
			result, status, err := hs.persistChatSendContext(ctx, msg, func(pending models.ChatMessage) error {
				calls++
				if rows := hs.chatMgr.GetMessages(); len(rows) != 1 || rows[0].Status != "Sending" || pending.Status != "Sending" {
					t.Error("provider started before committed Sending record")
				}
				if tc.cancelInSend {
					cancel()
				}
				return tc.sendErr
			})
			wantCalls := 1
			if tc.cancelAt == 1 {
				wantCalls = 0
			}
			if status != tc.status || calls != wantCalls || store.writes != 2 || result.Status != tc.wantState || (err == nil) != (tc.status == 200) {
				t.Fatalf("status=%d state=%q calls=%d writes=%d err=%v", status, result.Status, calls, store.writes, err)
			}
			var saved []models.ChatMessage
			if json.Unmarshal(store.data, &saved) != nil || len(saved) != 1 || saved[0].Status != tc.wantState || saved[0].ID != msg.ID || saved[0].PeerID != msg.PeerID {
				t.Fatal("saved observation does not match the selected send")
			}
			if tc.name == "not admitted" && errors.Is(err, context.Canceled) {
				t.Fatal("busy admission fabricated caller cancellation")
			}
		})
	}
}

func TestOutgoingDataUIForwardAndAttachmentFailureConvention(t *testing.T) {
	for _, sendErr := range []error{errors.New("ordinary transport failure"), errors.Join(transfer.ErrDeliveryUncertain, io.EOF), errors.Join(transfer.ErrSendCancelled, errors.New("runtime stopped"))} {
		store := &outgoingDataStore{}
		hs := outgoingDataHistory(t, store)
		result, status, err := hs.persistOutgoingSend(context.Background(), models.ChatMessage{ID: "attachment", PeerID: "peer", Kind: "file"}, "Failed", func(models.ChatMessage) error { return sendErr })
		wantState, wantStatus := "Failed", 502
		if transfer.IsSendCancellation(sendErr) || transfer.IsDeliveryUncertain(sendErr) {
			wantStatus = 500
		}
		if transfer.IsDeliveryUncertain(sendErr) {
			wantState = "Delivery uncertain"
		}
		if status != wantStatus || err != sendErr || result.Status != wantState {
			t.Fatal("forward/attachment failure or no-retry status changed", status, result.Status, err)
		}
	}
}

func TestOutgoingDataUIPreCancelledHasNoStoreOrProviderWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	hs := &HTTPServer{} // Nil store is deliberate: cancellation must be first.
	calls := 0
	if _, status, err := hs.persistChatSendContext(ctx, models.ChatMessage{}, func(models.ChatMessage) error { calls++; return nil }); status != 500 || !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal("cancelled send reached store/provider", status, err, calls)
	}
	if _, err := hs.sendChatAttachmentContext(ctx, "192.0.2.17", "must-not-open", false); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled attachment touched providers", err)
	}
	if _, status, err := hs.persistChatSendContext(nil, models.ChatMessage{}, func(models.ChatMessage) error { calls++; return nil }); status != 500 || err == nil || calls != 0 {
		t.Fatal("nil send context reached store/provider")
	}
	if _, err := hs.sendChatAttachmentContext(nil, "192.0.2.17", "must-not-open", false); err == nil {
		t.Fatal("nil attachment context reached providers")
	}
}

type outgoingBodyCounter struct{ reads int }

func (r *outgoingBodyCounter) Read([]byte) (int, error) { r.reads++; return 0, io.EOF }

func TestOutgoingDataUIActualHandlersRejectBeforeBodyOrPicker(t *testing.T) {
	for _, name := range []string{"text", "file", "folder", "forward", "forward-file", "archive"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			hs := &HTTPServer{} // No dialog, config, discovery or native provider.
			body := &outgoingBodyCounter{}
			r := httptest.NewRequest(http.MethodPost, "/", body).WithContext(ctx)
			w := httptest.NewRecorder()
			switch name {
			case "text":
				hs.handleChatSend(w, r)
			case "file":
				hs.handleSendFile(w, r)
			case "folder":
				hs.handleSendFolder(w, r)
			case "forward":
				hs.handleChatForward(w, r)
			case "forward-file":
				hs.handleChatForwardFile(w, r)
			case "archive":
				hs.handleChatFolderArchive(w, r)
			}
			if w.Code != 500 || !strings.Contains(w.Body.String(), context.Canceled.Error()) || body.reads != 0 {
				t.Fatal("cancelled handler reached body/picker/provider or claimed success", w.Code, body.reads)
			}
		})
	}
}

func TestOutgoingDataUIFailedAttemptAfterSuccessDoesNotReuseOutcome(t *testing.T) {
	store := &outgoingDataStore{}
	hs := outgoingDataHistory(t, store)
	msg := models.ChatMessage{ID: "first", PeerID: "peer", Mine: true}
	if _, status, err := hs.persistChatSendContext(context.Background(), msg, func(models.ChatMessage) error { return nil }); status != 200 || err != nil {
		t.Fatal("initial successful observation failed", status, err)
	}
	msg.ID = "second"
	if _, status, err := hs.persistChatSendContext(context.Background(), msg, func(models.ChatMessage) error { return errors.Join(transfer.ErrDeliveryUncertain, io.EOF) }); status != 500 || err == nil {
		t.Fatal("failed second observation reused success", status, err)
	}
	rows := hs.chatMgr.GetMessages()
	if len(rows) != 2 || rows[0].Status != "Sent" || rows[1].Status != "Delivery uncertain" || store.writes != 4 {
		t.Fatal("later failure relabeled earlier success or added retries", rows, store.writes)
	}
}

func TestOutgoingDataUICancelledFinalNativeSaveRemainsOwned(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &outgoingDataStore{blockAt: 2, entered: make(chan struct{}), release: make(chan struct{})}
	hs := outgoingDataHistory(t, store)
	done := make(chan int, 1)
	finished := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(store.release) }) }
	defer func() {
		unblock()
		select {
		case <-finished:
		case <-time.After(time.Second):
			t.Error("fixture cleanup did not join the final save")
		}
	}()
	go func() {
		defer close(finished)
		_, status, _ := hs.persistChatSendContext(ctx, models.ChatMessage{ID: "owned", PeerID: "peer"}, func(models.ChatMessage) error { return nil })
		done <- status
	}()
	select {
	case <-store.entered:
	case <-time.After(time.Second):
		t.Fatal("final save did not enter")
	}
	cancel()
	select {
	case <-done:
		t.Fatal("caller cancellation detached the native history save")
	case <-time.After(15 * time.Millisecond):
	}
	unblock()
	select {
	case status := <-done:
		if status != 500 || hs.chatMgr.GetMessages()[0].Status != "Sent" {
			t.Fatal("successful send became retryable after final save cancellation", status)
		}
	case <-time.After(time.Second):
		t.Fatal("owned final save never completed")
	}
}

func TestOutgoingDataUIFinalSaveFailurePreventsRetryableResponse(t *testing.T) {
	store := &outgoingDataStore{failAt: 2}
	hs := outgoingDataHistory(t, store)
	calls := 0
	_, status, err := hs.persistChatSendContext(context.Background(), models.ChatMessage{ID: "saved", PeerID: "peer"}, func(models.ChatMessage) error { calls++; return nil })
	if status != 500 || err != chat.ErrHistoryStorage || calls != 1 || store.writes != 2 || hs.chatMgr.GetMessages()[0].Status != "Sending" {
		t.Fatal("final save failure claimed durable Sent or retried provider", status, err, calls)
	}
}
