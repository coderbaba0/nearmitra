package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/calling"
)

func captureMediaAudit(t *testing.T) *bytes.Buffer {
	t.Helper()
	var output bytes.Buffer
	before := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(before) })
	return &output
}

func assertPrivateMediaAuditAbsent(t *testing.T, hs *HTTPServer, standard *bytes.Buffer) {
	t.Helper()
	for _, output := range []string{strings.Join(hs.logs, "\n"), standard.String()} {
		if strings.Contains(output, "private-media-") || strings.Contains(output, "forged-media-log") {
			t.Fatal("private signaling metadata entered audit diagnostics")
		}
	}
}

func TestMediaAuditIncomingSignalsKeepPayloadOutsideDiagnostics(t *testing.T) {
	for _, kind := range []string{"wireless_audio_reject", "wireless_audio_private-media-type\nforged-media-log", "private-media-unknown-type\nforged-media-log", "webrtc_ice"} {
		t.Run(kind, func(t *testing.T) {
			standard := captureMediaAudit(t)
			hs := &HTTPServer{}
			header := models.WireHeader{
				Type: kind, Sender: "private-media-sender", SenderID: "private-media-claim",
				SessionID: "private-media-session", Reason: "private-media-reason\nforged-media-log" + strings.Repeat("x", 8192),
				SDP: "private-media-sdp", Candidate: "private-media-candidate",
			}
			hs.PushStreamSignal("192.0.2.17", header)
			if len(savedStreamSignals(hs)) != 1 || !reflect.DeepEqual(savedStreamSignals(hs)[0].Header, header) || savedStreamSignals(hs)[0].PeerIP != "192.0.2.17" || savedStreamSignals(hs)[0].Received.IsZero() {
				t.Fatal("audit projection changed signaling payload, route or timestamp")
			}
			assertPrivateMediaAuditAbsent(t, hs, standard)
			if len(hs.logs) == 0 || !strings.Contains(hs.logs[0], "192.0.2.17") || len(strings.Join(hs.logs, ""))+standard.Len() > 1024 {
				t.Fatal("diagnostic lost route evidence or grew with signaling payload")
			}
			if kind == "wireless_audio_reject" && (!strings.Contains(strings.Join(hs.logs, ""), kind) || !strings.Contains(standard.String(), kind)) {
				t.Fatal("known audio signal kind disappeared from diagnostics")
			}
		})
	}
}

func TestMediaAuditAbsentApprovalStillWithholdsOffer(t *testing.T) {
	standard := captureMediaAudit(t)
	hs := &HTTPServer{}
	sends := 0
	hs.incomingMediaSend = func(_ context.Context, ip string, header map[string]any) error {
		sends++
		reason, _ := header["reason"].(string)
		if ip != "192.0.2.17" || header["type"] != "stream_rejected" || !strings.Contains(reason, "Approval interface unavailable") {
			t.Fatal("missing approval did not preserve existing rejection route")
		}
		return nil
	}
	hs.PushStreamSignal("192.0.2.17", models.WireHeader{Type: "stream_offer", Sender: "private-media-sender", SenderID: "private-media-claim", StreamType: "camera", SDPType: "offer", SDP: incomingTestSDP("recvonly", "")})
	if sends != 1 || len(savedStreamSignals(hs)) != 0 || len(hs.logs) != 0 {
		t.Fatal("missing approval reached legacy signaling or success diagnostics")
	}
	assertPrivateMediaAuditAbsent(t, hs, standard)
}

func isolateMediaAuditConfig(t *testing.T) bool {
	t.Helper()
	if os.Getenv("NEARMITRA_MEDIA_AUDIT_CHILD") == "1" {
		return false
	}
	root := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.count=1", "-test.v")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = os.Environ()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
		cmd.Env = append(cmd.Env, key+"="+root)
	}
	cmd.Env = append(cmd.Env, "NEARMITRA_MEDIA_AUDIT_CHILD=1", "NEARMITRA_FIREBASE_RTDB_URL=")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("isolated media audit fixture failed: %v\n%s", err, output)
	}
	return true
}

func TestMediaAuditOutboundSignalsPreserveTransportAndResponse(t *testing.T) {
	if isolateMediaAuditConfig(t) {
		return
	}
	cm := config.Get()
	if cm.StartupError() != nil || cm.SetDeviceIdentity("private-media-host", "private-media-avatar") != nil {
		t.Fatal("temporary media config could not be initialized")
	}
	cfg := cm.GetConfig()
	if !strings.HasPrefix(cfg.SaveDirectory, os.Getenv("USERPROFILE")) {
		t.Fatal("temporary media profile is not isolated")
	}
	for _, tc := range []struct {
		name, kind string
		sendErr    error
		wantStatus int
	}{
		{"audio sent", "wireless_audio_reject", nil, 200},
		{"audio failure", "wireless_audio_reject", errors.New("private-media-provider-error\nforged-media-log"), 502},
		{"unknown sent", "wireless_audio_private-media-type\nforged-media-log", nil, 200},
		{"stream request", "stream_offer", nil, 200},
		{"legacy answer denied", "stream_answer", nil, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			standard := captureMediaAudit(t)
			hs := &HTTPServer{cfgMgr: cm}
			payload := map[string]any{"target_ip": "192.0.2.17", "header": map[string]any{
				"type": tc.kind, "reason": "private-media-reason\nforged-media-log", "sdp": "private-media-sdp", "session_id": "private-media-session",
			}, "candidate": "private-media-candidate"}
			body, _ := json.Marshal(payload)
			response := httptest.NewRecorder()
			calls := 0
			hs.handleCCTVSignalWithSender(response, httptest.NewRequest("POST", "/api/cctv/signal", bytes.NewReader(body)), func(ip string, signal map[string]interface{}) error {
				calls++
				if ip != "192.0.2.17" || signal["type"] != tc.kind || signal["reason"] != "private-media-reason\nforged-media-log" || signal["session_id"] != "private-media-session" || signal["sdp"] != "private-media-sdp" || signal["candidate"] != "private-media-candidate" || signal["sender"] != cfg.DeviceName || signal["sender_id"] != cfg.DeviceID || signal["name"] != cfg.DeviceName || signal["id"] != cfg.DeviceID {
					t.Fatal("audit redaction changed the selected transport or signaling payload")
				}
				if _, exists := signal["target_ip"]; exists {
					t.Fatal("target was incorrectly added to the wire signal")
				}
				return tc.sendErr
			})
			if response.Code != tc.wantStatus || calls != map[bool]int{true: 0, false: 1}[tc.wantStatus == 403] {
				t.Fatal("signaling status, dispatch count or backend authorization changed")
			}
			if tc.sendErr != nil && strings.TrimSpace(response.Body.String()) != tc.sendErr.Error() {
				t.Fatal("provider error response was changed by audit redaction")
			}
			if tc.wantStatus == 200 {
				var result map[string]any
				if json.Unmarshal(response.Body.Bytes(), &result) != nil || result["success"] != true || result["signal_type"] != tc.kind {
					t.Fatal("legacy successful signal response changed")
				}
			}
			assertPrivateMediaAuditAbsent(t, hs, standard)
			if strings.Contains(strings.Join(hs.logs, ""), cfg.DeviceID) || len(strings.Join(hs.logs, ""))+standard.Len() > 1024 {
				t.Fatal("claimed identity entered diagnostics or audit grew with payload")
			}
		})
	}
}

func TestMediaAuditIncomingCallDoesNotLogCaller(t *testing.T) {
	for _, video := range []bool{false, true} {
		t.Run(map[bool]string{false: "voice", true: "video"}[video], func(t *testing.T) {
			standard := captureMediaAudit(t)
			hs := &HTTPServer{}
			al := &AppLauncher{httpServer: hs} // No tray/config: no notification API.
			al.receiveCallInvite("private-media-claim", "private-media-caller\nforged-media-log", video)
			if len(hs.logs) != 1 {
				t.Fatal("incoming call outcome disappeared")
			}
			assertPrivateMediaAuditAbsent(t, hs, standard)
		})
	}
}

func TestMediaAuditCallActionsPreserveArgumentsAndResponses(t *testing.T) {
	for _, video := range []bool{false, true} {
		t.Run(map[bool]string{false: "voice", true: "video"}[video], func(t *testing.T) {
			standard := captureMediaAudit(t)
			hs := &HTTPServer{signaling: &calling.CallState{PeerName: "private-media-caller\nforged-media-log", PeerIP: "192.0.2.17"}}
			body, _ := json.Marshal(map[string]any{"target_ip": "192.0.2.17", "peer_id": "private-media-claim", "peer_name": hs.signaling.PeerName, "is_video": video})
			invite := httptest.NewRecorder()
			invites := 0
			hs.handleCallInviteWithProvider(invite, httptest.NewRequest("POST", "/api/call/invite", bytes.NewReader(body)), func(ip, id, name string, receivedVideo bool) error {
				invites++
				if ip != "192.0.2.17" || id != "private-media-claim" || name != hs.signaling.PeerName || receivedVideo != video {
					t.Fatal("call invitation data changed")
				}
				return nil
			})
			answer := httptest.NewRecorder()
			answers := 0
			hs.handleCallAnswerWithProvider(answer, httptest.NewRequest("POST", "/api/call/answer", nil), func() error { answers++; return nil })
			if invite.Code != 200 || answer.Code != 200 || invites != 1 || answers != 1 || len(hs.logs) != 2 || hs.signaling.PeerName != "private-media-caller\nforged-media-log" {
				t.Fatal("call action result or retained caller state changed")
			}
			var result map[string]any
			if json.Unmarshal(invite.Body.Bytes(), &result) != nil || result["success"] != true || result["is_video"] != video {
				t.Fatal("call invitation response changed")
			}
			assertPrivateMediaAuditAbsent(t, hs, standard)
			providerErr := errors.New("private-media-call-error")
			failed := httptest.NewRecorder()
			hs.handleCallAnswerWithProvider(failed, httptest.NewRequest("POST", "/api/call/answer", nil), func() error { return providerErr })
			if failed.Code != 502 || strings.TrimSpace(failed.Body.String()) != providerErr.Error() || len(hs.logs) != 2 {
				t.Fatal("failed call action changed response or logged success")
			}
		})
	}
}
