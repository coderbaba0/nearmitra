package ui

import (
	"encoding/json"
	"nearmitra-windows-app/transports/lan/network"
	"net/http"
)

func (hs *HTTPServer) handleNearbyExtensions(w http.ResponseWriter, r *http.Request) {
	hs.extensionDiscoveryOnce.Do(func() { hs.extensionDiscovery = network.NewExtensionDiscovery() })
	var result network.ExtensionDiscoverySnapshot
	var err error
	if r.URL.Path == "/api/extensions/nearby" && r.Method == "GET" {
		result = hs.extensionDiscovery.Snapshot()
	} else if r.URL.Path == "/api/extensions/nearby/find" {
		if !resourceAction(w, r) {
			return
		}
		var input struct {
			InterfaceIP string `json:"interface_ip"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil {
			http.Error(w, "Select a LAN interface", 400)
			return
		}
		result, err = hs.extensionDiscovery.Find(r.Context(), input.InterfaceIP)
	} else {
		http.Error(w, "GET status or POST an explicit Find action", 405)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	reason := ""
	if err != nil {
		reason = err.Error()
		w.WriteHeader(400)
	}
	json.NewEncoder(w).Encode(map[string]any{"version": 1, "discovery": result, "interfaces": network.ExtensionInterfaces(), "error": reason})
}
