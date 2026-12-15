package ui

import (
	"encoding/json"
	"nearmitra-windows-app/platform/windows/audioipc"
	"net/http"
)

// Same-origin local UI publishes a completed declaration; no provider is called.
func (hs *HTTPServer) handleReplayResult(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	var body struct {
		Result    audioipc.ReplayResult `json:"result"`
		Publisher string                `json:"publisher"`
		Sequence  uint64                `json:"sequence"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil || len(body.Publisher) == 0 || len(body.Publisher) > 128 || body.Sequence == 0 || !hs.replayState.Store(body.Result, body.Publisher, body.Sequence) {
		http.Error(w, "Invalid compact replay result", 400)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
