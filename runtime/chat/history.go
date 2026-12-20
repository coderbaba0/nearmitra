// Package chat manages chat message history persistence, reactions, and conversational querying.
package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
)

// HistoryManager provides thread-safe chat storage and search.
type HistoryManager struct {
	mu         sync.RWMutex
	messages   []models.ChatMessage
	path       string
	storageErr error
	store      localfile.Store
	guarded    bool
	// Cached from successfully loaded/published bytes, never recomputed by a poll.
	pollRevision string
	// Temporary test owners may lower this; zero uses the approved ceiling.
	metadataLimit int64
	// Explicit compatibility fixtures may configure this fault seam before
	// use. It takes priority over store and runs under mu without reentry.
	// Production composition leaves it nil and requires the guarded store.
	writeFile func(string, []byte, os.FileMode) error
}

var (
	historyInstance     *HistoryManager
	historyOnce         sync.Once
	ErrAmbiguousMessage = errors.New("message context is ambiguous")
	ErrHistoryStorage   = errors.New("chat history storage is unavailable or invalid; saved data was not automatically repaired")
	ErrHistoryCandidate = errors.New("chat message could not be stored because its data is unsupported")
	ErrHistorySelection = errors.New("chat history selection must contain bounded unique exact identities")
	ErrHistoryRevision  = errors.New("chat history changed; review the current conversation before clearing")
)

// GetHistory returns the production owner with its platform store supplied by
// composition. Missing storage fails closed; it never selects the legacy writer.
func GetHistory(factory localfile.Factory) *HistoryManager {
	historyOnce.Do(func() {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = "."
		}
		dir := filepath.Join(appData, "NearMitra")
		path := filepath.Join(dir, "chat_history.json")
		var store localfile.Store
		if factory != nil {
			store = factory(path)
		}
		historyInstance = NewHistoryWithStorage(path, store)
	})
	return historyInstance
}

func (hm *HistoryManager) load() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	if hm.storageErr != nil {
		return
	}
	var data []byte
	if hm.guarded {
		if hm.store == nil {
			hm.storageErr = ErrHistoryStorage
			return
		}
		result, err := hm.store.Read()
		if err != nil {
			hm.storageErr = historyReadError(err)
			return
		}
		if !result.Exists {
			return
		}
		data = result.Data
	} else {
		var err error
		data, err = readHistoryMetadata(hm.path, hm.metadataLimitUnsafe())
		if err != nil {
			if os.IsNotExist(err) {
				if _, statErr := os.Lstat(hm.path); os.IsNotExist(statErr) {
					return // First use only; an existing dangling link is not absence.
				}
			}
			hm.storageErr = historyReadError(err)
			return
		}
	}
	if int64(len(data)) > hm.metadataLimitUnsafe() {
		hm.storageErr = ErrHistorySizeLimit
		return
	}
	trimmed := bytes.TrimSpace(data)
	var candidate []models.ChatMessage
	if len(trimmed) == 0 || !utf8.Valid(data) || trimmed[0] != '[' && !bytes.Equal(trimmed, []byte("null")) || json.Unmarshal(data, &candidate) != nil {
		hm.storageErr = ErrHistoryStorage
		return
	}
	hm.messages = candidate
	hm.pollRevision = historyContentRevision(data)
}

// saveCandidateUnsafe consumes an exclusively owned row slice. Every caller
// allocates it separately from hm.messages; attachment graphs may still be
// borrowed until validation succeeds. It publishes only after known commit.
// A cleanup warning follows a committed write: publish that candidate, then
// block future mutations. Failed/unknown publication preserves the old cache.
// The explicit legacy writer can still partially modify bytes on an error.
func (hm *HistoryManager) saveCandidateUnsafe(candidate []models.ChatMessage) error {
	if hm.storageErr != nil {
		return hm.storageErr
	}
	data, err := json.MarshalIndent(candidate, "", "  ")
	if err != nil {
		return ErrHistoryCandidate
	}
	if int64(len(data)) > hm.metadataLimitUnsafe() {
		// A rejected proposal is not a failed store. Keep the valid cache and
		// revision available so a smaller retry or explicit clear can succeed.
		return ErrHistorySizeLimit
	}
	// Capture before any provider/test callback can retain or modify data.
	revision := historyContentRevision(data)
	// Validate first so unsupported/cyclic candidates keep the existing error
	// path. Detach JSON graphs before the writer can retain or mutate inputs.
	detachHistoryAttachmentsInPlace(candidate)
	writer := hm.writeFile
	if writer == nil && hm.guarded {
		if hm.store == nil {
			hm.storageErr = ErrHistoryStorage
			return hm.storageErr
		}
		result := hm.store.Write(data)
		if result.Outcome != localfile.Committed || result.Err != nil {
			hm.storageErr = ErrHistoryStorage
			if result.Outcome == localfile.NotCommitted {
				// This candidate passed the local preflight; a provider size
				// failure describes saved storage and must remain sticky.
				hm.storageErr = historyReadError(result.Err)
			}
			return hm.storageErr
		}
		hm.messages = candidate
		hm.pollRevision = revision
		if result.Warning != nil {
			hm.storageErr = ErrHistoryStorage
		}
		return nil
	}
	if writer == nil {
		writer = os.WriteFile
	}
	if err := writer(hm.path, data, 0644); err != nil {
		hm.storageErr = ErrHistoryStorage
		return hm.storageErr
	}
	hm.messages = candidate
	hm.pollRevision = revision
	return nil
}

// Internal candidates need only independent rows until JSON validation succeeds.
func copyHistoryRows(messages []models.ChatMessage) []models.ChatMessage {
	result := make([]models.ChatMessage, len(messages))
	copy(result, messages)
	return result
}

func copyHistoryMessages(messages []models.ChatMessage) []models.ChatMessage {
	result := copyHistoryRows(messages)
	detachHistoryAttachmentsInPlace(result)
	return result
}

// The rows must already belong exclusively to the caller. Replacing their
// attachment fields preserves borrowed graphs without cloning the rows again.
func detachHistoryAttachmentsInPlace(messages []models.ChatMessage) {
	for i := range messages {
		messages[i].Attachment = copyHistoryAttachment(messages[i].Attachment)
	}
}

// Copy only builtin JSON object/array graphs used by browser input and saved
// history. Unknown named/custom values retain their legacy concrete semantics;
// this is not a general-purpose copy of arbitrary interface values. Callers
// must not mutate inputs concurrently with a history operation.
func copyHistoryAttachment(value interface{}) interface{} {
	switch value := value.(type) {
	case map[string]interface{}:
		if value == nil {
			return value
		}
		result := make(map[string]interface{}, len(value))
		for key, item := range value {
			result[key] = copyHistoryAttachment(item)
		}
		return result
	case []interface{}:
		if value == nil {
			return value
		}
		result := make([]interface{}, len(value))
		for i, item := range value {
			result[i] = copyHistoryAttachment(item)
		}
		return result
	default:
		return value
	}
}

// StorageError reports a sticky read/write failure without disclosing paths,
// message text or raw filesystem errors. Repair requires a new owner/process.
func (hm *HistoryManager) StorageError() error {
	if hm == nil {
		return ErrHistoryStorage
	}
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.storageErr
}

// Snapshot returns the last successful cache and its status under one lock.
// It detaches rows and builtin JSON attachment graphs without marshaling or
// changing their interface representation. Unknown custom values are unchanged.
func (hm *HistoryManager) Snapshot() ([]models.ChatMessage, error) {
	if hm == nil {
		return []models.ChatMessage{}, ErrHistoryStorage
	}
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return copyHistoryMessages(hm.messages), hm.storageErr
}

// AddMessage appends a message or refreshes its existing legacy conversation
// context. PeerID is a stored claim, not an authenticated identity. Address and
// LAN/WAN changes do not change a nonempty PeerID's context; a changed claim is
// never inferred to be the same conversation from a matching message ID.
func (hm *HistoryManager) AddMessage(msg models.ChatMessage) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	if hm.storageErr != nil {
		return hm.storageErr
	}
	if msg.At.IsZero() {
		msg.At = time.Now()
	}
	index, idMatches := -1, 0
	for i, previous := range hm.messages {
		if msg.ID == "" || previous.ID != msg.ID {
			continue
		}
		idMatches++
		if sameMessageContext(previous, msg) {
			if index != -1 {
				return ErrAmbiguousMessage
			}
			index = i
		}
	}
	if msg.PeerID == "" && msg.PeerIP == "" && idMatches > 1 {
		return ErrAmbiguousMessage
	}
	if index != -1 {
		// Delivery/status refreshes must not discard independent reaction updates.
		msg.Reaction = hm.messages[index].Reaction
		msg.LocalReaction = hm.messages[index].LocalReaction
		candidate := copyHistoryRows(hm.messages)
		candidate[index] = msg
		return hm.saveCandidateUnsafe(candidate)
	}
	candidate := make([]models.ChatMessage, len(hm.messages)+1)
	copy(candidate, hm.messages)
	candidate[len(hm.messages)] = msg
	return hm.saveCandidateUnsafe(candidate)
}

func sameMessageContext(a, b models.ChatMessage) bool {
	if a.PeerID != b.PeerID || a.Mine != b.Mine || a.IsAi != b.IsAi {
		return false
	}
	// Old address-only rows retain their explicit address context. An address
	// cannot connect a different nonempty peer claim to a saved conversation.
	return a.PeerID != "" || a.PeerIP == b.PeerIP
}

// messageIndexUnsafe returns no selection for either a missing or ambiguous
// context. The caller holds hm.mu; this helper never mutates or rewrites rows.
func (hm *HistoryManager) messageIndexUnsafe(id string, matches func(models.ChatMessage) bool) int {
	index := -1
	for i, message := range hm.messages {
		if message.ID != id || matches != nil && !matches(message) {
			continue
		}
		if index != -1 {
			return -1
		}
		index = i
	}
	return index
}

// AddReaction updates or sets reaction on a targeted message.
func (hm *HistoryManager) AddReaction(msgID string, emoji string) bool {
	return hm.SetReaction(msgID, emoji)
}

// GetMessages returns all chat messages.
func (hm *HistoryManager) GetMessages() []models.ChatMessage {
	messages, _ := hm.Snapshot()
	return messages
}

// FindMessageByID resolves only an unambiguous saved row. It reads no file or
// provider and rewrites no history. Duplicate IDs, even identical rows, are not
// enough to select an attachment or forwarding source. This is not an issuer
// identity check or a replacement for scoped write/update semantics.
func (hm *HistoryManager) FindMessageByID(id string) (models.ChatMessage, bool) {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	index := hm.messageIndexUnsafe(id, nil)
	if index == -1 {
		return models.ChatMessage{}, false
	}
	message := hm.messages[index]
	message.Attachment = copyHistoryAttachment(message.Attachment)
	return message, true
}

// SetReaction updates reaction on a targeted message.
func (hm *HistoryManager) SetReaction(msgID string, emoji string) bool {
	changed, _ := hm.SetReactionWithError(msgID, emoji)
	return changed
}

// SetReactionWithError preserves ambiguous/missing selection as false,nil;
// persistence failure is a separate per-attempt error, never success.
func (hm *HistoryManager) SetReactionWithError(msgID string, emoji string) (bool, error) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	return hm.setReactionUnsafe(hm.messageIndexUnsafe(msgID, nil), emoji, false)
}

// storedConversation matches a declared context exactly. A current route or
// display name cannot attribute another saved claim (including address-only
// history) to a different device. This does not authenticate the declared ID.
func storedConversation(m models.ChatMessage, peerID, peerIP string) bool {
	if peerID != "" {
		return m.PeerID == peerID
	}
	return peerIP != "" && (m.PeerID == peerIP || m.PeerID == "" && m.PeerIP == peerIP)
}

// GetMessagesForPeer retrieves only the requested stored conversation.
func (hm *HistoryManager) GetMessagesForPeer(peerID string, peerIP string, isAI bool) []models.ChatMessage {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	var result []models.ChatMessage
	for _, m := range hm.messages {
		if storedConversation(m, peerID, peerIP) && m.IsAi == isAI {
			m.Attachment = copyHistoryAttachment(m.Attachment)
			result = append(result, m)
		}
	}
	return result
}

// ClearChat removes the selected stored conversation. senderName remains in the
// private legacy signature for compatibility; a display name is not a selector.
func (hm *HistoryManager) ClearChat(peerID string, peerIP string, senderName ...string) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	if hm.storageErr != nil {
		return hm.storageErr
	}

	filtered := make([]models.ChatMessage, 0, len(hm.messages))
	for _, m := range hm.messages {
		if !storedConversation(m, peerID, peerIP) {
			filtered = append(filtered, m)
		}
	}
	return hm.saveCandidateUnsafe(filtered)
}

// ClearChatIDs clears one explicitly reviewed set of declared peer IDs in one
// locked mutation/publication. It performs no canonical alias, display-name or
// address fallback. Legacy empty-ID/address-only rows are not selected by it.
// Callers must not mutate the input slice concurrently with this operation.
func (hm *HistoryManager) ClearChatIDs(peerIDs []string) error {
	return hm.clearChatIDs(peerIDs, "")
}

// ClearChatIDsAtRevision additionally compares the accepted saved-content
// revision under the same mutation lock. A stale review/replayed request cannot
// clear later content. The revision remains a content observation, not a nonce
// or an authenticated identity/permission token.
func (hm *HistoryManager) ClearChatIDsAtRevision(peerIDs []string, expectedRevision string) error {
	if len(expectedRevision) != 64 || strings.Trim(expectedRevision, "0123456789abcdef") != "" {
		return ErrHistorySelection
	}
	return hm.clearChatIDs(peerIDs, expectedRevision)
}

func (hm *HistoryManager) clearChatIDs(peerIDs []string, expectedRevision string) error {
	if len(peerIDs) == 0 || len(peerIDs) > 64 {
		return ErrHistorySelection
	}
	selected := make(map[string]struct{}, len(peerIDs))
	for _, id := range peerIDs {
		if len(id) == 0 || len(id) > 512 || strings.TrimSpace(id) == "" || !utf8.ValidString(id) {
			return ErrHistorySelection
		}
		if _, duplicate := selected[id]; duplicate {
			return ErrHistorySelection
		}
		selected[id] = struct{}{}
	}
	hm.mu.Lock()
	defer hm.mu.Unlock()
	if hm.storageErr != nil {
		return hm.storageErr
	}
	currentRevision := hm.pollRevision
	if currentRevision == "" {
		currentRevision = emptyHistoryContentRevision
	}
	if expectedRevision != "" && expectedRevision != currentRevision {
		return ErrHistoryRevision
	}
	filtered := make([]models.ChatMessage, 0, len(hm.messages))
	for _, message := range hm.messages {
		if _, remove := selected[message.PeerID]; !remove {
			filtered = append(filtered, message)
		}
	}
	return hm.saveCandidateUnsafe(filtered)
}

// ClearAllChat removes all chat messages from storage.
func (hm *HistoryManager) ClearAllChat() error {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	return hm.saveCandidateUnsafe(make([]models.ChatMessage, 0))
}

// SetPeerReaction uses the existing caller-supplied legacy peer aliases and
// refuses ambiguous rows. These aliases are not authenticated identities.
func (hm *HistoryManager) SetPeerReaction(id, emoji string, aliases ...string) bool {
	changed, _ := hm.SetPeerReactionWithError(id, emoji, aliases...)
	return changed
}

// SetPeerReactionWithError keeps legacy peer matching and reports a failed
// persistence attempt separately from a missing or ambiguous message.
func (hm *HistoryManager) SetPeerReactionWithError(id, emoji string, aliases ...string) (bool, error) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hasPeerClaim := false
	for _, alias := range aliases {
		if alias != "" && net.ParseIP(alias) == nil {
			hasPeerClaim = true
		}
	}
	index := hm.messageIndexUnsafe(id, func(m models.ChatMessage) bool {
		for _, alias := range aliases {
			if alias == "" {
				continue
			}
			if hasPeerClaim {
				if net.ParseIP(alias) == nil && m.PeerID == alias {
					return true
				}
			} else if m.PeerID == alias || m.PeerIP == alias {
				return true
			}
		}
		return false
	})
	return hm.setReactionUnsafe(index, emoji, false)
}
func (hm *HistoryManager) SetLocalReaction(id, emoji string) bool {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	changed, _ := hm.setReactionUnsafe(hm.messageIndexUnsafe(id, nil), emoji, true)
	return changed
}

// SetLocalReactionForMessage retains the exact context resolved before sending
// a reaction. A newly received colliding ID must not redirect that saved update.
func (hm *HistoryManager) SetLocalReactionForMessage(message models.ChatMessage, emoji string) bool {
	changed, _ := hm.SetLocalReactionForMessageWithError(message, emoji)
	return changed
}

// SetLocalReactionForMessageWithError commits only the previously resolved
// message context, and never reports a failed persistence attempt as changed.
func (hm *HistoryManager) SetLocalReactionForMessageWithError(message models.ChatMessage, emoji string) (bool, error) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	index := hm.messageIndexUnsafe(message.ID, func(saved models.ChatMessage) bool {
		return sameMessageContext(saved, message)
	})
	return hm.setReactionUnsafe(index, emoji, true)
}

func (hm *HistoryManager) setReactionUnsafe(index int, emoji string, local bool) (bool, error) {
	if hm.storageErr != nil {
		return false, hm.storageErr
	}
	if index == -1 {
		return false, nil
	}
	candidate := copyHistoryRows(hm.messages)
	if local {
		candidate[index].LocalReaction = emoji
	} else {
		candidate[index].Reaction = emoji
	}
	if err := hm.saveCandidateUnsafe(candidate); err != nil {
		return false, err
	}
	return true, nil
}

// NewHistory retains the legacy file behavior for compatibility fixtures.
// Production composition uses GetHistory or NewHistoryWithStorage instead.
func NewHistory(path string) *HistoryManager {
	hm := &HistoryManager{path: path, messages: make([]models.ChatMessage, 0)}
	hm.load()
	return hm
}

// NewHistoryWithStorage opens one repository using its own revision-aware store.
// It performs no directory creation, recovery or legacy fallback before Read.
func NewHistoryWithStorage(path string, store localfile.Store) *HistoryManager {
	hm := &HistoryManager{path: path, messages: make([]models.ChatMessage, 0), store: store, guarded: true}
	hm.load()
	return hm
}

// AttachmentDirectory stores browser-selected outgoing bytes for later forwarding.
func (hm *HistoryManager) AttachmentDirectory() string {
	return filepath.Join(filepath.Dir(hm.path), "SentAttachments")
}
