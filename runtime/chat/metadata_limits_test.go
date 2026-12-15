package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

func limitedHistoryFixture(t *testing.T, limit int64, body []byte, exists bool) (*HistoryManager, *historyRepositoryStore) {
	t.Helper()
	store := &historyRepositoryStore{
		readResult:  localfile.ReadResult{Data: body, Exists: exists},
		writeResult: localfile.WriteResult{Outcome: localfile.Committed},
	}
	history := &HistoryManager{path: filepath.Join(t.TempDir(), "history.json"), messages: make([]models.ChatMessage, 0), guarded: true, store: store, metadataLimit: limit}
	history.load()
	return history, store
}

func TestHistoryMetadataCandidateBoundaryDoesNotPoisonSavedCache(t *testing.T) {
	message := attachmentMessage(attachmentFixture())
	body, err := json.MarshalIndent([]models.ChatMessage{message}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	history, store := limitedHistoryFixture(t, int64(len(body)), nil, false)
	store.onWrite = func(payload []byte) {
		if err := os.WriteFile(history.path, payload, 0600); err != nil {
			t.Fatal("cannot persist generated fixture")
		}
	}
	if err := history.AddMessage(message); err != nil || store.writes != 1 || history.StorageError() != nil {
		t.Fatal("exact-limit candidate was not stored")
	}
	before := history.SnapshotIfChanged("")
	oversized := message
	oversized.Text = "x" // Exact serialized limit plus one byte.
	if err := history.AddMessage(oversized); err != ErrHistorySizeLimit || history.StorageError() != nil || store.writes != 1 {
		t.Fatal("oversized candidate reached storage or poisoned a healthy owner")
	}
	if got := history.SnapshotIfChanged(before.Revision); !got.Unchanged || got.Err != nil || got.Revision != before.Revision {
		t.Fatal("candidate rejection changed the cached revision or availability")
	}
	after, err := os.ReadFile(history.path)
	if err != nil || !bytes.Equal(after, body) || !reflect.DeepEqual(history.GetMessages(), before.Messages) {
		t.Fatal("candidate rejection changed saved bytes or retained rows")
	}
	if err := history.ClearAllChat(); err != nil || store.writes != 2 || string(store.payload) != "[]" || history.StorageError() != nil {
		t.Fatal("candidate limit prevented a smaller explicit clear")
	}
	if err := history.AddMessage(message); err != nil || store.writes != 3 || history.StorageError() != nil {
		t.Fatal("candidate limit prevented a later valid retry")
	}
	t.Run("encoded expansion after a compact saved file", func(t *testing.T) {
		compact := []byte(`[{"id":"compact","text":"<&"}]`)
		owner, provider := limitedHistoryFixture(t, int64(len(compact)+8), compact, true)
		prior := owner.SnapshotIfChanged("")
		if prior.Err != nil || len(prior.Messages) != 1 {
			t.Fatal("valid compact input was rejected before any new serialization")
		}
		// Even a no-match clear must enforce the resulting indented/escaped
		// bytes, not merely the smaller original file's byte count.
		if owner.ClearChat("another conversation", "") != ErrHistorySizeLimit || owner.StorageError() != nil || provider.writes != 0 {
			t.Fatal("encoded expansion bypassed the candidate ceiling or poisoned the cache")
		}
		if got := owner.SnapshotIfChanged(prior.Revision); !got.Unchanged || got.Err != nil {
			t.Fatal("encoded rejection advanced the loaded content revision")
		}
		if owner.ClearAllChat() != nil || provider.writes != 1 || string(provider.payload) != "[]" {
			t.Fatal("encoded rejection prevented an explicit smaller clear")
		}
	})
}

func TestHistoryMetadataSavedInputAndExternalSizeFailuresAreSticky(t *testing.T) {
	for _, scenario := range []string{"oversized bytes", "wrapped provider limit", "typed history limit", "same-text ordinary error", "provider write limit", "unknown write limit"} {
		t.Run(scenario, func(t *testing.T) {
			history, store := limitedHistoryFixture(t, 128, []byte("[]"), true)
			before := history.SnapshotIfChanged("")
			want := error(ErrHistorySizeLimit)
			if scenario == "provider write limit" || scenario == "unknown write limit" {
				store.writeResult = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: localfile.ErrSizeLimit}
				if scenario == "unknown write limit" {
					store.writeResult.Outcome = localfile.RecoveryRequired
					want = ErrHistoryStorage
				}
				// Candidate [] is within this owner's limit. This failure comes
				// from saved storage, not from an oversized proposed candidate.
				if err := history.ClearAllChat(); err != want || store.writes != 1 {
					t.Fatal("saved-store limit was confused with candidate rejection")
				}
			} else {
				switch scenario {
				case "oversized bytes":
					store.readResult.Data = append([]byte("[]"), bytes.Repeat([]byte(" "), 127)...)
				case "wrapped provider limit":
					store.readErr = errors.Join(errors.New("private generated path"), localfile.ErrSizeLimit)
				case "typed history limit":
					store.readErr = ErrHistorySizeLimit
				case "same-text ordinary error":
					store.readErr = errors.New(localfile.ErrSizeLimit.Error())
					want = ErrHistoryStorage
				}
				history.load()
			}
			reads, writes := store.reads, store.writes
			if history.StorageError() != want || history.ClearAllChat() != want {
				t.Fatal("saved metadata failure did not block further writes")
			}
			history.load()
			got := history.SnapshotIfChanged(before.Revision)
			if !got.Unchanged || got.Err != want || got.Revision != before.Revision || store.reads != reads || store.writes != writes {
				t.Fatal("saved metadata failure changed the last revision or retried storage")
			}
		})
	}
}

func TestHistoryMetadataDefaultEncodedByteCeiling(t *testing.T) {
	if localfile.MaxSettingsBytes != 8_388_608 || localfile.MaxHistoryBytes != 33_554_432 {
		t.Fatal("approved metadata byte ceilings changed")
	}
	// A single generated buffer covers both exact and +1 boundaries. It holds
	// an empty JSON array plus whitespace, not millions of decoded records.
	body := bytes.Repeat([]byte(" "), int(localfile.MaxHistoryBytes)+1)
	copy(body, "[]")
	for _, extra := range []int{0, 1} {
		store := &historyRepositoryStore{readResult: localfile.ReadResult{Exists: true, Data: body[:int(localfile.MaxHistoryBytes)+extra]}}
		history := NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)
		if extra == 0 {
			if history.StorageError() != nil || len(history.GetMessages()) != 0 {
				t.Fatal("exact 32 MiB history was rejected or decoded incorrectly")
			}
		} else if history.StorageError() != ErrHistorySizeLimit || history.ClearAllChat() != ErrHistorySizeLimit || store.writes != 0 {
			t.Fatal("oversized saved history was decoded, cleared or treated as first use")
		}
	}
}

func TestHistoryMetadataLegacyReadRetainsMissingAndLinkSemantics(t *testing.T) {
	for _, extra := range []int{0, 1} {
		root := t.TempDir()
		path, alias := filepath.Join(root, "history.json"), filepath.Join(root, "alias.json")
		body := append([]byte("[]"), bytes.Repeat([]byte(" "), 126+extra)...)
		if os.WriteFile(path, body, 0600) != nil || os.Link(path, alias) != nil {
			t.Fatal("cannot prepare generated linked legacy fixture")
		}
		history := &HistoryManager{path: path, messages: make([]models.ChatMessage, 0), metadataLimit: 128}
		history.load()
		if (extra == 0 && history.StorageError() != nil) || (extra == 1 && history.StorageError() != ErrHistorySizeLimit) {
			t.Fatal("legacy fixture changed supported links or ignored its byte bound")
		}
		canonical, err := os.ReadFile(path)
		linked, linkedErr := os.ReadFile(alias)
		if err != nil || linkedErr != nil || !bytes.Equal(canonical, body) || !bytes.Equal(linked, body) {
			t.Fatal("bounded legacy read rewrote either saved alias")
		}
	}
	path := filepath.Join(t.TempDir(), "missing.json")
	if history := NewHistory(path); history.StorageError() != nil || len(history.GetMessages()) != 0 {
		t.Fatal("missing legacy first-use history changed")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("legacy first-use read created a canonical file")
	}
}
