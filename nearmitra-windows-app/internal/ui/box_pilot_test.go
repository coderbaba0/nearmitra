package ui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBoxCrossingLogsOnlyTypedObservation(t *testing.T) {
	hs := &HTTPServer{}
	body := `{"video_session":"session-a","run_id":"run-a","peer_id":"phone","target_ip":"192.0.2.1","direction":"right","line_position":0.5,"event_time":"2026-12-05T08:00:00Z","media_time":1.5,"track_id":1,"count":1,"raw_pixels":"MUST_NOT_LOG"}`
	request := httptest.NewRequest("POST", "/api/cctv/box-crossing", strings.NewReader(body))
	request.Header.Set("X-NearMitra-Box-Pilot", "crossing")
	response := httptest.NewRecorder()
	hs.routes().ServeHTTP(response, request)
	if response.Code != 204 || len(hs.logs) != 1 || !strings.Contains(hs.logs[0], "[BOX CROSSING]") || strings.Contains(hs.logs[0], "MUST_NOT_LOG") {
		t.Fatalf("incorrect crossing log: %d %v", response.Code, hs.logs)
	}
	if !strings.Contains(hs.logs[0], `"recognition_validated":false`) {
		t.Fatal("unvalidated foreground event appeared verified")
	}
	for _, scenario := range []string{"origin", "header", "invalid"} {
		r := httptest.NewRequest("POST", "/api/cctv/box-crossing", strings.NewReader(body))
		r.Header.Set("X-NearMitra-Box-Pilot", "crossing")
		if scenario == "origin" {
			r.Header.Set("Origin", "https://other.example")
		}
		if scenario == "header" {
			r.Header.Del("X-NearMitra-Box-Pilot")
		}
		if scenario == "invalid" {
			r = httptest.NewRequest("POST", "/api/cctv/box-crossing", strings.NewReader(`{}`))
			r.Header.Set("X-NearMitra-Box-Pilot", "crossing")
		}
		w := httptest.NewRecorder()
		hs.routes().ServeHTTP(w, r)
		if w.Code < 400 || len(hs.logs) != 1 {
			t.Fatalf("accepted %s", scenario)
		}
	}
}

func TestBoxCrossingPreservesAndValidatesLane(t *testing.T) {
	for _, test := range []struct {
		region string
		status int
	}{
		{`{"x":0.05,"y":0.2,"width":0.6,"height":0.6}`, 204},
		{`{"x":0.8,"y":0.2,"width":0.6,"height":0.6}`, 400},
	} {
		hs := &HTTPServer{}
		body := `{"video_session":"a","run_id":"b","target_ip":"192.0.2.1","direction":"right","line_position":0.5,"event_time":"2026-12-05T08:00:00Z","media_time":1,"track_id":1,"count":1,"region":` + test.region + `}`
		r := httptest.NewRequest("POST", "/api/cctv/box-crossing", strings.NewReader(body))
		r.Header.Set("X-NearMitra-Box-Pilot", "crossing")
		w := httptest.NewRecorder()
		hs.routes().ServeHTTP(w, r)
		if w.Code != test.status {
			t.Fatalf("region status %d, want %d", w.Code, test.status)
		}
		if w.Code == 204 && !strings.Contains(hs.logs[0], `"region":{"x":0.05`) {
			t.Fatal("crossing omitted its lane")
		}
	}
}
