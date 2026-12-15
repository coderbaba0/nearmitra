//go:build windows

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
)

// Historical mechanism evidence: the private native writer receives generated
// history bytes. NewHistory below deliberately exercises the legacy fixture
// constructor. The desktop now injects guarded storage instead; its integration
// tests live in history_store_integration_windows_test.go.
func publicationHistoryRows() []models.ChatMessage {
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	return []models.ChatMessage{
		{
			ID: "shared-message-id", PeerID: "peer-a", PeerIP: "192.0.2.17", Sender: "Synthetic",
			Text: "नमस्ते — generated history", Mine: true, At: at, Kind: "file", Status: "Sent",
			FileName: "synthetic.txt", FilePath: "synthetic-saved-attachment", FileSize: 17,
			Reaction: "👍", LocalReaction: "❤️", ReplyToID: "reply-id", ReplyToSender: "Synthetic reply", ReplyToText: "उत्तर",
			Attachment: map[string]interface{}{"source": "synthetic", "simulated": true},
		},
		{ID: "shared-message-id", PeerID: "peer-b", Sender: "Other synthetic peer", Text: "other conversation", Mine: true, At: at, Kind: "text", Status: "Delivered", Reaction: "other reaction"},
		{ID: "shared-message-id", PeerID: "peer-a", Sender: "Synthetic", Text: "opposite direction", Mine: false, At: at, Kind: "text", Status: "Delivered"},
		{ID: "shared-message-id", PeerID: "peer-a", Sender: "Synthetic AI", Text: "separate AI context", Mine: true, IsAi: true, IsWan: true, At: at, Kind: "ai", Status: "Sent"},
	}
}

func encodePublicationHistory(t *testing.T, rows []models.ChatMessage) []byte {
	t.Helper()
	body, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal("cannot encode generated history evidence")
	}
	return body
}

func assertPublishedHistory(t *testing.T, path string, body []byte) *chat.HistoryManager {
	t.Helper()
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(actual, body) {
		t.Fatal("native publication changed generated history bytes")
	}
	var expected []models.ChatMessage
	if json.Unmarshal(body, &expected) != nil {
		t.Fatal("generated publication payload is not legacy history JSON")
	}
	if expected == nil {
		expected = make([]models.ChatMessage, 0)
	}
	owner := chat.NewHistory(path)
	rows, err := owner.Snapshot()
	if err != nil || !reflect.DeepEqual(rows, expected) {
		t.Fatal("actual history reader changed generated legacy data")
	}
	return owner
}

func assertPublicationArtifactsClean(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 2 {
		t.Fatal("successful prototype publication left unexpected artifacts")
	}
	for _, entry := range entries {
		if entry.Name() != filepath.Base(path) && entry.Name() != filepath.Base(path)+".lock-v1" {
			t.Fatal("successful prototype publication retained a stage, backup or marker")
		}
	}
}

func TestHistoryPublicationEvidenceNativeFirstCreateAndReplacement(t *testing.T) {
	rows := publicationHistoryRows()
	for _, test := range []struct {
		name string
		body []byte
	}{
		{"legacy null", []byte(" \nnull\t")},
		{"empty array", []byte("[]")},
		{"UTF8 scoped duplicate IDs reactions and attachment", encodePublicationHistory(t, rows)},
		{"unknown legacy field", []byte(`[{"id":"legacy","peer_id":"peer-a","text":"नमस्ते","future_field":{"value":true}}]`)},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			store := newConfigDiskStore(path)
			initial, err := store.read()
			if err != nil || initial.exists {
				t.Fatal("cannot initialize absent prototype history target")
			}
			result := store.write(test.body)
			if result.outcome != committed || result.err != nil || result.warning != nil {
				t.Fatal("first native publication of generated history failed")
			}
			owner := assertPublishedHistory(t, path, test.body)
			if test.name == "UTF8 scoped duplicate IDs reactions and attachment" {
				if _, found := owner.FindMessageByID("shared-message-id"); found || len(owner.GetMessagesForPeer("peer-a", "", false)) != 2 || len(owner.GetMessagesForPeer("peer-a", "", true)) != 1 {
					t.Fatal("native publication changed actual history context or ambiguity rules")
				}
			}
			before, err := (nativeDiskOps{}).inspect(path)
			if err != nil {
				t.Fatal("cannot inspect first prototype history publication")
			}
			replacementRows := publicationHistoryRows()
			replacementRows[0].Status = "Delivered"
			replacementRows[0].Text = "दूसरी complete generated version"
			replacement := encodePublicationHistory(t, replacementRows)
			result = store.write(replacement)
			if result.outcome != committed || result.err != nil || result.warning != nil {
				t.Fatal("replacement native publication of generated history failed")
			}
			assertPublishedHistory(t, path, replacement)
			after, err := (nativeDiskOps{}).inspect(path)
			if err != nil || before.identity == after.identity || nativeAccessSignature(before.security) != nativeAccessSignature(after.security) {
				t.Fatal("native history replacement did not replace identity while preserving access")
			}
			assertPublicationArtifactsClean(t, path)
		})
	}
	t.Run("existing inherited access", checkHistoryPublicationInheritedAccess)
}

func checkHistoryPublicationInheritedAccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	beforeBody := []byte("[]")
	if os.WriteFile(path, beforeBody, 0600) != nil {
		t.Fatal("cannot prepare ordinary inherited-access history fixture")
	}
	before, err := (nativeDiskOps{}).inspect(path)
	if err != nil {
		t.Fatal("cannot inspect inherited-access history fixture")
	}
	beforePrincipals := nativeTargetPrincipals(t, path, before)
	store := newConfigDiskStore(path)
	if target, err := store.read(); err != nil || !bytes.Equal(target.data, beforeBody) {
		t.Fatal("prototype owner did not read existing generated history")
	}
	next := encodePublicationHistory(t, publicationHistoryRows())
	result := store.write(next)
	after, err := (nativeDiskOps{}).inspect(path)
	if result.outcome != committed || result.err != nil || result.warning != nil || err != nil || nativeAccessSignature(before.security) != nativeAccessSignature(after.security) {
		logNativeAccessDifference(t, before.security, after.security)
		t.Fatal("ordinary history fixture replacement changed inherited access or failed")
	}
	if nativeTargetPrincipals(t, path, after) != beforePrincipals {
		t.Fatal("ordinary history fixture replacement changed its owner/group")
	}
	assertPublishedHistory(t, path, next)
	assertPublicationArtifactsClean(t, path)
}

func TestHistoryPublicationEvidenceLegacyConstructorHardlinkCompatibility(t *testing.T) {
	root := t.TempDir()
	path, alias := filepath.Join(root, "history.json"), filepath.Join(root, "history-alias.json")
	rows := publicationHistoryRows()[:1]
	before := encodePublicationHistory(t, rows)
	if os.WriteFile(path, before, 0600) != nil || os.Link(path, alias) != nil {
		t.Fatal("cannot prepare generated hardlinked history fixture")
	}
	owner := chat.NewHistory(path)
	updated := rows[0]
	updated.Text = "generated legacy in-place update"
	if owner.AddMessage(updated) != nil {
		t.Fatal("existing history writer no longer accepts its synthetic hardlink")
	}
	canonical, err := os.ReadFile(path)
	linked, linkedErr := os.ReadFile(alias)
	firstInfo, firstErr := os.Stat(path)
	secondInfo, secondErr := os.Stat(alias)
	if err != nil || linkedErr != nil || firstErr != nil || secondErr != nil || !os.SameFile(firstInfo, secondInfo) || !bytes.Equal(canonical, linked) || bytes.Equal(canonical, before) {
		t.Fatal("legacy history hardlink behavior could not be established")
	}
	if _, err := (nativeDiskOps{}).inspect(path); !errors.Is(err, errUnsupportedConfigLocation) {
		t.Fatal("configuration native policy unexpectedly accepts linked history")
	}
	store := newConfigDiskStore(path)
	if _, err := store.read(); err == nil {
		t.Fatal("prototype store unexpectedly adopted the legacy hardlink policy")
	}
	if result := store.write([]byte("[]")); result.err == nil || result.outcome == committed {
		t.Fatal("rejected linked prototype target was reported committed")
	}
	after, err := os.ReadFile(path)
	aliasAfter, aliasErr := os.ReadFile(alias)
	entries, entriesErr := os.ReadDir(root)
	if err != nil || aliasErr != nil || entriesErr != nil || len(entries) != 2 || !bytes.Equal(after, canonical) || !bytes.Equal(aliasAfter, linked) {
		t.Fatal("prototype rejection changed linked history or created artifacts")
	}
	t.Log("LEGACY CONSTRUCTOR: writes through hardlinks; guarded desktop storage rejects them. Historical compatibility evidence only.")
}

func TestHistoryPublicationEvidenceLegacyConstructorMissingReaderBarrier(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	// Simulate only the namespace state, not a completed or recoverable history
	// transaction: there is deliberately no canonical file or automatic repair.
	if os.WriteFile(configPendingPath(path), []byte(`{"version":1}`), 0600) != nil {
		t.Fatal("cannot prepare generated pending-marker fixture")
	}
	owner := chat.NewHistory(path)
	rows, err := owner.Snapshot()
	if err != nil || len(rows) != 0 {
		t.Fatal("current history missing-file behavior changed during characterization")
	}
	store := newConfigDiskStore(path)
	if _, err := store.read(); err != errConfigRecovery {
		t.Fatal("prototype config reader ignored the pending marker")
	}
	if result := store.write([]byte("[]")); result.err != errConfigRecovery || result.outcome == committed {
		t.Fatal("prototype config writer ignored the pending marker")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("reader-barrier characterization created a canonical history")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(configPendingPath(path)) {
		t.Fatal("reader-barrier characterization changed recovery artifacts")
	}
	t.Log("LEGACY CONSTRUCTOR: missing canonical ignores a prototype marker; guarded desktop storage enforces the recovery barrier.")
}
