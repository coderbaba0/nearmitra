package chat

import (
	"errors"

	"nearmitra-windows-app/protocols/models"
)

// HistoryPageRows bounds cloned rows per page, not encoded bytes or total RAM.
// A single legacy row can occupy much of the approved metadata-file ceiling.
const HistoryPageRows = 128

var ErrHistoryPage = errors.New("invalid saved-history page cursor")

type HistoryPage struct {
	Messages                  []models.ChatMessage
	Revision                  string
	Offset, NextOffset, Total int
	Unchanged, Restart        bool
	Err, RequestErr           error
}

// SnapshotPage reads the one existing owner. Offsets refer to stored row order,
// including duplicate/empty IDs; timestamps and peer claims are not cursors.
// Continuations must match exactly. No old snapshot/session cache is retained.
func (hm *HistoryManager) SnapshotPage(expected string, offset int) HistoryPage {
	if hm == nil {
		return HistoryPage{Err: ErrHistoryStorage}
	}
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	revision := hm.pollRevision
	if revision == "" {
		revision = emptyHistoryContentRevision
	}
	result := HistoryPage{Revision: revision, Offset: offset, Total: len(hm.messages), Err: hm.storageErr}
	if offset < 0 || offset > 0 && expected == "" {
		result.RequestErr = ErrHistoryPage
		return result
	}
	if result.Err != nil {
		return result // Health never becomes a successful empty/partial snapshot.
	}
	if offset > 0 && expected != revision {
		result.Restart = true
		return result
	}
	if offset > len(hm.messages) {
		result.RequestErr = ErrHistoryPage
		return result
	}
	if offset == 0 && expected != "" && expected == revision {
		result.Unchanged = true
		return result
	}
	end := offset + min(HistoryPageRows, len(hm.messages)-offset)
	result.Messages = copyHistoryMessages(hm.messages[offset:end])
	result.NextOffset = end
	return result
}
