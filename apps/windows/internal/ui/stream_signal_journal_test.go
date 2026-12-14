package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

// Tests that need no blocked provider still exercise the actual dispatcher and
// acknowledge completion immediately. Production has no alternate policy path.
func (hs *HTTPServer) reserveStreamSignalDelivery(w http.ResponseWriter, r *http.Request, peer, kind, wire string) bool {
	finish, ok := hs.beginStreamSignalDispatch(w, r, peer, kind, wire)
	if ok {
		finish()
	}
	return ok
}

func signalJournalTestRequest(ui string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:43880/api/cctv/poll-signals", nil)
	r = r.WithContext(context.WithValue(r.Context(), localOperationContextKey{}, resource.PrincipalRef{Namespace: "same_user_local_session", Key: [32]byte{1}}))
	r.Header.Set(streamSignalHeader+"Events", "1")
	r.Header.Set(streamSignalHeader+"UI", strings.Repeat(ui, 64))
	return r
}

func signalJournalTestAttach(t *testing.T, j *streamSignalJournal, ui string) (*http.Request, streamSignalReply) {
	t.Helper()
	r := signalJournalTestRequest(ui)
	out := j.poll(r)
	if out.status != 200 || !out.attach || !validSignalToken(out.token) {
		t.Fatalf("attach failed: %#v", out)
	}
	r.Header.Set(streamSignalHeader+"Token", out.token)
	r.Header.Set(streamSignalHeader+"Epoch", strconv.FormatUint(out.epoch, 10))
	return r, out
}

func signalJournalTestRead(j *streamSignalJournal, source *http.Request, after uint64) streamSignalReply {
	r := source.Clone(source.Context())
	r.Header.Set(streamSignalHeader+"After", strconv.FormatUint(after, 10))
	return j.poll(r)
}

func signalJournalTestEvent(kind, wire string) StreamSignalEvent {
	return StreamSignalEvent{PeerIP: "192.0.2.7", Received: time.Unix(1234, 0), Header: models.WireHeader{Type: kind, SessionID: wire, Candidate: "candidate:fixture"}}
}

func signalJournalTestAction(j *streamSignalJournal, source *http.Request, action, kind, wire, flow string) streamSignalReply {
	r := source.Clone(source.Context())
	r.Header.Set(streamSignalHeader+"Action", action)
	r.Header.Set(streamSignalHeader+"Peer", "192.0.2.7")
	r.Header.Set(streamSignalHeader+"Type", kind)
	r.Header.Set(streamSignalHeader+"Session", wire)
	r.Header.Set(streamSignalHeader+"Flow", flow)
	return j.poll(r)
}

func TestStreamSignalJournalHTTPContractAndImmutableIndependentReaders(t *testing.T) {
	j := newStreamSignalJournal()
	hs := &HTTPServer{signalJournal: j}
	a, initial := signalJournalTestAttach(t, j, "a")
	b, _ := signalJournalTestAttach(t, j, "b")
	value := map[string]any{"nested": []any{"original"}}
	event := signalJournalTestEvent("future_signal", "")
	event.Header.Value = value
	j.append(event)
	value["nested"].([]any)[0] = "MUTATED"
	one := signalJournalTestRead(j, a, initial.cursor)
	two := signalJournalTestRead(j, b, 0)
	if one.status != 200 || len(one.signals) != 1 || !reflect.DeepEqual(one.signals, two.signals) || strings.Contains(string(one.signals[0]), "MUTATED") {
		t.Fatalf("independent/detached reads failed: %#v %#v", one, two)
	}
	if repeat := signalJournalTestRead(j, a, 0); !reflect.DeepEqual(one.signals, repeat.signals) || repeat.cursor != 1 {
		t.Fatal("lost-response retry changed the batch")
	}
	legacy := httptest.NewRecorder()
	hs.handleStreamSignalJournalPoll(legacy, httptest.NewRequest("GET", "/api/cctv/poll-signals", nil))
	var decoded struct {
		Signals []map[string]any `json:"signals"`
	}
	if json.Unmarshal(legacy.Body.Bytes(), &decoded) != nil || legacy.Code != 200 || len(decoded.Signals) != 1 || decoded.Signals[0]["seq"] != nil {
		t.Fatal("legacy event/envelope changed", legacy.Body.String())
	}
	if again := signalJournalTestRead(j, b, 0); len(again.signals) != 1 {
		t.Fatal("legacy cursor stole modern reader data")
	}
	attach := httptest.NewRecorder()
	hs.handleStreamSignalJournalPoll(attach, signalJournalTestRequest("c"))
	if attach.Code != 200 || attach.Body.String() != "{\"signals\":[]}\n" || attach.Header().Get(streamSignalHeader+"Token") == "" || strings.Contains(attach.Body.String(), "token") {
		t.Fatal("attachment metadata leaked into public payload", attach.Body.String())
	}
}

func TestStreamSignalJournalCountByteBatchAndGapBounds(t *testing.T) {
	j := newStreamSignalJournal()
	a, _ := signalJournalTestAttach(t, j, "a")
	for i := 0; i < streamSignalRecordLimit+2; i++ {
		j.append(signalJournalTestEvent("future_signal", ""))
	}
	if len(j.records) != 128 || j.oldestLocked() != 3 || j.bytes > streamSignalByteLimit {
		t.Fatal("record/byte bounds violated")
	}
	for _, after := range []uint64{0, 131} {
		out := signalJournalTestRead(j, a, after)
		if out.status != 409 || !out.resync || len(out.signals) != 0 {
			t.Fatal("stale/future cursor did not fail closed", out)
		}
	}
	if out := signalJournalTestRead(j, a, 2); out.status != 200 || len(out.signals) != 16 || out.cursor != 18 {
		t.Fatal("batch bound changed", out)
	}
	bytes := newStreamSignalJournal()
	for i := 0; i < 3; i++ {
		event := signalJournalTestEvent("future_signal", "")
		event.Header.SDP = strings.Repeat("x", 700000)
		bytes.append(event)
	}
	if len(bytes.records) != 2 || bytes.bytes > streamSignalByteLimit {
		t.Fatal("serialized-byte bound violated")
	}
	oversize := signalJournalTestEvent("future_signal", "")
	oversize.Header.SDP = strings.Repeat("x", streamSignalEventLimit)
	bytes.append(oversize)
	invalid := signalJournalTestEvent("future_signal", "")
	invalid.Header.Value = math.NaN()
	bytes.append(invalid)
	if bytes.latest != 5 || bytes.gap != 5 || len(bytes.records) != 2 {
		t.Fatal("oversize/encoding failure did not establish an explicit gap")
	}
	fresh, attached := signalJournalTestAttach(t, bytes, "a")
	if attached.cursor != 5 || signalJournalTestRead(bytes, fresh, attached.cursor).status != 200 {
		t.Fatal("a fresh attachment cannot recover beyond the known gap")
	}
	bytes.latest = streamSignalMaxSequence
	bytes.append(signalJournalTestEvent("future_signal", ""))
	if !bytes.exhausted || bytes.latest != streamSignalMaxSequence || signalJournalTestRead(bytes, fresh, 5).status != 409 {
		t.Fatal("sequence exhaustion wrapped or remained usable")
	}
}

func TestStreamSignalJournalExactLocalScopeAndMalformedHeaders(t *testing.T) {
	j := newStreamSignalJournal()
	a, _ := signalJournalTestAttach(t, j, "a")
	j.append(signalJournalTestEvent("future_signal", ""))
	for _, mode := range []string{"principal", "ui", "token", "epoch", "duplicate", "unsafe", "negative"} {
		t.Run(mode, func(t *testing.T) {
			r := a.Clone(a.Context())
			r.Header.Set(streamSignalHeader+"After", "0")
			switch mode {
			case "principal":
				r = r.WithContext(context.WithValue(r.Context(), localOperationContextKey{}, resource.PrincipalRef{Namespace: "same_user_local_session", Key: [32]byte{2}}))
			case "ui":
				r.Header.Set(streamSignalHeader+"UI", strings.Repeat("b", 64))
			case "token":
				r.Header.Set(streamSignalHeader+"Token", strings.Repeat("f", 64))
			case "epoch":
				r.Header.Set(streamSignalHeader+"Epoch", "2")
			case "duplicate":
				r.Header.Add(streamSignalHeader+"Token", r.Header.Get(streamSignalHeader+"Token"))
			case "unsafe":
				r.Header.Set(streamSignalHeader+"After", "9007199254740992")
			case "negative":
				r.Header.Set(streamSignalHeader+"After", "-1")
			}
			out := j.poll(r)
			wantStatus := http.StatusConflict
			if mode == "duplicate" {
				wantStatus = http.StatusBadRequest
			}
			if out.status != wantStatus || !out.resync || len(out.signals) != 0 {
				t.Fatal("invalid scope/cursor leaked data", out)
			}
		})
	}
	for _, version := range []string{"2", ""} {
		r := signalJournalTestRequest("b")
		r.Header.Set(streamSignalHeader+"Events", version)
		if out := j.poll(r); out.status != 400 {
			t.Fatal("unsupported version accepted", version)
		}
	}
	ctx, cancel := context.WithCancel(a.Context())
	cancel()
	if out := j.poll(a.WithContext(ctx)); out.status != 409 || out.reason != "request_cancelled" {
		t.Fatal("cancelled operation changed delivery state")
	}
}

func TestStreamSignalJournalIdleRetentionAndReaderCapacity(t *testing.T) {
	j := newStreamSignalJournal()
	now := time.Unix(2000, 0)
	j.now = func() time.Time { return now }
	a, _ := signalJournalTestAttach(t, j, "a")
	b, _ := signalJournalTestAttach(t, j, "b")
	now = now.Add(7 * time.Hour)
	if signalJournalTestRead(j, a, 0).status != 200 {
		t.Fatal("background delivery expired before its documented idle bound")
	}
	now = now.Add(7 * time.Hour)
	if signalJournalTestRead(j, a, 0).status != 200 || signalJournalTestRead(j, b, 0).status != 409 {
		t.Fatal("delivery reads did not renew only their own retention")
	}
	for i := 1; len(j.readers) < streamSignalReaderLimit; i++ {
		r := signalJournalTestRequest("c")
		r.Header.Set(streamSignalHeader+"UI", fmt.Sprintf("%064x", i))
		if out := j.poll(r); out.status != 200 {
			t.Fatal("unexpected reader-capacity failure", out)
		}
	}
	r := signalJournalTestRequest("f")
	if out := j.poll(r); out.status != 409 || out.reason != "delivery_capacity" || len(j.readers) != 64 {
		t.Fatal("reader count grew beyond its hard bound", out)
	}
}

func TestStreamSignalJournalWirelessOwnershipAndPassiveEarlyICE(t *testing.T) {
	j := newStreamSignalJournal()
	a, _ := signalJournalTestAttach(t, j, "a")
	b, _ := signalJournalTestAttach(t, j, "b")
	const wire = "wa-12345678-abcd"
	j.append(signalJournalTestEvent("wireless_audio_ice", wire))
	if got := signalJournalTestRead(j, a, 0); len(got.signals) != 1 || len(j.claims) != 0 {
		t.Fatal("passive early ICE created ownership or disappeared")
	}
	if got := signalJournalTestRead(j, b, 0); len(got.signals) != 1 || len(j.claims) != 0 {
		t.Fatal("independent passive ICE staging was stolen")
	}
	j.append(signalJournalTestEvent("wireless_audio_offer", wire))
	one := signalJournalTestRead(j, a, 1)
	two := signalJournalTestRead(j, b, 1)
	if len(one.signals) != 1 || len(two.signals) != 0 || two.cursor != 2 {
		t.Fatal("unsolicited offer was automatically dispatched twice")
	}
	legacy := j.poll(httptest.NewRequest("GET", "/", nil))
	if len(legacy.signals) != 0 {
		t.Fatal("legacy adapter stole a modern-owned invitation")
	}
	j.append(signalJournalTestEvent("wireless_audio_stop", wire))
	if len(signalJournalTestRead(j, a, 2).signals) != 1 || len(signalJournalTestRead(j, b, 2).signals) != 0 {
		t.Fatal("owned Stop reached another reader")
	}
	if out := signalJournalTestAction(j, a, "release", "wireless_audio_stop", wire, ""); out.status != 200 {
		t.Fatal(out)
	}
	j.append(signalJournalTestEvent("wireless_audio_offer", wire))
	if len(signalJournalTestRead(j, b, 3).signals) != 0 {
		t.Fatal("retired wire ID inherited another window's delivery")
	}
}

func TestStreamSignalJournalOutboundReservationPrecedesImmediateReply(t *testing.T) {
	j := newStreamSignalJournal()
	hs := &HTTPServer{signalJournal: j}
	a, _ := signalJournalTestAttach(t, j, "a")
	b, _ := signalJournalTestAttach(t, j, "b")
	const wire = "wa-12345678-abcd"
	if !hs.reserveStreamSignalDelivery(httptest.NewRecorder(), a, "192.0.2.7", "wireless_audio_ice", wire) {
		t.Fatal("first outbound ICE could not reserve its exact existing wire flow")
	}
	// This is the immediate sender callback: registration already exists.
	j.append(signalJournalTestEvent("wireless_audio_answer", wire))
	if len(signalJournalTestRead(j, a, 0).signals) != 1 || len(signalJournalTestRead(j, b, 0).signals) != 0 {
		t.Fatal("immediate reply lost its owner")
	}
	for _, request := range []*http.Request{b, httptest.NewRequest("POST", "/api/cctv/signal", nil)} {
		w := httptest.NewRecorder()
		if hs.reserveStreamSignalDelivery(w, request, "192.0.2.7", "wireless_audio_stop", wire) || w.Code != 409 {
			t.Fatal("another modern or legacy window controlled the reserved flow")
		}
	}
}

func TestStreamSignalJournalNonWirelessFlowGenerationAndStaleCleanup(t *testing.T) {
	for _, family := range []struct{ begin, ice, answer string }{{"call_invite", "webrtc_ice", "webrtc_answer"}, {"stream_offer", "stream_ice", "stream_answer"}} {
		t.Run(family.begin, func(t *testing.T) {
			j := newStreamSignalJournal()
			hs := &HTTPServer{signalJournal: j}
			a, _ := signalJournalTestAttach(t, j, "a")
			b, _ := signalJournalTestAttach(t, j, "b")
			oldFlow, newFlow := strings.Repeat("c", 64), strings.Repeat("d", 64)
			if out := signalJournalTestAction(j, a, "begin", family.begin, "", oldFlow); out.status != 200 {
				t.Fatal(out)
			}
			a.Header.Set(streamSignalHeader+"Flow", oldFlow)
			if !hs.reserveStreamSignalDelivery(httptest.NewRecorder(), a, "192.0.2.7", family.ice, "") {
				t.Fatal("first ICE was not admitted after explicit begin")
			}
			j.append(signalJournalTestEvent(family.answer, ""))
			if out := signalJournalTestAction(j, a, "begin", family.begin, "", newFlow); out.status != 200 {
				t.Fatal(out)
			}
			if out := signalJournalTestAction(j, a, "release", family.begin, "", oldFlow); out.status != 409 {
				t.Fatal("old cleanup cleared the later same-route flow")
			}
			if out := signalJournalTestAction(j, a, "begin", family.begin, "", oldFlow); out.status != 409 {
				t.Fatal("old begin replay overwrote a later flow")
			}
			if hs.reserveStreamSignalDelivery(httptest.NewRecorder(), a, "192.0.2.7", family.ice, "") {
				t.Fatal("old captured signaling headers were admitted")
			}
			if out := signalJournalTestAction(j, b, "begin", family.begin, "", strings.Repeat("e", 64)); out.status != 409 {
				t.Fatal("another reader stole the active delivery owner")
			}
			if out := signalJournalTestRead(j, a, 0); len(out.signals) != 0 {
				t.Fatal("new generation replayed pre-begin records")
			}
		})
	}
}

func TestStreamSignalJournalLegacyClaimAndDetachRetireOwnership(t *testing.T) {
	j := newStreamSignalJournal()
	a, _ := signalJournalTestAttach(t, j, "a")
	const wire = "wa-12345678-abcd"
	j.append(signalJournalTestEvent("wireless_audio_request", wire))
	if out := j.poll(httptest.NewRequest("GET", "/", nil)); len(out.signals) != 1 {
		t.Fatal("legacy invitation compatibility changed")
	}
	if out := signalJournalTestRead(j, a, 0); len(out.signals) != 0 {
		t.Fatal("modern reader stole the legacy active invitation")
	}
	other := "wa-22222222-abcd"
	j.append(signalJournalTestEvent("wireless_audio_offer", other))
	if len(signalJournalTestRead(j, a, 1).signals) != 1 {
		t.Fatal("new independent invitation unavailable")
	}
	r := a.Clone(a.Context())
	r.Header.Set(streamSignalHeader+"Action", "detach")
	if j.poll(r).status != 200 || signalJournalTestRead(j, a, 2).status != 409 {
		t.Fatal("detach did not invalidate exact local token")
	}
	b, attached := signalJournalTestAttach(t, j, "b")
	if got := signalJournalTestRead(j, b, attached.cursor); got.status != 200 || len(got.signals) != 0 {
		t.Fatal("detached ownership replayed into another window")
	}
}

func TestStreamSignalJournalClaimCapacityAndRetiredLifetime(t *testing.T) {
	j := newStreamSignalJournal()
	now := time.Unix(5000, 0)
	j.now = func() time.Time { return now }
	a, _ := signalJournalTestAttach(t, j, "a")
	for i := 0; i < streamSignalClaimLimit; i++ {
		j.claims[fmt.Sprint("fixture", i)] = &streamSignalClaim{owner: streamSignalLegacy, last: now}
	}
	j.append(signalJournalTestEvent("wireless_audio_offer", "wa-12345678-abcd"))
	if out := signalJournalTestRead(j, a, 0); out.status != 409 || out.reason != "claim_capacity" || len(out.signals) != 0 || len(j.claims) != 256 {
		t.Fatal("claim overflow did not fail closed", out)
	}
	delete(j.claims, "fixture0")
	if out := signalJournalTestRead(j, a, 0); out.status != 200 || len(out.signals) != 1 {
		t.Fatal("available claim slot did not recover", out)
	}
	signalJournalTestAction(j, a, "release", "wireless_audio_stop", "wa-12345678-abcd", "")
	key, _, _ := streamSignalFlow("192.0.2.7", models.WireHeader{Type: "wireless_audio_offer", SessionID: "wa-12345678-abcd"})
	now = now.Add(7 * time.Hour)
	j.mu.Lock()
	j.purgeLocked()
	kept := j.claims[key] != nil && j.claims[key].owner == ""
	j.mu.Unlock()
	if !kept {
		t.Fatal("retired wire identity was reclaimed before its eight-hour bound")
	}
	now = now.Add(time.Hour)
	j.mu.Lock()
	j.purgeLocked()
	reclaimed := j.claims[key] == nil
	j.mu.Unlock()
	if !reclaimed {
		t.Fatal("expired retired claim was retained indefinitely")
	}
}

func TestStreamSignalJournalActualSenderRegistersBeforeImmediatePush(t *testing.T) {
	if isolateMediaAuditConfig(t) {
		return
	}
	cm := config.Get()
	if cm.StartupError() != nil {
		t.Fatal("isolated temporary configuration unavailable")
	}
	j := newStreamSignalJournal()
	hs := &HTTPServer{cfgMgr: cm, signalJournal: j}
	a, _ := signalJournalTestAttach(t, j, "a")
	b, _ := signalJournalTestAttach(t, j, "b")
	const wire = "wa-12345678-abcd"
	body := []byte(`{"target_ip":"192.0.2.7","type":"wireless_audio_request","session_id":"` + wire + `","stream_type":"wireless_audio","audio_mode":"mic"}`)
	request := httptest.NewRequest("POST", "/api/cctv/signal", bytes.NewReader(body)).WithContext(a.Context())
	request.Header = a.Header.Clone()
	response := httptest.NewRecorder()
	sends := 0
	hs.handleCCTVSignalWithSender(response, request, func(peer string, payload map[string]interface{}) error {
		sends++
		if peer != "192.0.2.7" || payload["type"] != "wireless_audio_request" || payload["session_id"] != wire {
			t.Fatal("selected wire request changed")
		}
		for key := range payload {
			if strings.Contains(strings.ToLower(key), "nearmitra-signal") {
				t.Fatal("local registration headers escaped into wire payload")
			}
		}
		hs.PushStreamSignal(peer, models.WireHeader{Type: "wireless_audio_offer", SessionID: wire, SDP: "synthetic audio offer", SDPType: "offer"})
		hs.PushStreamSignal(peer, models.WireHeader{Type: "wireless_audio_ice", SessionID: wire, Candidate: "candidate:synthetic"})
		return nil
	})
	if response.Code != 200 || sends != 1 {
		t.Fatal("actual handler did not preserve successful dispatch", response.Code, sends)
	}
	read := a.Clone(a.Context())
	read.Header.Set(streamSignalHeader+"After", "0")
	polled := httptest.NewRecorder()
	hs.handleCCTVPollSignals(polled, read)
	var got struct {
		Signals []struct {
			Seq uint64 `json:"seq"`
			StreamSignalEvent
		} `json:"signals"`
	}
	if json.Unmarshal(polled.Body.Bytes(), &got) != nil || polled.Code != 200 || len(got.Signals) != 2 || got.Signals[0].Header.Type != "wireless_audio_offer" || got.Signals[1].Seq != 2 {
		t.Fatal("actual sender's immediate reply escaped journal ownership", polled.Body.String())
	}
	if out := signalJournalTestRead(j, b, 0); out.status != 200 || len(out.signals) != 0 {
		t.Fatal("immediate reply was dispatched to a second window", out)
	}
}

func TestStreamSignalJournalRetainedTerminalFenceAndIdempotentFinish(t *testing.T) {
	j := newStreamSignalJournal()
	hs := &HTTPServer{signalJournal: j}
	a, _ := signalJournalTestAttach(t, j, "a")
	oldFlow, newFlow := strings.Repeat("c", 64), strings.Repeat("d", 64)
	if out := signalJournalTestAction(j, a, "begin", "call_invite", "", oldFlow); out.status != 200 {
		t.Fatal(out)
	}
	a.Header.Set(streamSignalHeader+"Flow", oldFlow)
	finish, ok := hs.beginStreamSignalDispatch(httptest.NewRecorder(), a, "192.0.2.7", "call_ended", "")
	if !ok || finish == nil || j.dispatches != 1 {
		t.Fatal("terminal provider dispatch did not retain its fence")
	}
	if out := signalJournalTestAction(j, a, "release", "call_invite", "", oldFlow); out.status != 200 {
		t.Fatal(out)
	}
	if out := signalJournalTestAction(j, a, "begin", "call_invite", "", newFlow); out.status != 409 {
		t.Fatal("new call replaced a still-running old terminal provider")
	}
	otherPeer := a.Clone(a.Context())
	otherPeer.Header.Set(streamSignalHeader+"Action", "begin")
	otherPeer.Header.Set(streamSignalHeader+"Peer", "192.0.2.8")
	otherPeer.Header.Set(streamSignalHeader+"Type", "call_invite")
	otherPeer.Header.Set(streamSignalHeader+"Flow", newFlow)
	if out := j.poll(otherPeer); out.status != 409 || out.reason != "call_control_busy" {
		t.Fatal("different peer bypassed the host-global CallState fence", out)
	}
	if _, allowed := hs.beginStreamSignalDispatch(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), "192.0.2.7", "call_invite", ""); allowed {
		t.Fatal("legacy call replaced a retained modern terminal provider")
	}
	finish()
	finish()
	if j.dispatches != 0 || j.callControls != 0 {
		t.Fatal("duplicate finish underflowed or retained global capacity")
	}
	if out := signalJournalTestAction(j, a, "begin", "call_invite", "", newFlow); out.status != 200 {
		t.Fatal("completed old provider kept the next call blocked", out)
	}
	if out := signalJournalTestAction(j, a, "release", "call_invite", "", oldFlow); out.status != 409 {
		t.Fatal("old release cleared the next call")
	}
	finish()
	key, _, _ := streamSignalFlow("192.0.2.7", models.WireHeader{Type: "call_invite"})
	if j.claims[key].flow != newFlow || j.claims[key].owner != a.Header.Get(streamSignalHeader+"Token") {
		t.Fatal("late duplicate finish changed the replacement claim")
	}
}

func TestStreamSignalJournalLateRepliesCannotClaimRetiredRoutes(t *testing.T) {
	for _, family := range []struct{ begin, reply string }{{"call_invite", "webrtc_answer"}, {"stream_offer", "stream_answer"}} {
		t.Run(family.begin, func(t *testing.T) {
			j := newStreamSignalJournal()
			a, _ := signalJournalTestAttach(t, j, "a")
			b, _ := signalJournalTestAttach(t, j, "b")
			signalJournalTestAction(j, a, "begin", family.begin, "", strings.Repeat("c", 64))
			signalJournalTestAction(j, a, "release", family.begin, "", strings.Repeat("c", 64))
			j.append(signalJournalTestEvent(family.reply, ""))
			if out := signalJournalTestRead(j, b, 0); len(out.signals) != 0 {
				t.Fatal("late reply resurrected a retired route")
			}
			if out := signalJournalTestAction(j, b, "begin", family.begin, "", strings.Repeat("d", 64)); out.status != 200 {
				t.Fatal("late reply stole ownership from a new explicit begin", out)
			}
		})
	}
}

func TestStreamSignalJournalDispatchCapacityAndExpiryRetainProviders(t *testing.T) {
	j := newStreamSignalJournal()
	now := time.Unix(5000, 0)
	j.now = func() time.Time { return now }
	hs := &HTTPServer{signalJournal: j}
	a, _ := signalJournalTestAttach(t, j, "a")
	flow := strings.Repeat("c", 64)
	signalJournalTestAction(j, a, "begin", "call_invite", "", flow)
	a.Header.Set(streamSignalHeader+"Flow", flow)
	var finishes []func()
	for i := 0; i < streamSignalDispatchLimit; i++ {
		finish, ok := hs.beginStreamSignalDispatch(httptest.NewRecorder(), a, "192.0.2.7", "webrtc_ice", "")
		if !ok {
			t.Fatal("ordinary same-flow dispatch failed before its documented bound", i)
		}
		finishes = append(finishes, finish)
	}
	if _, allowed := hs.beginStreamSignalDispatch(httptest.NewRecorder(), a, "192.0.2.7", "webrtc_ice", ""); allowed || j.dispatches != 64 {
		t.Fatal("unbounded provider dispatch admitted work")
	}
	now = now.Add(24 * time.Hour)
	j.mu.Lock()
	j.purgeLocked()
	j.mu.Unlock()
	b, _ := signalJournalTestAttach(t, j, "b")
	if out := signalJournalTestAction(j, b, "begin", "call_invite", "", strings.Repeat("d", 64)); out.status != 409 {
		t.Fatal("expiry pretended retained provider work had stopped")
	}
	for _, finish := range finishes {
		finish()
	}
	if j.dispatches != 0 {
		t.Fatal("completed providers retained capacity")
	}
	if out := signalJournalTestAction(j, b, "begin", "call_invite", "", strings.Repeat("d", 64)); out.status != 200 {
		t.Fatal("all providers returned but new ownership stayed blocked", out)
	}
}

func TestStreamSignalJournalActualBlockedTerminalSenderKeepsFence(t *testing.T) {
	if isolateMediaAuditConfig(t) {
		return
	}
	cm := config.Get()
	if cm.StartupError() != nil {
		t.Fatal("isolated temporary configuration unavailable")
	}
	j := newStreamSignalJournal()
	hs := &HTTPServer{cfgMgr: cm, signalJournal: j}
	a, _ := signalJournalTestAttach(t, j, "a")
	oldFlow, newFlow := strings.Repeat("c", 64), strings.Repeat("d", 64)
	signalJournalTestAction(j, a, "begin", "stream_offer", "", oldFlow)
	a.Header.Set(streamSignalHeader+"Flow", oldFlow)
	r := httptest.NewRequest("POST", "/api/cctv/signal", strings.NewReader(`{"target_ip":"192.0.2.7","type":"stream_stopped"}`)).WithContext(a.Context())
	r.Header = a.Header.Clone()
	entered, unblock, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	response := httptest.NewRecorder()
	go func() {
		hs.handleCCTVSignalWithSender(response, r, func(string, map[string]interface{}) error { close(entered); <-unblock; return nil })
		close(done)
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		close(unblock)
		t.Fatal("actual sender was not invoked")
	}
	blocked := signalJournalTestAction(j, a, "begin", "stream_offer", "", newFlow)
	close(unblock)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("mocked terminal sender did not finish")
	}
	if blocked.status != 409 || response.Code != 200 {
		t.Fatal("actual sender released ownership before provider completion", blocked.status, response.Code)
	}
	if out := signalJournalTestAction(j, a, "begin", "stream_offer", "", newFlow); out.status != 200 {
		t.Fatal("actual sender completion did not release its retained fence", out)
	}
}

func TestStreamSignalJournalUnknownLegacySendersShareDispatchBound(t *testing.T) {
	j := newStreamSignalJournal()
	hs := &HTTPServer{signalJournal: j}
	request := httptest.NewRequest("POST", "/api/cctv/signal", nil)
	var finishes []func()
	providerCalls := 0
	for i := 0; i < streamSignalDispatchLimit; i++ {
		finish, allowed := hs.beginStreamSignalDispatch(httptest.NewRecorder(), request, "192.0.2.7", "future_protocol_message", "")
		if !allowed {
			t.Fatal("legacy unknown payload was rejected before its normal dispatch bound", i)
		}
		providerCalls++ // The caller reaches its unchanged sender only if admitted.
		finishes = append(finishes, finish)
	}
	if _, allowed := hs.beginStreamSignalDispatch(httptest.NewRecorder(), request, "192.0.2.7", "future_protocol_message", ""); allowed {
		providerCalls++
	}
	if providerCalls != 64 || j.dispatches != 64 || len(j.claims) != 0 {
		t.Fatal("unknown sender bypassed dispatch bounds or gained a resource claim", providerCalls, j.dispatches, len(j.claims))
	}
	for _, finish := range finishes {
		finish()
		finish()
	}
	if j.dispatches != 0 || j.callControls != 0 {
		t.Fatal("unknown sender completion did not release bounded capacity idempotently")
	}
}
