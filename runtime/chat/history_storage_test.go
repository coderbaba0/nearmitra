package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

// These fixtures never open the singleton or real user history.
func storedHistoryFixture(t *testing.T) (*HistoryManager, string, []models.ChatMessage, []byte) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history.json")
	rows := []models.ChatMessage{historyIdentityBaselineMessage()}
	body, err := json.MarshalIndent(rows, "", "  ")
	if err != nil || os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot prepare synthetic history")
	}
	return NewHistory(path), path, rows, body
}

func TestHistoryFailedLoadCannotOverwriteSavedBytes(t *testing.T) {
	for _, operation := range []string{"insert", "refresh", "clear peer", "clear all", "remote reaction", "peer reaction", "local reaction", "resolved local reaction"} {
		t.Run(operation, func(t *testing.T) {
			history, path, rows, _ := storedHistoryFixture(t)
			corrupt := []byte(`[{"text":"private-fixture-content"`)
			if err := os.WriteFile(path, corrupt, 0600); err != nil {
				t.Fatal("cannot prepare corrupt fixture")
			}
			history.load()
			switch operation {
			case "insert":
				if err := history.AddMessage(models.ChatMessage{ID: "new", PeerID: "another"}); err == nil {
					t.Error("failed load accepted a new history write")
				}
			case "refresh":
				update := rows[0]
				update.Status = "Delivered"
				if err := history.AddMessage(update); err == nil {
					t.Error("failed load accepted a status refresh")
				}
			case "clear peer":
				history.ClearChat(rows[0].PeerID, rows[0].PeerIP)
			case "clear all":
				history.ClearAllChat()
			case "remote reaction":
				if history.SetReaction(rows[0].ID, "changed") {
					t.Error("failed load accepted a generic reaction")
				}
			case "peer reaction":
				if history.SetPeerReaction(rows[0].ID, "changed", rows[0].PeerID) {
					t.Error("failed load accepted a peer reaction")
				}
			case "local reaction":
				if history.SetLocalReaction(rows[0].ID, "changed") {
					t.Error("failed load accepted a local reaction")
				}
			case "resolved local reaction":
				if history.SetLocalReactionForMessage(rows[0], "changed") {
					t.Error("failed load accepted a resolved local reaction")
				}
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, corrupt) || !reflect.DeepEqual(history.GetMessages(), rows) {
				t.Error("failed load was treated as writable history or altered the last successful snapshot")
			}
		})
	}
}

func TestHistoryFailedInitialLoadDoesNotBecomeEmptyWritableHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	corrupt := []byte(`{"fixture-private-field":true}`)
	if err := os.WriteFile(path, corrupt, 0600); err != nil {
		t.Fatal("cannot prepare corrupt initial fixture")
	}
	history := NewHistory(path)
	if err := history.AddMessage(models.ChatMessage{ID: "new", PeerID: "a"}); err == nil {
		t.Error("initial corrupt history accepted a write")
	}
	history.ClearAllChat()
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, corrupt) || len(history.GetMessages()) != 0 {
		t.Error("initial corrupt history was overwritten as empty history")
	}
}

func TestHistoryRealWriteFailureDoesNotAdvanceRAM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	history := NewHistory(path)
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal("cannot prepare write-denied fixture")
	}
	if err := history.AddMessage(models.ChatMessage{ID: "not-saved", PeerID: "a"}); err == nil {
		t.Error("file write failure did not propagate")
	}
	if len(history.GetMessages()) != 0 {
		t.Error("failed write advanced the cached successful history")
	}
}

func TestHistoryStorageRejectsInvalidSavedInputsWithoutRewriting(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"empty", ""},
		{"whitespace", " \n\t"},
		{"object", `{"text":"fixture-private-text"}`},
		{"scalar", `"fixture-private-text"`},
		{"number", "123"},
		{"malformed", `[{"id":`},
		{"trailing data", `[] {}`},
		{"wrong field type", `[{"text":123}]`},
		{"invalid timestamp", `[{"at":"invalid"}]`},
		{"partial array", `[{"id":"would-be-partial"},{"mine":123}]`},
		{"invalid UTF8", "[{\"text\":\"\xff\"}]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			original := []byte(tc.body)
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal("cannot prepare invalid history fixture")
			}
			history := NewHistory(path)
			rows, err := history.Snapshot()
			if err != ErrHistoryStorage || history.StorageError() != ErrHistoryStorage || rows == nil || len(rows) != 0 {
				t.Error("invalid history became an available or partial snapshot")
			}
			if history.ClearAllChat() != ErrHistoryStorage || history.ClearChat("a", "") != ErrHistoryStorage {
				t.Error("invalid store permitted a clear operation")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, original) {
				t.Error("invalid saved input was rewritten")
			}
		})
	}
}

func TestHistoryStoragePreservesMissingNullAndValidLegacyJSON(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		count      int
	}{
		{"missing", "", 0},
		{"null", " \nnull\t", 0},
		{"empty", "[]", 0},
		{"legacy UTF8 and unknown fields", `[{"id":"हिंदी-fixture","text":"नमस्ते","future_fixture_field":true}]`, 1},
		{"legacy null row", `[null]`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			if tc.name != "missing" {
				if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
					t.Fatal("cannot prepare valid history fixture")
				}
			}
			history := NewHistory(path)
			rows, err := history.Snapshot()
			if err != nil || history.StorageError() != nil || rows == nil || len(rows) != tc.count {
				t.Error("valid legacy history lost its availability/shape")
			}
			if tc.name == "legacy UTF8 and unknown fields" && len(rows) == 1 && (rows[0].ID != "हिंदी-fixture" || rows[0].Text != "नमस्ते") {
				t.Error("UTF8 message fields changed")
			}
			before, readErr := os.ReadFile(path)
			if tc.name == "missing" {
				if !os.IsNotExist(readErr) {
					t.Error("initial history read created a file")
				}
			} else if readErr != nil || !bytes.Equal(before, []byte(tc.body)) {
				t.Error("valid history read rewrote its bytes")
			}
			if err := history.ClearAllChat(); err != nil {
				t.Fatal("valid store clear failed")
			}
			after, err := os.ReadFile(path)
			if err != nil || string(after) != "[]" {
				t.Error("successful clear no longer stores the legacy empty array")
			}
		})
	}
}

func TestHistoryStorageWriterFailureIsStickyAndPreservesLastSuccess(t *testing.T) {
	for _, operation := range []string{"insert", "refresh", "clear peer", "clear all", "generic reaction", "peer reaction", "resolved local reaction"} {
		t.Run(operation, func(t *testing.T) {
			history, path, rows, original := storedHistoryFixture(t)
			writes := 0
			history.writeFile = func(gotPath string, data []byte, mode os.FileMode) error {
				writes++
				if gotPath != path || mode != 0644 || !json.Valid(data) {
					t.Error("history persistence contract changed")
				}
				if !reflect.DeepEqual(history.messages, rows) {
					t.Error("candidate was published to RAM before the writer returned")
				}
				return errors.New("fixture-private-path/fixture-private-error")
			}
			var err error
			var changed bool
			switch operation {
			case "insert":
				err = history.AddMessage(models.ChatMessage{ID: "new", PeerID: "b"})
			case "refresh":
				update := rows[0]
				update.Status = "Delivered"
				err = history.AddMessage(update)
			case "clear peer":
				err = history.ClearChat(rows[0].PeerID, rows[0].PeerIP)
			case "clear all":
				err = history.ClearAllChat()
			case "generic reaction":
				changed, err = history.SetReactionWithError(rows[0].ID, "changed")
			case "peer reaction":
				changed, err = history.SetPeerReactionWithError(rows[0].ID, "changed", rows[0].PeerID)
			case "resolved local reaction":
				changed, err = history.SetLocalReactionForMessageWithError(rows[0], "changed")
			}
			if err != ErrHistoryStorage || changed || writes != 1 || history.StorageError() != ErrHistoryStorage {
				t.Error("failed writer was acknowledged as a saved mutation or lost its static status")
			}
			rows[0].Text = "modified caller snapshot"
			cached, status := history.Snapshot()
			if status != ErrHistoryStorage || len(cached) != 1 || cached[0].Text == rows[0].Text {
				t.Fatal("last successful snapshot or detached row boundary was lost")
			}
			cached[0].Text = "another caller change"
			if history.GetMessages()[0].Text == cached[0].Text {
				t.Error("snapshot row mutation escaped into the owner")
			}
			if history.AddMessage(models.ChatMessage{ID: "later"}) != ErrHistoryStorage || history.ClearAllChat() != ErrHistoryStorage || history.ClearChat("a", "") != ErrHistoryStorage || history.AddReaction(cached[0].ID, "x") || history.SetPeerReaction(cached[0].ID, "x", cached[0].PeerID) || history.SetLocalReaction(cached[0].ID, "x") || history.SetLocalReactionForMessage(cached[0], "x") {
				t.Error("failed owner accepted a later mutation")
			}
			history.load()
			if writes != 1 || history.StorageError() != ErrHistoryStorage {
				t.Error("failed owner retried its writer or automatically recovered")
			}
			after, readErr := os.ReadFile(path)
			if readErr != nil || !bytes.Equal(after, original) {
				t.Error("injected no-write failure changed temporary saved bytes")
			}
			if ErrHistoryStorage.Error() != "chat history storage is unavailable or invalid; saved data was not automatically repaired" {
				t.Error("storage status exposed variable/raw data")
			}
		})
	}
}

func TestHistoryStorageCandidateEncodingErrorDoesNotPoisonOwner(t *testing.T) {
	for _, attachment := range []interface{}{func() {}, math.NaN()} {
		history, path, rows, original := storedHistoryFixture(t)
		writes := 0
		history.writeFile = func(path string, data []byte, mode os.FileMode) error {
			writes++
			return os.WriteFile(path, data, mode)
		}
		candidate := models.ChatMessage{ID: "invalid", PeerID: "b", Attachment: attachment}
		if err := history.AddMessage(candidate); err != ErrHistoryCandidate || history.StorageError() != nil || writes != 0 || !reflect.DeepEqual(history.GetMessages(), rows) {
			t.Error("invalid candidate reached disk, changed RAM or poisoned healthy history")
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(after, original) {
			t.Error("candidate validation changed saved history")
		}
		if err := history.AddMessage(models.ChatMessage{ID: "valid-after-error", PeerID: "b"}); err != nil || history.StorageError() != nil || writes != 1 || len(history.GetMessages()) != 2 {
			t.Error("healthy owner could not save after a rejected candidate")
		}
	}
}

func TestHistoryStorageRepairRequiresANewOwner(t *testing.T) {
	history, path, rows, original := storedHistoryFixture(t)
	if err := os.WriteFile(path, []byte("invalid fixture"), 0600); err != nil {
		t.Fatal("cannot prepare reload failure")
	}
	history.load()
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal("cannot repair disposable fixture")
	}
	history.load()
	if history.StorageError() != ErrHistoryStorage || !reflect.DeepEqual(history.GetMessages(), rows) || history.ClearAllChat() != ErrHistoryStorage {
		t.Error("old owner automatically recovered or lost its last good snapshot")
	}
	restarted := NewHistory(path)
	if restarted.StorageError() != nil || !reflect.DeepEqual(restarted.GetMessages(), rows) {
		t.Error("new owner could not read the repaired fixture")
	}
}

func TestHistoryStorageNilStatusFailsClosed(t *testing.T) {
	var history *HistoryManager
	rows, err := history.Snapshot()
	if err != ErrHistoryStorage || history.StorageError() != ErrHistoryStorage || rows == nil || len(rows) != 0 {
		t.Error("nil history owner appeared healthy or panicked")
	}
}

func TestHistoryStoragePartialWriteStaysFailedWithoutAutomaticRepair(t *testing.T) {
	history, path, rows, _ := storedHistoryFixture(t)
	damaged := []byte(`[{"id":"partially-written-fixture"`)
	writes := 0
	history.writeFile = func(gotPath string, _ []byte, mode os.FileMode) error {
		writes++
		if err := os.WriteFile(gotPath, damaged, mode); err != nil {
			t.Fatal("cannot prepare partial-write fixture")
		}
		return errors.New("fixture-private-disk-fault")
	}
	if err := history.AddMessage(models.ChatMessage{ID: "new", PeerID: "b"}); err != ErrHistoryStorage || !reflect.DeepEqual(history.GetMessages(), rows) {
		t.Error("partial write was acknowledged or advanced the last successful cache")
	}
	if history.ClearAllChat() != ErrHistoryStorage || history.ClearChat(rows[0].PeerID, rows[0].PeerIP) != ErrHistoryStorage || writes != 1 {
		t.Error("failed owner retried writes after partial failure")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, damaged) {
		t.Error("failed owner silently repaired or rewrote damaged history")
	}
	restarted := NewHistory(path)
	if restarted.StorageError() != ErrHistoryStorage || restarted.AddMessage(models.ChatMessage{ID: "after-restart"}) != ErrHistoryStorage || len(restarted.GetMessages()) != 0 {
		t.Error("restart treated damaged data as writable empty history")
	}
}
