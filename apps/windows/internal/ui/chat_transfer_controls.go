package ui

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"nearmitra-windows-app/transports/lan/transfer"
)

// This handler is registered only in the existing authenticated desktop route
// table. It operates an already admitted transport owner; it neither grants a
// peer permission nor creates a new transport/session/resource authority.
func (hs *HTTPServer) handleChatTransferCancel(w http.ResponseWriter, r *http.Request) {
	if hs.server == nil {
		http.Error(w, "Transfer control is unavailable.", http.StatusServiceUnavailable)
		return
	}
	handleChatTransferCancelWith(w, r, hs.server.CancelTransfer)
}

func handleChatTransferCancelWith(w http.ResponseWriter, r *http.Request, cancel func(context.Context, transfer.FileTransferRef) error) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	var ref transfer.FileTransferRef
	reader := http.MaxBytesReader(w, r.Body, 2048)
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&ref) != nil || decoder.Decode(new(any)) != io.EOF || !validChatTransferRef(ref) {
		http.Error(w, "Invalid transfer control reference.", http.StatusBadRequest)
		return
	}
	if cancel == nil {
		http.Error(w, "Transfer control is unavailable.", http.StatusServiceUnavailable)
		return
	}
	ctx, stop := context.WithTimeout(r.Context(), 750*time.Millisecond)
	defer stop()
	err := cancel(ctx, ref)
	if r.Context().Err() != nil {
		return
	}
	status, code := "stopped", http.StatusOK
	if errors.Is(err, transfer.ErrTransferControlUnavailable) {
		http.Error(w, "This exact transfer is no longer controlled. Refresh its status.", http.StatusConflict)
		return
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		status, code = "cancelling", http.StatusAccepted
	} else if err != nil {
		http.Error(w, "Transfer cleanup could not be confirmed. Review its final status.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status, "message": "Cancellation does not undo files or delivery already committed. Review the final transfer and saved history."})
}

func validChatTransferRef(ref transfer.FileTransferRef) bool {
	if len(ref.Ref) != 64 || ref.Ref != strings.ToLower(ref.Ref) {
		return false
	}
	if _, err := hex.DecodeString(ref.Ref); err != nil {
		return false
	}
	for _, value := range []string{ref.ID, ref.PeerID, ref.PeerIP} {
		if value == "" || len(value) > 512 || value != strings.TrimSpace(value) || strings.ContainsAny(value, "\r\n\x00") {
			return false
		}
	}
	return ref.Direction == "upload" || ref.Direction == "download"
}
