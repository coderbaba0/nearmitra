package chat

import (
	"strings"
	"time"

	"nearmitra-windows-app/protocols/models"
)

// InsertQueuedText publishes a new explicit text intent through this same
// history owner. The duplicate check and committed append share mu with all
// delivery updates: a stale queue request cannot rewind an existing message.
func (hm *HistoryManager) InsertQueuedText(msg models.ChatMessage) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	if hm.storageErr != nil {
		return hm.storageErr
	}
	if msg.ID == "" || msg.PeerID == "" || !msg.Mine || msg.IsAi || msg.Kind != "text" ||
		msg.Status != "Queued" || strings.TrimSpace(msg.Text) == "" || len(msg.Text) > 128*1024 ||
		msg.Attachment != nil || msg.FileName != "" || msg.FilePath != "" || msg.FileSize != 0 {
		return ErrHistoryCandidate
	}
	for _, previous := range hm.messages {
		if previous.ID == msg.ID {
			return ErrAmbiguousMessage
		}
	}
	if msg.At.IsZero() {
		msg.At = time.Now()
	}
	candidate := make([]models.ChatMessage, len(hm.messages)+1)
	copy(candidate, hm.messages)
	candidate[len(hm.messages)] = msg
	return hm.saveCandidateUnsafe(candidate)
}

// ClaimQueuedText atomically admits a single automatic attempt across all UI
// clients. A claim is local ownership, not acknowledgement by a remote device.
// Sending/uncertain/final rows never become eligible merely by replaying a stale
// Queued snapshot. The request cannot alter the saved message's payload/context.
func (hm *HistoryManager) ClaimQueuedText(expected models.ChatMessage) (models.ChatMessage, error) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	if hm.storageErr != nil {
		return models.ChatMessage{}, hm.storageErr
	}
	index := hm.messageIndexUnsafe(expected.ID, nil)
	if expected.ID == "" || index < 0 {
		return models.ChatMessage{}, ErrHistorySelection
	}
	saved := hm.messages[index]
	if saved.Status != "Queued" || !saved.Mine || saved.IsAi || saved.Attachment != nil ||
		(saved.Kind != "text" && saved.Kind != "") || strings.TrimSpace(saved.Text) == "" || len(saved.Text) > 128*1024 ||
		saved.FileName != "" || saved.FilePath != "" || saved.FileSize != 0 ||
		!sameMessageContext(saved, expected) || saved.IsWan != expected.IsWan || saved.Kind != expected.Kind ||
		saved.Text != expected.Text || saved.Sender != expected.Sender || !saved.At.Equal(expected.At) ||
		saved.ReplyToID != expected.ReplyToID || saved.ReplyToText != expected.ReplyToText || saved.ReplyToSender != expected.ReplyToSender ||
		saved.IsForwarded != expected.IsForwarded || expected.FileName != "" || expected.FilePath != "" || expected.FileSize != 0 || expected.Attachment != nil {
		return models.ChatMessage{}, ErrHistorySelection
	}
	// Only the current resolved address may change, under the server's exact
	// route validation. Independent stored reaction metadata remains intact.
	saved.PeerIP, saved.Status = expected.PeerIP, "Sending"
	candidate := copyHistoryRows(hm.messages)
	candidate[index] = saved
	if err := hm.saveCandidateUnsafe(candidate); err != nil {
		return models.ChatMessage{}, err
	}
	return saved, nil
}
