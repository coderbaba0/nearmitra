package localapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/localauthority"
	"nearmitra-windows-app/internal/localfile"
	"nearmitra-windows-app/internal/resource"
)

type authorityFixture struct {
	at     time.Time
	tokens int
	owner  *localauthority.Authority
}

func authority(t *testing.T) *authorityFixture {
	t.Helper()
	f := &authorityFixture{at: time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)}
	f.owner = localauthority.NewWithDependencies(43880, localauthority.Dependencies{
		Now:   func() time.Time { return f.at },
		Token: func() string { f.tokens++; return fmt.Sprintf("%064x", f.tokens) },
	})
	return f
}

func request(method, path, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:43880"
	return r
}

func TestSessionWireScopeAndOneUse(t *testing.T) {
	for _, purpose := range []string{"", localauthority.CommandPurpose} {
		t.Run("purpose="+purpose, func(t *testing.T) {
			f := authority(t)
			bootstrap := Bootstrap(f.owner)
			if bootstrap.Version != 1 || !bootstrap.Available || bootstrap.Origin != "http://127.0.0.1:43880" || !bootstrap.ExpiresAt.Equal(f.at.Add(30*time.Second)) {
				t.Fatal("bootstrap projection changed")
			}
			body := `{"ticket":"` + bootstrap.Ticket + `"}`
			if purpose != "" {
				body = `{"ticket":"` + bootstrap.Ticket + `","purpose":"command"}`
			}
			calls := 0
			factory := func() *localauthority.Authority { calls++; return f.owner }
			w := httptest.NewRecorder()
			HandleSession(w, request("POST", "/api/local/session", body), factory)
			var got Session
			var fields map[string]json.RawMessage
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || json.Unmarshal(w.Body.Bytes(), &fields) != nil || len(fields) != 3 || fields["version"] == nil || fields["token"] == nil || fields["expires_at"] == nil || got.Version != 1 {
				t.Fatal("session v1 envelope changed", w.Code)
			}
			lifetime := 8 * time.Hour
			if purpose != "" {
				lifetime = 30 * time.Second
			}
			if !got.ExpiresAt.Equal(f.at.Add(lifetime)) || got.Token == bootstrap.Ticket || calls != 1 || f.tokens != 2 || strings.Contains(w.Body.String(), bootstrap.Ticket) || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" {
				t.Fatal("session scope, token separation or headers changed")
			}
			r := request("POST", localauthority.CommandPath, "")
			r.Header.Set(localauthority.SessionHeader, got.Token)
			if !f.owner.Authorized(r) {
				t.Fatal("session cannot use existing command path")
			}
			r = request("GET", "/api/state", "")
			r.Header.Set(localauthority.SessionHeader, got.Token)
			if f.owner.Authorized(r) != (purpose == "") {
				t.Fatal("command/browser route scope changed")
			}
			w = httptest.NewRecorder()
			HandleSession(w, request("POST", "/api/local/session", body), factory)
			if w.Code != 401 || f.tokens != 2 {
				t.Fatal("consumed ticket replayed")
			}
		})
	}
}

func TestSessionParserAndLazyFailureCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, body         string
		status, factories  int
		cancelled, expired bool
	}{
		{"case-insensitive ticket", `{"TiCkEt":"TICKET"}`, 200, 1, false, false},
		{"legacy duplicate ticket", `{"ticket":"invalid","TICKET":"TICKET"}`, 200, 1, false, false},
		{"null reaches ticket validation", `null`, 401, 1, false, false},
		{"array", `[]`, 400, 0, false, false},
		{"missing", `{}`, 401, 1, false, false},
		{"trailing JSON", `{"ticket":"TICKET"} {}`, 400, 0, false, false},
		{"empty purpose", `{"ticket":"TICKET","purpose":""}`, 400, 0, false, false},
		{"null purpose", `{"ticket":"TICKET","purpose":null}`, 400, 0, false, false},
		{"case purpose field", `{"ticket":"TICKET","Purpose":"command"}`, 400, 0, false, false},
		{"case purpose value", `{"ticket":"TICKET","purpose":"Command"}`, 400, 0, false, false},
		{"duplicate purpose", `{"ticket":"TICKET","purpose":"command","pur\u0070ose":"command"}`, 400, 0, false, false},
		{"unknown field", `{"ticket":"TICKET","approved":true}`, 400, 0, false, false},
		{"oversize", `{"ticket":"TICKET"}` + strings.Repeat(" ", 1024), 400, 0, false, false},
		{"cancelled", `{"ticket":"TICKET"}`, 200, 0, true, false},
		{"expired", `{"ticket":"TICKET"}`, 401, 1, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := authority(t)
			b := Bootstrap(f.owner)
			r := request("POST", "/api/local/session", strings.ReplaceAll(tc.body, "TICKET", b.Ticket))
			// Keep the legacy case-folded duplicate key intact when substituting the value.
			if tc.name == "legacy duplicate ticket" {
				r = request("POST", "/api/local/session", `{"ticket":"invalid","TICKET":"`+b.Ticket+`"}`)
			}
			if tc.cancelled {
				ctx, cancel := context.WithCancel(r.Context())
				cancel()
				r = r.WithContext(ctx)
			}
			if tc.expired {
				f.at = b.ExpiresAt
			}
			calls := 0
			w := httptest.NewRecorder()
			HandleSession(w, r, func() *localauthority.Authority { calls++; return f.owner })
			if w.Code != tc.status || calls != tc.factories || strings.Contains(w.Body.String(), b.Ticket) {
				t.Fatal("parser/factory/credential boundary changed", w.Code, calls)
			}
			if tc.status != 200 && f.tokens != 1 || tc.cancelled && (f.tokens != 1 || w.Body.Len() != 0) {
				t.Fatal("rejected input generated authority")
			}
			if tc.status == 400 || tc.cancelled {
				if _, err := f.owner.ExchangeForPurpose(b.Ticket, b.Origin, ""); err != nil {
					t.Fatal("invalid/cancelled input consumed its ticket")
				}
			}
		})
	}
}

func TestResourceActionRetainsHelperSemantics(t *testing.T) {
	for _, tc := range []struct {
		name, method, header, origin string
		allow                        bool
		status                       int
	}{
		{"method", "GET", "user-action", "", false, 405},
		{"missing header", "POST", "", "", false, 403},
		{"wrong header", "POST", "true", "", false, 403},
		{"other origin", "POST", "user-action", "http://other.test:43880", false, 403},
		{"malformed origin", "POST", "user-action", "%", false, 403},
		{"absent origin", "POST", "user-action", "", true, 200},
		{"same origin", "POST", "user-action", "http://127.0.0.1:43880", true, 200},
		{"same host helper only", "POST", "user-action", "https://127.0.0.1:43880", true, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := request(tc.method, "/api/extensions/enabled", "")
			r.Header.Set("X-NearMitra-Workspace", tc.header)
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			if ResourceAction(w, r) != tc.allow || w.Code != tc.status {
				t.Fatal("existing method/action/origin helper changed")
			}
			// This helper is deliberately not local authority: these fixtures have
			// no issued session token. Production ingress must authenticate first.
		})
	}
}

func TestWorkspaceBoundedSavedProjectionAndLazyMethod(t *testing.T) {
	var fresh, factories, visits, audio, scale int
	ports := resource.WorkspacePorts{
		Peers: func() resource.PeerSnapshot {
			return func(visit func(resource.WorkspacePeer) bool) {
				for i := 0; i < 120; i++ {
					visits++
					if !visit(resource.WorkspacePeer{DiscoveryID: fmt.Sprint(i)}) {
						return
					}
				}
			}
		},
		Phone: func(context.Context, string) resource.PhoneBatteryCompletion { fresh++; return nil },
		Local: func(context.Context) resource.LocalOllamaObservation {
			fresh++
			return resource.LocalOllamaObservation{}
		},
		Audio: func() resource.AudioSnapshot { audio++; return resource.AudioSnapshot{Version: 1} },
		Scale: func() resource.ScaleResource { scale++; return resource.ScaleResource{} },
	}
	owner := resource.NewWorkspace(ports)
	factory := func() *resource.Workspace { factories++; return owner }
	w := httptest.NewRecorder()
	Workspace(w, request("POST", "/api/resources/workspace", ""), factory)
	if w.Code != 405 || factories != 0 {
		t.Fatal("method failure created owner")
	}
	for i := 0; i < 2; i++ {
		w = httptest.NewRecorder()
		Workspace(w, request("GET", "/api/resources/workspace", ""), factory)
		var fields map[string]json.RawMessage
		var result struct {
			Workspace resource.ResourceWorkspace `json:"workspace"`
			Peers     []resource.WorkspacePeer   `json:"peers"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &fields) != nil || len(fields) != 2 || json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Peers) != 100 || !result.Workspace.Available || result.Workspace.Pending || result.Workspace.SelectedPeer != nil || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("saved projection/envelope/peer cap changed")
		}
	}
	if fresh != 0 || factories != 2 || visits != 200 || audio != 2 || scale != 2 {
		t.Fatal("saved projection activated a provider or changed traversal", fresh, factories, visits, audio, scale)
	}
}

func TestExtensionEnvelopeAndMalformedMutations(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{nil, 200}, {fmt.Errorf("wrapped: %w", extensions.ErrDisabled), 403}, {extensions.ErrBusy, 409}, {extensions.ErrNotFound, 404}, {extensions.ErrPreference, 500}, {errors.New("fixture failure"), 400},
	} {
		w := httptest.NewRecorder()
		ExtensionJSON(w, extensions.State{}, tc.err)
		var fields map[string]json.RawMessage
		if w.Code != tc.status || json.Unmarshal(w.Body.Bytes(), &fields) != nil || len(fields) != 3 || fields["version"] == nil || fields["extension"] == nil || fields["error"] == nil || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("extension status/envelope changed")
		}
	}
	for _, tc := range []struct {
		name                 string
		handler              func(http.ResponseWriter, *http.Request, func() *extensions.Manager)
		method, body, action string
		status               int
	}{
		{"list method", HandleExtensions, "POST", `{}`, "user-action", 405},
		{"missing id", HandleExtensionEnabled, "POST", `{"enabled":true}`, "user-action", 400},
		{"missing enabled", HandleExtensionEnabled, "POST", `{"id":"sample"}`, "user-action", 400},
		{"invalid mode JSON", HandleExtensionMode, "POST", `{`, "user-action", 400},
		{"missing action", HandleExtensionMode, "POST", `{"id":"sample","mode":"online"}`, "", 403},
		{"test method", HandleExtensionTest, "GET", `{}`, "user-action", 405},
		{"oversize", HandleExtensionTest, "POST", `{"id":"` + strings.Repeat("x", 1024) + `"}`, "user-action", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			r := request(tc.method, "/api/extensions/test", tc.body)
			r.Header.Set("X-NearMitra-Workspace", tc.action)
			w := httptest.NewRecorder()
			tc.handler(w, r, func() *extensions.Manager { calls++; return nil })
			if w.Code != tc.status || calls != 0 {
				t.Fatal("malformed action initialized manager", w.Code, calls)
			}
		})
	}
}

type memoryStore struct{ reads, writes int }

func (s *memoryStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{}, nil
}
func (s *memoryStore) Write([]byte) localfile.WriteResult {
	s.writes++
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func TestExternalCatalogOptInAndMalformedPairDoesNotConnect(t *testing.T) {
	preferences, access := &memoryStore{}, &memoryStore{}
	manager, err := extensions.NewWithStoresAndCatalog(filepath.Join(t.TempDir(), "extensions.json"), func(string) localfile.Store { return preferences }, func(string) (localfile.Store, error) { return access, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	var factories int
	factory := func() *extensions.ExternalManager { factories++; return manager.External() }
	for _, catalog := range []string{"", "0", "1"} {
		w := httptest.NewRecorder()
		External(w, request("GET", "/api/extensions/external?catalog="+catalog, ""), factory)
		var fields map[string]json.RawMessage
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &fields) != nil || fields["version"] == nil || fields["extension"] == nil || fields["error"] == nil || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("external envelope changed")
		}
		want := 3
		if catalog == "1" {
			want = 4
			var manifests []extensions.Manifest
			if json.Unmarshal(fields["approved_manifests"], &manifests) != nil || len(manifests) != len(manager.External().SupportedManifests()) {
				t.Fatal("catalog opt-in omitted declared manifests")
			}
		}
		if len(fields) != want {
			t.Fatal("catalog leaked to legacy caller")
		}
	}
	var connections atomic.Int32
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	before := manager.External().Snapshot()
	for _, extra := range []string{`,"extra":true`, `,"approved":false`} {
		body := fmt.Sprintf(`{"host":%q,"port":%d,"fingerprint":%q,"pairing_code":%q,"approved":true%s}`, host, port, strings.Repeat("a", 64), strings.Repeat("b", 64), extra)
		r := request("POST", "/api/extensions/external/pair", body)
		r.Header.Set("X-NearMitra-Workspace", "user-action")
		w := httptest.NewRecorder()
		External(w, r, factory)
		if w.Code != 400 {
			t.Fatal("malformed/unapproved pair was accepted", w.Code)
		}
	}
	after := manager.External().Snapshot()
	if connections.Load() != 0 || preferences.reads != 1 || access.reads != 1 || preferences.writes+access.writes != 0 || factories != 5 || after.Revision != before.Revision || after.Pairing != "unpaired" || after.LastCheck != before.LastCheck {
		t.Fatal("cached/malformed external request connected, wrote or acquired grant")
	}
}
