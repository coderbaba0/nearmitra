package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/wan"
)

func queuedTextFixture(t *testing.T) (*HTTPServer, *pollFixtureStore, models.ChatMessage) {
	t.Helper()
	saved := models.ChatMessage{ID: "existing", PeerID: "saved-peer", PeerIP: "192.0.2.210", Mine: false, Text: "Earlier saved message", Kind: "text", At: time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC), Status: "Delivered"}
	data, err := json.Marshal([]models.ChatMessage{saved})
	if err != nil {
		t.Fatal(err)
	}
	store := &pollFixtureStore{data: data, result: localfile.WriteResult{Outcome: localfile.Committed}}
	hs := &HTTPServer{chatMgr: chat.NewHistoryWithStorage("never-accessed-queue.json", store)}
	msg := models.ChatMessage{ID: "new-queued", PeerID: saved.PeerID, PeerIP: saved.PeerIP, Sender: "This PC", Text: "Send after reconnect", Mine: true, Kind: "text", At: saved.At}
	return hs, store, msg
}

type queueWANFixture struct {
	wanRequestService
	state  *wan.WanState
	onRead func()
}

func (f *queueWANFixture) GetState() *wan.WanState {
	if f.onRead != nil {
		f.onRead()
	}
	return f.state
}

func queuedAttemptRequest(t *testing.T, hs *HTTPServer, msg models.ChatMessage, ctx context.Context) *httptest.ResponseRecorder {
	t.Helper()
	msg.Status = "Sending"
	body, err := json.Marshal(struct {
		models.ChatMessage
		QueueAttempt bool `json:"queue_attempt"`
	}{msg, true})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	hs.handleChatSend(w, httptest.NewRequest(http.MethodPost, "/api/chat/send", strings.NewReader(string(body))).WithContext(ctx))
	return w
}

func TestQueuedChatTextAttemptConcurrentServerClientsDispatchAtMostOnce(t *testing.T) {
	hs, store, msg := queuedTextFixture(t)
	msg.Status = "Queued"
	if err := hs.chatMgr.InsertQueuedText(msg); err != nil {
		t.Fatal(err)
	}
	msg, _ = hs.chatMgr.FindMessageByID(msg.ID)
	const clients = 32
	var providers atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	results := make(chan int, clients)
	for range clients {
		go func() {
			_, code, _ := hs.persistQueuedTextAttempt(context.Background(), msg, func(models.ChatMessage) error {
				if providers.Add(1) == 1 {
					close(entered)
				}
				<-release
				return nil
			})
			results <- code
		}()
	}
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("no queued attempt was admitted")
	}
	for range clients - 1 {
		if code := <-results; code != http.StatusConflict {
			t.Fatal("concurrent queued client was not denied", code)
		}
	}
	if providers.Load() != 1 {
		t.Fatal("more than one transport was admitted")
	}
	releaseOnce.Do(func() { close(release) })
	if code := <-results; code != http.StatusOK {
		t.Fatal("admitted queued attempt failed", code)
	}
	saved, _ := hs.chatMgr.FindMessageByID(msg.ID)
	if saved.Status != "Sent" || providers.Load() != 1 || store.writes != 3 {
		t.Fatal("queued delivery did not retain single admission and real final save")
	}
}

func TestQueuedChatTextAttemptWANClaimsBeforeAnyBrowserWire(t *testing.T) {
	hs, store, msg := queuedTextFixture(t)
	msg.IsWan, msg.PeerIP, msg.Status = true, "wan://"+msg.PeerID, "Queued"
	if err := hs.chatMgr.InsertQueuedText(msg); err != nil {
		t.Fatal(err)
	}
	hs.wanRequests = &queueWANFixture{state: &wan.WanState{InternetModeEnabled: true, TrustedDevices: []*wan.WanDevice{{ID: msg.PeerID}}}}
	const clients = 24
	var group sync.WaitGroup
	results := make(chan *httptest.ResponseRecorder, clients)
	for range clients {
		group.Add(1)
		go func() { defer group.Done(); results <- queuedAttemptRequest(t, hs, msg, context.Background()) }()
	}
	group.Wait()
	close(results)
	claimed := 0
	for w := range results {
		if w.Code == http.StatusOK {
			var value models.ChatMessage
			if json.Unmarshal(w.Body.Bytes(), &value) != nil || value.Status != "Sending" || value.ID != msg.ID {
				t.Fatal("WAN claim pretended to deliver bytes")
			}
			claimed++
		} else if w.Code != http.StatusConflict {
			t.Fatal("unexpected WAN claim result", w.Code)
		}
	}
	if claimed != 1 || store.writes != 2 || len(hs.transfers) != 0 {
		t.Fatal("WAN claim duplicated browser permission or manufactured transport")
	}
}

func TestQueuedChatTextAttemptStorageCancelAndRouteFences(t *testing.T) {
	hs, store, msg := queuedTextFixture(t)
	msg.Status = "Queued"
	if err := hs.chatMgr.InsertQueuedText(msg); err != nil {
		t.Fatal(err)
	}
	var providers int
	store.result = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("failed generated claim")}
	if _, code, err := hs.persistQueuedTextAttempt(context.Background(), msg, func(models.ChatMessage) error { providers++; return nil }); err == nil || code != http.StatusInternalServerError || providers != 0 {
		t.Fatal("failed claim save emitted transport", code, err)
	}
	hs, store, msg = queuedTextFixture(t)
	msg.Status = "Queued"
	if err := hs.chatMgr.InsertQueuedText(msg); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := hs.persistQueuedTextAttempt(ctx, msg, func(models.ChatMessage) error { providers++; return nil }); err == nil || providers != 0 || store.writes != 1 {
		t.Fatal("cancelled attempt claimed/emitted work")
	}
	if w := queuedAttemptRequest(t, hs, msg, context.Background()); w.Code != http.StatusServiceUnavailable || store.writes != 1 {
		t.Fatal("missing current Nearby owner consumed queue intent", w.Code)
	}
	msg.IsWan, msg.PeerIP, msg.ID = true, "wan://"+msg.PeerID, "wan-cancel"
	if err := hs.chatMgr.InsertQueuedText(msg); err != nil {
		t.Fatal(err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	hs.wanRequests = &queueWANFixture{state: &wan.WanState{InternetModeEnabled: true, TrustedDevices: []*wan.WanDevice{{ID: msg.PeerID}}}, onRead: cancel}
	if w := queuedAttemptRequest(t, hs, msg, ctx); w.Code != http.StatusInternalServerError || store.writes != 2 {
		t.Fatal("WAN retirement admitted a late queued claim", w.Code)
	}
}

func queueTextRequest(t *testing.T, hs *HTTPServer, msg models.ChatMessage, ctx context.Context) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(struct {
		models.ChatMessage
		QueueOnly bool `json:"queue_only"`
	}{msg, true})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/chat/send", strings.NewReader(string(body))).WithContext(ctx)
	w := httptest.NewRecorder()
	hs.handleChatSend(w, req)
	return w
}

func TestQueuedChatTextStoresOfflineIntentWithoutTransport(t *testing.T) {
	hs, store, msg := queuedTextFixture(t)
	w := queueTextRequest(t, hs, msg, context.Background())
	if w.Code != http.StatusOK || store.writes != 1 {
		t.Fatal("offline save failed", w.Code, store.writes)
	}
	var got models.ChatMessage
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || got.ID != msg.ID || got.PeerID != msg.PeerID || got.PeerIP != msg.PeerIP || got.Status != "Queued" {
		t.Fatal("response did not confirm the exact saved queue intent", w.Body.String())
	}
	// Nil discovery/transfer/configuration owners prove this is save-only.
	if hs.discovery != nil || hs.server != nil || len(hs.chatMgr.GetMessages()) != 2 || len(hs.transfers) != 0 {
		t.Fatal("queue requested runtime/transport work")
	}
	if w := queueTextRequest(t, hs, msg, context.Background()); w.Code != http.StatusConflict || store.writes != 1 {
		t.Fatal("duplicate queue request overwrote saved delivery state")
	}
}

func TestQueuedChatTextRejectsUncertainExistingMessageAndInvalidTargets(t *testing.T) {
	for _, status := range []string{"Queued", "Sending", "Sent", "Delivered", "Failed", "Delivery uncertain"} {
		t.Run(status, func(t *testing.T) {
			hs, store, msg := queuedTextFixture(t)
			original := msg
			original.Status = status
			if err := hs.chatMgr.AddMessage(original); err != nil {
				t.Fatal(err)
			}
			writes := store.writes
			if w := queueTextRequest(t, hs, msg, context.Background()); w.Code != http.StatusConflict || store.writes != writes {
				t.Fatal("queue could revive/overwrite an existing delivery", w.Code)
			}
		})
	}
	for _, id := range []string{"", "unknown", "192.0.2.210", "manual_192.0.2.210", "unknown_device_id", "wan://saved-peer", "saved-peer\n"} {
		t.Run("id-"+id, func(t *testing.T) {
			hs, store, msg := queuedTextFixture(t)
			msg.PeerID = id
			if w := queueTextRequest(t, hs, msg, context.Background()); w.Code != http.StatusConflict || store.writes != 0 {
				t.Fatal("unknown/address-only target stored", w.Code)
			}
		})
	}
}

func TestQueuedChatTextRejectsNontextAndRetainsFailedSave(t *testing.T) {
	for _, mutate := range []func(*models.ChatMessage){func(m *models.ChatMessage) { m.Mine = false }, func(m *models.ChatMessage) { m.IsAi = true }, func(m *models.ChatMessage) { m.Kind = "file" }, func(m *models.ChatMessage) { m.Kind = "folder" }, func(m *models.ChatMessage) { m.FilePath = "C:\\private\\payload" }, func(m *models.ChatMessage) { m.Attachment = map[string]any{"name": "payload"} }, func(m *models.ChatMessage) { m.Text = " " }, func(m *models.ChatMessage) { m.Text = strings.Repeat("a", 128*1024+1) }} {
		hs, store, msg := queuedTextFixture(t)
		mutate(&msg)
		if w := queueTextRequest(t, hs, msg, context.Background()); w.Code != http.StatusBadRequest || store.writes != 0 {
			t.Fatal("invalid queue payload changed saved history", w.Code)
		}
	}
	hs, store, msg := queuedTextFixture(t)
	store.result = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("generated failed save")}
	if w := queueTextRequest(t, hs, msg, context.Background()); w.Code != http.StatusInternalServerError || store.writes != 1 || len(hs.chatMgr.GetMessages()) != 1 {
		t.Fatal("failed queue save was reported/published as success", w.Code)
	}
}

func TestQueuedChatTextCancellationAndCachedIdentityFence(t *testing.T) {
	hs, store, msg := queuedTextFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if w := queueTextRequest(t, hs, msg, ctx); w.Code != http.StatusInternalServerError || store.writes != 0 {
		t.Fatal("cancelled queue wrote saved history")
	}
	peer := &models.Peer{ID: msg.PeerID, IP: msg.PeerIP, IsOnline: false}
	if !knownQueuedChatPeer(msg, []*models.Peer{peer}, nil, nil) {
		t.Fatal("cached offline exact identity rejected")
	}
	for _, peers := range [][]*models.Peer{{peer, peer}, {{ID: "replacement", IP: msg.PeerIP}}, {{ID: msg.PeerID, IP: "192.0.2.211"}}, {peer, {ID: "replacement", IP: msg.PeerIP}}} {
		if knownQueuedChatPeer(msg, peers, hs.chatMgr.GetMessages(), nil) {
			t.Fatal("ambiguous/stale cached target could receive queued intent")
		}
	}
	msg.IsWan, msg.PeerIP = true, "wan://saved-peer"
	if !knownQueuedChatPeer(msg, nil, nil, []*wan.WanDevice{{ID: msg.PeerID}}) || knownQueuedChatPeer(msg, nil, nil, []*wan.WanDevice{{ID: msg.PeerID}, {ID: msg.PeerID}}) {
		t.Fatal("saved WAN queue scope was not exact")
	}
	msg.PeerIP = "wan://other-peer"
	if knownQueuedChatPeer(msg, nil, nil, []*wan.WanDevice{{ID: msg.PeerID}}) {
		t.Fatal("WAN alias could redirect queued intent")
	}
}
