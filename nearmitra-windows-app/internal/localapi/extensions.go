package localapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"nearmitra-windows-app/internal/extensions"
)

func ExtensionJSON(w http.ResponseWriter, state extensions.State, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	code := 200
	reason := ""
	if err != nil {
		reason = err.Error()
		switch {
		case errors.Is(err, extensions.ErrDisabled):
			code = 403
		case errors.Is(err, extensions.ErrBusy):
			code = 409
		case errors.Is(err, extensions.ErrNotFound):
			code = 404
		case errors.Is(err, extensions.ErrPreference):
			code = 500
		default:
			code = 400
		}
	}
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"version": 1, "extension": state, "error": reason})
}
func HandleExtensions(w http.ResponseWriter, r *http.Request, manager func() *extensions.Manager) {
	if r.Method != "GET" {
		http.Error(w, "GET required", 405)
		return
	}
	ExtensionJSON(w, manager().Snapshot(), nil)
}

type extensionActionBody struct {
	ID      string `json:"id"`
	Enabled *bool  `json:"enabled"`
	Mode    string `json:"mode"`
}

func readExtensionAction(w http.ResponseWriter, r *http.Request) (extensionActionBody, bool) {
	var body extensionActionBody
	if !ResourceAction(w, r) {
		return body, false
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body) != nil || body.ID == "" {
		http.Error(w, "A bundled extension id is required", 400)
		return body, false
	}
	return body, true
}
func HandleExtensionEnabled(w http.ResponseWriter, r *http.Request, manager func() *extensions.Manager) {
	body, ok := readExtensionAction(w, r)
	if !ok {
		return
	}
	if body.Enabled == nil {
		http.Error(w, "enabled must be true or false", 400)
		return
	}
	state, err := manager().SetEnabled(body.ID, *body.Enabled)
	ExtensionJSON(w, state, err)
}
func HandleExtensionMode(w http.ResponseWriter, r *http.Request, manager func() *extensions.Manager) {
	body, ok := readExtensionAction(w, r)
	if !ok {
		return
	}
	state, err := manager().SetMode(body.ID, body.Mode)
	ExtensionJSON(w, state, err)
}
func HandleExtensionTest(w http.ResponseWriter, r *http.Request, manager func() *extensions.Manager) {
	body, ok := readExtensionAction(w, r)
	if !ok {
		return
	}
	state, err := manager().Test(r.Context(), body.ID)
	ExtensionJSON(w, state, err)
}

func External(w http.ResponseWriter, r *http.Request, manager func() *extensions.ExternalManager) {
	m := manager()
	var state extensions.ExternalState
	var err error
	if r.URL.Path == "/api/extensions/external" && r.Method == "GET" {
		state = m.Snapshot()
	} else {
		if !ResourceAction(w, r) {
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
