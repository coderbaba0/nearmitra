package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nearmitra-windows-app/transports/lan/network"
)

func TestDiscoveryScanHTTPKeepsSuccessShapesWithExplicitAdmission(t *testing.T) {
	for _, lan := range []bool{true, false} {
		hs := &HTTPServer{}
		calls := 0
		w := httptest.NewRecorder()
		hs.handleDiscoveryScanRequest(w, httptest.NewRequest(http.MethodGet, "/api/lan/scan", nil), func() error { calls++; return nil }, lan)
		if calls != 1 || w.Code != 200 {
			t.Fatal("scan request did not use sole admission")
		}
		if lan {
			var result map[string]bool
			if json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result) != 1 || !result["scanning"] {
				t.Fatal("LAN scan response changed")
			}
		} else if w.Body.Len() != 0 {
			t.Fatal("discovery rescan response changed")
		}
	}
}

func TestDiscoveryScanHTTPFailureAndCancellationCannotRestartProvider(t *testing.T) {
	for _, lan := range []bool{true, false} {
		hs := &HTTPServer{}
		calls := 0
		w := httptest.NewRecorder()
		hs.handleDiscoveryScanRequest(w, httptest.NewRequest(http.MethodGet, "/api/lan/scan", nil), func() error { calls++; return network.ErrDiscoveryStopped }, lan)
		if calls != 1 || w.Code != 503 || len(hs.logs) != 0 {
			t.Fatal("stopped provider advertised success or added an activity")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		w = httptest.NewRecorder()
		hs.handleDiscoveryScanRequest(w, httptest.NewRequest(http.MethodGet, "/api/lan/scan", nil).WithContext(ctx), func() error { calls++; return nil }, lan)
		if calls != 1 || len(hs.logs) != 0 {
			t.Fatal("cancelled HTTP request dispatched work")
		}
	}
}
