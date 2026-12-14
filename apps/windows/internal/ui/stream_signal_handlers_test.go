package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nearmitra-windows-app/providers/calling"
)

func signalCallFixture(t *testing.T) (*HTTPServer, *http.Request) {
	t.Helper()
	hs := &HTTPServer{signaling: &calling.CallState{PeerIP: "192.0.2.1"}}
	r, _ := signalJournalTestAttach(t, hs.streamSignalsJournal(), "a")
	r.Header.Set(streamSignalHeader+"Flow", strings.Repeat("c", 64))
	begin := r.Clone(r.Context())
	begin.Header.Set(streamSignalHeader+"Action", "begin")
	begin.Header.Set(streamSignalHeader+"Peer", "192.0.2.1")
	begin.Header.Set(streamSignalHeader+"Type", "call_invite")
	if out := hs.streamSignalsJournal().poll(begin); out.status != 200 {
		t.Fatal("begin failed", out.status)
	}
	return hs, r
}

func TestStreamSignalActualCallControlsRejectLegacyAndMismatchedOwners(t *testing.T) {
	for _, action := range []string{"answer", "decline", "end"} {
		t.Run(action, func(t *testing.T) {
			hs, owner := signalCallFixture(t)
			calls := 0
			run := func(r *http.Request) *httptest.ResponseRecorder {
				w := httptest.NewRecorder()
				switch action {
				case "answer":
					hs.handleCallAnswerWithProvider(w, r, func() error { calls++; return nil })
				case "decline":
					hs.handleCallDeclineWithProvider(w, r, func() error { calls++; return nil })
				case "end":
					hs.handleVoiceEndWithProvider(w, r, func() error { calls++; return nil })
				}
				return w
			}
			legacy := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:43880/api/call/"+action, nil)
			if w := run(legacy); w.Code != 409 || calls != 0 {
				t.Fatal("legacy request controlled modern call", w.Code, calls)
			}
			wrong := owner.Clone(owner.Context())
			wrong.Header.Set(streamSignalHeader+"Flow", strings.Repeat("d", 64))
			if w := run(wrong); w.Code != 409 || calls != 0 {
				t.Fatal("stale request controlled modern call", w.Code, calls)
			}
			if w := run(owner); w.Code != 200 || calls != 1 {
				t.Fatal("owner action failed", w.Code, calls)
			}
		})
	}
}

func TestStreamSignalActualEndRetainsFenceUntilProviderReturns(t *testing.T) {
	hs, r := signalCallFixture(t)
	entered, unblock, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		hs.handleVoiceEndWithProvider(httptest.NewRecorder(), r, func() error { close(entered); <-unblock; return nil })
	}()
	<-entered
	begin := r.Clone(r.Context())
	begin.Header.Set(streamSignalHeader+"Action", "begin")
	begin.Header.Set(streamSignalHeader+"Peer", "192.0.2.1")
	begin.Header.Set(streamSignalHeader+"Type", "call_invite")
	begin.Header.Set(streamSignalHeader+"Flow", strings.Repeat("d", 64))
	out := hs.streamSignalsJournal().poll(begin)
	close(unblock)
	<-finished
	if out.status != 409 {
		t.Fatal("old provider overlapped a replacement", out.status)
	}
	if out = hs.streamSignalsJournal().poll(begin); out.status != 200 {
		t.Fatal("cleanup failed to release fence", out.status)
	}
	calls := 0
	w := httptest.NewRecorder()
	hs.handleVoiceEndWithProvider(w, r, func() error { calls++; return nil })
	if w.Code != 409 || calls != 0 {
		t.Fatal("old cleanup affected replacement", w.Code, calls)
	}
}

func TestStreamSignalLegacyIdleCallResponseCompatibility(t *testing.T) {
	hs := &HTTPServer{signaling: &calling.CallState{}}
	w := httptest.NewRecorder()
	hs.handleCallAnswer(w, httptest.NewRequest("POST", "/api/call/answer", nil))
	if w.Code != 502 || strings.TrimSpace(w.Body.String()) != "no incoming call to answer" {
		t.Fatal("idle answer changed", w.Code, w.Body.String())
	}
	for _, handler := range []func(http.ResponseWriter, *http.Request){hs.handleVoiceEnd, hs.handleCallDecline} {
		w = httptest.NewRecorder()
		handler(w, httptest.NewRequest("POST", "/api/call/end", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"success":true`) {
			t.Fatal("idle cleanup changed", w.Code)
		}
	}
}
