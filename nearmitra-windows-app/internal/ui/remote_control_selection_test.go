package ui

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestRemoteControlRejectsInvalidSelectionBeforeAnyProvider(t *testing.T) {
	for _, body := range []string{
		`{`,
		`{"target_ip":"192.0.2.17","action":"torch_on",`,
		`{"target_ip":"192.0.2.17","action":"torch_on"} junk`,
		`{"target_ip":"192.0.2.17","action":"torch_on"}{"action":"reset"}`,
		`{"target_ip":"192.0.2.17","action":"torch_on"} null`,
		`{"action":"torch_on"}`,
		`{"target_ip":"","action":"torch_on"}`,
		`{"target_ip":null,"action":"torch_on"}`,
		`{"target_ip":42,"action":"torch_on"}`,
		`{"target_ip":"phone.local","action":"torch_on"}`,
		`{"target_ip":"wan://peer","action":"torch_on"}`,
		`{"target_ip":" ","action":"torch_on"}`,
		`{"target_ip":" 192.0.2.17","action":"torch_on"}`,
		`{"target_ip":"192.0.2.17 ","action":"torch_on"}`,
		`{"target_ip":"192.0.2.17:43889","action":"torch_on"}`,
		`{"target_ip":"192.0.2.999","action":"torch_on"}`,
	} {
		t.Run(body, func(t *testing.T) {
			// Nil config/discovery prove validation cannot select a fallback
			// peer or consult providers before requiring an explicit route.
			hs := &HTTPServer{}
			calls := 0
			response := httptest.NewRecorder()
			hs.handleCCTVRemoteCtrlWithSender(response, httptest.NewRequest("POST", "/api/cctv/remote-ctrl", strings.NewReader(body)), func(string, string, interface{}) error {
				calls++
				return nil
			})
			if response.Code != 400 || calls != 0 || len(hs.logs) != 0 {
				t.Fatal("invalid target reached fallback/dispatch or was reported successful")
			}
		})
	}
}

func TestRemoteControlExplicitRoutePreservesCommandAndLegacyResponse(t *testing.T) {
	for _, ip := range []string{"192.0.2.17", "2001:db8::17"} {
		for _, providerFails := range []bool{false, true} {
			name := ip + "/success"
			if providerFails {
				name = ip + "/provider failure"
			}
			t.Run(name, func(t *testing.T) {
				hs := &HTTPServer{}
				action := "private-control-action\nforged-control-log"
				value := map[string]interface{}{"enabled": true, "nested": []interface{}{float64(0), "private-control-value"}}
				body, err := json.Marshal(map[string]interface{}{"target_ip": ip, "action": action, "value": value})
				if err != nil {
					t.Fatal(err)
				}
				calls := 0
				response := httptest.NewRecorder()
				hs.handleCCTVRemoteCtrlWithSender(response, httptest.NewRequest("POST", "/api/cctv/remote-ctrl", strings.NewReader(string(body)+" \r\n\t")), func(target, command string, payload interface{}) error {
					calls++
					if target != ip || command != action || !reflect.DeepEqual(payload, value) {
						t.Fatal("explicit target or command/value changed")
					}
					if providerFails {
						return errors.New("private-control-provider-error")
					}
					return nil
				})
				var result map[string]interface{}
				if response.Code != 200 || calls != 1 || json.Unmarshal(response.Body.Bytes(), &result) != nil || !reflect.DeepEqual(result, map[string]interface{}{"success": true, "action": action}) {
					t.Fatal("existing explicit-control response or one-call contract changed")
				}
				if len(hs.logs) != 1 || !strings.Contains(hs.logs[0], ip) || strings.Contains(hs.logs[0], "private-control-") || strings.Contains(hs.logs[0], "forged-control-log") {
					t.Fatal("control audit lost selected route or leaked command/provider payload")
				}
			})
		}
	}
}
