package localapi

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"nearmitra-windows-app/internal/resource"
)

func Workspace(w http.ResponseWriter, r *http.Request, workspace func() *resource.Workspace) {
	if r.Method != "GET" {
		http.Error(w, "GET required", 405)
		return
	}
	manager := workspace()
	peers := []resource.WorkspacePeer{}
	manager.PeersSnapshot().Visit(func(peer resource.WorkspacePeer) bool {
		peers = append(peers, peer)
		return len(peers) < 100
	})
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]interface{}{"workspace": manager.Snapshot(), "peers": peers})
}

func ResourceAction(w http.ResponseWriter, r *http.Request) bool {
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
