package ui

import (
	"encoding/json"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The desktop browser owns the decoded track and counting state. This endpoint
// logs its typed crossing observation, not a server-verified semantic detection.
func (hs *HTTPServer) handleBoxCrossing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if r.Header.Get("X-NearMitra-Box-Pilot") != "crossing" {
		http.Error(w, "Use the local box pilot", http.StatusForbidden)
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			http.Error(w, "Use the local box pilot", http.StatusForbidden)
			return
		}
	}
	var crossing struct {
		VideoSession         string    `json:"video_session"`
		RunID                string    `json:"run_id"`
		PeerID               string    `json:"peer_id"`
		TargetIP             string    `json:"target_ip"`
		Direction            string    `json:"direction"`
		LinePosition         float64   `json:"line_position"`
		EventTime            time.Time `json:"event_time"`
		MediaTime            float64   `json:"media_time"`
		TrackID              int       `json:"track_id"`
		Count                int       `json:"count"`
		RecognitionValidated bool      `json:"recognition_validated"`
		Region               *struct {
			X      float64 `json:"x"`
			Y      float64 `json:"y"`
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
		} `json:"region,omitempty"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&crossing) != nil ||
		crossing.VideoSession == "" || len(crossing.VideoSession) > 128 || crossing.RunID == "" || len(crossing.RunID) > 128 ||
		len(crossing.PeerID) > 128 || net.ParseIP(crossing.TargetIP) == nil || crossing.EventTime.IsZero() ||
		crossing.LinePosition < 0.1 || crossing.LinePosition > 0.9 ||
		math.IsNaN(crossing.MediaTime) || math.IsInf(crossing.MediaTime, 0) || crossing.MediaTime < 0 ||
		crossing.TrackID < 1 || crossing.Count < 1 || crossing.Count > 1000000 ||
		(crossing.Direction != "right" && crossing.Direction != "left" && crossing.Direction != "down" && crossing.Direction != "up") {
		http.Error(w, "Invalid pilot crossing", http.StatusBadRequest)
		return
	}
	if roi := crossing.Region; roi != nil && (roi.X < 0 || roi.Y < 0 || roi.Width < 0.1 || roi.Height < 0.1 || roi.X+roi.Width > 1.000001 || roi.Y+roi.Height > 1.000001) {
		http.Error(w, "Invalid counting lane", http.StatusBadRequest)
		return
	}
	data, _ := json.Marshal(crossing)
	hs.AddLog("[BOX CROSSING] " + string(data))
	w.WriteHeader(http.StatusNoContent)
}
