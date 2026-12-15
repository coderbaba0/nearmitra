//go:build windows

package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

// These tests use the same repository constructor and native adapter injected
// by main. The older publication evidence keeps its legacy-constructor scope.
func guardedHistory(t *testing.T, path string) *chat.HistoryManager {
	t.Helper()
	return chat.NewHistoryWithStorage(path, NewLocalFileStore(path))
}

func guardedRows(t *testing.T, owner *chat.HistoryManager) []models.ChatMessage {
	t.Helper()
	rows, err := owner.Snapshot()
	if err != nil {
		t.Fatal("generated guarded history is unavailable")
	}
	return rows
}

func TestGuardedHistoryNativePublicationAndLegacySemantics(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		count      int
	}{
		{"missing", "", 0},
		{"null", " \nnull\t", 0},
		{"empty", "[]", 0},
		{"scoped UTF8 rows", string(encodePublicationHistory(t, publicationHistoryRows())), 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			if tc.name != "missing" {
				if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before, err := (nativeDiskOps{}).inspect(path)
			if err != nil {
				t.Fatal("cannot inspect generated history before load")
			}
			var beforePrincipals nativeAccessPrincipals
			if before.exists {
				beforePrincipals = nativeTargetPrincipals(t, path, before)
			}
			owner := guardedHistory(t, path)
			if got := guardedRows(t, owner); got == nil || len(got) != tc.count {
				t.Fatal("guarded load changed legacy null/empty/row shape")
			}
			if tc.name == "missing" {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatal("guarded initial load created canonical history")
				}
			} else if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, []byte(tc.body)) {
				t.Fatal("guarded initial load normalized saved JSON")
			}
			if tc.count != 0 {
				if _, found := owner.FindMessageByID("shared-message-id"); found || len(owner.GetMessagesForPeer("peer-a", "", false)) != 2 || len(owner.GetMessagesForPeer("peer-a", "", true)) != 1 {
					t.Fatal("guarded load changed ambiguity or conversation selection")
				}
				updated := publicationHistoryRows()[0]
				updated.Status = "Delivered"
				if err := owner.AddMessage(updated); err != nil || len(guardedRows(t, owner)) != tc.count {
					t.Fatal("exact-context refresh changed row count")
				}
			}
			message := models.ChatMessage{ID: "guarded-new", PeerID: "generated-peer", Mine: true, At: publicationHistoryRows()[0].At, Text: "नमस्ते — guarded", Attachment: map[string]interface{}{"value": float64(0), "flags": []interface{}{false, nil}}}
			if err := owner.AddMessage(message); err != nil {
				t.Fatal("native first/replacement publication failed")
			}
			if changed, err := owner.SetReactionWithError(message.ID, "generated reaction"); err != nil || !changed {
				t.Fatal("guarded reaction failed")
			}
			rows := guardedRows(t, owner)
			reloaded := guardedHistory(t, path)
			if !reflect.DeepEqual(guardedRows(t, reloaded), rows) || len(rows) != tc.count+1 || rows[len(rows)-1].Reaction != "generated reaction" {
				t.Fatal("native roundtrip lost persisted fields or reaction")
			}
			after, err := (nativeDiskOps{}).inspect(path)
			if err != nil || !after.exists || nativeAccessSignature(before.security) != nativeAccessSignature(after.security) || (before.exists && before.identity == after.identity) {
				logNativeAccessDifference(t, before.security, after.security)
				t.Fatal("guarded publication failed identity or supported access preservation")
			}
			if before.exists && nativeTargetPrincipals(t, path, after) != beforePrincipals {
				t.Fatal("guarded publication changed the existing target owner/group")
			}
			if err := owner.ClearAllChat(); err != nil {
				t.Fatal("guarded clear failed")
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != "[]" {
				t.Fatal("guarded clear changed the legacy empty-array encoding")
			}
			assertPublicationArtifactsClean(t, path)
		})
	}
}

func TestGuardedHistoryPendingBarrierWithOrWithoutCanonical(t *testing.T) {
	for _, canonical := range []bool{false, true} {
		t.Run(map[bool]string{false: "absent canonical", true: "existing canonical"}[canonical], func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "history.json")
			if canonical {
				if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			marker := []byte("generated invalid marker; never automatic repair")
			if err := os.WriteFile(configPendingPath(path), marker, 0600); err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadDir(root)
			owner := guardedHistory(t, path)
			rows, err := owner.Snapshot()
			if err != chat.ErrHistoryStorage || len(rows) != 0 || owner.ClearAllChat() != chat.ErrHistoryStorage || owner.AddMessage(models.ChatMessage{ID: "not-published"}) != chat.ErrHistoryStorage {
				t.Fatal("guarded history ignored pending recovery")
			}
			after, readErr := os.ReadDir(root)
			gotMarker, markerErr := os.ReadFile(configPendingPath(path))
			if readErr != nil || markerErr != nil || !bytes.Equal(gotMarker, marker) || len(after) != len(before) {
				t.Fatal("recovery refusal changed artifacts")
			}
			got, err := os.ReadFile(path)
			if canonical && (err != nil || string(got) != "[]") || !canonical && !os.IsNotExist(err) {
				t.Fatal("pending recovery created or changed canonical history")
			}
		})
	}
}

func TestGuardedHistoryRejectsStaleOwnerWithoutLosingCache(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	first, second := guardedHistory(t, path), guardedHistory(t, path)
	guardedRows(t, first)
	guardedRows(t, second)
	if err := first.AddMessage(models.ChatMessage{ID: "first", PeerID: "generated"}); err != nil {
		t.Fatal("first guarded owner failed")
	}
	before, _ := os.ReadFile(path)
	if err := second.AddMessage(models.ChatMessage{ID: "stale", PeerID: "generated"}); err != chat.ErrHistoryStorage || second.StorageError() != chat.ErrHistoryStorage || len(second.GetMessages()) != 0 || second.ClearAllChat() != chat.ErrHistoryStorage {
		t.Fatal("stale history owner overwrote current revision or lost its prior cache")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) || len(guardedRows(t, guardedHistory(t, path))) != 1 {
		t.Fatal("stale-owner refusal changed current bytes")
	}
}

func TestGuardedHistoryRejectsHardlinksBeforeLoadAndBeforeWrite(t *testing.T) {
	for _, linkBeforeLoad := range []bool{true, false} {
		t.Run(map[bool]string{true: "before load", false: "after load"}[linkBeforeLoad], func(t *testing.T) {
			root := t.TempDir()
			path, alias := filepath.Join(root, "history.json"), filepath.Join(root, "alias.json")
			body := encodePublicationHistory(t, publicationHistoryRows()[:1])
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal(err)
			}
			var owner *chat.HistoryManager
			if !linkBeforeLoad {
				owner = guardedHistory(t, path)
				guardedRows(t, owner)
			}
			if err := os.Link(path, alias); err != nil {
				t.Fatal("cannot prepare temporary hardlink")
			}
			before, _ := os.ReadDir(root)
			if linkBeforeLoad {
				owner = guardedHistory(t, path)
			}
			if err := owner.AddMessage(models.ChatMessage{ID: "not-published"}); err != chat.ErrHistoryStorage || owner.StorageError() != chat.ErrHistoryStorage {
				t.Fatal("guarded owner accepted linked history")
			}
			wantCount := 0
			if !linkBeforeLoad {
				wantCount = 1
			}
			if len(owner.GetMessages()) != wantCount {
				t.Fatal("link refusal lost prior successful cache")
			}
			canonical, canonicalErr := os.ReadFile(path)
			linked, aliasErr := os.ReadFile(alias)
			after, readErr := os.ReadDir(root)
			one, oneErr := os.Stat(path)
			two, twoErr := os.Stat(alias)
			if canonicalErr != nil || aliasErr != nil || readErr != nil || oneErr != nil || twoErr != nil || !os.SameFile(one, two) || !bytes.Equal(canonical, body) || !bytes.Equal(linked, body) || len(after) != len(before) {
				t.Fatal("hardlink refusal rewrote an alias or created artifacts")
			}
		})
	}
}

func TestGuardedHistoryInvalidSavedBytesArePreserved(t *testing.T) {
	for _, body := range []string{`[{"id":`, `{"not":"history"}`, `[{"at":"invalid"}]`, "[{\"text\":\"\xff\"}]"} {
		t.Run("invalid saved input", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			owner := guardedHistory(t, path)
			if owner.StorageError() != chat.ErrHistoryStorage || owner.ClearAllChat() != chat.ErrHistoryStorage {
				t.Fatal("invalid guarded history became writable")
			}
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, []byte(body)) {
				t.Fatal("invalid guarded history was repaired or normalized")
			}
		})
	}
}

func TestGuardedHistoryReadOnlyTargetIsRefusedWithoutRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	body := []byte("[]")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal("cannot prepare generated readonly history")
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0600) })
	owner := guardedHistory(t, path)
	if owner.StorageError() != chat.ErrHistoryStorage || owner.ClearAllChat() != chat.ErrHistoryStorage {
		t.Fatal("readonly history bypassed the native writable-file policy")
	}
	got, err := os.ReadFile(path)
	entries, dirErr := os.ReadDir(filepath.Dir(path))
	if err != nil || dirErr != nil || !bytes.Equal(got, body) || len(entries) != 1 {
		t.Fatal("readonly refusal changed bytes or created artifacts")
	}
}

func TestGuardedHistoryConsumesActualNativePublicationOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name, fault string
		committed   bool
	}{
		{"known noncommit", "1175", false},
		{"uncertain partial", "1177", false},
		{"committed cleanup warning", "marker cleanup", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			old := encodePublicationHistory(t, publicationHistoryRows()[:1])
			if err := os.WriteFile(path, old, 0600); err != nil {
				t.Fatal(err)
			}
			store := &localFileStore{disk: newConfigDiskStore(path)}
			owner := chat.NewHistoryWithStorage(path, store)
			guardedRows(t, owner)
			ops := &faultDisk{fault: tc.fault}
			store.disk.ops = ops
			err := owner.AddMessage(models.ChatMessage{ID: "new-result", PeerID: "generated", At: publicationHistoryRows()[0].At, Text: "generated publication"})
			if (err == nil) != tc.committed || owner.StorageError() != chat.ErrHistoryStorage || ops.mutations != 1 {
				t.Fatal("history confused committed warning with failed/unknown publication")
			}
			wantRows := 1
			if tc.committed {
				wantRows++
			}
			if len(owner.GetMessages()) != wantRows || owner.ClearAllChat() != chat.ErrHistoryStorage || ops.mutations != 1 {
				t.Fatal("history lost its known cache or retried blocked storage")
			}
			if tc.committed {
				body, readErr := os.ReadFile(path)
				var rows []models.ChatMessage
				if readErr != nil || json.Unmarshal(body, &rows) != nil || !reflect.DeepEqual(rows, owner.GetMessages()) {
					t.Fatal("committed cleanup warning did not publish matching RAM/disk history")
				}
			} else if tc.fault == "1175" {
				body, readErr := os.ReadFile(path)
				if readErr != nil || !bytes.Equal(body, old) {
					t.Fatal("known noncommit changed original history")
				}
			}
			if tc.fault != "1175" {
				fresh := guardedHistory(t, path)
				if fresh.StorageError() != chat.ErrHistoryStorage || len(fresh.GetMessages()) != 0 || fresh.ClearAllChat() != chat.ErrHistoryStorage {
					t.Fatal("restart crossed recovery barrier or fabricated fresh history")
				}
			}
		})
	}
}
