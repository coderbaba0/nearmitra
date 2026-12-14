package chat

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

func pollDigest(body []byte) string {
	digest := sha256.Sum256(body)
	return hex.EncodeToString(digest[:])
}

func pollStore(t *testing.T, body []byte, exists bool) (*HistoryManager, *historyRepositoryStore) {
	t.Helper()
	store := &historyRepositoryStore{
		readResult:  localfile.ReadResult{Data: bytes.Clone(body), Exists: exists},
		writeResult: localfile.WriteResult{Outcome: localfile.Committed},
	}
	return NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store), store
}

func TestHistoryPollLoadAndFirstUseRevision(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		exists     bool
	}{
		{"first use", "", false},
		{"empty array", "[]", true},
		{"legacy null", " \nnull\t", true},
		{"legacy row", `[{"id":"generated","text":"नमस्ते","future":true}]`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			history, store := pollStore(t, []byte(tc.body), tc.exists)
			first := history.SnapshotIfChanged("")
			body := []byte(tc.body)
			if !tc.exists {
				body = []byte("[]")
			}
			if first.Unchanged || first.Messages == nil || first.Revision != pollDigest(body) || first.Err != nil {
				t.Fatal("initial poll lost the loaded revision, full array or health")
			}
			before := store.reads
			second := history.SnapshotIfChanged(first.Revision)
			if !second.Unchanged || second.Messages != nil || second.Revision != first.Revision || second.Err != nil || store.reads != before || store.writes != 0 {
				t.Fatal("matching revision copied history, lost health or called storage")
			}
			legacy, err := history.Snapshot()
			if err != nil || legacy == nil || !reflect.DeepEqual(legacy, first.Messages) {
				t.Fatal("conditional lookup changed the existing full snapshot contract")
			}
		})
	}
	var missing *HistoryManager
	if got := missing.SnapshotIfChanged("untrusted cursor"); got.Unchanged || got.Messages == nil || got.Revision != "" || got.Err != ErrHistoryStorage {
		t.Fatal("nil owner claimed a cached available history")
	}
}

func TestHistoryPollCommittedChangeReactionClearAndRestart(t *testing.T) {
	history, store := pollStore(t, nil, false)
	empty := history.SnapshotIfChanged("")
	message := attachmentMessage(attachmentFixture())
	if err := history.AddMessage(message); err != nil {
		t.Fatal(err)
	}
	first := history.SnapshotIfChanged(empty.Revision)
	if first.Unchanged || len(first.Messages) != 1 || first.Revision != pollDigest(store.payload) || first.Revision == empty.Revision {
		t.Fatal("committed insert did not invalidate the previous content revision")
	}
	mutateAttachmentFixture(first.Messages[0].Attachment)
	first.Messages[0].Text = "response-only mutation"
	assertAttachmentUnchanged(t, history)
	if got := history.SnapshotIfChanged(first.Revision); !got.Unchanged || got.Messages != nil {
		t.Fatal("editing a detached response changed the owner revision")
	}
	if changed, err := history.SetReactionWithError(message.ID, "generated reaction"); err != nil || !changed {
		t.Fatal("reaction fixture failed")
	}
	reacted := history.SnapshotIfChanged(first.Revision)
	if reacted.Unchanged || reacted.Revision == first.Revision || reacted.Revision != pollDigest(store.payload) || reacted.Messages[0].Reaction != "generated reaction" {
		t.Fatal("reaction publication was hidden by the insert revision")
	}
	if err := history.ClearChat(message.PeerID, ""); err != nil {
		t.Fatal(err)
	}
	cleared := history.SnapshotIfChanged(reacted.Revision)
	if cleared.Unchanged || cleared.Messages == nil || len(cleared.Messages) != 0 || cleared.Revision != empty.Revision || string(store.payload) != "[]" {
		t.Fatal("clear did not expose the current empty content")
	}
	// This is a snapshot cursor, not an event cursor: A -> B -> A is unchanged
	// for a client whose successfully applied content is already A.
	if got := history.SnapshotIfChanged(empty.Revision); !got.Unchanged || got.Messages != nil {
		t.Fatal("identical current content was treated as an intermediate event")
	}
	if err := history.AddMessage(message); err != nil {
		t.Fatal(err)
	}
	if got := history.SnapshotIfChanged(first.Revision); !got.Unchanged {
		t.Fatal("identical reinserted bytes changed the content revision")
	}
	restarted, reloaded := pollStore(t, store.payload, true)
	if got := restarted.SnapshotIfChanged(first.Revision); !got.Unchanged || got.Err != nil || reloaded.reads != 1 || reloaded.writes != 0 {
		t.Fatal("restart confused identical content with an owner-local counter")
	}
	reads, writes := store.reads, store.writes
	for _, invalid := range []string{"", "invalid", "0000000000000000000000000000000000000000000000000000000000000000"} {
		if got := history.SnapshotIfChanged(invalid); got.Unchanged || len(got.Messages) != 1 || got.Err != nil {
			t.Fatal("missing or unmatched cursor did not safely return the full snapshot")
		}
	}
	if store.reads != reads || store.writes != writes {
		t.Fatal("conditional snapshots accessed storage")
	}
}

func TestHistoryPollFailureAndCommittedWarningKeepHealthIndependent(t *testing.T) {
	privateFault := errors.New("private generated storage failure")
	for _, tc := range []struct {
		name      string
		result    localfile.WriteResult
		published bool
	}{
		{"not committed", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: privateFault}, false},
		{"unknown publication", localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: privateFault}, false},
		{"contradictory result", localfile.WriteResult{Outcome: localfile.Committed, Err: privateFault}, false},
		{"committed cleanup warning", localfile.WriteResult{Outcome: localfile.Committed, Warning: privateFault}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			history, store, _ := historyRepositoryFixture(t)
			before := history.SnapshotIfChanged("")
			store.writeResult = tc.result
			message := attachmentMessage(attachmentFixture())
			message.ID = "generated next row"
			err := history.AddMessage(message)
			if (err == nil) != tc.published {
				t.Fatal("publication outcome changed while computing its revision")
			}
			after := history.SnapshotIfChanged(before.Revision)
			if after.Err != ErrHistoryStorage || after.Unchanged == tc.published || (tc.published && (len(after.Messages) != 2 || after.Revision != pollDigest(store.payload))) || (!tc.published && (after.Messages != nil || after.Revision != before.Revision)) {
				t.Fatal("revision hid new committed content or advanced on a failed publication")
			}
			matching := history.SnapshotIfChanged(after.Revision)
			if !matching.Unchanged || matching.Messages != nil || matching.Err != ErrHistoryStorage {
				t.Fatal("unchanged content concealed unavailable storage health")
			}
			history.load()
			if history.AddMessage(message) != ErrHistoryStorage || store.reads != 1 || store.writes != 1 {
				t.Fatal("polling or a blocked mutation retried storage")
			}
		})
	}
}

func TestHistoryPollFailedLoadKeepsLastSuccessfulRevision(t *testing.T) {
	for _, providerFailure := range []bool{false, true} {
		t.Run(fmt.Sprint(providerFailure), func(t *testing.T) {
			history, store, _ := historyRepositoryFixture(t)
			before := history.SnapshotIfChanged("")
			store.readResult.Data = []byte(`[{"id":"truncated"`)
			if providerFailure {
				store.readErr = errors.New("private generated read failure")
			}
			history.load() // Explicit private reload; polling never calls this.
			got := history.SnapshotIfChanged(before.Revision)
			if !got.Unchanged || got.Messages != nil || got.Revision != before.Revision || got.Err != ErrHistoryStorage || len(history.GetMessages()) != 1 {
				t.Fatal("failed reload published invalid bytes or lost cached content")
			}
			for i := 0; i < 10; i++ {
				history.SnapshotIfChanged(before.Revision)
			}
			if store.reads != 2 || store.writes != 0 {
				t.Fatal("unavailable conditional polls performed storage work")
			}
		})
	}
	t.Run("initial failure and healthy restart", func(t *testing.T) {
		failed, store := pollStore(t, []byte("invalid generated history"), true)
		first := failed.SnapshotIfChanged("")
		if first.Unchanged || first.Messages == nil || len(first.Messages) != 0 || first.Err != ErrHistoryStorage {
			t.Fatal("initial failure fabricated an available history")
		}
		matching := failed.SnapshotIfChanged(first.Revision)
		if !matching.Unchanged || matching.Messages != nil || matching.Err != ErrHistoryStorage || store.reads != 1 || store.writes != 0 {
			t.Fatal("initial unavailable content concealed health or retried storage")
		}
		// The same content can be healthy after explicit repair/new owner.
		// Consumers must apply this independent health even without new rows.
		restarted, _ := pollStore(t, []byte("[]"), true)
		got := restarted.SnapshotIfChanged(first.Revision)
		if !got.Unchanged || got.Messages != nil || got.Err != nil {
			t.Fatal("a healthy identical restart retained the old owner's failure")
		}
	})
}

func TestHistoryPollCapturesRevisionBeforeWriterAndDoesNotMarshalQueries(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(map[bool]string{false: "store", true: "explicit legacy seam"}[legacy], func(t *testing.T) {
			history, store := pollStore(t, nil, false)
			input := attachmentFixture()
			var captured []byte
			mutate := func(body []byte) {
				captured = bytes.Clone(body)
				for i := range body {
					body[i] = 'x'
				}
				mutateAttachmentFixture(input)
			}
			if legacy {
				history.writeFile = func(_ string, body []byte, _ os.FileMode) error { mutate(body); return nil }
			} else {
				store.onWrite = mutate
			}
			if history.AddMessage(attachmentMessage(input)) != nil {
				t.Fatal("generated publication failed")
			}
			got := history.SnapshotIfChanged("")
			if got.Revision != pollDigest(captured) || !reflect.DeepEqual(got.Messages[0].Attachment, attachmentFixture()) {
				t.Fatal("writer callback mutated the revision or published attachment graph")
			}
		})
	}
	history, store := pollStore(t, nil, false)
	custom := &attachmentMarshaler{}
	if history.AddMessage(attachmentMessage(map[string]interface{}{"custom": custom})) != nil || custom.calls != 1 {
		t.Fatal("publication changed existing custom marshaling behavior")
	}
	first := history.SnapshotIfChanged("")
	for i := 0; i < 10; i++ {
		if got := history.SnapshotIfChanged(first.Revision); !got.Unchanged {
			t.Fatal("matching custom-value snapshot changed")
		}
	}
	if custom.calls != 1 || store.reads != 1 || store.writes != 1 {
		t.Fatal("polling marshaled custom values or called storage")
	}
}

func TestHistoryPollMatchingRevisionAllocationDoesNotGrowWithHistory(t *testing.T) {
	var small float64
	for _, count := range []int{1, 1000} {
		rows := make([]models.ChatMessage, count)
		for i := range rows {
			rows[i] = attachmentMessage(attachmentFixture())
			rows[i].ID = fmt.Sprint(i)
		}
		body, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		history, store := pollStore(t, body, true)
		revision := history.SnapshotIfChanged("").Revision
		allocations := testing.AllocsPerRun(100, func() {
			got := history.SnapshotIfChanged(revision)
			if !got.Unchanged || got.Messages != nil || got.Err != nil || got.Revision != revision {
				t.Fatal("matching poll did not return the constant-size observation")
			}
		})
		if count == 1 {
			small = allocations
		}
		if allocations > 1 || allocations > small+0.1 || store.reads != 1 || store.writes != 0 {
			t.Fatal("unchanged poll allocated with row count or accessed storage", count, allocations)
		}
		t.Logf("rows=%d matching-poll allocations/run=%g", count, allocations)
	}
}
