package ui

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/internal/chat"
	"nearmitra-windows-app/internal/models"
)

// Exercise the exact cached projection consumed by /api/state. A response
// consumer may edit its result without changing the history owner or disk.
func TestChatAttachmentSnapshotDetachesStateProjection(t *testing.T) {
	for _, failed := range []bool{false, true} {
		name := "healthy"
		if failed {
			name = "last success after storage failure"
		}
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			hm := chat.NewHistory(path)
			at := time.Date(2026, 12, 8, 12, 30, 0, 123000000, time.UTC)
			attachment := map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{"label": "synthetic item", "weight": float64(0)},
					[]interface{}{false, nil},
				},
				"empty": []interface{}{},
				"null":  []interface{}(nil),
			}
			if err := hm.AddMessage(models.ChatMessage{
				ID: "projection-fixture", PeerID: "synthetic-peer", Text: "synthetic saved row",
				At: at, Mine: true, Kind: "file", Status: "Sent", Attachment: attachment,
			}); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if failed {
				unlock := shareDenyChat(t, path)
				err := hm.ClearAllChat()
				unlock()
				if err != chat.ErrHistoryStorage {
					t.Fatal("temporary storage failure did not preserve the unavailable cache")
				}
			}
			hs := &HTTPServer{chatMgr: hm}
			state := map[string]interface{}{"other": "untouched", "chat_history_error": "old diagnostic"}
			hs.addChatSnapshot(state)
			rows, ok := state["chat_messages"].([]models.ChatMessage)
			if !ok || len(rows) != 1 || !rows[0].At.Equal(at) || rows[0].Status != "Sent" || !reflect.DeepEqual(rows[0].Attachment, attachment) {
				t.Fatal("state projection changed the saved row, timestamp or attachment representation")
			}
			if failed {
				if len(state) != 3 || state["chat_history_error"] != chat.ErrHistoryStorage.Error() {
					t.Fatal("unavailable projection lost its redacted optional error")
				}
			} else if _, exists := state["chat_history_error"]; exists || len(state) != 2 {
				t.Fatal("healthy projection changed its existing response fields")
			}
			encoded, err := json.Marshal(state)
			if err != nil || bytes.Contains(encoded, []byte(path)) {
				t.Fatal("state projection disclosed a storage path or produced invalid JSON")
			}

			projected := rows[0].Attachment.(map[string]interface{})
			items := projected["items"].([]interface{})
			items[0].(map[string]interface{})["label"] = "projection-only change"
			items[1].([]interface{})[0] = true
			projected["extra"] = "not saved"
			rows[0].Text = "projection-only text"
			rows[0].At = at.Add(time.Hour)

			// Compare against saved bytes, not another retained in-memory graph
			// that could share the same mutation. This also preserves the legacy
			// JSON representation of typed nil and empty attachment values.
			got, health := hm.Snapshot()
			cached, err := json.MarshalIndent(got, "", "  ")
			if err != nil || !bytes.Equal(cached, before) || (failed && health != chat.ErrHistoryStorage) || (!failed && health != nil) {
				t.Fatal("editing an HTTP state projection mutated the history owner or its health")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, before) {
				t.Fatal("reading or editing a cached projection rewrote saved history")
			}
			hs.addChatSnapshot(state)
			repeated, err := json.MarshalIndent(state["chat_messages"], "", "  ")
			if err != nil || state["other"] != "untouched" || !bytes.Equal(repeated, before) {
				t.Fatal("a later state read retained response mutations or changed unrelated fields")
			}
		})
	}
}
