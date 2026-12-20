package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/transports/lan/transfer"
)

func (hs *HTTPServer) storedChatMessage(id string) (models.ChatMessage, bool) {
	return hs.chatMgr.FindMessageByID(id)
}

// The active LAN text handler uses the same store-before-transport order as
// attachments/forwarding. The provider runs outside the history lock. A failed
// final save cannot undo delivery, so callers return storage uncertainty and
// must not silently resend through another route.
func (hs *HTTPServer) persistChatSend(msg models.ChatMessage, send func(models.ChatMessage) error) (models.ChatMessage, int, error) {
	return hs.persistChatSendContext(context.Background(), msg, send)
}

func (hs *HTTPServer) persistChatSendContext(ctx context.Context, msg models.ChatMessage, send func(models.ChatMessage) error) (models.ChatMessage, int, error) {
	return hs.persistOutgoingSend(ctx, msg, "Queued", send)
}

// Ordinary transport failures retain the caller's existing status convention.
// A cancellation or uncertain delivery must not enter the automatic outbox.
// Native history writes remain synchronous and owned even after cancellation.
func (hs *HTTPServer) persistOutgoingSend(ctx context.Context, msg models.ChatMessage, ordinaryFailure string, send func(models.ChatMessage) error) (models.ChatMessage, int, error) {
	if ctx == nil {
		return msg, http.StatusInternalServerError, fmt.Errorf("send context is required")
	}
	if err := ctx.Err(); err != nil {
		return msg, http.StatusInternalServerError, err
	}
	msg.Status = "Sending"
	if err := hs.chatMgr.AddMessage(msg); err != nil {
		return msg, http.StatusInternalServerError, err
	}
	return hs.completeOutgoingSend(ctx, msg, ordinaryFailure, send)
}

// The caller has already committed its Sending admission through this same
// history owner, either an ordinary send or an atomic queued-attempt claim.
func (hs *HTTPServer) completeOutgoingSend(ctx context.Context, msg models.ChatMessage, ordinaryFailure string, send func(models.ChatMessage) error) (models.ChatMessage, int, error) {
	sendErr := ctx.Err()
	if sendErr == nil {
		sendErr = send(msg)
	}
	msg.Status = "Sent"
	if sendErr != nil && !transfer.IsDeliveryConfirmed(sendErr) {
		msg.Status = ordinaryFailure
		if transfer.IsDeliveryUncertain(sendErr) {
			msg.Status = "Delivery uncertain"
		} else if ctx.Err() != nil || transfer.IsSendCancellation(sendErr) {
			msg.Status = "Failed"
		}
	}
	if err := hs.chatMgr.AddMessage(msg); err != nil {
		return msg, http.StatusInternalServerError, err
	}
	if sendErr != nil {
		return msg, outgoingSendHTTPStatus(ctx, sendErr, http.StatusBadGateway), sendErr
	}
	// A successful provider result remains Sent on disk if cancellation arrives
	// during its final save or callback. It must not become a retryable failure.
	if err := ctx.Err(); err != nil {
		return msg, http.StatusInternalServerError, err
	}
	return msg, http.StatusOK, nil
}

func outgoingSendHTTPStatus(ctx context.Context, err error, ordinary int) int {
	if ctx != nil && ctx.Err() != nil || transfer.IsSendCancellation(err) || transfer.IsDeliveryUncertain(err) || transfer.IsDeliveryConfirmed(err) {
		return http.StatusInternalServerError
	}
	return ordinary
}

// Forward uses a stored message, never a browser-supplied arbitrary file path.
func (hs *HTTPServer) handleChatForward(w http.ResponseWriter, r *http.Request) {
	if err := r.Context().Err(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", 405)
		return
	}
	if !hs.requireChatStorage(w) {
		return
	}
	var body struct {
		ID     string `json:"id"`
		PeerID string `json:"peer_id"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		http.Error(w, "Invalid forward request", 400)
		return
	}
	original, ok := hs.storedChatMessage(body.ID)
	if !ok {
		http.Error(w, "Original message is not saved yet", 404)
		return
	}
	var ip string
	for _, p := range hs.discovery.GetPeers() {
		if p.IsOnline && (p.ID == body.PeerID || p.InternetDeviceID == body.PeerID) {
			ip = p.IP
			break
		}
	}
	if ip == "" {
		http.Error(w, "Nearby recipient is unavailable", 503)
		return
	}
	forwarded := models.ChatMessage{ID: fmt.Sprintf("fwd_%d", time.Now().UnixNano()), PeerID: body.PeerID, PeerIP: ip, Sender: hs.cfgMgr.GetConfig().DeviceName, Mine: true, At: time.Now(), Text: original.Text, Kind: original.Kind, IsForwarded: true, FileName: original.FileName, FilePath: original.FilePath, FileSize: original.FileSize, Status: "Sending"}
	isFile := original.Kind == "file" || original.Kind == "folder" || original.FileName != "" || original.Attachment != nil
	if isFile {
		if original.FilePath == "" {
			http.Error(w, "File is not saved on this PC", 404)
			return
		}
		if _, err := os.Stat(original.FilePath); err != nil {
			http.Error(w, "Original file is no longer available on this PC", 404)
			return
		}
	}
	forwarded, status, err := hs.persistOutgoingSend(r.Context(), forwarded, "Failed", func(pending models.ChatMessage) error {
		if isFile {
			info, statErr := os.Stat(original.FilePath)
			if statErr != nil {
				return statErr
			} else if info.IsDir() {
				return transfer.SendFolderContext(r.Context(), ip, original.FilePath, nil, pending)
			} else {
				return transfer.SendFileContext(r.Context(), ip, original.FilePath, nil, pending)
			}
		} else {
			return transfer.SendTextMessageContext(r.Context(), ip, pending.ID, original.Text, pending)
		}
	})
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(forwarded)
}

// Supplies a stored attachment to the existing WAN file sender, including folders.
func (hs *HTTPServer) handleChatForwardFile(w http.ResponseWriter, r *http.Request) {
	if err := r.Context().Err(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", 405)
		return
	}
	if !hs.requireChatStorage(w) {
		return
	}
	m, ok := hs.storedChatMessage(r.URL.Query().Get("id"))
	if !ok || m.FilePath == "" {
		http.Error(w, "File is not saved on this PC", 404)
		return
	}
	info, err := os.Stat(m.FilePath)
	if err != nil {
		http.Error(w, "Original file is no longer available on this PC", 404)
		return
	}
	path := m.FilePath
	if info.IsDir() {
		dir, err := os.MkdirTemp("", "nearmitra-forward-*")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer os.RemoveAll(dir)
		path = filepath.Join(dir, filepath.Base(m.FilePath)+".zip")
		if err = transfer.ArchiveFolderContext(r.Context(), m.FilePath, path); err != nil {
			if writeTransferQuotaError(w, err) {
				return
			}
			http.Error(w, err.Error(), 500)
			return
		}
	}
	if r.Context().Err() != nil {
		return
	}
	serveTransferFile(w, r, path)
}

// A common identity on disk, in chat and on the wire also makes file reactions work.
func (hs *HTTPServer) sendChatAttachment(ip, path string, folder bool, selectedID ...string) (models.ChatMessage, error) {
	return hs.sendChatAttachmentContext(context.Background(), ip, path, folder, selectedID...)
}

func (hs *HTTPServer) sendChatAttachmentContext(ctx context.Context, ip, path string, folder bool, selectedID ...string) (models.ChatMessage, error) {
	if ctx == nil {
		return models.ChatMessage{}, fmt.Errorf("send context is required")
	}
	if err := ctx.Err(); err != nil {
		return models.ChatMessage{}, err
	}
	if err := hs.chatMgr.StorageError(); err != nil {
		return models.ChatMessage{}, err
	}
	identity := ""
	if len(selectedID) > 0 {
		identity = selectedID[0]
	}
	peer, routeErr := nearbyRecipient(hs.discovery.GetPeers(), identity, ip)
	if routeErr != nil {
		return models.ChatMessage{}, routeErr
	}
	return hs.sendResolvedChatAttachmentContext(ctx, peer, path, folder)
}

// Retain the selected discovery snapshot across native source inspection and
// first history publication. The existing transport still revalidates this
// exact peer/address before any wire write.
func (hs *HTTPServer) sendResolvedChatAttachmentContext(ctx context.Context, peer *models.Peer, path string, folder bool) (models.ChatMessage, error) {
	if ctx == nil || peer == nil {
		return models.ChatMessage{}, fmt.Errorf("selected attachment context is required")
	}
	if err := ctx.Err(); err != nil {
		return models.ChatMessage{}, err
	}
	ip := peer.IP
	info, err := os.Stat(path)
	if err != nil {
		return models.ChatMessage{}, err
	}
	id := fmt.Sprintf("attachment_%d", time.Now().UnixNano())
	peerID := peer.InternetDeviceID
	if peerID == "" || peerID == "unknown_device_id" {
		peerID = peer.ID
	}
	kind := "file"
	if folder {
		kind = "folder"
	}
	msg := models.ChatMessage{ID: id, PeerID: peerID, PeerIP: ip, Sender: hs.cfgMgr.GetConfig().DeviceName, Mine: true, At: time.Now(), Kind: kind, FileName: filepath.Base(path), FilePath: path, FileSize: info.Size(), Status: "Sending"}
	if folder {
		msg.FileSize = 0
	}
	progress := hs.newChatAttachmentProgress(msg, peer.Name)
	msg, _, err = hs.persistOutgoingSend(ctx, msg, "Failed", func(pending models.ChatMessage) error {
		progress.start(pending)
		if folder {
			return transfer.SendFolderContext(ctx, ip, path, progress.report, pending)
		}
		return transfer.SendFileContext(ctx, ip, path, progress.report, pending)
	})
	progress.finish(err)
	return msg, err
}
