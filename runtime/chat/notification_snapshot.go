package chat

import (
	"strings"
	"time"
	"unicode/utf8"
)

// NotificationRows limits recent cached observations, not unread messages or a
// durable event queue. Arrivals between observations can exceed this window.
const NotificationRows = 64

// NotificationMessage deliberately has no body, file, attachment or reply fields.
// Identity values are exact cached claims, not authenticated device identities.
type NotificationMessage struct {
	ID     string    `json:"id"`
	PeerID string    `json:"peer_id"`
	PeerIP string    `json:"peer_ip"`
	Sender string    `json:"sender"`
	At     time.Time `json:"at"`
	IsWan  bool      `json:"is_wan"`
}

type NotificationSnapshot struct {
	Rows      []NotificationMessage
	Revision  string
	Unchanged bool
	Truncated bool
	Err       error
}

// NotificationSnapshot projects the latest eligible incoming non-AI metadata
// from the existing cache under one read lock. Rows retain stored order, oldest
// to newest; timestamps are untrusted labels, not ordering/cursor authority.
// Matching reads do not scan history, clone attachments, marshal or access the
// store. An unhealthy cache exposes no stale rows or usable revision.
func (hm *HistoryManager) NotificationSnapshot(previous string) NotificationSnapshot {
	if hm == nil {
		return NotificationSnapshot{Err: ErrHistoryStorage}
	}
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	if hm.storageErr != nil {
		return NotificationSnapshot{Err: hm.storageErr}
	}
	revision := hm.pollRevision
	if revision == "" {
		revision = emptyHistoryContentRevision
	}
	result := NotificationSnapshot{Revision: revision}
	if previous != "" && previous == revision {
		result.Unchanged = true
		return result
	}
	result.Rows = make([]NotificationMessage, 0, min(len(hm.messages), NotificationRows))
	for i := len(hm.messages) - 1; i >= 0; i-- {
		row := &hm.messages[i]
		if row.Mine || row.IsAi {
			continue
		}
		// Do not truncate an identity into a different operation target. Legacy
		// malformed/unaddressable rows stay in history, outside notifications.
		if row.ID == "" || row.PeerID == "" && row.PeerIP == "" ||
			!noticeIdentity(row.ID, 256) || !noticeIdentity(row.PeerID, 256) || !noticeIdentity(row.PeerIP, 128) {
			result.Truncated = true
			continue
		}
		if len(result.Rows) == NotificationRows {
			result.Truncated = true
			break
		}
		sender, clipped := noticeLabel(row.Sender, 128)
		result.Truncated = result.Truncated || clipped
		result.Rows = append(result.Rows, NotificationMessage{
			ID: row.ID, PeerID: row.PeerID, PeerIP: row.PeerIP,
			Sender: sender, At: row.At, IsWan: row.IsWan,
		})
	}
	for left, right := 0, len(result.Rows)-1; left < right; left, right = left+1, right-1 {
		result.Rows[left], result.Rows[right] = result.Rows[right], result.Rows[left]
	}
	return result
}

func noticeIdentity(value string, limit int) bool {
	return len(value) <= limit && utf8.ValidString(value)
}

func noticeLabel(value string, limit int) (string, bool) {
	clipped := len(value) > limit
	if clipped {
		value = value[:limit]
	}
	if !utf8.ValidString(value) {
		value = strings.ToValidUTF8(value, "")
		clipped = true
	}
	return value, clipped
}
