package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nearmitra-windows-app/transports/lan/transfer"
)

func TestChatTransferCancelHandlerKeepsExactTupleAndHonestPendingStatus(t *testing.T) {
	ref := transfer.FileTransferRef{Ref: strings.Repeat("a", 64), ID: "fixture-transfer", PeerID: "fixture-peer", PeerIP: "192.0.2.17", Direction: "download"}
	for _, tc := range []struct {
		name   string
		err    error
		code   int
		status string
	}{
		{"completed", nil, 200, "stopped"},
		{"pending native close", context.DeadlineExceeded, 202, "cancelling"},
		{"stale", transfer.ErrTransferControlUnavailable, 409, ""},
		{"cleanup failure", errors.New("PRIVATE_NATIVE_DETAILS"), 500, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(ref)
			request := httptest.NewRequest(http.MethodPost, "/api/chat/transfer/cancel", strings.NewReader(string(body)))
			w := httptest.NewRecorder()
			calls := 0
			handleChatTransferCancelWith(w, request, func(ctx context.Context, got transfer.FileTransferRef) error {
				calls++
				if got != ref {
					t.Fatal("tuple changed", got)
				}
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("unbounded cancel wait")
				}
				return tc.err
			})
			if w.Code != tc.code || calls != 1 || strings.Contains(w.Body.String(), "PRIVATE_NATIVE_DETAILS") {
				t.Fatal(w.Code, calls, w.Body.String())
			}
			if tc.status != "" {
				var value map[string]string
				if json.Unmarshal(w.Body.Bytes(), &value) != nil || value["status"] != tc.status || !strings.Contains(value["message"], "does not undo") {
					t.Fatal(w.Body.String())
				}
			}
		})
	}
}

func TestChatTransferCancelHandlerRejectsMalformedOrUncontrolledInputBeforeOwner(t *testing.T) {
	valid := `{"ref":"` + strings.Repeat("a", 64) + `","id":"fixture","peer_id":"peer","peer_ip":"192.0.2.17","direction":"download"}`
	for _, body := range []string{`{}`, strings.Replace(valid, `"download"`, `"pause"`, 1), strings.Replace(valid, `"peer"`, `""`, 1), strings.Replace(valid, strings.Repeat("a", 64), "../other", 1), strings.TrimSuffix(valid, "}") + `,"url":"/arbitrary"}`, valid + ` {}`, `{"ref":"` + strings.Repeat("a", 3000) + `"}`} {
		w := httptest.NewRecorder()
		calls := 0
		handleChatTransferCancelWith(w, httptest.NewRequest(http.MethodPost, "/api/chat/transfer/cancel", strings.NewReader(body)), func(context.Context, transfer.FileTransferRef) error { calls++; return nil })
		if w.Code != 400 || calls != 0 {
			t.Fatal("invalid request reached owner", w.Code, calls)
		}
	}
	w := httptest.NewRecorder()
	handleChatTransferCancelWith(w, httptest.NewRequest(http.MethodGet, "/api/chat/transfer/cancel", nil), func(context.Context, transfer.FileTransferRef) error { t.Fatal("GET cancelled transfer"); return nil })
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w = httptest.NewRecorder()
	handleChatTransferCancelWith(w, httptest.NewRequest(http.MethodPost, "/api/chat/transfer/cancel", strings.NewReader(valid)).WithContext(ctx), func(context.Context, transfer.FileTransferRef) error {
		t.Fatal("pre-cancelled request reached owner")
		return nil
	})
	w = httptest.NewRecorder()
	(&HTTPServer{}).handleChatTransferCancel(w, httptest.NewRequest(http.MethodPost, "/api/chat/transfer/cancel", strings.NewReader(valid)))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
