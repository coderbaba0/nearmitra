package chat

import (
	"errors"
	"sync"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

func TestInsertQueuedTextSerializesDuplicateIntentAndDeliveryUpdate(t *testing.T) {
	history, store := clearIDsFixture(t)
	msg := models.ChatMessage{ID: "new-intent", PeerID: "saved-peer", Mine: true, Kind: "text", Text: "Explicit queued intent", Status: "Queued"}
	const attempts = 32
	var group sync.WaitGroup
	results := make(chan error, attempts)
	for range attempts {
		group.Add(1)
		go func() { defer group.Done(); results <- history.InsertQueuedText(msg) }()
	}
	group.Wait()
	close(results)
	success, conflicts := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, ErrAmbiguousMessage) {
			conflicts++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflicts != attempts-1 || store.writes != 1 {
		t.Fatal("concurrent requests rewrote/duplicated a queue intent", success, conflicts, store.writes)
	}
	msg.Status = "Sent"
	if err := history.AddMessage(msg); err != nil {
		t.Fatal(err)
	}
	msg.Status = "Queued"
	if err := history.InsertQueuedText(msg); !errors.Is(err, ErrAmbiguousMessage) {
		t.Fatal("stale explicit queue request rewound delivery", err)
	}
	saved, ok := history.FindMessageByID(msg.ID)
	if !ok || saved.Status != "Sent" || store.writes != 2 {
		t.Fatal("sent status was overwritten by queued intent")
	}
}

func TestInsertQueuedTextFailedSaveDoesNotPublishOrBecomeRetryable(t *testing.T) {
	history, store := clearIDsFixture(t)
	before := len(history.GetMessages())
	store.fail = true
	msg := models.ChatMessage{ID: "not-saved", PeerID: "saved-peer", Mine: true, Kind: "text", Text: "Explicit intent", Status: "Queued"}
	if err := history.InsertQueuedText(msg); !errors.Is(err, ErrHistoryStorage) || len(history.GetMessages()) != before {
		t.Fatal("failed queue save entered the cached outbox", err)
	}
	for _, status := range []string{"Sending", "Sent", "Delivery uncertain"} {
		history, _ := clearIDsFixture(t)
		msg.Status = status
		if err := history.InsertQueuedText(msg); !errors.Is(err, ErrHistoryCandidate) {
			t.Fatal("non-Queued intent accepted", status, err)
		}
	}
}

func TestClaimQueuedTextAdmitsOnlyOneConcurrentAttemptAndRetainsExactPayload(t *testing.T) {
	history, store := clearIDsFixture(t)
	msg := models.ChatMessage{ID: "claim-intent", PeerID: "saved-peer", PeerIP: "192.0.2.3", Sender: "This PC", Mine: true, Kind: "text", Text: "Exact explicit intent", Status: "Queued", ReplyToID: "quote"}
	if err := history.InsertQueuedText(msg); err != nil {
		t.Fatal(err)
	}
	msg, _ = history.FindMessageByID(msg.ID)
	msg.PeerIP, msg.Status = "192.0.2.4", "Sending"
	const count = 32
	var group sync.WaitGroup
	results := make(chan error, count)
	for range count {
		group.Add(1)
		go func() { defer group.Done(); _, err := history.ClaimQueuedText(msg); results <- err }()
	}
	group.Wait()
	close(results)
	claimed := 0
	for err := range results {
		if err == nil {
			claimed++
		} else if !errors.Is(err, ErrHistorySelection) {
			t.Fatal(err)
		}
	}
	saved, _ := history.FindMessageByID(msg.ID)
	if claimed != 1 || saved.Status != "Sending" || saved.Text != msg.Text || saved.PeerIP != msg.PeerIP || store.writes != 2 {
		t.Fatal("concurrent clients acquired more than one saved attempt", claimed, store.writes)
	}
	for _, status := range []string{"Sending", "Sent", "Delivered", "Failed", "Delivery uncertain"} {
		saved.Status = status
		if err := history.AddMessage(saved); err != nil {
			t.Fatal(err)
		}
		if _, err := history.ClaimQueuedText(msg); !errors.Is(err, ErrHistorySelection) {
			t.Fatal("stale Queued frame revived a non-Queued attempt", status, err)
		}
	}
}

func TestClaimQueuedTextRejectsChangedIntentAndFailedClaimCommit(t *testing.T) {
	for _, mutate := range []func(*models.ChatMessage){func(m *models.ChatMessage) { m.Text = "different" }, func(m *models.ChatMessage) { m.PeerID = "other" }, func(m *models.ChatMessage) { m.Sender = "other" }, func(m *models.ChatMessage) { m.ReplyToID = "other" }, func(m *models.ChatMessage) { m.IsWan = true }, func(m *models.ChatMessage) { m.At = m.At.Add(1) }, func(m *models.ChatMessage) { m.FileName = "file" }} {
		history, store := clearIDsFixture(t)
		msg := models.ChatMessage{ID: "exact-claim", PeerID: "saved-peer", Mine: true, Kind: "text", Text: "Exact intent", Status: "Queued"}
		if err := history.InsertQueuedText(msg); err != nil {
			t.Fatal(err)
		}
		msg, _ = history.FindMessageByID(msg.ID)
		mutate(&msg)
		if _, err := history.ClaimQueuedText(msg); !errors.Is(err, ErrHistorySelection) || store.writes != 1 {
			t.Fatal("changed payload acquired queued delivery", err)
		}
	}
	history, store := clearIDsFixture(t)
	msg := models.ChatMessage{ID: "failed-claim", PeerID: "saved-peer", Mine: true, Kind: "text", Text: "Exact intent", Status: "Queued"}
	if err := history.InsertQueuedText(msg); err != nil {
		t.Fatal(err)
	}
	msg, _ = history.FindMessageByID(msg.ID)
	store.fail = true
	if _, err := history.ClaimQueuedText(msg); !errors.Is(err, ErrHistoryStorage) {
		t.Fatal("failed claim storage reported admission", err)
	}
	saved, _ := history.FindMessageByID(msg.ID)
	if saved.Status != "Queued" {
		t.Fatal("failed claim commit altered last successful saved state")
	}
}
