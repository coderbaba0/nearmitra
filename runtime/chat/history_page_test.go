package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

func pageFixture(t *testing.T, n int) (*HistoryManager, *historyRepositoryStore, []models.ChatMessage) {
	t.Helper()
	rows := make([]models.ChatMessage, n)
	for i := range rows {
		rows[i] = models.ChatMessage{ID: fmt.Sprint(i), PeerID: "fixture", Text: fmt.Sprint(i), At: time.Unix(int64(n-i), 0), Attachment: map[string]interface{}{"items": []interface{}{float64(i)}}}
	}
	if n > 2 {
		rows[0].ID = ""
		rows[1].ID = "same"
		rows[2].ID = "same"
	}
	body, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	owner, store := pollStore(t, body, true)
	return owner, store, rows
}

func TestHistoryPagesAssembleStoredOrderAndDetach(t *testing.T) {
	history, store, want := pageFixture(t, 300)
	var all []models.ChatMessage
	revision := ""
	offset := 0
	pages := 0
	for {
		page := history.SnapshotPage(revision, offset)
		if page.Err != nil || page.RequestErr != nil || page.Restart || page.Unchanged || len(page.Messages) > HistoryPageRows || page.Offset != offset || page.Total != len(want) {
			t.Fatal("invalid page")
		}
		if revision != "" && revision != page.Revision {
			t.Fatal("mixed revisions")
		}
		revision = page.Revision
		all = append(all, page.Messages...)
		pages++
		if page.NextOffset == page.Total {
			break
		}
		offset = page.NextOffset
	}
	if pages != 3 || len(all) != 300 || store.reads != 1 || store.writes != 0 {
		t.Fatal("page lookup did storage work or lost rows")
	}
	for i := range all {
		if all[i].ID != want[i].ID || all[i].Text != want[i].Text || !all[i].At.Equal(want[i].At) {
			t.Fatal("ID/time ordering was used instead of stored position")
		}
	}
	all[0].Text = "changed"
	all[0].Attachment.(map[string]interface{})["items"].([]interface{})[0] = "changed"
	first := history.SnapshotPage("", 0)
	if first.Messages[0].Text != want[0].Text || first.Messages[0].Attachment.(map[string]interface{})["items"].([]interface{})[0] != float64(0) {
		t.Fatal("page alias changed saved cache")
	}
	unchanged := history.SnapshotPage(revision, 0)
	if !unchanged.Unchanged || unchanged.Messages != nil || unchanged.Total != 300 {
		t.Fatal("acknowledged full snapshot was copied")
	}
}

func TestHistoryPagesRestartOnAnySavedChange(t *testing.T) {
	for _, operation := range []string{"append", "reaction", "clear", "replacement owner"} {
		t.Run(operation, func(t *testing.T) {
			history, store, _ := pageFixture(t, 140)
			first := history.SnapshotPage("", 0)
			switch operation {
			case "append":
				if history.AddMessage(models.ChatMessage{ID: "new", PeerID: "fixture"}) != nil {
					t.Fatal("append failed")
				}
			case "reaction":
				if changed, err := history.SetReactionWithError("5", "x"); err != nil || !changed {
					t.Fatal("reaction failed")
				}
			case "clear":
				if history.ClearAllChat() != nil {
					t.Fatal("clear failed")
				}
			case "replacement owner":
				store.readResult = localfile.ReadResult{Exists: true, Data: []byte(`[{"id":"other"}]`)}
				history = NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)
			}
			next := history.SnapshotPage(first.Revision, first.NextOffset)
			if !next.Restart || next.Messages != nil || next.RequestErr != nil || next.Err != nil {
				t.Fatal("changed data yielded a mixed page or request error")
			}
		})
	}
}

func TestHistoryPagesValidationHealthEmptyAndRestartBytes(t *testing.T) {
	history, store, _ := pageFixture(t, 140)
	first := history.SnapshotPage("", 0)
	for _, input := range []struct {
		revision string
		offset   int
	}{{"", 1}, {first.Revision, -1}, {first.Revision, 141}} {
		if p := history.SnapshotPage(input.revision, input.offset); !errors.Is(p.RequestErr, ErrHistoryPage) || p.Messages != nil {
			t.Fatal("invalid cursor accepted")
		}
	}
	copyOwner := NewHistoryWithStorage(filepath.Join(t.TempDir(), "other.json"), store)
	if p := copyOwner.SnapshotPage(first.Revision, 128); p.Restart || len(p.Messages) != 12 {
		t.Fatal("identical saved bytes unnecessarily invalidated an offset")
	}
	store.writeResult = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: localfile.ErrSizeLimit}
	if history.ClearAllChat() == nil {
		t.Fatal("fault did not fail")
	}
	for _, offset := range []int{0, 128} {
		p := history.SnapshotPage(first.Revision, offset)
		if p.Err != ErrHistorySizeLimit || p.Messages != nil || p.Unchanged {
			t.Fatal("health was hidden behind matching cursor")
		}
	}
	empty, _ := pollStore(t, nil, false)
	p := empty.SnapshotPage("", 0)
	if p.Messages == nil || len(p.Messages) != 0 || p.Total != 0 || p.Err != nil {
		t.Fatal("empty snapshot changed")
	}
	var missing *HistoryManager
	if p := missing.SnapshotPage("", 0); p.Err != ErrHistoryStorage {
		t.Fatal("nil owner claimed availability")
	}
}

func TestHistoryPagesCloneBoundIndependentOfStoredCount(t *testing.T) {
	for _, n := range []int{128, 10000} {
		rows := make([]models.ChatMessage, n)
		body, err := json.Marshal(rows)
		if err != nil {
			t.Fatal(err)
		}
		history, _ := pollStore(t, body, true)
		allocs := testing.AllocsPerRun(100, func() {
			p := history.SnapshotPage("", 0)
			if len(p.Messages) != 128 {
				panic("page row bound")
			}
		})
		if allocs > 2 {
			t.Fatal("page allocations grew beyond the row slice", allocs)
		}
		t.Logf("stored=%d page=128 allocations=%g", n, allocs)
	}
}
