package wan

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// A nil entry is valid JSON but not a usable saved device. Use the actual Init
// with persisted WAN OFF and a loopback-only backend, never the user profile.
func TestInitRejectsNullTrustedEntriesBeforePublishingAnyDevice(t *testing.T) {
	for _, scenario := range []struct{ name, body string }{
		{"null only", `[null]`},
		{"null first", `[null,{"id":"fixture-existing","name":"fixture-private-name","is_online":true}]`},
		{"null middle", `[{"id":"fixture-new","name":"fixture-private-name"},null,{"id":"fixture-existing"}]`},
		{"null last", `[{"id":"fixture-existing","name":"fixture-private-name"},{"id":"fixture-new"},null]`},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			preferencePath, _ := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
			preferenceBefore := markStartupPreference(t, preferencePath)
			path := filepath.Join(ws.getAppDataDir(), "wan_trusted.json")
			if err := os.WriteFile(path, []byte(scenario.body), 0600); err != nil {
				t.Fatal(err)
			}
			trustedBefore := markStartupPreference(t, path)
			existing := &WanDevice{ID: "fixture-existing", Name: "cached original", IsOnline: true, IsTrusted: false, UnreadCount: 2}
			original := *existing
			ws.trustedDevices[existing.ID] = existing
			logs := capturePairingLogs(t)
			func() {
				defer func() {
					if recover() != nil {
						t.Error("null trusted entry panicked during initialization")
					}
				}()
				ws.Init()
			}()
			if len(ws.trustedDevices) != 1 || ws.trustedDevices[existing.ID] != existing || !reflect.DeepEqual(*existing, original) {
				t.Error("invalid saved list partially replaced or normalized cached trust")
			}
			if ws.running || ws.config.InternetModeEnabled || requests.Load() != 0 {
				t.Error("invalid trusted list activated WAN or issued a backend request")
			}
			assertStartupPreferenceUnchanged(t, preferencePath, preferenceBefore)
			assertStartupPreferenceUnchanged(t, path, trustedBefore)
			if got := logs.text(); got != "[WanService] Trusted devices were not loaded: saved list contains an invalid entry.\n" {
				t.Error("invalid trusted list did not produce exactly one static diagnostic")
			} else if strings.Contains(got, "fixture-") || strings.Contains(got, path) {
				t.Error("trusted-load diagnostic disclosed saved content or path")
			}
		})
	}
}

func TestInitTrustedLoadPreservesLegacyValidAndNoLoadSemantics(t *testing.T) {
	for _, scenario := range []struct {
		name, body string
		wantName   string
		wantNew    bool
	}{
		{"valid", `[{"id":"fixture-existing","name":"replacement","is_online":true,"is_trusted":false,"unread_count":7},{"id":"fixture-new","name":"new"}]`, "replacement", true},
		{"duplicate last wins", `[{"id":"fixture-existing","name":"first"},{"id":"fixture-existing","name":"last","is_online":true}]`, "last", false},
		{"empty list", `[]`, "", false},
		{"top level null", `null`, "", false},
		{"missing", "", "", false},
		{"unreadable path", "", "", false},
		{"malformed", `[{"id":"fixture-existing","name":"partial"},`, "", false},
		{"wrong entry type", `[{"id":"fixture-existing"},123]`, "", false},
		{"wrong top level", `{}`, "", false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			preferencePath, _ := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
			preferenceBefore := markStartupPreference(t, preferencePath)
			path := filepath.Join(ws.getAppDataDir(), "wan_trusted.json")
			switch scenario.name {
			case "missing":
			case "unreadable path":
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			default:
				if err := os.WriteFile(path, []byte(scenario.body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			existing := &WanDevice{ID: "fixture-existing", Name: "cached original", IsOnline: true, IsTrusted: false, UnreadCount: 2}
			untouched := &WanDevice{ID: "fixture-untouched", Name: "retained", IsOnline: true}
			original := *existing
			ws.trustedDevices[existing.ID] = existing
			ws.trustedDevices[untouched.ID] = untouched
			logs := capturePairingLogs(t)
			ws.Init()
			got := ws.trustedDevices[existing.ID]
			wantCount := 2
			if scenario.wantNew {
				wantCount++
				if added := ws.trustedDevices["fixture-new"]; added == nil || !added.IsTrusted || added.IsOnline || added.Name != "new" {
					t.Error("new valid trusted entry changed")
				}
			}
			if len(ws.trustedDevices) != wantCount || ws.trustedDevices[untouched.ID] != untouched || !untouched.IsOnline || untouched.IsTrusted {
				t.Error("trusted load cleared or normalized an unrelated cached entry")
			}
			if scenario.wantName == "" {
				if got != existing || !reflect.DeepEqual(*existing, original) {
					t.Error("no-load input changed cached trust")
				}
			} else if got == nil || got == existing || got.Name != scenario.wantName || !got.IsTrusted || got.IsOnline {
				t.Error("valid normalization or duplicate last-wins behavior changed")
			}
			if scenario.name == "valid" && got.UnreadCount != 7 {
				t.Error("valid saved fields were lost")
			}
			if ws.running || ws.config.InternetModeEnabled || requests.Load() != 0 || logs.text() != "" {
				t.Error("WAN-off load contacted a backend or changed legacy diagnostics")
			}
			assertStartupPreferenceUnchanged(t, preferencePath, preferenceBefore)
			switch scenario.name {
			case "missing":
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Error("trusted load created a missing file")
				}
			case "unreadable path":
				if info, err := os.Stat(path); err != nil || !info.IsDir() {
					t.Error("unreadable trusted path was replaced")
				}
			default:
				data, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(data, []byte(scenario.body)) {
					t.Error("trusted input was rewritten")
				}
			}
		})
	}
}
