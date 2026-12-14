package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

const testMediaEventsVersionHeader = "X-NearMitra-Media-Events"

type mediaEventsHarness struct {
	f  *incomingMediaFixture
	hs *HTTPServer
}

func newMediaEventsHarness(t *testing.T) *mediaEventsHarness {
	t.Helper()
	f := newIncomingMediaFixture(t)
	hs := &HTTPServer{}
	hs.incomingMediaOnce.Do(func() { hs.mediaAuthorization = f.m })
	return &mediaEventsHarness{f: f, hs: hs}
}

func (h *mediaEventsHarness) raw(t *testing.T, body string, versions ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/api/cctv/incoming-media", strings.NewReader(body))
	r.Host, r.RemoteAddr = "127.0.0.1:43880", "127.0.0.1:51234"
	r.Header.Set("X-NearMitra-Workspace", "user-action")
	for _, version := range versions {
		r.Header.Add(testMediaEventsVersionHeader, version)
	}
	w := httptest.NewRecorder()
	h.hs.routes().ServeHTTP(w, r)
	return w
}

func (h *mediaEventsHarness) action(t *testing.T, a incomingMediaAction, versions ...string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(a)
	if err != nil {
		t.Fatal("cannot encode generated incoming-media action")
	}
	return h.raw(t, string(body), versions...)
}

func mediaEventsReply(t *testing.T, w *httptest.ResponseRecorder, code int) incomingMediaReply {
	t.Helper()
	if w.Code != code {
		t.Fatalf("incoming-media HTTP status %d, expected %d: %s", w.Code, code, w.Body.String())
	}
	var out incomingMediaReply
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal("incoming-media reply was not the existing JSON shape")
	}
	return out
}

func (h *mediaEventsHarness) attach(t *testing.T, version bool) *httptest.ResponseRecorder {
	t.Helper()
	var versions []string
	if version {
		versions = []string{"1"}
	}
	w := h.action(t, incomingMediaAction{Action: "attach"}, versions...)
	out := mediaEventsReply(t, w, 200)
	if out.UIID == "" {
		t.Fatal("actual attach did not return an approval interface")
	}
	h.f.ui = out.UIID
	return w
}

func (h *mediaEventsHarness) offer(t *testing.T, session string) incomingMediaRequest {
	t.Helper()
	b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer-a", InternetID: "internet-a", DiscoverySession: h.f.epoch}
	header := models.WireHeader{Type: "stream_offer", Sender: "Generated phone", SenderID: "peer-a", InternetDeviceID: "internet-a", SessionID: session, StreamType: "camera", SDPType: "offer", SDP: incomingTestSDP("recvonly", "recvonly")}
	if err := h.f.m.offer(b, header); err != nil {
		t.Fatal("could not offer generated camera/microphone scope", err)
	}
	return *h.f.m.request
}

func (h *mediaEventsHarness) approve(t *testing.T, r incomingMediaRequest) string {
	t.Helper()
	yes := true
	a := h.f.act(r, "decide")
	a.Allow = &yes
	out := mediaEventsReply(t, h.action(t, a), 200)
	if out.ApprovalToken == "" || out.Offer != nil || len(out.ICE) != 0 {
		t.Fatal("approval was missing or exposed signaling before consumption")
	}
	return out.ApprovalToken
}

func (h *mediaEventsHarness) consume(t *testing.T, r incomingMediaRequest) *httptest.ResponseRecorder {
	t.Helper()
	a := h.f.act(r, "consume")
	a.ApprovalToken = h.approve(t, r)
	w := h.action(t, a)
	if out := mediaEventsReply(t, w, 200); out.Offer == nil || out.Request == nil || out.Request.State != "starting" {
		t.Fatal("consume did not retain the existing authorized startup contract")
	}
	return w
}

func (h *mediaEventsHarness) poll(t *testing.T, r incomingMediaRequest, after uint64) *httptest.ResponseRecorder {
	t.Helper()
	a := h.f.act(r, "events")
	a.After = &after
	return h.action(t, a)
}

func (h *mediaEventsHarness) ice(r incomingMediaRequest, value string) {
	h.hs.PushStreamSignal(r.Binding.PeerIP, models.WireHeader{Type: "stream_ice", SenderID: r.Binding.ClaimedID, InternetDeviceID: r.Binding.InternetID, SessionID: r.header.SessionID, Candidate: value, SDPMid: "0", SDPMLineIdx: 0})
}

func testMediaEventCandidates(out incomingMediaReply) []string {
	values := make([]string, len(out.ICE))
	for i, event := range out.ICE {
		values[i] = event.Candidate
	}
	return values
}

func testMediaEventHeaderNumber(t *testing.T, w *httptest.ResponseRecorder, name string, expected uint64) {
	t.Helper()
	value, err := strconv.ParseUint(w.Header().Get("X-NearMitra-Media-"+name), 10, 64)
	if err != nil || value != expected {
		t.Fatalf("wrong numeric media %s header", name)
	}
}

func TestIncomingMediaEventsAttachNegotiatesOnlyExplicitSupportedHeader(t *testing.T) {
	for _, versions := range [][]string{{"2"}, {"1", "1"}, {"1", "2"}} {
		t.Run(strings.Join(versions, "+"), func(t *testing.T) {
			h := newMediaEventsHarness(t)
			w := h.action(t, incomingMediaAction{Action: "attach"}, versions...)
			if w.Code != 400 || h.f.m.uiID != "" || h.f.m.request != nil {
				t.Fatal("unsupported or duplicate event version acquired an interface")
			}
		})
	}
	for _, mode := range []bool{false, true} {
		t.Run(fmt.Sprint("opt-in=", mode), func(t *testing.T) {
			h := newMediaEventsHarness(t)
			w := h.attach(t, mode)
			if (w.Header().Get(testMediaEventsVersionHeader) == "1") != mode {
				t.Fatal("event delivery was not an explicit attach choice")
			}
			var fields map[string]json.RawMessage
			if json.Unmarshal(w.Body.Bytes(), &fields) != nil {
				t.Fatal("attach result is not JSON")
			}
			for _, name := range []string{"events", "after", "cursor", "oldest", "latest", "event_version"} {
				if _, exists := fields[name]; exists {
					t.Fatal("event negotiation changed the existing response JSON shape")
				}
			}
		})
	}
	h := newMediaEventsHarness(t)
	if w := h.raw(t, `{"action":"attach","event_version":1}`); w.Code != 400 || h.f.m.uiID != "" {
		t.Fatal("a JSON field bypassed explicit header negotiation")
	}
}

func TestIncomingMediaEventsNeedConsumedApprovalAndDoNotRenewLease(t *testing.T) {
	h := newMediaEventsHarness(t)
	h.attach(t, true)
	r := h.offer(t, "events-consume")
	h.ice(r, "candidate:private-pending")
	for _, phase := range []string{"pending", "approved"} {
		if phase == "approved" {
			h.approve(t, r)
		}
		beforeUI, beforeRequest := h.f.m.uiUntil, h.f.m.request.ExpiresAt
		w := h.poll(t, r, 0)
		out := mediaEventsReply(t, w, 409)
		if out.Offer != nil || len(out.ICE) != 0 || strings.Contains(w.Body.String(), "candidate:private-pending") || !h.f.m.uiUntil.Equal(beforeUI) || !h.f.m.request.ExpiresAt.Equal(beforeRequest) {
			t.Fatal("pre-consume events exposed data or renewed authority")
		}
	}
	// The previous loop approved once; consume exactly that saved approval.
	h.f.m.mu.Lock()
	token := h.f.m.request.approval
	h.f.m.mu.Unlock()
	h.ice(r, "candidate:private-approved")
	a := h.f.act(r, "consume")
	a.ApprovalToken = token
	w := h.action(t, a)
	out := mediaEventsReply(t, w, 200)
	if out.Offer == nil || len(out.ICE) != 0 || w.Header().Get(testMediaEventsVersionHeader) != "1" || w.Header().Get("X-NearMitra-Media-Request") != r.ID {
		t.Fatal("journal consume drained ICE or lost its request correlation")
	}
	testMediaEventHeaderNumber(t, w, "Cursor", 0)
	testMediaEventHeaderNumber(t, w, "Oldest", 1)
	testMediaEventHeaderNumber(t, w, "Latest", 2)
	beforeUI, beforeRequest := h.f.m.uiUntil, h.f.m.request.ExpiresAt
	h.f.at = h.f.at.Add(time.Second)
	poll := h.poll(t, r, 0)
	got := mediaEventsReply(t, poll, 200)
	if !reflect.DeepEqual(testMediaEventCandidates(got), []string{"candidate:private-pending", "candidate:private-approved"}) || !h.f.m.uiUntil.Equal(beforeUI) || !h.f.m.request.ExpiresAt.Equal(beforeRequest) || got.LeaseMS != 5000 {
		t.Fatal("event read was destructive or renewed the existing authority bound")
	}
	if replay := h.action(t, a); replay.Code != 409 || strings.Contains(replay.Body.String(), "candidate:") || strings.Contains(replay.Body.String(), "m=video") {
		t.Fatal("event mode enabled approval replay or leaked signaling")
	}
}

func TestIncomingMediaEventsRequireExactScopeAndSafeCursor(t *testing.T) {
	h := newMediaEventsHarness(t)
	h.attach(t, true)
	r := h.offer(t, "events-scope")
	h.consume(t, r)
	h.ice(r, "candidate:private-scoped-payload")
	mutations := map[string]func(*incomingMediaAction){
		"ui":                   func(a *incomingMediaAction) { a.UIID = "other-ui" },
		"request":              func(a *incomingMediaAction) { a.RequestID = "other-request" },
		"peer":                 func(a *incomingMediaAction) { a.Binding.ClaimedID = "other-peer" },
		"route":                func(a *incomingMediaAction) { a.Binding.PeerIP = "192.0.2.54" },
		"discovery generation": func(a *incomingMediaAction) { a.Binding.DiscoverySession++ },
		"resource":             func(a *incomingMediaAction) { a.Binding.ResourceID = "other-resource" },
		"media scope":          func(a *incomingMediaAction) { a.Binding.Camera = false },
		"offer":                func(a *incomingMediaAction) { a.Binding.OfferHash = "different-offer" },
		"missing cursor":       func(a *incomingMediaAction) { a.After = nil },
		"unsafe cursor":        func(a *incomingMediaAction) { value := uint64(9007199254740992); a.After = &value },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			zero := uint64(0)
			a := h.f.act(r, "events")
			a.After = &zero
			mutate(&a)
			beforeUI, beforeRequest := h.f.m.uiUntil, h.f.m.request.ExpiresAt
			w := h.action(t, a)
			out := mediaEventsReply(t, w, 409)
			if out.Offer != nil || len(out.ICE) != 0 || strings.Contains(w.Body.String(), "candidate:private-scoped-payload") || !h.f.m.uiUntil.Equal(beforeUI) || !h.f.m.request.ExpiresAt.Equal(beforeRequest) {
				t.Fatal("mismatched event reader obtained payloads or renewed authority")
			}
		})
	}
	for _, malformed := range []string{`-1`, `1.5`, `"0"`, `18446744073709551616`} {
		t.Run("malformed="+malformed, func(t *testing.T) {
			base, _ := json.Marshal(h.f.act(r, "events"))
			body := strings.TrimSuffix(string(base), "}") + `,"after":` + malformed + `}`
			if w := h.raw(t, body); w.Code != 400 || strings.Contains(w.Body.String(), "candidate:") {
				t.Fatal("malformed cursor reached session event delivery")
			}
		})
	}
	if out := mediaEventsReply(t, h.poll(t, r, 0), 200); len(out.ICE) != 1 {
		t.Fatal("invalid readers consumed or poisoned the valid reader's events")
	}
}

func TestIncomingMediaEventsPageWithoutDrainingAcrossIndependentCursors(t *testing.T) {
	h := newMediaEventsHarness(t)
	h.attach(t, true)
	r := h.offer(t, "events-pages")
	h.consume(t, r)
	for i := 1; i <= 20; i++ {
		h.ice(r, fmt.Sprintf("candidate:page-%02d", i))
	}
	first := h.poll(t, r, 0)
	out := mediaEventsReply(t, first, 200)
	if len(out.ICE) != 16 || out.ICE[0].Candidate != "candidate:page-01" || out.ICE[15].Candidate != "candidate:page-16" {
		t.Fatal("first event page did not use the bounded ordered batch")
	}
	testMediaEventHeaderNumber(t, first, "Cursor", 16)
	testMediaEventHeaderNumber(t, first, "Oldest", 1)
	testMediaEventHeaderNumber(t, first, "Latest", 20)
	// Simulate a lost reply and a second reader, both still at cursor zero.
	for i := 0; i < 2; i++ {
		if retry := mediaEventsReply(t, h.poll(t, r, 0), 200); !reflect.DeepEqual(retry.ICE, out.ICE) {
			t.Fatal("a lost reply or independent reader lost events to another consumer")
		}
	}
	last := h.poll(t, r, 16)
	if got := mediaEventsReply(t, last, 200); len(got.ICE) != 4 || got.ICE[0].Candidate != "candidate:page-17" || got.ICE[3].Candidate != "candidate:page-20" {
		t.Fatal("second event page skipped or duplicated sequence order")
	}
	testMediaEventHeaderNumber(t, last, "Cursor", 20)
	empty := h.poll(t, r, 20)
	if got := mediaEventsReply(t, empty, 200); len(got.ICE) != 0 {
		t.Fatal("completed cursor repeated old events")
	}
	testMediaEventHeaderNumber(t, empty, "Cursor", 20)
	legacy := httptest.NewRecorder()
	h.hs.handleCCTVPollSignals(legacy, httptest.NewRequest(http.MethodGet, "/api/cctv/poll-signals", nil))
	if strings.Contains(legacy.Body.String(), "candidate:page-") || len(savedStreamSignals(h.hs)) != 0 || len(mediaEventsReply(t, h.poll(t, r, 0), 200).ICE) != 16 {
		t.Fatal("global signaling polling stole a session journal event")
	}
}

func TestIncomingMediaEventsRingOverflowAndFutureCursorRequireResync(t *testing.T) {
	h := newMediaEventsHarness(t)
	h.attach(t, true)
	r := h.offer(t, "events-ring")
	h.consume(t, r)
	for i := 1; i <= 40; i++ {
		h.ice(r, fmt.Sprintf("candidate:ring-%02d", i))
	}
	for _, after := range []uint64{0, 41} {
		beforeUI, beforeRequest := h.f.m.uiUntil, h.f.m.request.ExpiresAt
		w := h.poll(t, r, after)
		out := mediaEventsReply(t, w, 409)
		if len(out.ICE) != 0 || out.Offer != nil || w.Header().Get("X-NearMitra-Media-Resync") != "required" || h.f.m.request.State != "starting" || !h.f.m.uiUntil.Equal(beforeUI) || !h.f.m.request.ExpiresAt.Equal(beforeRequest) {
			t.Fatal("invalid cursor delivered a partial history, closed another reader, or renewed authority")
		}
	}
	w := h.poll(t, r, 8)
	out := mediaEventsReply(t, w, 200)
	if len(out.ICE) != 16 || out.ICE[0].Candidate != "candidate:ring-09" || out.ICE[15].Candidate != "candidate:ring-24" {
		t.Fatal("ring did not retain exactly its latest 32 events")
	}
	testMediaEventHeaderNumber(t, w, "Oldest", 9)
	testMediaEventHeaderNumber(t, w, "Latest", 40)
	testMediaEventHeaderNumber(t, w, "Cursor", 24)
	if again := mediaEventsReply(t, h.poll(t, r, 8), 200); !reflect.DeepEqual(again.ICE, out.ICE) {
		t.Fatal("a resync failure damaged an independent valid cursor")
	}
}

func TestIncomingMediaEventsOverflowBeforeConsumeDoesNotExposeOffer(t *testing.T) {
	h := newMediaEventsHarness(t)
	h.attach(t, true)
	r := h.offer(t, "events-early-overflow")
	for i := 1; i <= 33; i++ {
		h.ice(r, fmt.Sprintf("candidate:early-%02d", i))
	}
	a := h.f.act(r, "consume")
	a.ApprovalToken = h.approve(t, r)
	w := h.action(t, a)
	out := mediaEventsReply(t, w, 409)
	if out.Offer != nil || len(out.ICE) != 0 || strings.Contains(w.Body.String(), "m=video") || strings.Contains(w.Body.String(), "candidate:") || len(savedStreamSignals(h.hs)) != 0 {
		t.Fatal("incomplete initial ICE history allowed browser startup or leaked a partial history")
	}
}

func TestIncomingMediaEventsModeSuppressesOnlyOwnedGlobalICEAndKeepsLegacy(t *testing.T) {
	for _, mode := range []bool{false, true} {
		t.Run(fmt.Sprint("journal=", mode), func(t *testing.T) {
			h := newMediaEventsHarness(t)
			h.attach(t, mode)
			r := h.offer(t, "events-routing")
			h.ice(r, "candidate:early-route")
			consumed := h.consume(t, r)
			out := mediaEventsReply(t, consumed, 200)
			if (len(out.ICE) == 1) == mode {
				t.Fatal("consume did not preserve opt-in versus legacy early-ICE behavior")
			}
			h.ice(r, "candidate:starting-route")
			mediaEventsReply(t, h.action(t, h.f.act(r, "activate")), 200)
			h.ice(r, "candidate:active-route")
			if mode {
				if len(savedStreamSignals(h.hs)) != 0 || len(mediaEventsReply(t, h.poll(t, r, 0), 200).ICE) != 3 {
					t.Fatal("owned journal ICE reached or was drained by the legacy global queue")
				}
			} else if len(savedStreamSignals(h.hs)) != 2 || savedStreamSignals(h.hs)[0].Header.Candidate != "candidate:starting-route" || savedStreamSignals(h.hs)[1].Header.Candidate != "candidate:active-route" {
				t.Fatal("default legacy ICE delivery changed")
			}
			// A mismatched remote claim must not contaminate this exact session.
			h.hs.PushStreamSignal(incomingTestIP, models.WireHeader{Type: "stream_ice", SenderID: "other-peer", SessionID: "other-wire-session", Candidate: "candidate:foreign"})
			h.hs.PushStreamSignal(incomingTestIP, models.WireHeader{Type: "wireless_audio_offer"})
			if mode {
				if got := mediaEventsReply(t, h.poll(t, r, 0), 200); len(got.ICE) != 3 || strings.Contains(fmt.Sprint(testMediaEventCandidates(got)), "foreign") {
					t.Fatal("unrelated remote context was accepted into the owned event journal")
				}
			}
			if len(savedStreamSignals(h.hs)) == 0 || savedStreamSignals(h.hs)[len(savedStreamSignals(h.hs))-1].Header.Type != "wireless_audio_offer" {
				t.Fatal("unrelated signaling protocol stopped following its existing route")
			}
		})
	}
}

func TestIncomingMediaEventsLifecycleClearsOldHistoryAndNewRequestStartsFresh(t *testing.T) {
	for _, reason := range []string{"denied", "cancel", "remote stop", "permission revoke", "peer replacement", "UI expiry", "detach"} {
		t.Run(reason, func(t *testing.T) {
			h := newMediaEventsHarness(t)
			h.attach(t, true)
			old := h.offer(t, "events-old-"+reason)
			if reason != "denied" {
				h.consume(t, old)
			}
			h.ice(old, "candidate:old-private-history")
			switch reason {
			case "denied":
				no := false
				a := h.f.act(old, "decide")
				a.Allow = &no
				mediaEventsReply(t, h.action(t, a), 200)
			case "cancel":
				mediaEventsReply(t, h.action(t, h.f.act(old, "cancel")), 200)
			case "remote stop":
				h.hs.PushStreamSignal(incomingTestIP, models.WireHeader{Type: "stream_stopped", SenderID: "peer-a", InternetDeviceID: "internet-a", SessionID: old.header.SessionID})
			case "permission revoke":
				h.f.policy.AllowAudio = false
			case "peer replacement":
				h.f.epoch++
			case "UI expiry":
				h.f.at = h.f.at.Add(incomingMediaLease + time.Millisecond)
			case "detach":
				mediaEventsReply(t, h.action(t, incomingMediaAction{Action: "detach", UIID: h.f.ui}), 200)
			}
			closed := h.poll(t, old, 0)
			if got := mediaEventsReply(t, closed, 409); len(got.ICE) != 0 || got.Offer != nil || strings.Contains(closed.Body.String(), "candidate:old-private-history") || h.f.m.request.State != "closed" {
				t.Fatal("ended or revoked request retained readable ICE history")
			}
			h.f.policy.AllowAudio, h.f.policy.AllowCamera, h.f.connected = true, true, true
			if h.f.m.uiID == "" || !h.f.at.Before(h.f.m.uiUntil) {
				h.attach(t, true)
			}
			next := h.offer(t, "events-new-"+reason)
			if next.ID == old.ID {
				t.Fatal("new capture reused an old request identity")
			}
			h.ice(next, "candidate:new-private-history")
			h.consume(t, next)
			fresh := h.poll(t, next, 0)
			got := mediaEventsReply(t, fresh, 200)
			if !reflect.DeepEqual(testMediaEventCandidates(got), []string{"candidate:new-private-history"}) || fresh.Header().Get("X-NearMitra-Media-Request") != next.ID {
				t.Fatal("new request inherited old history or lost new history")
			}
			testMediaEventHeaderNumber(t, fresh, "Oldest", 1)
			testMediaEventHeaderNumber(t, fresh, "Latest", 1)
			testMediaEventHeaderNumber(t, fresh, "Cursor", 1)
			if stale := h.poll(t, old, 0); stale.Code != 409 || strings.Contains(stale.Body.String(), "candidate:new-private-history") || h.f.m.request.State != "starting" {
				t.Fatal("old request read or invalidated the new session")
			}
		})
	}
}

func TestIncomingMediaEventsValidateRemoteBoundsProjectionAndSequenceExhaustion(t *testing.T) {
	t.Run("invalid bounds do not advance", func(t *testing.T) {
		h := newMediaEventsHarness(t)
		h.attach(t, true)
		r := h.offer(t, "events-remote-bounds")
		h.consume(t, r)
		valid := models.WireHeader{Type: "stream_ice", SenderID: "peer-a", InternetDeviceID: "internet-a", SessionID: r.header.SessionID, Candidate: "candidate:validated", SDPMid: "0", SDPMLineIdx: 0}
		mutations := []func(*models.WireHeader){
			func(h *models.WireHeader) { h.Candidate = "" },
			func(h *models.WireHeader) { h.Candidate = strings.Repeat("x", 4097) },
			func(h *models.WireHeader) { h.SDPMid = strings.Repeat("m", 129) },
			func(h *models.WireHeader) { h.SDPMLineIdx = -1 },
			func(h *models.WireHeader) { h.SDPMLineIdx = 33 },
		}
		for i, mutate := range mutations {
			candidate := valid
			mutate(&candidate)
			h.hs.PushStreamSignal(incomingTestIP, candidate)
			w := h.poll(t, r, 0)
			if got := mediaEventsReply(t, w, 200); len(got.ICE) != 0 || len(savedStreamSignals(h.hs)) != 0 {
				t.Fatalf("malformed owned remote candidate %d was delivered", i)
			}
			testMediaEventHeaderNumber(t, w, "Latest", 0)
			testMediaEventHeaderNumber(t, w, "Cursor", 0)
		}
		// Accepted boundary values must occupy exactly the first sequence, not
		// leave invisible gaps left by rejected packets.
		valid.Candidate, valid.SDPMid, valid.SDPMLineIdx = strings.Repeat("c", 4096), strings.Repeat("m", 128), 32
		h.hs.PushStreamSignal(incomingTestIP, valid)
		w := h.poll(t, r, 0)
		out := mediaEventsReply(t, w, 200)
		if len(out.ICE) != 1 || out.ICE[0].Candidate != valid.Candidate || out.ICE[0].SDPMid != valid.SDPMid || out.ICE[0].SDPMLineIdx != 32 || len(savedStreamSignals(h.hs)) != 0 {
			t.Fatal("valid remote candidate bounds were changed")
		}
		testMediaEventHeaderNumber(t, w, "Latest", 1)
		testMediaEventHeaderNumber(t, w, "Cursor", 1)
	})
	t.Run("candidate projection only", func(t *testing.T) {
		h := newMediaEventsHarness(t)
		h.attach(t, true)
		r := h.offer(t, "events-private-projection")
		h.consume(t, r)
		h.hs.PushStreamSignal(incomingTestIP, models.WireHeader{
			Type: "stream_ice", SenderID: "peer-a", InternetDeviceID: "internet-a", SessionID: r.header.SessionID,
			Candidate: "candidate:projected", SDPMid: "video", SDPMLineIdx: 1,
			Name: "PRIVATE_NAME", Sender: "PRIVATE_SENDER", Message: "PRIVATE_MESSAGE", Text: "PRIVATE_TEXT",
			Prompt: "PRIVATE_PROMPT", Reply: "PRIVATE_REPLY", SDP: "PRIVATE_RAW_SDP", Value: map[string]any{"private": "PRIVATE_RAW_VALUE"},
			ComputeInfo: models.HardwareComputeInfo{Device: "PRIVATE_COMPUTE", AIModels: []string{"PRIVATE_MODEL"}},
		})
		w := h.poll(t, r, 0)
		out := mediaEventsReply(t, w, 200)
		if len(out.ICE) != 1 {
			t.Fatal("valid candidate was not retained")
		}
		body, err := json.Marshal(out.ICE[0])
		if err != nil || strings.Contains(string(body), "PRIVATE_") || strings.Contains(string(body), incomingTestIP) || strings.Contains(string(body), "peer-a") || strings.Contains(string(body), "internet-a") || strings.Contains(string(body), r.header.SessionID) {
			t.Fatal("journal retained or returned raw transport, SDP or private peer fields")
		}
		var projected map[string]any
		// The legacy WireHeader always encodes its zero-value non-pointer
		// ComputeInfo struct as {}, even though that field has omitempty.
		if json.Unmarshal(body, &projected) != nil || !reflect.DeepEqual(projected, map[string]any{"type": "stream_ice", "candidate": "candidate:projected", "sdp_mid": "video", "sdp_mline_index": float64(1), "compute_info": map[string]any{}}) {
			t.Fatal("candidate projection changed its allowed typed wire fields")
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(w.Body.Bytes(), &fields) != nil {
			t.Fatal("event result was not JSON")
		}
		allowed := map[string]bool{"revision": true, "ui_id": true, "lease_ms": true, "request": true, "approval_token": true, "offer": true, "ice": true}
		for name := range fields {
			if !allowed[name] {
				t.Fatal("event cursor metadata appeared in the preserved JSON response contract")
			}
		}
	})
	t.Run("sequence exhaustion closes without wrapping", func(t *testing.T) {
		h := newMediaEventsHarness(t)
		h.attach(t, true)
		r := h.offer(t, "events-sequence-exhaustion")
		h.consume(t, r)
		h.f.m.mu.Lock()
		journal, sessionCtx := h.f.m.request.events, h.f.m.request.ctx
		journal.latest = incomingMediaEventMaxSequence
		h.f.m.mu.Unlock()
		h.ice(r, "candidate:must-not-wrap")
		if h.f.m.request.State != "closed" || h.f.m.request.events != nil || sessionCtx.Err() == nil || journal.latest != incomingMediaEventMaxSequence || len(savedStreamSignals(h.hs)) != 0 {
			t.Fatal("exhausted event sequence wrapped, retained authority or entered the global queue")
		}
		w := h.poll(t, r, incomingMediaEventMaxSequence)
		if out := mediaEventsReply(t, w, 409); len(out.ICE) != 0 || out.Offer != nil || strings.Contains(w.Body.String(), "candidate:must-not-wrap") {
			t.Fatal("exhausted request still delivered signaling")
		}
	})
}
