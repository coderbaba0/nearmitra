package ui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCCTVSignalRequiresExplicitTargetBeforeAnyConfigurationOrDispatch(t *testing.T) {
	for _, body := range []string{
		`{"type":"stream_offer"}`,
		`{"target_ip":"","type":"stream_ice"}`,
		`{"target_ip":" ","type":"stream_offer"}`,
		`{"target_ip":"wan://peer","type":"stream_offer"}`,
		`{"target_ip":"phone.local","type":"stream_offer"}`,
		`{"target_ip":42,"type":"stream_offer"}`,
	} {
		t.Run(body, func(t *testing.T) {
			// Nil config/discovery deliberately proves no fallback, provider or
			// network dispatch is consulted for a missing/invalid selection.
			hs := &HTTPServer{}
			r := httptest.NewRequest("POST", "/api/cctv/signal", strings.NewReader(body))
			w := httptest.NewRecorder()
			hs.handleCCTVSignal(w, r)
			if w.Code != 400 || !strings.Contains(w.Body.String(), "Select a Nearby device") {
				t.Fatal("missing selection reached dispatch", w.Code, w.Body.String())
			}
		})
	}
}
