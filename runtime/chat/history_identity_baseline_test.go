package chat

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

// All data below is synthetic and stored only in t.TempDir. These tests retain
// the legacy schema and query compatibility while checking scoped mutation
// containment. Stored peer claims and address aliases are not authentication.
func historyIdentityBaseline(t *testing.T) (*HistoryManager, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history.json")
	return NewHistory(path), path
}

func historyIdentityBaselineMessage() models.ChatMessage {
	return models.ChatMessage{
		ID: "fixture-message", PeerID: "fixture-peer", PeerIP: "192.0.2.20", Sender: "Fixture",
		Text: "Synthetic message", Mine: true, At: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
		Kind: "text", Status: "Sending", ReplyToID: "fixture-parent", ReplyToSender: "Fixture peer",
		ReplyToText: "Synthetic quote", IsForwarded: true, Reaction: "remote-reaction", LocalReaction: "local-reaction",
	}
}

func TestHistoryIdentityBaselineLoadsLegacyJSONWithoutRewritingBytes(t *testing.T) {
	const original = `[
  {"id":"legacy-full","peer_id":"wan://fixture-peer","peer_ip":"192.0.2.20","sender":"Fixture","text":"Synthetic text","mine":false,"at":"2026-12-06T12:00:00Z","kind":"file","file_name":"fixture.txt","file_size":9223372036854775807,"file_path":"fixture-relative/fixture.txt","status":"Delivered","reply_to_id":"parent","reply_to_sender":"Other fixture","reply_to_text":"Synthetic quote","is_forwarded":true,"local_reaction":"local","reaction":"remote","is_ai":true,"is_wan":true,"attachment":{"fixture":"metadata","size":0}},
  {"id":"legacy-minimal"}
]
`
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	for load := 0; load < 2; load++ {
		history := NewHistory(path)
		messages := history.GetMessages()
		if len(messages) != 2 {
			t.Fatal("legacy array was discarded or changed during load")
		}
		full := messages[0]
		if full.ID != "legacy-full" || full.PeerID != "wan://fixture-peer" || full.PeerIP != "192.0.2.20" || full.Sender != "Fixture" || full.Text != "Synthetic text" || full.Mine || !full.At.Equal(time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)) || full.Kind != "file" || full.FileName != "fixture.txt" || full.FileSize != 9223372036854775807 || full.FilePath != "fixture-relative/fixture.txt" || full.Status != "Delivered" || full.ReplyToID != "parent" || full.ReplyToSender != "Other fixture" || full.ReplyToText != "Synthetic quote" || !full.IsForwarded || full.LocalReaction != "local" || full.Reaction != "remote" || !full.IsAi || !full.IsWan {
			t.Fatal("legacy field, integer width, source time or route/declaration value changed")
		}
		attachment, ok := full.Attachment.(map[string]interface{})
		if !ok || attachment["fixture"] != "metadata" || attachment["size"] != float64(0) {
			t.Fatal("legacy attachment metadata shape changed")
		}
		if !reflect.DeepEqual(messages[1], models.ChatMessage{ID: "legacy-minimal"}) {
			t.Fatal("missing legacy fields acquired invented identity, direction, time or status")
		}
		data, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(data, []byte(original)) {
			t.Fatal("loading or reading legacy history rewrote its bytes", err)
		}
	}
}

func TestHistoryIdentityBaselineStatusRefreshPreservesIndependentReactions(t *testing.T) {
	history, path := historyIdentityBaseline(t)
	original := historyIdentityBaselineMessage()
	original.Reaction, original.LocalReaction = "", ""
	if err := history.AddMessage(original); err != nil {
		t.Fatal(err)
	}
	if !history.SetPeerReaction(original.ID, "remote-new", original.PeerID) || !history.SetLocalReaction(original.ID, "local-new") {
		t.Fatal("fixture reactions were not recorded")
	}
	for _, status := range []string{"Sent", "Delivered", "Failed"} {
		update := original
		update.Status, update.Reaction, update.LocalReaction = status, "stale-remote", "stale-local"
		if err := history.AddMessage(update); err != nil {
			t.Fatal(err)
		}
		want := update
		want.Reaction, want.LocalReaction = "remote-new", "local-new"
		messages := NewHistory(path).GetMessages()
		if len(messages) != 1 || !reflect.DeepEqual(messages[0], want) || update.Reaction != "stale-remote" || update.LocalReaction != "stale-local" {
			t.Fatal("same-message status refresh appended a duplicate, changed caller input or discarded an independent reaction")
		}
	}
}

func TestHistoryIdentityBaselineCrossScopeIDsRemainSeparate(t *testing.T) {
	for _, test := range []struct {
		name     string
		change   func(*models.ChatMessage)
		separate bool
	}{
		{"different_peer", func(m *models.ChatMessage) { m.PeerID = "another-peer" }, true},
		{"different_direction", func(m *models.ChatMessage) { m.Mine = false }, true},
		{"different_AI_conversation", func(m *models.ChatMessage) { m.IsAi = true }, true},
		{"different_transport_flag", func(m *models.ChatMessage) { m.IsWan = true }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			history, path := historyIdentityBaseline(t)
			original := historyIdentityBaselineMessage()
			if err := history.AddMessage(original); err != nil {
				t.Fatal(err)
			}
			replacement := original
			test.change(&replacement)
			replacement.Text, replacement.Sender = "Synthetic conflicting message", "Other fixture"
			replacement.Reaction, replacement.LocalReaction = "replacement-remote", "replacement-local"
			if err := history.AddMessage(replacement); err != nil {
				t.Fatal(err)
			}
			want := []models.ChatMessage{original, replacement}
			if !test.separate {
				replacement.Reaction, replacement.LocalReaction = original.Reaction, original.LocalReaction
				want = []models.ChatMessage{replacement}
			}
			messages := NewHistory(path).GetMessages()
			if !reflect.DeepEqual(messages, want) {
				t.Fatal("different conversation, direction or AI context overwrote a row, or route metadata split it")
			}
		})
	}
}

func TestHistoryIdentityBaselineRouteRefreshDoesNotInferClaimAliases(t *testing.T) {
	for _, test := range []struct {
		name     string
		change   func(*models.ChatMessage)
		separate bool
	}{
		{"same_peer_new_address", func(m *models.ChatMessage) { m.PeerIP, m.IsWan = "192.0.2.21", true }, false},
		{"LAN_claim_to_cloud_alias", func(m *models.ChatMessage) { m.PeerID = "fixture-cloud-alias" }, true},
		{"WAN_to_LAN_retry", func(m *models.ChatMessage) { m.PeerID, m.PeerIP, m.IsWan = "fixture-peer", "192.0.2.21", false }, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			history, path := historyIdentityBaseline(t)
			original := historyIdentityBaselineMessage()
			if test.name == "WAN_to_LAN_retry" {
				original.PeerID, original.PeerIP, original.IsWan = "wan://fixture-peer", "wan://fixture-peer", true
			}
			if err := history.AddMessage(original); err != nil {
				t.Fatal(err)
			}
			update := original
			test.change(&update)
			update.Status = "Sent"
			if err := history.AddMessage(update); err != nil {
				t.Fatal(err)
			}
			messages := NewHistory(path).GetMessages()
			want := []models.ChatMessage{update}
			if test.separate {
				want = []models.ChatMessage{original, update}
			}
			if !reflect.DeepEqual(messages, want) {
				t.Fatal("route refresh split an exact conversation or matching ID inferred a different peer claim")
			}
		})
	}
}

func TestHistoryIdentityBaselineConversationQueriesUseExactLegacyAliasRules(t *testing.T) {
	history, _ := historyIdentityBaseline(t)
	for _, message := range []models.ChatMessage{
		{ID: "declared", PeerID: "fixture-peer", PeerIP: "192.0.2.20"},
		{ID: "legacy-address", PeerID: "192.0.2.20", PeerIP: "192.0.2.20"},
		{ID: "other-occupant", PeerID: "another-peer", PeerIP: "192.0.2.20"},
		{ID: "AI", PeerID: "fixture-peer", IsAi: true},
		{ID: "WAN-prefix", PeerID: "wan://fixture-peer", IsWan: true},
	} {
		if err := history.AddMessage(message); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		name, peer, route string
		AI                bool
		want              []string
	}{
		{"declared_context_excludes_address_alias", "fixture-peer", "192.0.2.20", false, []string{"declared"}},
		{"other_occupant_cannot_inherit_address_row", "another-peer", "192.0.2.20", false, []string{"other-occupant"}},
		{"no_route_alias", "fixture-peer", "", false, []string{"declared"}},
		{"AI_flag_separates_query", "fixture-peer", "192.0.2.20", true, []string{"AI"}},
		{"WAN_prefix_not_normalized", "wan://fixture-peer", "", false, []string{"WAN-prefix"}},
		{"unmatched_peer", "absent", "", false, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, message := range history.GetMessagesForPeer(test.peer, test.route, test.AI) {
				got = append(got, message.ID)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatal("legacy query implicitly normalized identity or changed its address/AI matching", got)
			}
		})
	}
}

func TestHistoryIdentityBaselineReactionScopeAndDuplicateIDLimits(t *testing.T) {
	const duplicateRows = `[{"id":"duplicate","peer_id":"first-peer","peer_ip":"192.0.2.20"},{"id":"duplicate","peer_id":"second-peer","peer_ip":"192.0.2.21"}]`
	for _, test := range []struct {
		name   string
		update func(*HistoryManager) bool
		first  string
		second string
		local  bool
	}{
		{"unrelated_peer_rejected", func(h *HistoryManager) bool { return h.SetPeerReaction("duplicate", "reaction", "unrelated") }, "", "", false},
		{"peer_scoped_second_row", func(h *HistoryManager) bool { return h.SetPeerReaction("duplicate", "reaction", "second-peer") }, "", "reaction", false},
		{"different_claim_cannot_inherit_address", func(h *HistoryManager) bool {
			return h.SetPeerReaction("duplicate", "reaction", "new-claim", "192.0.2.20")
		}, "", "", false},
		{"generic_ID_update_rejects_ambiguity", func(h *HistoryManager) bool { return h.AddReaction("duplicate", "reaction") }, "", "", false},
		{"local_ID_update_rejects_ambiguity", func(h *HistoryManager) bool { return h.SetLocalReaction("duplicate", "reaction") }, "", "", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "duplicate-fixture.json")
			if err := os.WriteFile(path, []byte(duplicateRows), 0600); err != nil {
				t.Fatal(err)
			}
			history := NewHistory(path)
			updated := test.update(history)
			if updated != (test.first != "" || test.second != "") {
				t.Fatal("reaction lookup result changed")
			}
			messages := NewHistory(path).GetMessages()
			if len(messages) != 2 || messages[0].PeerID != "first-peer" || messages[1].PeerID != "second-peer" {
				t.Fatal("reaction updated identity fields or removed a seeded legacy duplicate")
			}
			first, second := messages[0].Reaction, messages[1].Reaction
			if test.local {
				first, second = messages[0].LocalReaction, messages[1].LocalReaction
			}
			if first != test.first || second != test.second {
				t.Fatal("reaction crossed a legacy conversation or selected an ambiguous ID")
			}
		})
	}
}
