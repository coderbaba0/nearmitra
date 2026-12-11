package ui

import (
	"encoding/json"
	"errors"
	"nearmitra-windows-app/internal/config"
	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/localfile"
	"net/http"
	"os"
	"path/filepath"
)

func (hs *HTTPServer) extensionCenter() *extensions.Manager {
	hs.extensionCenterOnce.Do(func() {
		path := ""
		if dir, err := os.UserConfigDir(); err == nil {
			path = filepath.Join(dir, "NearMitra", "extensions.json")
		}
		manager, err := extensions.NewWithStoresAndCatalog(path, func(path string) localfile.Store {
			return config.NewBoundedLocalFileStore(path, extensions.BundledPreferenceMaxBytes)
		}, func(path string) (localfile.Store, error) {
			if err := config.PrepareLocalFileParent(path, 0700); err != nil {
				return nil, err
			}
			return config.NewBoundedLocalFileStore(path, extensions.AccessMaxBytes), nil
		}, hs.extensionCatalog)
		if err != nil {
			// Constructor validation and immutable metadata make this a programmer
			// error. Do not silently select the default catalog or another grant.
			panic("invalid local extension catalog")
		}
		hs.extensionManager = manager
	})
	return hs.extensionManager
}
func extensionJSON(w http.ResponseWriter, state extensions.State, err error) {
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
func (hs *HTTPServer) handleExtensions(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "GET required", 405)
		return
	}
	extensionJSON(w, hs.extensionCenter().Snapshot(), nil)
}

type extensionActionBody struct {
	ID      string `json:"id"`
	Enabled *bool  `json:"enabled"`
	Mode    string `json:"mode"`
}

func readExtensionAction(w http.ResponseWriter, r *http.Request) (extensionActionBody, bool) {
	var body extensionActionBody
	if !resourceAction(w, r) {
		return body, false
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body) != nil || body.ID == "" {
		http.Error(w, "A bundled extension id is required", 400)
		return body, false
	}
	return body, true
}
func (hs *HTTPServer) handleExtensionEnabled(w http.ResponseWriter, r *http.Request) {
	body, ok := readExtensionAction(w, r)
	if !ok {
		return
	}
	if body.Enabled == nil {
		http.Error(w, "enabled must be true or false", 400)
		return
	}
	state, err := hs.extensionCenter().SetEnabled(body.ID, *body.Enabled)
	extensionJSON(w, state, err)
}
func (hs *HTTPServer) handleExtensionMode(w http.ResponseWriter, r *http.Request) {
	body, ok := readExtensionAction(w, r)
	if !ok {
		return
	}
	state, err := hs.extensionCenter().SetMode(body.ID, body.Mode)
	extensionJSON(w, state, err)
}
func (hs *HTTPServer) handleExtensionTest(w http.ResponseWriter, r *http.Request) {
	body, ok := readExtensionAction(w, r)
	if !ok {
		return
	}
	state, err := hs.extensionCenter().Test(r.Context(), body.ID)
	extensionJSON(w, state, err)
}
