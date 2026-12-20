package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

func notificationFixture(t *testing.T, rows []models.ChatMessage) (*HistoryManager, *historyRepositoryStore) {
	t.Helper()
	body, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	return pollStore(t, body, true)
}

func notificationRow(i int) models.ChatMessage {
	return models.ChatMessage{ID: fmt.Sprintf("incoming-%03d", i), PeerID: "peer", PeerIP: "192.0.2.1", Sender: "Device", At: time.Date(2026, 12, 17, 1, 0, i, 0, time.UTC)}
}

func TestNotificationSnapshotNewestIncomingBeyondHistoryFirstPage(t *testing.T) {
	var rows []models.ChatMessage
	for i := 0; i < 260; i++ {
		row := notificationRow(i)
		row.Text = "private message body"
		rows = append(rows, row)
	}
	outgoing, ai := notificationRow(260), notificationRow(261)
	outgoing.Mine, ai.IsAi = true, true
	rows = append(rows, outgoing, ai)
	history, store := notificationFixture(t, rows)
	if first := history.SnapshotPage("", 0); len(first.Messages) != HistoryPageRows || first.Messages[len(first.Messages)-1].ID != "incoming-127" {
		t.Fatal("fixture no longer exercises the oldest-first partial page")
	}
	snapshot := history.NotificationSnapshot("")
	if snapshot.Err != nil || snapshot.Unchanged || !snapshot.Truncated || len(snapshot.Rows) != NotificationRows || snapshot.Revision != history.pollRevision {
		t.Fatal("recent metadata lost its bound, revision or truncation status")
	}
	for i, row := range snapshot.Rows {
		if row.ID != fmt.Sprintf("incoming-%03d", i+196) {
			t.Fatal("recent rows did not retain stored oldest-to-newest order")
		}
	}
	snapshot.Rows[0].Sender = "response-only change"
	if again := history.NotificationSnapshot(""); again.Rows[0].Sender != "Device" || store.reads != 1 || store.writes != 0 {
		t.Fatal("projection mutated history or accessed persistent storage")
	}
}

func TestNotificationSnapshotOmitsPrivateGraphsAndKeepsExactBoundedIdentity(t *testing.T) {
	row := notificationRow(1)
	row.Text, row.FileName, row.FilePath = "PRIVATE-TEXT", "PRIVATE-FILE", "PRIVATE-PATH"
	row.Attachment = map[string]interface{}{"private": "PRIVATE-ATTACHMENT"}
	history, store := notificationFixture(t, []models.ChatMessage{row})
	// An arbitrary/cyclic legacy attachment must never be cloned or marshalled
	// by this projection, even when the content revision does not match.
	cycle := map[string]interface{}{}
	cycle["cycle"] = cycle
	history.messages[0].Attachment = cycle
	got := history.NotificationSnapshot("")
	body, err := json.Marshal(got.Rows)
	if err != nil || strings.Contains(string(body), "PRIVATE") {
		t.Fatal("notification metadata traversed or exposed a private payload")
	}
	var wire []map[string]interface{}
	if json.Unmarshal(body, &wire) != nil || len(wire) != 1 || len(wire[0]) != 6 || wire[0]["is_wan"] != false || wire[0]["id"] != row.ID {
		t.Fatal("projection includes fields beyond its six metadata values")
	}
	if store.reads != 1 || store.writes != 0 {
		t.Fatal("metadata projection queried storage")
	}
	for _, field := range []string{"ID", "PeerID", "PeerIP"} {
		t.Run(field, func(t *testing.T) {
			invalid := notificationRow(2)
			switch field {
			case "ID":
				invalid.ID = strings.Repeat("x", 257)
			case "PeerID":
				invalid.PeerID = strings.Repeat("x", 257)
			case "PeerIP":
				invalid.PeerIP = strings.Repeat("x", 129)
			}
			history := &HistoryManager{messages: []models.ChatMessage{row, invalid}}
			got := history.NotificationSnapshot("")
			if len(got.Rows) != 1 || got.Rows[0].ID != row.ID || !got.Truncated {
				t.Fatal("oversized identity was truncated into a different target")
			}
		})
	}
}

func TestNotificationSnapshotBoundsUTF8LabelsWithoutChangingIdentity(t *testing.T) {
	for _, tc := range []struct{ name, sender, want string }{
		{"ASCII", strings.Repeat("x", 200), strings.Repeat("x", 128)},
		{"complete rune", strings.Repeat("x", 125) + "界tail", strings.Repeat("x", 125) + "界"},
		{"split rune", strings.Repeat("x", 127) + "界", strings.Repeat("x", 127)},
		{"invalid label", "label\xff", "label"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := notificationRow(1)
			row.ID, row.Sender = strings.Repeat("界", 85), tc.sender
			history := &HistoryManager{messages: []models.ChatMessage{row}}
			got := history.NotificationSnapshot("")
			if len(got.Rows) != 1 || got.Rows[0].ID != row.ID || got.Rows[0].Sender != tc.want || !utf8.ValidString(got.Rows[0].Sender) || len(got.Rows[0].Sender) > 128 || !got.Truncated {
				t.Fatal("label projection broke UTF8 bounds or exact identity")
			}
		})
	}
	for _, row := range []models.ChatMessage{{ID: ""}, {ID: "missing-peer"}, {ID: "bad\xff", PeerID: "peer"}, {ID: "id", PeerID: "bad\xff"}} {
		history := &HistoryManager{messages: []models.ChatMessage{row}}
		if got := history.NotificationSnapshot(""); len(got.Rows) != 0 || !got.Truncated {
			t.Fatal("invalid or unaddressable identity entered notifications")
		}
	}
}

func TestNotificationSnapshotConditionalHasConstantAllocationAndNoProviderWork(t *testing.T) {
	for _, count := range []int{1, 20000} {
		rows := make([]models.ChatMessage, count)
		for i := range rows {
			rows[i] = notificationRow(i)
		}
		history := &HistoryManager{messages: rows, pollRevision: emptyHistoryContentRevision}
		if allocs := testing.AllocsPerRun(20, func() {
			got := history.NotificationSnapshot(emptyHistoryContentRevision)
			if !got.Unchanged || got.Rows != nil || got.Truncated || got.Revision != emptyHistoryContentRevision || got.Err != nil {
				t.Fatal("matching metadata revision scanned or returned another page")
			}
		}); allocs != 0 {
			t.Fatal("matching metadata revision allocates history-dependent data")
		}
	}
	history, store := notificationFixture(t, []models.ChatMessage{notificationRow(1)})
	revision := history.NotificationSnapshot("").Revision
	for range 20 {
		history.NotificationSnapshot(revision)
	}
	if store.reads != 1 || store.writes != 0 {
		t.Fatal("conditional observation performed storage work")
	}
}

func TestNotificationSnapshotFailureNeverPublishesStaleRows(t *testing.T) {
	for _, outcome := range []localfile.WriteResult{
		{Outcome: localfile.NotCommitted, Err: errors.New("PRIVATE-store-error")},
		{Outcome: localfile.RecoveryRequired, Err: errors.New("PRIVATE-store-error")},
		{Outcome: localfile.Committed, Warning: errors.New("PRIVATE-cleanup-warning")},
	} {
		history, store := notificationFixture(t, []models.ChatMessage{notificationRow(1)})
		before := history.NotificationSnapshot("")
		store.writeResult = outcome
		_ = history.AddMessage(notificationRow(2))
		for _, revision := range []string{"", before.Revision, history.pollRevision} {
			got := history.NotificationSnapshot(revision)
			if got.Err == nil || got.Rows != nil || got.Revision != "" || got.Unchanged || got.Truncated {
				t.Fatal("unhealthy cache was reported as a fresh/unchanged notification page")
			}
		}
		if store.reads != 1 || store.writes != 1 {
			t.Fatal("failed projection retried storage")
		}
	}
	var absent *HistoryManager
	if got := absent.NotificationSnapshot(""); got.Err != ErrHistoryStorage || got.Rows != nil || got.Revision != "" {
		t.Fatal("nil owner fabricated available metadata")
	}
}

func TestNotificationSnapshotCommittedUpdatesAndHealthyRestart(t *testing.T) {
	history, store := notificationFixture(t, []models.ChatMessage{})
	empty := history.NotificationSnapshot("")
	if empty.Rows == nil || len(empty.Rows) != 0 || empty.Truncated || empty.Err != nil {
		t.Fatal("healthy empty observation must be an explicit empty array")
	}
	if err := history.AddMessage(notificationRow(1)); err != nil {
		t.Fatal(err)
	}
	changed := history.NotificationSnapshot(empty.Revision)
	if changed.Unchanged || len(changed.Rows) != 1 || changed.Revision == empty.Revision || changed.Revision != pollDigest(store.payload) {
		t.Fatal("committed message did not change coherent metadata/revision")
	}
	restarted, reloaded := pollStore(t, store.payload, true)
	if got := restarted.NotificationSnapshot(changed.Revision); !got.Unchanged || got.Rows != nil || reloaded.reads != 1 || reloaded.writes != 0 {
		t.Fatal("identical healthy restart lost conditional cache semantics")
	}
	if err := history.ClearAllChat(); err != nil {
		t.Fatal(err)
	}
	if got := history.NotificationSnapshot(changed.Revision); got.Unchanged || got.Rows == nil || len(got.Rows) != 0 || got.Err != nil {
		t.Fatal("committed clear retained stale notification candidates")
	}
}

func TestNotificationSnapshotConcurrentCommitUsesOneCacheLock(t *testing.T) {
	history, _ := notificationFixture(t, []models.ChatMessage{})
	var group sync.WaitGroup
	group.Add(1)
	go func() {
		defer group.Done()
		for i := 0; i < 30; i++ {
			if err := history.AddMessage(notificationRow(i)); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	for range 100 {
		got := history.NotificationSnapshot("")
		if got.Err != nil || len(got.Revision) != 64 || len(got.Rows) > NotificationRows {
			t.Error("concurrent projection lost a coherent available revision")
		}
		for i, row := range got.Rows {
			if row.ID != fmt.Sprintf("incoming-%03d", i) {
				t.Error("projection mixed rows from different committed candidates")
			}
		}
	}
	group.Wait()
}
