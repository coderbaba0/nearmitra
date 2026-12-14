package chat

import (
	"crypto/sha256"
	"encoding/hex"

	"nearmitra-windows-app/protocols/models"
)

// First-use history has the same full-snapshot array representation as [].
var emptyHistoryContentRevision = historyContentRevision([]byte("[]"))

func historyContentRevision(body []byte) string {
	digest := sha256.Sum256(body)
	return hex.EncodeToString(digest[:])
}

// HistorySnapshot is a cached content observation, not an event cursor or an
// authenticated identity. Messages is nil only when Unchanged is true; Err is
// independent, including when the last successful content has not changed.
type HistorySnapshot struct {
	Messages  []models.ChatMessage
	Revision  string
	Unchanged bool
	Err       error
}

// SnapshotIfChanged returns a detached full snapshot unless previous matches
// the cached content revision. Matching reads do not clone, hash or access
// storage. Only loaded or known-committed bytes establish a new revision.
func (hm *HistoryManager) SnapshotIfChanged(previous string) HistorySnapshot {
	if hm == nil {
		return HistorySnapshot{Messages: []models.ChatMessage{}, Err: ErrHistoryStorage}
	}
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	revision := hm.pollRevision
	if revision == "" {
		revision = emptyHistoryContentRevision
	}
	result := HistorySnapshot{Revision: revision, Err: hm.storageErr}
	if previous != "" && previous == revision {
		result.Unchanged = true
		return result
	}
	result.Messages = copyHistoryMessages(hm.messages)
	return result
}
