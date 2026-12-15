package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

func ownedCandidateFixture(t *testing.T) (*HistoryManager, *historyRepositoryStore, []models.ChatMessage) {
	t.Helper()
	rows := make([]models.ChatMessage, 3)
	for i := range rows {
		rows[i] = attachmentMessage(attachmentFixture())
		rows[i].ID = fmt.Sprintf("owned-%d", i)
		rows[i].Reaction = "existing-remote"
		rows[i].LocalReaction = "existing-local"
	}
	body, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal("cannot encode synthetic candidate fixture")
	}
	store := &historyRepositoryStore{readResult: localfile.ReadResult{Data: body, Exists: true}, writeResult: localfile.WriteResult{Outcome: localfile.Committed}}
	owner := NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)
	if owner.StorageError() != nil {
		t.Fatal("cannot load synthetic candidate fixture")
	}
	return owner, store, rows
}

func TestHistoryOwnedCandidatePublicationKeepsNeighborsAndRevision(t *testing.T) {
	for _, outcome := range []struct {
		name      string
		result    localfile.WriteResult
		published bool
		blocked   bool
	}{
		{"committed", localfile.WriteResult{Outcome: localfile.Committed}, true, false},
		{"not committed", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("synthetic refusal")}, false, true},
		{"unknown", localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: errors.New("synthetic uncertainty")}, false, true},
		{"committed warning", localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("synthetic cleanup warning")}, true, true},
	} {
		t.Run(outcome.name, func(t *testing.T) {
			owner, store, original := ownedCandidateFixture(t)
			before := owner.SnapshotIfChanged("")
			retained := before.Messages
			input := attachmentFixture()
			update := original[1]
			update.Text = "explicit delivery refresh"
			update.Attachment = input
			// AddMessage preserves independently saved reactions during refresh.
			update.Reaction, update.LocalReaction = "discarded remote", "discarded local"
			want := copyHistoryMessages(original)
			want[1] = update
			want[1].Reaction, want[1].LocalReaction = original[1].Reaction, original[1].LocalReaction
			wantBytes, err := json.MarshalIndent(want, "", "  ")
			if err != nil {
				t.Fatal("cannot encode expected fixture")
			}
			store.writeResult = outcome.result
			store.onWrite = func(payload []byte) {
				if !reflect.DeepEqual(owner.messages, original) || owner.pollRevision != before.Revision {
					t.Error("candidate changed the cache before publication")
				}
				if !bytes.Equal(payload, wantBytes) {
					t.Error("candidate encoding changed saved order, neighbors or reactions")
				}
				// The provider receives bytes, while the caller can still retain
				// input/query graphs. Neither can change the published candidate.
				for i := range payload {
					payload[i] = 'x'
				}
				mutateAttachmentFixture(input)
				mutateAttachmentFixture(retained[0].Attachment)
				retained[2].Text = "retained query changed"
			}
			err = owner.AddMessage(update)
			if (err == nil) != outcome.published || store.reads != 1 || store.writes != 1 {
				t.Fatal("publication outcome or storage calls changed")
			}
			if !bytes.Equal(store.payload, wantBytes) {
				t.Fatal("provider did not receive exactly the expected encoded snapshot")
			}
			got := owner.SnapshotIfChanged("")
			wantRows, wantRevision := original, before.Revision
			if outcome.published {
				// input was mutated by the callback; expected rows use fresh graphs.
				want[1].Attachment = attachmentFixture()
				wantRows, wantRevision = want, pollDigest(wantBytes)
			}
			if !reflect.DeepEqual(got.Messages, wantRows) || got.Revision != wantRevision || (got.Err != nil) != outcome.blocked {
				t.Fatal("cache, independent neighbors, revision or health changed incorrectly")
			}
			mutateAttachmentFixture(got.Messages[2].Attachment)
			if check := owner.SnapshotIfChanged(""); !reflect.DeepEqual(check.Messages, wantRows) {
				t.Fatal("post-publication query alias changed the owner")
			}
		})
	}
}

func TestHistoryOwnedCandidateMutationsPreserveExactSnapshots(t *testing.T) {
	for _, operation := range []string{"append", "remote reaction", "local reaction", "clear peer", "clear all"} {
		t.Run(operation, func(t *testing.T) {
			owner, store, original := ownedCandidateFixture(t)
			want := copyHistoryMessages(original)
			var err error
			switch operation {
			case "append":
				message := attachmentMessage(attachmentFixture())
				message.ID = "appended"
				want = append(want, message)
				err = owner.AddMessage(message)
			case "remote reaction":
				want[1].Reaction = "new remote"
				var changed bool
				changed, err = owner.SetReactionWithError(original[1].ID, want[1].Reaction)
				if !changed {
					t.Fatal("remote reaction was not changed")
				}
			case "local reaction":
				want[1].LocalReaction = "new local"
				var changed bool
				changed, err = owner.SetLocalReactionForMessageWithError(original[1], want[1].LocalReaction)
				if !changed {
					t.Fatal("local reaction was not changed")
				}
			case "clear peer":
				want = make([]models.ChatMessage, 0)
				err = owner.ClearChat(original[0].PeerID, "")
			case "clear all":
				want = make([]models.ChatMessage, 0)
				err = owner.ClearAllChat()
			}
			body, encodeErr := json.MarshalIndent(want, "", "  ")
			if err != nil || encodeErr != nil || !bytes.Equal(store.payload, body) {
				t.Fatal("mutation changed its complete encoded snapshot")
			}
			got := owner.SnapshotIfChanged("")
			if got.Err != nil || got.Revision != pollDigest(body) || !reflect.DeepEqual(got.Messages, want) {
				t.Fatal("mutation did not publish exact rows and revision")
			}
		})
	}
}

// This fake store measures only repository CPU/allocations. It does not retain
// the encoded write or perform native guarded publication/durable I/O.
type ownedCandidateBenchmarkStore struct {
	body   []byte
	writes int
}

func (s *ownedCandidateBenchmarkStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{Data: s.body, Exists: true}, nil
}

func (s *ownedCandidateBenchmarkStore) Write([]byte) localfile.WriteResult {
	s.writes++
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func BenchmarkHistoryOwnedCandidate(b *testing.B) {
	for _, rows := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("rows=%d", rows), func(b *testing.B) {
			b.StopTimer()
			path, jsonBytes, existing := historyBenchmarkFixture(b, rows)
			body, err := os.ReadFile(path)
			if err != nil {
				b.Fatal("cannot read generated temporary benchmark bytes")
			}
			store := &ownedCandidateBenchmarkStore{body: body}
			owner := NewHistoryWithStorage(path, store)
			if owner.StorageError() != nil {
				b.Fatal("cannot load generated benchmark owner")
			}
			text := [2]string{strings.Repeat("a", historyBenchmarkTextBytes), strings.Repeat("b", historyBenchmarkTextBytes)}
			b.ResetTimer()
			b.StartTimer()
			for i := 0; i < b.N; i++ {
				existing.Text = text[i&1]
				if owner.AddMessage(existing) != nil {
					b.Fatal("generated existing-row update failed")
				}
			}
			b.StopTimer()
			b.ReportAllocs()
			b.ReportMetric(float64(rows), "rows")
			b.ReportMetric(float64(jsonBytes), "json-B")
			b.ReportMetric(historyBenchmarkTextBytes, "text-B/row")
			if store.writes != b.N || len(owner.messages) != rows || owner.messages[rows-1].Text != existing.Text {
				b.Fatal("benchmark skipped writes, appended a row or lost its update")
			}
		})
	}
}
