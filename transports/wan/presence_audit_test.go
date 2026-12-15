package wan

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/platform/windows/config"
)

// This transport exercises FirebaseClient and syncPresenceImmediate without
// opening a socket or starting the WAN workers. Every configuration is synthetic.
type presenceAuditTransport func(*http.Request) (*http.Response, error)

func (f presenceAuditTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func presenceAuditFixture(t *testing.T, transport presenceAuditTransport) *WanService {
	t.Helper()
	profile := t.TempDir()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE"} {
		t.Setenv(key, profile)
	}
	t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", "")
	_ = config.Get().GetConfig()
	ws := startupService("https://presence-fixture.invalid/private-namespace?auth=fixture-query-marker")
	ws.client.httpClient.Transport = transport
	ws.running = true // No Start, timers, discovery or remote service is used.
	return ws
}

func presenceAuditResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header), Request: r}
}

func TestPresenceAuditPublicFailureRedactsProviderDetails(t *testing.T) {
	for _, failure := range []string{"backend-body", "transport-error"} {
		t.Run(failure, func(t *testing.T) {
			logs := capturePairingLogs(t)
			var requests []string
			var payloads []map[string]interface{}
			ws := presenceAuditFixture(t, func(r *http.Request) (*http.Response, error) {
				requests = append(requests, r.Method+" "+r.URL.Path)
				var payload map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal("presence request did not retain its JSON payload")
				}
				payloads = append(payloads, payload)
				if strings.Contains(r.URL.Path, "/public_presence/") {
					if failure == "transport-error" {
						// http.Client also wraps this in a URL error containing the
						// complete request URL, including the synthetic auth query.
						return nil, errors.New("fixture-transport-marker\nFORGED-PRESENCE-LOG")
					}
					return presenceAuditResponse(r, http.StatusForbidden, "fixture-body-marker "+r.URL.String()+" "+payload["deviceName"].(string)+"\nFORGED-PRESENCE-LOG"), nil
				}
				return presenceAuditResponse(r, http.StatusOK, "null"), nil
			})
			ws.syncPresenceImmediate()
			if got := logs.text(); got != "[WanService] Public presence refresh failed.\n" {
				// Do not echo the captured provider material in test diagnostics.
				t.Error("public-presence failure was not projected to the fixed diagnostic")
			}
			cfg := config.Get().GetConfig()
			want := []string{"PUT /private-namespace/presence/" + cfg.DeviceID + ".json", "PUT /private-namespace/public_presence/" + cfg.DeviceID + ".json"}
			if !reflect.DeepEqual(requests, want) || len(payloads) != 2 || !reflect.DeepEqual(payloads[0], payloads[1]) {
				t.Error("redaction changed presence routing or payloads")
			}
			if !ws.isPresenceOnline || !ws.isFirebaseConnected || ws.lastPresenceAt.IsZero() || ws.presenceCancel != nil {
				t.Error("public failure changed the existing private-presence health or cleanup")
			}
		})
	}
}

func TestPresenceAuditKeepsExistingSuccessPrivateAndInactivePaths(t *testing.T) {
	for _, scenario := range []string{"public-success", "private-success", "private-failure", "stopped", "disabled"} {
		t.Run(scenario, func(t *testing.T) {
			logs := capturePairingLogs(t)
			var methods []string
			ws := presenceAuditFixture(t, func(r *http.Request) (*http.Response, error) {
				methods = append(methods, r.Method)
				if scenario == "private-failure" && strings.Contains(r.URL.Path, "/presence/") {
					return nil, errors.New("fixture-private-error-marker")
				}
				return presenceAuditResponse(r, http.StatusOK, "null"), nil
			})
			switch scenario {
			case "private-success":
				ws.config.DiscoveryMode = ModePinOnly
			case "stopped":
				ws.running = false
			case "disabled":
				ws.config.InternetModeEnabled = false
			}
			ws.syncPresenceImmediate()
			var want []string
			switch scenario {
			case "public-success":
				want = []string{"PUT", "PUT"}
			case "private-success", "private-failure":
				want = []string{"PUT", "DELETE"}
			}
			if !reflect.DeepEqual(methods, want) || logs.text() != "" || ws.presenceCancel != nil {
				t.Error("existing presence requests, silent controls or cleanup changed")
			}
			wantOnline := scenario == "public-success" || scenario == "private-success"
			if ws.isPresenceOnline != wantOnline || ws.isFirebaseConnected != wantOnline || ws.lastPresenceAt.IsZero() == wantOnline {
				t.Error("presence health no longer follows the existing private PUT outcome")
			}
		})
	}
}
