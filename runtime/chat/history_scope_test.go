package chat

import (
	"bytes"
	"os"
	"reflect"
	"sync"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

func TestHistoryMutationScopesCollidingIDsWithoutMovingReactions(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*models.ChatMessage)
	}{
		{"conversation", func(m *models.ChatMessage) { m.PeerID = "other-peer" }},
		{"direction", func(m *models.ChatMessage) { m.Mine = !m.Mine }},
		{"AI conversation", func(m *models.ChatMessage) { m.IsAi = !m.IsAi }},
	} {
		t.Run(test.name, func(t *testing.T) {
			history, path := historyIdentityBaseline(t)
			first := historyIdentityBaselineMessage()
			second := first
			test.change(&second)
			second.Text, second.Reaction, second.LocalReaction = "second", "other remote", "other local"
			for _, message := range []models.ChatMessage{first, second} {
				if err := history.AddMessage(message); err != nil {
					t.Fatal(err)
				}
			}
			refresh := second
			refresh.Status, refresh.Reaction, refresh.LocalReaction = "Delivered", "stale", "stale"
			if err := history.AddMessage(refresh); err != nil {
				t.Fatal(err)
			}
			second.Status = "Delivered"
			want := []models.ChatMessage{first, second}
			if got := NewHistory(path).GetMessages(); !reflect.DeepEqual(got, want) {
				t.Fatalf("colliding context overwrote another row or its reactions: %+v", got)
			}
			if _, ok := history.FindMessageByID(first.ID); ok {
				t.Fatal("ID-only lookup selected one of two contexts")
			}
		})
	}
}

func TestHistoryMutationRejectsAmbiguousRefreshWithoutChangingBytes(t *testing.T) {
	for _, seed := range []string{
		`[{"id":"m","peer_id":"a"},{"id":"m","peer_id":"a"}]`,
		`[{"id":"m","peer_id":"a"},{"id":"m","peer_id":"b"}]`,
	} {
		t.Run(seed, func(t *testing.T) {
			history, path := historyIdentityBaseline(t)
			if err := os.WriteFile(path, []byte(seed), 0600); err != nil {
				t.Fatal(err)
			}
			history.load()
			before := history.GetMessages()
			update := models.ChatMessage{ID: "m", Status: "Delivered"}
			if before[0].PeerID == before[1].PeerID {
				update.PeerID = before[0].PeerID
			}
			if err := history.AddMessage(update); err == nil {
				t.Fatal("ambiguous or unscoped status refresh was accepted")
			}
			assertHistoryUnchanged(t, history, path, before, []byte(seed))
		})
	}
}

func TestHistoryMutationAmbiguousReactionsDoNotChooseFirstRow(t *testing.T) {
	const seed = `[{"id":"m","peer_id":"a","mine":true},{"id":"m","peer_id":"a","mine":false}]`
	for _, test := range []struct {
		name   string
		update func(*HistoryManager) bool
	}{
		{"generic", func(h *HistoryManager) bool { return h.SetReaction("m", "x") }},
		{"legacy generic", func(h *HistoryManager) bool { return h.AddReaction("m", "x") }},
		{"local", func(h *HistoryManager) bool { return h.SetLocalReaction("m", "x") }},
		{"peer without direction", func(h *HistoryManager) bool { return h.SetPeerReaction("m", "x", "a") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			history, path := historyIdentityBaseline(t)
			if err := os.WriteFile(path, []byte(seed), 0600); err != nil {
				t.Fatal(err)
			}
			history.load()
			before := history.GetMessages()
			if test.update(history) {
				t.Fatal("reaction selected an ambiguous row")
			}
			assertHistoryUnchanged(t, history, path, before, []byte(seed))
		})
	}
}

func TestHistoryMutationConcurrentContextsRetainIndependentRows(t *testing.T) {
	history, path := historyIdentityBaseline(t)
	var wait sync.WaitGroup
	for _, peer := range []string{"a", "b"} {
		wait.Add(1)
		go func(peer string) {
			defer wait.Done()
			for n := 0; n < 20; n++ {
				if err := history.AddMessage(models.ChatMessage{ID: "same", PeerID: peer, Text: peer, Status: "Delivered"}); err != nil {
					t.Error(err)
				}
			}
		}(peer)
	}
	wait.Wait()
	rows := NewHistory(path).GetMessages()
	if len(rows) != 2 || rows[0].PeerID == rows[1].PeerID || rows[0].Text != rows[0].PeerID || rows[1].Text != rows[1].PeerID {
		t.Fatalf("concurrent contexts replaced or duplicated each other: %+v", rows)
	}
}

func TestHistoryMutationResolvedLocalReactionRetainsContextAfterCollision(t *testing.T) {
	history, path := historyIdentityBaseline(t)
	first := historyIdentityBaselineMessage()
	if err := history.AddMessage(first); err != nil {
		t.Fatal(err)
	}
	resolved, found := history.FindMessageByID(first.ID)
	if !found {
		t.Fatal("unique fixture missing")
	}
	other := first
	other.PeerID, other.Reaction, other.LocalReaction = "other", "other remote", "other local"
	if err := history.AddMessage(other); err != nil {
		t.Fatal(err)
	}
	if !history.SetLocalReactionForMessage(resolved, "selected local") {
		t.Fatal("previously resolved context was lost after an unrelated collision")
	}
	first.LocalReaction = "selected local"
	if got := NewHistory(path).GetMessages(); !reflect.DeepEqual(got, []models.ChatMessage{first, other}) {
		t.Fatalf("delayed local reaction selected another context: %+v", got)
	}
}

func TestHistoryMutationAddressOnlyLegacyContextsAndEmptyIDs(t *testing.T) {
	history, _ := historyIdentityBaseline(t)
	for _, message := range []models.ChatMessage{
		{ID: "same", PeerIP: "192.0.2.20", Text: "first"},
		{ID: "same", PeerIP: "192.0.2.21", Text: "second"},
		{ID: "same", PeerIP: "192.0.2.20", Text: "refreshed"},
		{PeerID: "a", Text: "no ID first"},
		{PeerID: "a", Text: "no ID second"},
	} {
		if err := history.AddMessage(message); err != nil {
			t.Fatal(err)
		}
	}
	rows := history.GetMessages()
	if len(rows) != 4 || rows[0].Text != "refreshed" || rows[1].Text != "second" || rows[2].Text != "no ID first" || rows[3].Text != "no ID second" {
		t.Fatalf("address-only context merged or empty IDs deduplicated: %+v", rows)
	}
}

func TestHistoryMutationDifferentClaimCannotAcquireAddressReaction(t *testing.T) {
	for _, peerID := range []string{"saved-peer", "192.0.2.20", ""} {
		t.Run(peerID, func(t *testing.T) {
			history, _ := historyIdentityBaseline(t)
			if err := history.AddMessage(models.ChatMessage{ID: "m", PeerID: peerID, PeerIP: "192.0.2.20"}); err != nil {
				t.Fatal(err)
			}
			before := history.GetMessages()
			if history.SetPeerReaction("m", "x", "replacement-peer", "192.0.2.20") || !reflect.DeepEqual(history.GetMessages(), before) {
				t.Fatal("different declared peer acquired a reaction through the saved route")
			}
			if !history.SetPeerReaction("m", "x", "192.0.2.20") {
				t.Fatal("unambiguous route-only legacy compatibility was lost")
			}
		})
	}
}

func assertHistoryUnchanged(t *testing.T, history *HistoryManager, path string, before []models.ChatMessage, content []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, content) || !reflect.DeepEqual(history.GetMessages(), before) {
		t.Fatalf("rejected mutation changed history: %v", err)
	}
}

func TestHistoryConversationSelectionDoesNotUseAnotherClaimsRouteOrName(t *testing.T) {
	rows := []models.ChatMessage{
		{ID: "selected", PeerID: "a", PeerIP: "192.0.2.20", Sender: "Same name"},
		{ID: "other", PeerID: "b", PeerIP: "192.0.2.20", Sender: "Same name"},
		{ID: "a", PeerID: "c", Sender: "Same name"},
		{ID: "address", PeerID: "192.0.2.20", PeerIP: "192.0.2.20"},
	}
	for _, operation := range []string{"read", "clear"} {
		t.Run(operation, func(t *testing.T) {
			history, path := historyIdentityBaseline(t)
			for _, row := range rows {
				if err := history.AddMessage(row); err != nil {
					t.Fatal(err)
				}
			}
			stored := NewHistory(path).GetMessages()
			if operation == "read" {
				if got := history.GetMessagesForPeer("a", "192.0.2.20", false); len(got) != 1 || got[0].ID != "selected" {
					t.Fatalf("route/name transferred another stored context: %+v", got)
				}
			} else {
				history.ClearChat("a", "192.0.2.20", "Same name")
				if got := NewHistory(path).GetMessages(); !reflect.DeepEqual(got, stored[1:]) {
					t.Fatalf("clear crossed conversation context: %+v", got)
				}
				history.ClearChat("", "", "Same name")
				if got := NewHistory(path).GetMessages(); !reflect.DeepEqual(got, stored[1:]) {
					t.Fatal("display name alone selected a conversation")
				}
			}
		})
	}
}
