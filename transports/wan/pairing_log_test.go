package wan

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
)

// The standard logger is process global. These tests never run in parallel and
// restore its complete configuration; the writer itself is concurrency safe.
var pairingLogTestMu sync.Mutex

type pairingLogBuffer struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (b *pairingLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.data.Write(p)
}
func (b *pairingLogBuffer) text() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.data.String()
}

func capturePairingLogs(t *testing.T) *pairingLogBuffer {
	t.Helper()
	pairingLogTestMu.Lock()
	previousWriter, previousFlags, previousPrefix := log.Writer(), log.Flags(), log.Prefix()
	buffer := &pairingLogBuffer{}
	log.SetOutput(buffer)
	log.SetFlags(0)
	log.SetPrefix("")
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
		log.SetPrefix(previousPrefix)
		pairingLogTestMu.Unlock()
	})
	return buffer
}

type pairingRequest struct {
	method, path string
	body         map[string]interface{}
}

type pairingRequestLog struct {
	mu       sync.Mutex
	requests []pairingRequest
}

func (l *pairingRequestLog) record(t *testing.T, r *http.Request) pairingRequest {
	t.Helper()
	request := pairingRequest{method: r.Method, path: r.URL.Path}
	if r.Method == http.MethodPut {
		if err := json.NewDecoder(r.Body).Decode(&request.body); err != nil {
			t.Error("fixture received invalid pairing JSON")
		}
	}
	l.mu.Lock()
	l.requests = append(l.requests, request)
	l.mu.Unlock()
	return request
}
func (l *pairingRequestLog) snapshot() []pairingRequest {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]pairingRequest(nil), l.requests...)
}

func pairingServiceFixture(t *testing.T, handler http.HandlerFunc) (*WanService, string) {
	t.Helper()
	profile := t.TempDir()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE"} {
		t.Setenv(key, profile)
	}
	t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", "")
	// Initialize only the existing config singleton under the isolated process
	// profile. The service is already marked running, with no workers or Start.
	_ = config.Get().GetConfig()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	ws := startupService(server.URL + "/?ns=fixture-private-namespace")
	ws.running = true
	return ws, server.URL
}

func assertPairingDiagnostic(t *testing.T, logs string, expected []string, forbidden ...string) {
	t.Helper()
	for _, value := range expected {
		if !strings.Contains(logs, value) {
			t.Error("pairing lifecycle diagnostic is missing")
		}
	}
	for _, value := range forbidden {
		if value != "" && strings.Contains(logs, value) {
			t.Error("pairing diagnostics exposed private fixture data")
		}
	}
}

func TestGeneratePairCodeLogsLifecycleWithoutCodeOrProviderDetails(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "saved", true: "provider failure"}[fail], func(t *testing.T) {
			logs := capturePairingLogs(t)
			var requests pairingRequestLog
			const providerMarker = "fixture-private-provider-response"
			ws, endpoint := pairingServiceFixture(t, func(w http.ResponseWriter, r *http.Request) {
				request := requests.record(t, r)
				if r.Method != http.MethodPut || !strings.HasPrefix(r.URL.Path, "/pairCodes/") {
					t.Error("unexpected pairing-code request")
				}
				if fail {
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = io.WriteString(w, providerMarker+" "+request.path)
					return
				}
				_, _ = io.WriteString(w, `null`)
			})
			code, err := ws.GeneratePairCode()
			if fail {
				if err == nil || code != nil || !strings.Contains(err.Error(), providerMarker) {
					t.Error("existing provider failure return contract changed")
				}
			} else if err != nil || code == nil {
				t.Fatal("loopback pairing-code creation failed")
			}
			ws.mu.RLock()
			saved := *ws.activePairCode
			ws.mu.RUnlock()
			cfg := config.Get().GetConfig()
			if len(saved.Code) != 6 || saved.OwnerDeviceID != cfg.DeviceID || saved.OwnerName != cfg.DeviceName || saved.Used || saved.ExpiresAt-saved.CreatedAt != (5*time.Minute).Milliseconds() {
				t.Error("pairing-code state/expiry changed")
			}
			for _, char := range saved.Code {
				if char < '0' || char > '9' {
					t.Error("pairing code format changed")
				}
			}
			observed := requests.snapshot()
			if len(observed) != 1 || observed[0].path != "/pairCodes/"+saved.Code+".json" || observed[0].body["code"] != saved.Code || observed[0].body["ownerDeviceId"] != cfg.DeviceID || observed[0].body["ownerDeviceName"] != cfg.DeviceName {
				t.Error("pairing-code wire payload changed")
			}
			expected := "[WanService] Generated a pairing code; expires in 5m."
			if fail {
				expected = "[WanService] Pairing code could not be saved to the configured backend."
			}
			assertPairingDiagnostic(t, logs.text(), []string{expected}, saved.Code, cfg.DeviceID, cfg.DeviceName, providerMarker, endpoint, "fixture-private-namespace")
		})
	}
}

func TestClaimPairCodeLogsRequestWithoutPeerIdentity(t *testing.T) {
	logs := capturePairingLogs(t)
	const code, targetID, targetName = "614927", "fixture-private-target-id", "fixture-private-target-name\nFORGED-PAIR-LOG"
	var requests pairingRequestLog
	ws, endpoint := pairingServiceFixture(t, func(w http.ResponseWriter, r *http.Request) {
		request := requests.record(t, r)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case request.method == http.MethodGet && request.path == "/pairCodes/"+code+".json":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"used": false, "expiresAt": time.Now().Add(time.Minute).UnixMilli(), "ownerDeviceId": targetID, "ownerDeviceName": targetName, "platform": "android"})
		case request.method == http.MethodGet && strings.HasPrefix(request.path, "/pairRequests/"+targetID+"/"):
			_, _ = io.WriteString(w, `{"status":"rejected"}`)
		case request.method == http.MethodPut || request.method == http.MethodDelete:
			_, _ = io.WriteString(w, `null`)
		default:
			t.Error("unexpected claim pairing request")
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	device, err := ws.ClaimPairCode(code)
	if device != nil || err == nil || err.Error() != "pairing request was declined by remote device" {
		t.Error("claim rejection return behavior changed")
	}
	observed := requests.snapshot()
	if len(observed) != 4 || observed[1].method != http.MethodPut || observed[1].body["toDeviceId"] != targetID || observed[1].body["code"] != code || observed[1].body["status"] != "pending" || observed[3].method != http.MethodDelete {
		t.Error("claim request/poll/cleanup behavior changed")
	}
	if len(ws.trustedDevices) != 0 {
		t.Error("rejected claim added a trust record")
	}
	assertPairingDiagnostic(t, logs.text(), []string{"[WanService] Pairing request sent; awaiting response."}, code, targetID, targetName, "FORGED-PAIR-LOG", endpoint)
}

func TestDirectPairingLogsLifecycleWithoutPeerIdentity(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		t.Run(map[bool]string{false: "rejected", true: "accepted"}[accepted], func(t *testing.T) {
			logs := capturePairingLogs(t)
			const targetID, targetName, targetAvatar = "fixture-private-direct-id", "fixture-private-direct-name\nFORGED-DIRECT-LOG", "fixture-private-avatar"
			var requests pairingRequestLog
			ws, endpoint := pairingServiceFixture(t, func(w http.ResponseWriter, r *http.Request) {
				request := requests.record(t, r)
				w.Header().Set("Content-Type", "application/json")
				if request.method == http.MethodGet && strings.HasPrefix(request.path, "/pairRequests/"+targetID+"/") {
					status := "rejected"
					if accepted {
						status = "accepted"
					}
					_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
					return
				}
				if request.method != http.MethodPut && request.method != http.MethodDelete {
					t.Error("unexpected direct pairing request")
				}
				_, _ = io.WriteString(w, `null`)
			})
			device, err := ws.SendDirectPairRequest(targetID, targetName, "android", targetAvatar)
			observed := requests.snapshot()
			wantRequests := 3
			if accepted {
				wantRequests = 5
				if err != nil || device == nil || device.ID != targetID || device.Name != targetName || device.AvatarEmoji != targetAvatar || !device.IsTrusted || ws.trustedDevices[targetID] != device {
					t.Error("accepted direct pairing result/trust behavior changed")
				}
				data, readErr := os.ReadFile(filepath.Join(ws.getAppDataDir(), "wan_trusted.json"))
				var saved []WanDevice
				if readErr != nil || json.Unmarshal(data, &saved) != nil || len(saved) != 1 || saved[0].ID != targetID || saved[0].Name != targetName {
					t.Error("accepted direct pairing did not retain its temporary saved trust record")
				}
			} else if device != nil || err == nil || err.Error() != "connection request was declined by "+targetName || len(ws.trustedDevices) != 0 {
				t.Error("direct rejection return behavior changed")
			}
			if len(observed) != wantRequests || observed[0].body["toDeviceId"] != targetID || observed[0].body["code"] != "" || observed[0].body["isDirectRadar"] != true || observed[0].body["status"] != "pending" || observed[len(observed)-1].method != http.MethodDelete {
				t.Error("direct pairing request/poll/cleanup behavior changed")
			}
			expected := []string{"[WanService] Direct pairing request sent; awaiting acceptance."}
			if accepted {
				expected = append(expected, "[WanService] Direct pairing succeeded; peer added to trusted peers.")
			}
			assertPairingDiagnostic(t, logs.text(), expected, targetID, targetName, targetAvatar, "FORGED-DIRECT-LOG", endpoint)
		})
	}
}
