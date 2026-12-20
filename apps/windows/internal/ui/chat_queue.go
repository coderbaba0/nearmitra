package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/transfer"
	"nearmitra-windows-app/transports/wan"
)

// queue_only is an explicit save-only variant of the existing authenticated
// send request. It owns no worker, payload cache, transport, permission or store.
// Only a later current-route send may change this saved intent to Sent.
func stableQueuedChatID(id string) bool {
	return id != "" && len(id) <= 256 && utf8.ValidString(id) && strings.TrimSpace(id) == id &&
		id != "unknown_device_id" && !strings.HasPrefix(id, "manual_") && !strings.Contains(id, "://") &&
		net.ParseIP(id) == nil && strings.IndexFunc(id, unicode.IsControl) < 0
}

func queuedChatConflictStatus(err error) int {
	if errors.Is(err, chat.ErrHistorySelection) || errors.Is(err, chat.ErrAmbiguousMessage) {
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}

func (hs *HTTPServer) persistQueuedTextAttempt(ctx context.Context, msg models.ChatMessage, send func(models.ChatMessage) error) (models.ChatMessage, int, error) {
	if ctx == nil || ctx.Err() != nil {
		return msg, http.StatusInternalServerError, fmt.Errorf("queued attempt was cancelled")
	}
	claimed, err := hs.chatMgr.ClaimQueuedText(msg)
	if err != nil {
		return msg, queuedChatConflictStatus(err), err
	}
	return hs.completeOutgoingSend(ctx, claimed, "Queued", send)
}

func currentQueuedNearbyPeer(peers []*models.Peer, id, ip string) (*models.Peer, error) {
	var selected *models.Peer
	if !stableQueuedChatID(id) || ip == "" {
		return nil, fmt.Errorf("queued recipient is unavailable")
	}
	for _, peer := range peers {
		if peer == nil {
			continue
		}
		if peer.ID == id || peer.InternetDeviceID != "" && peer.InternetDeviceID == id {
			if selected != nil || !peer.IsOnline || peer.IP != ip {
				return nil, fmt.Errorf("queued recipient changed")
			}
			selected = peer
		} else if peer.IP == ip {
			return nil, fmt.Errorf("queued recipient changed")
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("queued recipient is unavailable")
	}
	return selected, nil
}

func (hs *HTTPServer) handleQueuedChatAttempt(w http.ResponseWriter, r *http.Request, msg models.ChatMessage) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if !stableQueuedChatID(msg.PeerID) || !msg.Mine || msg.IsAi || msg.Status != "Sending" {
		http.Error(w, "An exact queued text intent is required", http.StatusBadRequest)
		return
	}
	if msg.IsWan {
		// WAN bytes remain owned by the existing browser channel. This request
		// only claims its local saved intent before that owner may emit bytes.
		if msg.PeerIP != "wan://"+msg.PeerID {
			http.Error(w, "Queued WAN recipient changed", http.StatusConflict)
			return
		}
		reader, ok := hs.wanRequestService().(interface{ GetState() *wan.WanState })
		if !ok {
			http.Error(w, "WAN saved state is unavailable", http.StatusConflict)
			return
		}
		state := reader.GetState()
		matches := 0
		if state != nil && state.InternetModeEnabled && state.TrustedStorageError == "" {
			for _, peer := range state.TrustedDevices {
				if peer != nil && peer.ID == msg.PeerID {
					matches++
				}
			}
		}
		if matches != 1 {
			http.Error(w, "Queued WAN saved recipient changed", http.StatusConflict)
			return
		}
		if r.Context().Err() != nil {
			http.Error(w, "Queued WAN claim was cancelled", http.StatusInternalServerError)
			return
		}
		claimed, err := hs.chatMgr.ClaimQueuedText(msg)
		if err != nil {
			http.Error(w, "Queued intent was already claimed or changed", queuedChatConflictStatus(err))
			return
		}
		if r.Context().Err() != nil {
			return // Sending remains non-retryable after a lost/cancelled claim.
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(claimed)
		return
	}
	var peers []*models.Peer
	if hs.discovery != nil {
		peers = hs.discovery.GetPeers()
	}
	peer, err := currentQueuedNearbyPeer(peers, msg.PeerID, msg.PeerIP)
	if err != nil {
		http.Error(w, "Queued Nearby recipient is unavailable", http.StatusServiceUnavailable)
		return
	}
	stored, status, err := hs.persistQueuedTextAttempt(r.Context(), msg, func(pending models.ChatMessage) error {
		return transfer.SendTextMessageContext(r.Context(), peer.IP, pending.ID, pending.Text, pending)
	})
	if err != nil {
		http.Error(w, "Queued delivery or saving was not confirmed", status)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stored)
}

func knownQueuedChatPeer(msg models.ChatMessage, peers []*models.Peer, history []models.ChatMessage, trusted []*wan.WanDevice) bool {
	if !stableQueuedChatID(msg.PeerID) {
		return false
	}
	if msg.IsWan && msg.PeerIP != "wan://"+msg.PeerID {
		return false
	}
	if !msg.IsWan {
		matches := 0
		for _, peer := range peers {
			if peer == nil {
				continue
			}
			match := peer.ID == msg.PeerID || peer.InternetDeviceID != "" && peer.InternetDeviceID == msg.PeerID
			if match {
				if msg.PeerIP != "" && msg.PeerIP != peer.IP {
					return false
				}
				matches++
			} else if msg.PeerIP != "" && peer.IP == msg.PeerIP {
				return false // A different cached occupant cannot inherit this intent.
			}
		}
		if matches > 1 {
			return false
		}
		if matches == 1 {
			return true
		}
	} else {
		matches := 0
		for _, peer := range trusted {
			if peer != nil && peer.ID == msg.PeerID {
				matches++
			}
		}
		if matches > 1 {
			return false
		}
		if matches == 1 {
			return true
		}
	}
	for _, saved := range history {
		if !saved.IsAi && saved.PeerID == msg.PeerID && saved.IsWan == msg.IsWan &&
			(msg.PeerIP == "" || saved.PeerIP == msg.PeerIP) {
			return true
		}
	}
	return false
}

func (hs *HTTPServer) handleQueueChatText(w http.ResponseWriter, r *http.Request, msg models.ChatMessage) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if !msg.Mine || msg.IsAi || msg.Kind != "text" || strings.TrimSpace(msg.Text) == "" ||
		len(msg.Text) > 128*1024 || msg.FileName != "" || msg.FilePath != "" || msg.FileSize != 0 || msg.Attachment != nil {
		http.Error(w, "Only a saved-recipient text message can be queued", http.StatusBadRequest)
		return
	}
	history, err := hs.chatMgr.Snapshot()
	if err != nil {
		http.Error(w, "Chat history is unavailable", http.StatusInternalServerError)
		return
	}
	for _, saved := range history {
		if saved.ID == msg.ID {
			http.Error(w, "Message already exists; inspect its current delivery state", http.StatusConflict)
			return
		}
	}
	var peers []*models.Peer
	if hs.discovery != nil {
		peers = hs.discovery.GetPeers()
	}
	known := knownQueuedChatPeer(msg, peers, history, nil)
	if !known && msg.IsWan {
		// This is a passive cached snapshot of the existing service on an
		// explicit request, never a start, poll, pairing action or new owner.
		if reader, ok := hs.wanRequestService().(interface{ GetState() *wan.WanState }); ok {
			if state := reader.GetState(); state != nil && state.TrustedStorageError == "" {
				known = knownQueuedChatPeer(msg, peers, history, state.TrustedDevices)
			}
		}
	}
	if !known {
		http.Error(w, "The saved recipient changed or is unavailable", http.StatusConflict)
		return
	}
	if err := r.Context().Err(); err != nil {
		http.Error(w, "The queue request was cancelled", http.StatusInternalServerError)
		return
	}
	msg.Status = "Queued"
	if err := hs.chatMgr.InsertQueuedText(msg); err != nil {
		if errors.Is(err, chat.ErrAmbiguousMessage) {
			http.Error(w, "Message already exists; inspect its current delivery state", http.StatusConflict)
			return
		}
		http.Error(w, "Message queue saving could not be confirmed", http.StatusInternalServerError)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(msg)
}
