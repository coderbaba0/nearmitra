package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"nearmitra-windows-app/internal/localapi"
	"nearmitra-windows-app/internal/resource"
)

func (hs *HTTPServer) handleResourceWorkspace(w http.ResponseWriter, r *http.Request) {
	localapi.Workspace(w, r, hs.resourceWorkspace)
}

func resourceAction(w http.ResponseWriter, r *http.Request) bool {
	return localapi.ResourceAction(w, r)
}

func (hs *HTTPServer) handleResourceScaleRead(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	view, err := hs.resourceScale().read(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]interface{}{"scale": view})
}

func (hs *HTTPServer) handleResourceSelect(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	var body struct {
		PeerID string `json:"peer_id"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body) != nil {
		http.Error(w, "peer_id required", 400)
		return
	}
	if err := hs.resourceWorkspace().SelectPeer(body.PeerID); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"workspace": hs.resourceWorkspace().Snapshot()})
}

// A user-triggered response stream publishes only the bounded check's state
// changes. It is not a recurring poll and never repeats an approval request.
func (hs *HTTPServer) handleResourceCheck(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	updates, err := hs.resourceWorkspace().Check(ctx)
	if err != nil {
		code := 400
		if errors.Is(err, resource.ErrWorkspaceBusy) {
			code = 409
		}
		http.Error(w, err.Error(), code)
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	encoder := json.NewEncoder(w)
	for snapshot := range updates {
		if err := encoder.Encode(map[string]interface{}{"workspace": snapshot}); err != nil {
			cancel()
			// A lost response is not provider completion. Retain this admitted
			// HTTP request through the bounded stream's actual worker drain.
			for range updates {
			}
			return
		}
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}
}
