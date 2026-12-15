package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

const incomingTestIP = "192.0.2.53"

type incomingMediaFixture struct {
	m         *incomingMediaManager
	at        time.Time
	policy    models.StreamingSecurityConfig
	connected bool
	epoch     uint64
	ui        string
	notices   []string
}

func newIncomingMediaFixture(t *testing.T) *incomingMediaFixture {
	t.Helper()
	f := &incomingMediaFixture{at: time.Now(), connected: true, epoch: 42, policy: models.StreamingSecurityConfig{AllowCamera: true, AllowAudio: true, AlwaysTrust: true, TrustedDevices: []string{"peer-a", incomingTestIP}}}
	f.m = newIncomingMediaManager()
	f.m.now = func() time.Time { return f.at }
	f.m.policy = func() models.StreamingSecurityConfig { return f.policy }
	f.m.peerCurrent = func(b incomingMediaBinding) bool {
		return f.connected && b.PeerIP == incomingTestIP && b.ClaimedID == "peer-a" && b.DiscoverySession == f.epoch && b.InternetID == "internet-a"
	}
	f.m.notify = func(_ incomingMediaBinding, kind, reason string) { f.notices = append(f.notices, kind+":"+reason) }
	t.Cleanup(func() { f.m.revoke("test cleanup") })
	return f
}

func incomingTestSDP(video, audio string) string {
	s := "v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\n"
	if video != "" {
		s += "m=video 9 UDP/TLS/RTP/SAVPF 96\r\na=" + video + "\r\n"
	}
	if audio != "" {
		s += "m=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=" + audio + "\r\n"
	}
	return s
}

func (f *incomingMediaFixture) attach(t *testing.T) {
	t.Helper()
	out, err := f.m.action(incomingMediaAction{Action: "attach"})
	if err != nil || out.UIID == "" {
		t.Fatal("attach failed", out, err)
	}
	f.ui = out.UIID
}

func (f *incomingMediaFixture) offer(t *testing.T) incomingMediaRequest {
	t.Helper()
	b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer-a", InternetID: "internet-a", DiscoverySession: f.epoch}
	h := models.WireHeader{Type: "stream_offer", Sender: "Phone <untrusted>", SenderID: "peer-a", InternetDeviceID: "internet-a", SessionID: "wire-session", StreamType: "camera", SDPType: "offer", SDP: incomingTestSDP("recvonly", "recvonly")}
	if err := f.m.offer(b, h); err != nil {
		t.Fatal("offer failed", err)
	}
	return *f.m.request
}

func (f *incomingMediaFixture) act(r incomingMediaRequest, action string) incomingMediaAction {
	return incomingMediaAction{Action: action, UIID: f.ui, RequestID: r.ID, Binding: r.Binding}
}

func (f *incomingMediaFixture) approve(t *testing.T, r incomingMediaRequest) string {
	t.Helper()
	a := f.act(r, "decide")
	yes := true
	a.Allow = &yes
	out, err := f.m.action(a)
	if err != nil || out.ApprovalToken == "" || out.Offer != nil || out.Request.State != "approved" {
		t.Fatal("approve failed or exposed SDP too early", out, err)
	}
	return out.ApprovalToken
}

func (f *incomingMediaFixture) start(t *testing.T, r incomingMediaRequest) incomingMediaReply {
	t.Helper()
	a := f.act(r, "consume")
	a.ApprovalToken = f.approve(t, r)
	out, err := f.m.action(a)
	if err != nil || out.Offer == nil || out.Request.State != "starting" {
		t.Fatal("consume failed", out, err)
	}
	return out
}

func (f *incomingMediaFixture) active(t *testing.T, r incomingMediaRequest) {
	t.Helper()
	f.start(t, r)
	out, err := f.m.action(f.act(r, "activate"))
	if err != nil || out.Request.State != "active" {
		t.Fatal("activate failed", out, err)
	}
}

func TestIncomingMediaSDPExactScopeAndDirections(t *testing.T) {
	cases := []struct {
		name, sdp string
		sending   bool
		cam, mic  bool
		invalid   bool
	}{
		{"camera_and_mic", incomingTestSDP("recvonly", "recvonly"), false, true, true, false},
		{"audio_only", incomingTestSDP("", "recvonly"), false, false, true, false},
		{"camera_only", incomingTestSDP("recvonly", "sendonly"), false, true, false, false},
		{"sendonly_is_not_local_capture", incomingTestSDP("sendonly", "sendonly"), false, false, false, false},
		{"inactive_is_not_local_capture", incomingTestSDP("inactive", "inactive"), false, false, false, false},
		{"answer_sending_scope", incomingTestSDP("sendonly", "recvonly"), true, true, false, false},
		{"sendrecv_requests_both", incomingTestSDP("sendrecv", "sendrecv"), false, true, true, false},
		{"disabled_section", strings.Replace(incomingTestSDP("recvonly", ""), "m=video 9", "m=video 0", 1), false, false, false, false},
		{"default_sendrecv", "v=0\nm=audio 9 UDP/TLS/RTP/SAVPF 111\n", false, false, true, false},
		{"session_direction", "v=0\na=sendonly\nm=audio 9 UDP/TLS/RTP/SAVPF 111\n", false, false, false, false},
		{"conflicting_section_directions", "v=0\nm=video 9 UDP/TLS/RTP/SAVPF 96\na=sendonly\na=recvonly\n", false, false, false, true},
		{"duplicate_section_direction", "v=0\nm=audio 9 UDP/TLS/RTP/SAVPF 111\na=recvonly\na=recvonly\n", false, false, false, true},
		{"conflicting_session_directions", "v=0\na=sendonly\na=recvonly\nm=audio 9 UDP/TLS/RTP/SAVPF 111\n", false, false, false, true},
		{"empty", "", false, false, false, true},
		{"no_media", "v=0\ns=-\n", false, false, false, true},
		{"unsupported_data", "v=0\nm=application 9 UDP/DTLS/SCTP webrtc-datachannel\n", false, false, false, true},
		{"invalid_port", "v=0\nm=audio -1 UDP/TLS/RTP/SAVPF 111\n", false, false, false, true},
		{"oversized", "v=0" + strings.Repeat("x", 64*1024), false, false, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cam, mic, err := incomingSDPScope(c.sdp, c.sending)
			if (err != nil) != c.invalid || cam != c.cam || mic != c.mic {
				t.Fatalf("scope=(%v,%v) err=%v; expected=(%v,%v), invalid=%v", cam, mic, err, c.cam, c.mic, c.invalid)
			}
		})
	}
}

func TestIncomingMediaAbsentUICannotUseBrowserPermissionOrLegacyTrust(t *testing.T) {
	f := newIncomingMediaFixture(t)
	b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer-a", InternetID: "internet-a", DiscoverySession: f.epoch}
	if err := f.m.offer(b, models.WireHeader{StreamType: "camera", SDP: incomingTestSDP("recvonly", "recvonly")}); err == nil || f.m.request != nil {
		t.Fatal("legacy trust/permission allowed capture without UI", err)
	}
	f.attach(t)
	f.at = f.at.Add(incomingMediaLease + time.Second)
	if err := f.m.offer(b, models.WireHeader{StreamType: "camera", SDP: incomingTestSDP("recvonly", "recvonly")}); err == nil {
		t.Fatal("expired UI accepted offer")
	}
}

func TestIncomingMediaOfferRejectsContradictoryOrUnsupportedResource(t *testing.T) {
	for _, tc := range []struct{ name, kind, sdp string }{
		{"audio_cannot_request_video", "audio", incomingTestSDP("recvonly", "recvonly")},
		{"camera_requires_video", "camera", incomingTestSDP("sendonly", "recvonly")},
		{"screen_is_unsupported", "screen", incomingTestSDP("recvonly", "recvonly")},
		{"inactive_is_not_capture", "camera", incomingTestSDP("inactive", "inactive")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newIncomingMediaFixture(t)
			f.attach(t)
			b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer-a", InternetID: "internet-a", DiscoverySession: f.epoch}
			if err := f.m.offer(b, models.WireHeader{StreamType: tc.kind, SDP: tc.sdp}); err == nil || f.m.request != nil {
				t.Fatal("contradictory resource allowed", err)
			}
		})
	}
}

func TestIncomingMediaApprovalIsOneUseAndStoredScopeIsAuthoritative(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	r := f.offer(t)
	status, _ := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
	data, _ := json.Marshal(status)
	if status.Offer != nil || status.ApprovalToken != "" || strings.Contains(string(data), "m=video") || !r.Binding.Camera || !r.Binding.Microphone || r.Binding.ResourceID != incomingMediaResource || r.Binding.OfferHash == "" || r.IdentityTrust != "unverified_peer_claim" {
		t.Fatal("pending request exposed capture/SDP or invented auth", string(data))
	}
	if _, err := f.m.action(f.act(r, "consume")); err == nil {
		t.Fatal("missing approval accepted")
	}
	token := f.approve(t, r)
	a := f.act(r, "consume")
	a.ApprovalToken = "wrong"
	if _, err := f.m.action(a); err == nil {
		t.Fatal("wrong token accepted")
	}
	a.ApprovalToken = token
	out, err := f.m.action(a)
	if err != nil || out.Offer == nil || out.Offer.SDP != r.header.SDP || out.Request.Binding != r.Binding {
		t.Fatal("stored request changed", out, err)
	}
	if _, err := f.m.action(a); err == nil {
		t.Fatal("consumed token replay accepted")
	}
	if _, err := f.m.action(f.act(r, "activate")); err != nil {
		t.Fatal(err)
	}
	if _, err := f.m.action(f.act(r, "activate")); err == nil {
		t.Fatal("duplicate activation accepted")
	}
}

func TestIncomingMediaApprovalBindingMismatchRejected(t *testing.T) {
	mutations := map[string]func(*incomingMediaAction){
		"ui":                func(a *incomingMediaAction) { a.UIID = "other-window" },
		"request":           func(a *incomingMediaAction) { a.RequestID = "old-request" },
		"peer":              func(a *incomingMediaAction) { a.Binding.ClaimedID = "another-peer" },
		"route":             func(a *incomingMediaAction) { a.Binding.PeerIP = "192.0.2.54" },
		"internet_identity": func(a *incomingMediaAction) { a.Binding.InternetID = "different" },
		"generation":        func(a *incomingMediaAction) { a.Binding.DiscoverySession++ },
		"resource":          func(a *incomingMediaAction) { a.Binding.ResourceID = "windows.screen.capture" },
		"scope":             func(a *incomingMediaAction) { a.Binding.Microphone = false },
		"offer_hash":        func(a *incomingMediaAction) { a.Binding.OfferHash = "replaced-sdp" },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			f := newIncomingMediaFixture(t)
			f.attach(t)
			r := f.offer(t)
			a := f.act(r, "decide")
			yes := true
			a.Allow = &yes
			mutate(&a)
			if _, err := f.m.action(a); err == nil || f.m.request.State != "pending" {
				t.Fatal("mismatched binding accepted/overwrote request", err)
			}
		})
	}
}

func TestIncomingMediaDenialCancelAndRemoteStopInvalidateAuthorization(t *testing.T) {
	for _, method := range []string{"deny", "cancel", "detach", "remote_stop"} {
		t.Run(method, func(t *testing.T) {
			f := newIncomingMediaFixture(t)
			f.attach(t)
			r := f.offer(t)
			token := ""
			if method != "deny" {
				token = f.approve(t, r)
			}
			switch method {
			case "deny":
				a := f.act(r, "decide")
				no := false
				a.Allow = &no
				if _, err := f.m.action(a); err != nil {
					t.Fatal(err)
				}
			case "cancel":
				if _, err := f.m.action(f.act(r, "cancel")); err != nil {
					t.Fatal(err)
				}
			case "detach":
				if _, err := f.m.action(incomingMediaAction{Action: "detach", UIID: f.ui}); err != nil {
					t.Fatal(err)
				}
			case "remote_stop":
				if owned, forward := f.m.remote(incomingTestIP, models.WireHeader{Type: "stream_stopped", SenderID: "peer-a", SessionID: "wire-session"}); !owned || forward {
					t.Fatal("remote stop not consumed")
				}
			}
			if f.m.request.State != "closed" || f.m.request.ctx.Err() == nil {
				t.Fatal("session not invalidated")
			}
			a := f.act(r, "consume")
			a.ApprovalToken = token
			if _, err := f.m.action(a); err == nil {
				t.Fatal("closed authorization reused")
			}
		})
	}
}

func TestIncomingMediaPendingApprovalStartupAndUIExpiry(t *testing.T) {
	for _, state := range []string{"pending", "approved", "starting", "active"} {
		t.Run(state, func(t *testing.T) {
			f := newIncomingMediaFixture(t)
			f.attach(t)
			r := f.offer(t)
			seconds := 60
			switch state {
			case "approved":
				f.approve(t, r)
				seconds = 10
			case "starting":
				f.start(t, r)
				seconds = 30
			case "active":
				f.active(t, r)
				seconds = 7
			}
			if state != "active" {
				for i := 5; i < seconds; i += 5 {
					f.at = f.at.Add(5 * time.Second)
					if _, err := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui}); err != nil {
						t.Fatal("heartbeat before request expiry failed", err)
					}
				}
				f.at = f.at.Add(5 * time.Second)
			} else {
				f.at = f.at.Add(7 * time.Second)
			}
			_, _ = f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
			if f.m.request.State != "closed" || f.m.request.ctx.Err() == nil {
				t.Fatal("expired state still live", f.m.request.State)
			}
			if _, err := f.m.action(f.act(r, "activate")); err == nil {
				t.Fatal("expired state activated")
			}
		})
	}
}

func TestIncomingMediaBusyReplayAndOldApprovalCannotOverwriteSession(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	r := f.offer(t)
	b := r.Binding
	b.Camera, b.Microphone, b.OfferHash, b.ResourceID = false, false, "", ""
	if err := f.m.offer(b, r.header); err == nil {
		t.Fatal("duplicate offer accepted")
	}
	h := r.header
	h.SDP += "a=x-fixture-second:1\r\n"
	if err := f.m.offer(b, h); err == nil || f.m.request.ID != r.ID {
		t.Fatal("busy request replaced active owner")
	}
	token := f.approve(t, r)
	f.m.action(f.act(r, "cancel"))
	if err := f.m.offer(b, r.header); err == nil {
		t.Fatal("closed offer replay accepted")
	}
	if err := f.m.offer(b, h); err != nil {
		t.Fatal(err)
	}
	next := *f.m.request
	if next.ID == r.ID {
		t.Fatal("request ID reused")
	}
	a := f.act(next, "consume")
	a.ApprovalToken = token
	if _, err := f.m.action(a); err == nil || f.m.request.State != "pending" {
		t.Fatal("old token authorized later session")
	}
	f.m.failRequest(r.ID, "late failure")
	if f.m.request.ID != next.ID || f.m.request.State != "pending" {
		t.Fatal("late old request failure closed new session")
	}
}

func TestIncomingMediaConcurrentConsumptionAllowsOneCaptureStart(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	r := f.offer(t)
	a := f.act(r, "consume")
	a.ApprovalToken = f.approve(t, r)
	var successes atomic.Int32
	var workers sync.WaitGroup
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if out, err := f.m.action(a); err == nil && out.Offer != nil {
				successes.Add(1)
			}
		}()
	}
	workers.Wait()
	if successes.Load() != 1 || f.m.request.State != "starting" {
		t.Fatal("duplicate capture admission", successes.Load())
	}
}

func TestIncomingMediaPolicyAndPeerContinuityRevokeLiveSession(t *testing.T) {
	for _, cause := range []string{"camera_revoked", "microphone_revoked", "disconnect", "new_generation"} {
		t.Run(cause, func(t *testing.T) {
			f := newIncomingMediaFixture(t)
			f.attach(t)
			r := f.offer(t)
			f.active(t, r)
			switch cause {
			case "camera_revoked":
				f.policy.AllowCamera = false
			case "microphone_revoked":
				f.policy.AllowAudio = false
			case "disconnect":
				f.connected = false
			case "new_generation":
				f.epoch++
			}
			out, _ := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
			if out.Request.State != "closed" || f.m.request.ctx.Err() == nil {
				t.Fatal("revoked session remained live")
			}
			if len(f.notices) != 1 || !strings.HasPrefix(f.notices[0], "stream_stopped:") {
				t.Fatal("missing bounded stop", f.notices)
			}
		})
	}
}

func TestIncomingMediaRemoteMessagesRespectPeerAndSessionBinding(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	r := f.offer(t)
	f.active(t, r)
	for _, tc := range []struct{ ip, sender, session string }{
		{"192.0.2.54", "peer-a", "wire-session"},
		{incomingTestIP, "replacement", "wire-session"},
		{incomingTestIP, "peer-a", "old-wire-session"},
	} {
		if owned, forward := f.m.remote(tc.ip, models.WireHeader{Type: "stream_stopped", SenderID: tc.sender, SessionID: tc.session}); owned || forward || f.m.request.State != "active" {
			t.Fatal("mismatched remote Stop affected session", tc)
		}
	}
	// Legacy installed companion does not echo a wire session ID. Same-peer
	// Stop is deliberately conservative: it can end access, never grant it.
	if owned, forward := f.m.remote(incomingTestIP, models.WireHeader{Type: "stream_stopped", SenderID: "peer-a"}); !owned || forward || f.m.request.State != "closed" {
		t.Fatal("legacy Stop failed safe")
	}
}

func TestIncomingMediaAnswerScopeAndBoundedICE(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	b := incomingMediaBinding{PeerIP: incomingTestIP, ClaimedID: "peer-a", InternetID: "internet-a", DiscoverySession: f.epoch}
	if err := f.m.offer(b, models.WireHeader{Type: "stream_offer", SenderID: "peer-a", StreamType: "audio", SDP: incomingTestSDP("", "recvonly")}); err != nil {
		t.Fatal(err)
	}
	r := *f.m.request
	for i := 0; i < 40; i++ {
		f.m.remote(incomingTestIP, models.WireHeader{Type: "stream_ice", SenderID: "peer-a", Candidate: fmt.Sprint("candidate:", i)})
	}
	out := f.start(t, r)
	if len(out.ICE) != 32 {
		t.Fatal("early ICE not bounded", len(out.ICE))
	}
	f.m.action(f.act(r, "activate"))
	a := f.act(r, "signal")
	a.Signal = map[string]any{"type": "stream_answer", "sdp": incomingTestSDP("sendonly", "sendonly")}
	if _, err := f.m.action(a); err == nil {
		t.Fatal("audio-only approval escalated to camera")
	}
	a.Signal = map[string]any{"type": "stream_answer", "sdp": incomingTestSDP("", "sendonly"), "command": "never forward"}
	out, err := f.m.action(a)
	if err != nil || out.send == nil || out.send.ip != incomingTestIP || out.send.header["command"] != nil {
		t.Fatal("authorized signal missing/unsafe", out, err)
	}
	if _, err := f.m.action(a); err == nil {
		t.Fatal("answer replay accepted")
	}
	a.Signal = map[string]any{"type": "stream_ice", "candidate": "candidate:fixture"}
	for i := 0; i < 64; i++ {
		if _, err := f.m.action(a); err != nil {
			t.Fatal("ICE allowance failed", i, err)
		}
	}
	if _, err := f.m.action(a); err == nil {
		t.Fatal("ICE overflow accepted")
	}
}

func TestIncomingMediaOfferNeverReachesLegacySignalQueue(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.epoch = 0 // The injected no-discovery test fixture still validates all claims.
	f.attach(t)
	hs := &HTTPServer{}
	hs.incomingMediaOnce.Do(func() { hs.mediaAuthorization = f.m })
	var sends []map[string]any
	hs.incomingMediaSend = func(_ context.Context, _ string, h map[string]any) error { sends = append(sends, h); return nil }
	h := models.WireHeader{Type: "stream_offer", SenderID: "peer-a", InternetDeviceID: "internet-a", StreamType: "camera", SDP: incomingTestSDP("recvonly", "recvonly")}
	hs.PushStreamSignal(incomingTestIP, h)
	if len(savedStreamSignals(hs)) != 0 || f.m.request == nil || f.m.request.State != "pending" || len(sends) != 0 {
		t.Fatal("raw offer exposed to stale browser or auto-replied")
	}
	f.m.action(incomingMediaAction{Action: "detach", UIID: f.ui})
	hs.PushStreamSignal(incomingTestIP, h)
	if len(savedStreamSignals(hs)) != 0 || len(sends) != 1 || sends[0]["type"] != "stream_rejected" {
		t.Fatal("absent UI did not fail closed")
	}
	// Unrelated protocols still follow the existing signaling path.
	hs.PushStreamSignal(incomingTestIP, models.WireHeader{Type: "wireless_audio_offer"})
	if len(savedStreamSignals(hs)) != 1 || savedStreamSignals(hs)[0].Header.Type != "wireless_audio_offer" {
		t.Fatal("unrelated signaling changed")
	}
}

func TestIncomingMediaHTTPGuardsAndLegacyAnswerDenial(t *testing.T) {
	for _, tc := range []struct {
		name, method, host, remote, origin, body string
		header                                   bool
		code                                     int
	}{
		{"valid_attach", "POST", "127.0.0.1:43880", "127.0.0.1:51234", "", `{"action":"attach"}`, true, 200},
		{"method", "GET", "127.0.0.1:43880", "127.0.0.1:51234", "", `{}`, true, 405},
		{"header", "POST", "127.0.0.1:43880", "127.0.0.1:51234", "", `{}`, false, 403},
		{"origin", "POST", "127.0.0.1:43880", "127.0.0.1:51234", "https://evil.invalid", `{}`, true, 403},
		{"host", "POST", "evil.invalid", "127.0.0.1:51234", "", `{}`, true, 403},
		{"remote", "POST", "127.0.0.1:43880", "192.0.2.1:51234", "", `{}`, true, 403},
		{"unknown_field", "POST", "127.0.0.1:43880", "127.0.0.1:51234", "", `{"action":"attach","command":"x"}`, true, 400},
		{"trailing", "POST", "127.0.0.1:43880", "127.0.0.1:51234", "", `{"action":"attach"} {}`, true, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newIncomingMediaFixture(t)
			hs := &HTTPServer{}
			hs.incomingMediaOnce.Do(func() { hs.mediaAuthorization = f.m })
			r := httptest.NewRequest(tc.method, "/api/cctv/incoming-media", strings.NewReader(tc.body))
			r.Host, r.RemoteAddr = tc.host, tc.remote
			if tc.header {
				r.Header.Set("X-NearMitra-Workspace", "user-action")
			}
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			out := httptest.NewRecorder()
			hs.routes().ServeHTTP(out, r)
			if out.Code != tc.code {
				t.Fatal(out.Code, out.Body.String())
			}
		})
	}
	f := newIncomingMediaFixture(t)
	hs := &HTTPServer{cfgMgr: config.Get()}
	hs.incomingMediaOnce.Do(func() { hs.mediaAuthorization = f.m })
	r := httptest.NewRequest(http.MethodPost, "/api/cctv/signal", strings.NewReader(`{"target_ip":"192.0.2.53","type":"stream_answer","sdp":"not authorized"}`))
	out := httptest.NewRecorder()
	hs.routes().ServeHTTP(out, r)
	if out.Code != 403 {
		t.Fatal("legacy answer bypassed approval", out.Code, out.Body.String())
	}
}

func TestIncomingMediaMonotonicReplyRevisionAndLegacyICEGate(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	before, _ := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
	r := f.offer(t)
	pending, _ := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
	if pending.Revision <= before.Revision || !f.m.blocksLegacySignal(incomingTestIP, "stream_ice") || f.m.blocksLegacySignal("192.0.2.54", "stream_ice") || f.m.blocksLegacySignal(incomingTestIP, "stream_offer") {
		t.Fatal("reply ordering or ICE/offer routing guard missing")
	}
	f.start(t, r)
	starting, _ := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
	if starting.Revision <= pending.Revision {
		t.Fatal("later state does not supersede old pending reply")
	}
	f.m.action(f.act(r, "cancel"))
	closed, _ := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
	if closed.Revision <= starting.Revision || f.m.blocksLegacySignal(incomingTestIP, "stream_ice") {
		t.Fatal("closed request retained ICE gate or stale reply order")
	}
	if !f.m.blocksLegacySignal(incomingTestIP, "stream_answer") {
		t.Fatal("generic answer route remains an approval bypass")
	}
}

func TestIncomingMediaCanceledDispatchCannotCloseLaterRequest(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	old := f.offer(t)
	f.active(t, old)
	hs := &HTTPServer{}
	hs.incomingMediaOnce.Do(func() { hs.mediaAuthorization = f.m })
	started, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	defer unblock()
	hs.incomingMediaSend = func(ctx context.Context, _ string, _ map[string]any) error {
		close(started)
		<-ctx.Done()
		<-release // Let a new request exist before the old network error returns.
		return ctx.Err()
	}
	a := f.act(old, "signal")
	a.Signal = map[string]any{"type": "stream_answer", "sdp": incomingTestSDP("sendonly", "sendonly")}
	body, _ := json.Marshal(a)
	r := httptest.NewRequest("POST", "/api/cctv/incoming-media", strings.NewReader(string(body)))
	r.Host, r.RemoteAddr = "127.0.0.1:43880", "127.0.0.1:51234"
	r.Header.Set("X-NearMitra-Workspace", "user-action")
	out, done := httptest.NewRecorder(), make(chan struct{})
	go func() { hs.handleIncomingMedia(out, r); close(done) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("authorized dispatch not reached")
	}
	if _, err := f.m.action(f.act(old, "cancel")); err != nil {
		t.Fatal(err)
	}
	h := old.header
	h.SDP += "a=x-fixture-new:1\r\n"
	b := old.Binding
	b.ResourceID, b.OfferHash, b.Camera, b.Microphone = "", "", false, false
	if err := f.m.offer(b, h); err != nil {
		t.Fatal(err)
	}
	next := *f.m.request
	unblock()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancelled dispatch remained blocked")
	}
	if out.Code != 502 || f.m.request.ID != next.ID || f.m.request.State != "pending" {
		t.Fatal("old failed signaling invalidated newer request", out.Code, out.Body.String())
	}
}

func TestIncomingMediaNonRenewingRepliesDoNotExtendUILease(t *testing.T) {
	f := newIncomingMediaFixture(t)
	f.attach(t)
	r := f.offer(t)
	originalUIUntil := f.m.uiUntil
	f.at = f.at.Add(5 * time.Second)
	a := f.act(r, "decide")
	yes := true
	a.Allow = &yes
	approved, err := f.m.action(a)
	if err != nil || approved.LeaseMS != 1000 || !f.m.uiUntil.Equal(originalUIUntil) {
		t.Fatal("decision overstated or renewed remaining UI lease", approved.LeaseMS, err)
	}
	f.at = f.at.Add(500 * time.Millisecond)
	a = f.act(r, "consume")
	a.ApprovalToken = approved.ApprovalToken
	starting, err := f.m.action(a)
	if err != nil || starting.LeaseMS != 500 || !f.m.uiUntil.Equal(originalUIUntil) {
		t.Fatal("consumption overstated or renewed remaining UI lease", starting.LeaseMS, err)
	}
	active, err := f.m.action(f.act(r, "activate"))
	if err != nil || active.LeaseMS != 6000 || !f.m.uiUntil.Equal(f.at.Add(incomingMediaLease)) || !f.m.request.ExpiresAt.Equal(f.m.uiUntil) {
		t.Fatal("activation failed to renew the authoritative active lease", active.LeaseMS, err)
	}
	activeUntil := f.m.uiUntil
	f.at = f.at.Add(5 * time.Second)
	a = f.act(r, "signal")
	a.Signal = map[string]any{"type": "stream_answer", "sdp": incomingTestSDP("sendonly", "sendonly")}
	answer, err := f.m.action(a)
	if err != nil || answer.LeaseMS != 1000 || !f.m.uiUntil.Equal(activeUntil) || !f.m.request.ExpiresAt.Equal(activeUntil) {
		t.Fatal("signaling overstated or renewed active lease", answer.LeaseMS, err)
	}
	f.at = f.at.Add(500 * time.Millisecond)
	status, err := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
	if err != nil || status.LeaseMS != 6000 || !f.m.uiUntil.Equal(f.at.Add(incomingMediaLease)) || !f.m.request.ExpiresAt.Equal(f.m.uiUntil) {
		t.Fatal("active status failed to renew authoritative UI/session lease", status.LeaseMS, err)
	}
	f.at = f.at.Add(7 * time.Second)
	expired, err := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
	if err == nil || expired.LeaseMS != 0 || expired.Request.State != "closed" {
		t.Fatal("expired interface got a positive/new lease", expired.LeaseMS, err)
	}
}

func TestIncomingMediaRepliesAreCappedByPendingApprovalAndStartupExpiry(t *testing.T) {
	for _, phase := range []string{"pending", "approved", "starting"} {
		t.Run(phase, func(t *testing.T) {
			f := newIncomingMediaFixture(t)
			f.attach(t)
			r := f.offer(t)
			seconds := 60
			token := "not-a-valid-token"
			switch phase {
			case "approved":
				token = f.approve(t, r)
				seconds = 10
			case "starting":
				f.start(t, r)
				seconds = 30
			}
			deadline := f.m.request.ExpiresAt
			for step := 5; step < seconds; step += 5 {
				f.at = f.at.Add(5 * time.Second)
				if _, err := f.m.action(incomingMediaAction{Action: "status", UIID: f.ui}); err != nil {
					t.Fatal("heartbeat before expiration failed", err)
				}
			}
			f.at = f.at.Add(4500 * time.Millisecond)
			oldUIUntil := f.m.uiUntil
			// A bad/replayed consumption returns state without renewing either
			// deadline; the browser must not get a fresh six-second allowance.
			a := f.act(r, "consume")
			if phase == "approved" {
				a.ApprovalToken = "wrong-" + token
			} else {
				a.ApprovalToken = token
			}
			out, err := f.m.action(a)
			if err == nil || out.LeaseMS != 500 || !f.m.request.ExpiresAt.Equal(deadline) || !f.m.uiUntil.Equal(oldUIUntil) {
				t.Fatal("nonrenewing reply exceeded phase expiry", phase, out.LeaseMS, err)
			}
			// Status renews the interface lease, but pending/approved/starting
			// operation deadlines remain unchanged and cap the returned duration.
			out, err = f.m.action(incomingMediaAction{Action: "status", UIID: f.ui})
			if err != nil || out.LeaseMS != 500 || !f.m.request.ExpiresAt.Equal(deadline) || !f.m.uiUntil.Equal(f.at.Add(incomingMediaLease)) {
				t.Fatal("heartbeat extended the operation/startup approval", phase, out.LeaseMS, err)
			}
		})
	}
}
