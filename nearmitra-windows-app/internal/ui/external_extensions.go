package ui

import (
	"encoding/json"
	"net/http"

	"nearmitra-windows-app/internal/extensions"
)

func (hs *HTTPServer) handleExternalExtension(w http.ResponseWriter, r *http.Request) {
	m := hs.extensionCenter().External()
	var state extensions.ExternalState
	var err error
	if r.URL.Path == "/api/extensions/external" && r.Method == "GET" {
		state = m.Snapshot()
	} else {
		if !resourceAction(w, r) {
			return
		}
		switch r.URL.Path {
		case "/api/extensions/external/pair":
			var input struct {
				Host        string `json:"host"`
				Port        int    `json:"port"`
				Fingerprint string `json:"fingerprint"`
				PairingCode string `json:"pairing_code"`
				Approved    bool   `json:"approved"`
				OperationID string `json:"operation_id"`
			}
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
			d.DisallowUnknownFields()
			if d.Decode(&input) != nil || !input.Approved {
				http.Error(w, "Explicit approval of the verified simulator identity and read-only sensor capability is required", 400)
				return
			}
			state, err = m.PairForOperation(r.Context(), input.Host, input.Port, input.Fingerprint, input.PairingCode, input.OperationID)
		case "/api/extensions/external/test":
			state, err = m.Test(r.Context())
		case "/api/extensions/external/read":
			state, err = m.Read(r.Context())
		case "/api/extensions/external/remove":
			state, err = m.Remove(r.Context())
		default:
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	reason := ""
	if err != nil {
		reason = err.Error()
		w.WriteHeader(400)
	}
	reply := map[string]any{"version": 1, "extension": state, "error": reason}
	// Preserve the exact v1 envelope for existing callers and all mutations.
	// The current selector explicitly opts into safe local display metadata.
	if r.Method == http.MethodGet && r.URL.Path == "/api/extensions/external" && r.URL.Query().Get("catalog") == "1" {
		reply["approved_manifests"] = m.SupportedManifests()
	}
	json.NewEncoder(w).Encode(reply)
}
