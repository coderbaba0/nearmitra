package ui

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"nearmitra-windows-app/internal/capabilities"
)

func (hs *HTTPServer) handleResourceWorkspace(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "GET required", 405)
		return
	}
	manager := hs.resourceWorkspace()
	peers := []capabilities.WorkspacePeer{}
	for _, p := range manager.peers() {
		if len(peers) >= 100 {
			break
		}
		peers = append(peers, workspacePeer(p))
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]interface{}{"workspace": manager.snapshot(), "peers": peers})
}

func resourceAction(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return false
	}
	if r.Header.Get("X-NearMitra-Workspace") != "user-action" {
		http.Error(w, "Use the local Resource Workspace", 403)
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			http.Error(w, "Use the local Resource Workspace", 403)
			return false
		}
	}
	return true
}

func (hs *HTTPServer) handleResourceScaleRead(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	manager := hs.resourceWorkspace()
	manager.mu.Lock()
	manager.initLocked()
	scale := manager.scale
	manager.mu.Unlock()
	view, err := scale.read(r.Context())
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
	if err := hs.resourceWorkspace().selectPeer(body.PeerID); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"workspace": hs.resourceWorkspace().snapshot()})
}

// A user-triggered response stream publishes only the bounded check's state
// changes. It is not a recurring poll and never repeats an approval request.
func (hs *HTTPServer) handleResourceCheck(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	updates, err := hs.resourceWorkspace().check(r.Context())
	if err != nil {
		code := 400
		if errors.Is(err, errWorkspaceBusy) {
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
			return
		}
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}
}
