package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

type historyRepositoryStore struct {
	readResult  localfile.ReadResult
	readErr     error
	writeResult localfile.WriteResult
	reads       int
	writes      int
	payload     []byte
	onWrite     func([]byte)
}

func (s *historyRepositoryStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.readResult, s.readErr
}

func (s *historyRepositoryStore) Write(payload []byte) localfile.WriteResult {
	s.writes++
	s.payload = bytes.Clone(payload)
	if s.onWrite != nil {
		s.onWrite(payload)
	}
	return s.writeResult
}

func historyRepositoryFixture(t *testing.T) (*HistoryManager, *historyRepositoryStore, []models.ChatMessage) {
	t.Helper()
	rows := []models.ChatMessage{attachmentMessage(attachmentFixture())}
	body, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	store := &historyRepositoryStore{readResult: localfile.ReadResult{Data: body, Exists: true}, writeResult: localfile.WriteResult{Outcome: localfile.Committed}}
	history := NewHistoryWithStorage(filepath.Join(t.TempDir(), "history.json"), store)
	if history.StorageError() != nil {
		t.Fatal("injected history fixture was not loaded")
	}
	return history, store, rows
}

func TestHistoryRepositoryReadsOnlyInjectedBytes(t *testing.T) {
	for _, scenario := range []struct {
		name, body string
		exists     bool
		readErr    error
		wantRows   int
		failed     bool
	}{
		{name: "missing"},
		{name: "null", body: " \nnull\t", exists: true},
		{name: "empty array", body: `[]`, exists: true},
		{name: "legacy UTF8 unknown field and null row", body: `[{"id":"हिंदी","text":"नमस्ते","future":true},null]`, exists: true, wantRows: 2},
		{name: "existing empty bytes", exists: true, failed: true},
		{name: "malformed", body: `[{"id":`, exists: true, failed: true},
		{name: "partial array", body: `[{"id":"partial"},{"mine":123}]`, exists: true, failed: true},
		{name: "invalid UTF8", body: "[{\"text\":\"\xff\"}]", exists: true, failed: true},
		{name: "provider failure", readErr: errors.New("private-provider-path-and-error"), failed: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			original := []byte("not the injected bytes")
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			store := &historyRepositoryStore{readResult: localfile.ReadResult{Data: []byte(scenario.body), Exists: scenario.exists}, readErr: scenario.readErr}
			history := NewHistoryWithStorage(path, store)
			rows, err := history.Snapshot()
			if store.reads != 1 || store.writes != 0 || rows == nil || len(rows) != scenario.wantRows || (scenario.failed && err != ErrHistoryStorage) || (!scenario.failed && err != nil) {
				t.Fatal("injected load lost absence, validation or static failure semantics")
			}
			if scenario.failed {
				history.load()
				if history.ClearAllChat() != ErrHistoryStorage || store.reads != 1 || store.writes != 0 {
					t.Fatal("failed load automatically retried or wrote")
				}
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, original) {
				t.Fatal("repository bypassed the injected store or rewrote a load")
			}
		})
	}
}

func TestHistoryRepositoryPublicationOutcomes(t *testing.T) {
	privateError := errors.New("private-provider-path-and-error")
	for _, scenario := range []struct {
		name      string
		result    localfile.WriteResult
		published bool
		blocked   bool
	}{
		{"committed", localfile.WriteResult{Outcome: localfile.Committed}, true, false},
		{"committed cleanup warning", localfile.WriteResult{Outcome: localfile.Committed, Warning: privateError}, true, true},
		{"not committed", localfile.WriteResult{Outcome: localfile.NotCommitted, Err: privateError}, false, true},
		{"not committed without error", localfile.WriteResult{Outcome: localfile.NotCommitted}, false, true},
		{"recovery required", localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: privateError}, false, true},
		{"recovery without error", localfile.WriteResult{Outcome: localfile.RecoveryRequired}, false, true},
		{"invalid outcome", localfile.WriteResult{Outcome: localfile.Outcome(255)}, false, true},
		{"contradictory commit error", localfile.WriteResult{Outcome: localfile.Committed, Err: privateError}, false, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			history, store, original := historyRepositoryFixture(t)
			store.writeResult = scenario.result
			store.onWrite = func(payload []byte) {
				if !reflect.DeepEqual(history.messages, original) {
					t.Error("candidate published before storage returned its outcome")
				}
				var rows []models.ChatMessage
				if json.Unmarshal(payload, &rows) != nil || len(rows) != 2 {
					t.Error("store did not receive the complete validated candidate")
				}
			}
			message := attachmentMessage(attachmentFixture())
			message.ID = "new"
			err := history.AddMessage(message)
			if (scenario.published && err != nil) || (!scenario.published && err != ErrHistoryStorage) || store.writes != 1 || store.reads != 1 {
				t.Fatal("publication outcome was confused with cleanup or failure")
			}
			rows, health := history.Snapshot()
			wantCount := 1
			if scenario.published {
				wantCount = 2
			}
			if len(rows) != wantCount || (scenario.blocked && health != ErrHistoryStorage) || (!scenario.blocked && health != nil) {
				t.Fatal("publication and cached health were not recorded independently")
			}
			if scenario.blocked {
				history.load()
				if history.AddMessage(message) != ErrHistoryStorage || history.ClearAllChat() != ErrHistoryStorage || store.writes != 1 || store.reads != 1 {
					t.Fatal("blocked repository retried or automatically repaired itself")
				}
			} else {
				store.onWrite = nil
				if history.ClearAllChat() != nil || string(store.payload) != "[]" || store.writes != 2 {
					t.Fatal("healthy repository lost the existing clear-array contract")
				}
			}
		})
	}
}

func TestHistoryRepositoryReloadFailurePreservesCacheAndStaysBlocked(t *testing.T) {
	history, store, original := historyRepositoryFixture(t)
	store.readErr = errors.New("private-provider-read-error")
	history.load()
	rows, err := history.Snapshot()
	if err != ErrHistoryStorage || !reflect.DeepEqual(rows, original) || store.reads != 2 || store.writes != 0 {
		t.Fatal("failed store reload changed the last successful cache or lost static health")
	}
	store.readErr = nil
	history.load()
	if history.ClearAllChat() != ErrHistoryStorage || store.reads != 2 || store.writes != 0 {
		t.Fatal("failed owner automatically recovered after its provider became readable")
	}
}

func TestHistoryRepositoryRejectsInvalidCandidatesBeforeStore(t *testing.T) {
	cycle := map[string]interface{}{}
	cycle["self"] = cycle
	for name, attachment := range map[string]interface{}{"function": func() {}, "nonfinite": math.NaN(), "cycle": cycle} {
		t.Run(name, func(t *testing.T) {
			history, store, original := historyRepositoryFixture(t)
			invalid := attachmentMessage(attachment)
			invalid.ID = "invalid"
			if history.AddMessage(invalid) != ErrHistoryCandidate || store.writes != 0 || history.StorageError() != nil || !reflect.DeepEqual(history.GetMessages(), original) {
				t.Fatal("invalid candidate reached storage or poisoned the owner")
			}
			valid := attachmentMessage(attachmentFixture())
			valid.ID = "valid"
			if history.AddMessage(valid) != nil || store.writes != 1 {
				t.Fatal("valid write failed after a rejected candidate")
			}
		})
	}
}

func TestHistoryRepositoryDetachesBeforeStoreAndKeepsLegacyWriterSeam(t *testing.T) {
	t.Run("detach before provider", func(t *testing.T) {
		history, store, _ := historyRepositoryFixture(t)
		input := attachmentFixture()
		message := attachmentMessage(input)
		message.ID = "new"
		store.onWrite = func([]byte) { mutateAttachmentFixture(input) }
		if history.AddMessage(message) != nil {
			t.Fatal("fixture write failed")
		}
		got, found := history.FindMessageByID("new")
		if !found || !reflect.DeepEqual(got.Attachment, attachmentFixture()) {
			t.Fatal("provider callback changed the published attachment graph")
		}
	})
	t.Run("explicit legacy fault seam", func(t *testing.T) {
		history, store, original := historyRepositoryFixture(t)
		calls := 0
		history.writeFile = func(path string, payload []byte, mode os.FileMode) error {
			calls++
			if path != history.path || mode != 0644 || !json.Valid(payload) || !reflect.DeepEqual(history.messages, original) {
				t.Error("explicit legacy writer callback contract changed")
			}
			return nil
		}
		message := attachmentMessage(nil)
		message.ID = "new"
		if history.AddMessage(message) != nil || calls != 1 || store.writes != 0 || len(history.GetMessages()) != 2 {
			t.Fatal("explicit callback stopped taking priority or candidate failed to publish")
		}
	})
}

// No other chat tests use the process singleton or run in parallel. Reset only
// this test's singleton between cases; never copy sync.Once after use.
func TestHistoryRepositorySingletonRequiresFactoryWithoutCreatingDirectory(t *testing.T) {
	if historyInstance != nil {
		t.Fatal("singleton fixture must start before any process history owner")
	}
	t.Cleanup(func() { historyInstance, historyOnce = nil, sync.Once{} })
	for _, scenario := range []string{"nil factory", "nil store", "valid store"} {
		t.Run(scenario, func(t *testing.T) {
			historyInstance, historyOnce = nil, sync.Once{}
			profile := t.TempDir()
			t.Setenv("APPDATA", profile)
			calls := 0
			store := &historyRepositoryStore{writeResult: localfile.WriteResult{Outcome: localfile.Committed}}
			var factory localfile.Factory
			if scenario != "nil factory" {
				factory = func(path string) localfile.Store {
					calls++
					if path != filepath.Join(profile, "NearMitra", "chat_history.json") {
						t.Error("factory did not receive the existing configured history path")
					}
					if scenario == "nil store" {
						return nil
					}
					return store
				}
			}
			history := GetHistory(factory)
			repeated := GetHistory(func(string) localfile.Store { t.Error("singleton called a replacement factory"); return store })
			if repeated != history {
				t.Fatal("singleton owner was replaced")
			}
			if scenario == "valid store" {
				if history.StorageError() != nil || history.AddMessage(attachmentMessage(nil)) != nil || calls != 1 || store.reads != 1 || store.writes != 1 {
					t.Fatal("valid injected singleton was not used")
				}
			} else {
				rows, err := history.Snapshot()
				if err != ErrHistoryStorage || rows == nil || len(rows) != 0 || history.ClearAllChat() != ErrHistoryStorage || store.reads != 0 || store.writes != 0 {
					t.Fatal("missing factory/store silently fell back to legacy file access")
				}
			}
			if _, err := os.Lstat(filepath.Join(profile, "NearMitra")); !os.IsNotExist(err) {
				t.Fatal("history created a directory before the storage provider validated it")
			}
		})
	}
}
