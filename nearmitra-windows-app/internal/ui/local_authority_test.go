package ui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type localAuthorityFixture struct {
	a  *localAuthority
	at time.Time
	n  uint64
}

func newLocalAuthorityFixture() *localAuthorityFixture {
	f := &localAuthorityFixture{a: newLocalAuthority(ingressTestPort), at: time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)}
	f.a.now = func() time.Time { return f.at }
	f.a.token = func() string { f.n++; return fmt.Sprintf("%064x", f.n) }
	return f
}

func (f *localAuthorityFixture) session(t *testing.T) localSession {
	t.Helper()
	b := f.a.bootstrap()
	if !b.Available {
		t.Fatal("fixture bootstrap unavailable")
	}
	s, err := f.a.exchange(b.Ticket, b.Origin)
	if err != nil {
		t.Fatal("fixture ticket exchange failed", err)
	}
	return s
}

func (f *localAuthorityFixture) server() *HTTPServer {
	hs := &HTTPServer{port: ingressTestPort}
	hs.localAuthorityOnce.Do(func() { hs.localAccess = f.a })
	return hs
}

func authorityRequest(method, path, credential string) *http.Request {
	r := ingressRequest(method, path, nil)
	if credential != "" {
		r.Header.Set(localSessionHeader, credential)
	}
	return r
}

func TestLocalAuthorityExchangesOneUseTicketsAndStoresOnlyDigests(t *testing.T) {
	f := newLocalAuthorityFixture()
	b := f.a.bootstrap()
	if b.Version != 1 || !b.Available || b.Origin != "http://127.0.0.1:43880" || b.Reason != "" || !b.ExpiresAt.Equal(f.at.Add(30*time.Second)) {
		t.Fatal("bootstrap did not describe the reviewed local origin and thirty-second lifetime")
	}
	key := sha256.Sum256([]byte(b.Ticket))
	if _, ok := f.a.tickets[key]; !ok || len(f.a.tickets) != 1 {
		t.Fatal("ticket was not retained by digest")
	}
	if _, err := f.a.exchange(b.Ticket, "http://127.0.0.1:43881"); err == nil || len(f.a.sessions) != 0 {
		t.Fatal("ticket was accepted for a different origin")
	}
	s, err := f.a.exchange(b.Ticket, b.Origin)
	if err != nil || s.Version != 1 || s.Token == b.Ticket || !s.ExpiresAt.Equal(f.at.Add(8*time.Hour)) {
		t.Fatal("valid ticket did not yield a distinct bounded local session", err)
	}
	if len(f.a.tickets) != 0 || len(f.a.sessions) != 1 {
		t.Fatal("successful exchange did not consume its ticket exactly once")
	}
	if _, ok := f.a.sessions[sha256.Sum256([]byte(s.Token))]; !ok {
		t.Fatal("session was not retained by digest")
	}
	if _, err := f.a.exchange(b.Ticket, b.Origin); err == nil || len(f.a.sessions) != 1 {
		t.Fatal("consumed ticket was replayed")
	}
	if !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", s.Token)) || f.a.authorized(authorityRequest(http.MethodGet, "/api/state", b.Ticket)) {
		t.Fatal("ticket and session credentials were interchangeable")
	}
}

func TestLocalAuthorityFailsClosedForEntropyFailureAndDuplicateTokens(t *testing.T) {
	for _, tokenValue := range []string{"", "short", strings.Repeat("A", 64), strings.Repeat("g", 64)} {
		t.Run("invalid-"+tokenValue, func(t *testing.T) {
			f := newLocalAuthorityFixture()
			calls := 0
			f.a.token = func() string { calls++; return tokenValue }
			b := f.a.bootstrap()
			if b.Available || b.Ticket != "" || b.Origin != "" || b.Reason == "" || calls != 3 || len(f.a.tickets) != 0 {
				t.Fatal("invalid entropy output authorized a bootstrap or was retried without a bound")
			}
		})
	}
	f := newLocalAuthorityFixture()
	b := f.a.bootstrap()
	f.a.token = func() string { return b.Ticket }
	if duplicate := f.a.bootstrap(); duplicate.Available || duplicate.Ticket != "" || len(f.a.tickets) != 1 {
		t.Fatal("duplicate RNG output overwrote an existing ticket")
	}
	if _, err := f.a.exchange(b.Ticket, b.Origin); err == nil || len(f.a.tickets) != 0 || len(f.a.sessions) != 0 {
		t.Fatal("exchange reused its ticket as a session credential")
	}
	f.a.token = func() string { return strings.Repeat("b", 64) }
	if _, err := f.a.exchange(b.Ticket, b.Origin); err == nil || len(f.a.sessions) != 0 {
		t.Fatal("entropy failure left its ticket reusable")
	}
	for _, port := range []int{0, -1, 65536} {
		if got := newLocalAuthority(port).bootstrap(); got.Available || got.Ticket != "" || got.Reason == "" {
			t.Fatal("invalid configured port created local authority", port)
		}
	}
}

func TestLocalAuthorityConcurrentTicketExchangeSucceedsOnce(t *testing.T) {
	f := newLocalAuthorityFixture()
	b := f.a.bootstrap()
	var successful atomic.Uint32
	var workers sync.WaitGroup
	for i := 0; i < 32; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if _, err := f.a.exchange(b.Ticket, b.Origin); err == nil {
				successful.Add(1)
			}
		}()
	}
	workers.Wait()
	if successful.Load() != 1 || len(f.a.sessions) != 1 || len(f.a.tickets) != 0 {
		t.Fatal("concurrent ticket replay created duplicate sessions", successful.Load())
	}
}

func TestLocalAuthorityRejectsWrongScopeAndAmbiguousCredentials(t *testing.T) {
	f := newLocalAuthorityFixture()
	s := f.session(t)
	tests := []struct {
		name   string
		change func(*http.Request)
	}{
		{"missing", func(r *http.Request) { r.Header.Del(localSessionHeader) }},
		{"wrong", func(r *http.Request) { r.Header.Set(localSessionHeader, strings.Repeat("f", 64)) }},
		{"short", func(r *http.Request) { r.Header.Set(localSessionHeader, "short") }},
		{"uppercase", func(r *http.Request) { r.Header.Set(localSessionHeader, "A"+s.Token[1:]) }},
		{"comma_joined", func(r *http.Request) { r.Header.Set(localSessionHeader, s.Token+", "+s.Token) }},
		{"duplicate_headers", func(r *http.Request) { r.Header.Add(localSessionHeader, s.Token) }},
		{"wrong_host", func(r *http.Request) { r.Host = "attacker.example:43880" }},
		{"different_loopback_alias", func(r *http.Request) { r.Host = "localhost:43880" }},
		{"different_port", func(r *http.Request) { r.Host = "127.0.0.1:43881" }},
		{"cookie_only", func(r *http.Request) {
			r.Header.Del(localSessionHeader)
			r.Header.Set("Cookie", localSessionHeader+"="+s.Token)
		}},
		{"query_only", func(r *http.Request) { r.Header.Del(localSessionHeader); r.URL.RawQuery = "token=" + s.Token }},
		{"public_action_header_only", func(r *http.Request) {
			r.Header.Del(localSessionHeader)
			r.Header.Set("X-NearMitra-Workspace", "user-action")
		}},
		{"authorization_other_header", func(r *http.Request) {
			r.Header.Del(localSessionHeader)
			r.Header.Set("Authorization", "Bearer "+s.Token)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := authorityRequest(http.MethodGet, "/api/state", s.Token)
			tt.change(r)
			if f.a.authorized(r) {
				t.Fatal("wrong origin or ambiguous credential accepted")
			}
		})
	}
	if !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", s.Token)) {
		t.Fatal("failed credential attempt invalidated the independent valid session")
	}
}

func TestLocalAuthorityExpiryRestartAndCapacityPurge(t *testing.T) {
	t.Run("ticket_expiry", func(t *testing.T) {
		f := newLocalAuthorityFixture()
		b := f.a.bootstrap()
		f.at = b.ExpiresAt
		if _, err := f.a.exchange(b.Ticket, b.Origin); err == nil || len(f.a.sessions) != 0 || len(f.a.tickets) != 0 {
			t.Fatal("ticket survived its exact expiration boundary")
		}
	})
	t.Run("nonrenewing_session_and_restart", func(t *testing.T) {
		f := newLocalAuthorityFixture()
		s := f.session(t)
		f.at = f.at.Add(7 * time.Hour)
		if !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", s.Token)) {
			t.Fatal("unexpired session rejected")
		}
		if got := f.a.sessions[sha256.Sum256([]byte(s.Token))]; !got.expiresAt.Equal(s.ExpiresAt) {
			t.Fatal("ordinary API read extended the session lifetime")
		}
		restarted := newLocalAuthority(ingressTestPort)
		restarted.now = f.a.now
		if restarted.authorized(authorityRequest(http.MethodGet, "/api/state", s.Token)) {
			t.Fatal("session from an earlier desktop process survived restart")
		}
		f.at = s.ExpiresAt
		if f.a.authorized(authorityRequest(http.MethodGet, "/api/state", s.Token)) || len(f.a.sessions) != 0 {
			t.Fatal("session survived its exact expiration boundary")
		}
	})
	t.Run("bounded_tickets", func(t *testing.T) {
		f := newLocalAuthorityFixture()
		for i := 0; i < localAuthorityCapacity; i++ {
			if !f.a.bootstrap().Available {
				t.Fatal("ticket capacity reached before the reviewed bound", i)
			}
		}
		if f.a.bootstrap().Available || len(f.a.tickets) != 64 {
			t.Fatal("pending ticket collection exceeded its bound")
		}
		f.at = f.at.Add(30 * time.Second)
		if !f.a.bootstrap().Available || len(f.a.tickets) != 1 {
			t.Fatal("expired tickets were not purged before a new attachment")
		}
	})
	t.Run("bounded_sessions", func(t *testing.T) {
		f := newLocalAuthorityFixture()
		for i := 0; i < localAuthorityCapacity; i++ {
			f.session(t)
		}
		if f.a.bootstrap().Available || len(f.a.sessions) != 64 {
			t.Fatal("active session collection exceeded its bound")
		}
		f.at = f.at.Add(8 * time.Hour)
		if !f.a.bootstrap().Available || len(f.a.sessions) != 0 {
			t.Fatal("expired sessions were not purged before a new attachment")
		}
	})
}

func TestLocalAuthorityIngressProtectsReadsAndMutationsBeforeProviderDispatch(t *testing.T) {
	f := newLocalAuthorityFixture()
	s := f.session(t)
	paths := []struct{ method, path string }{
		{http.MethodGet, "/api/state"}, {http.MethodGet, "/api/ai/get-config"}, {http.MethodGet, "/api/iot/config"},
		{http.MethodGet, "/api/recents/files"}, {http.MethodGet, "/api/open-file?path=unused"},
		{http.MethodPost, "/api/chat/send"}, {http.MethodPost, "/api/cctv/incoming-media"},
		{http.MethodPost, "/api/resources/check"}, {http.MethodPost, "/api/extensions/external/read"},
		{http.MethodPost, "/api/send-file-upload"},
	}
	for _, p := range paths {
		t.Run(p.method+p.path, func(t *testing.T) {
			calls := 0
			guarded := localIngressWithAuthority(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(204) }), ingressTestPort, f.a.authorized)
			for _, credential := range []string{"", strings.Repeat("f", 64)} {
				w := httptest.NewRecorder()
				r := authorityRequest(p.method, p.path, credential)
				r.Header.Set("X-NearMitra-Workspace", "user-action")
				guarded.ServeHTTP(w, r)
				if w.Code != http.StatusUnauthorized || calls != 0 {
					t.Fatal("untrusted caller reached a provider", w.Code, calls)
				}
			}
			w := httptest.NewRecorder()
			guarded.ServeHTTP(w, authorityRequest(p.method, p.path, s.Token))
			if w.Code != http.StatusNoContent || calls != 1 {
				t.Fatal("valid local session could not reach existing provider policy", w.Code, calls)
			}
			// Exercise the actual server chain on a read and a mutation that
			// cannot activate resources even if this regression test fails.
			// Mock dispatch above covers the native/shell/network route cases.
			if p.path == "/api/state" || p.path == "/api/chat/send" {
				w = httptest.NewRecorder()
				f.server().localHTTPServer().Handler.ServeHTTP(w, authorityRequest(p.method, p.path, ""))
				if w.Code != http.StatusUnauthorized {
					t.Fatal("installed server omitted local authority", w.Code)
				}
			}
		})
	}
}

func TestLocalAuthorityActualBootstrapHandlerAndReplay(t *testing.T) {
	f := newLocalAuthorityFixture()
	hs := f.server()
	b := f.a.bootstrap()
	body := `{"ticket":"` + b.Ticket + `"}`
	request := ingressRequest(http.MethodPost, "/api/local/session", strings.NewReader(body))
	request.Header.Set("Origin", b.Origin)
	w := httptest.NewRecorder()
	hs.localHTTPServer().Handler.ServeHTTP(w, request)
	var got localSession
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Token == "" || got.Token == b.Ticket || !got.ExpiresAt.Equal(f.at.Add(localSessionLifetime)) {
		t.Fatal("actual bootstrap path did not produce a usable distinct session", w.Code)
	}
	if strings.Contains(w.Body.String(), b.Ticket) || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("bootstrap response reflected its consumed ticket or allowed caching")
	}
	w = httptest.NewRecorder()
	hs.localHTTPServer().Handler.ServeHTTP(w, ingressRequest(http.MethodPost, "/api/local/session", strings.NewReader(body)))
	if w.Code != http.StatusUnauthorized || len(f.a.sessions) != 1 {
		t.Fatal("actual bootstrap endpoint accepted ticket replay", w.Code)
	}
	if !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", got.Token)) {
		t.Fatal("actual handler's credential failed authoritative validation")
	}
	for _, path := range []string{"/", "/app.js", "/local-session.js"} {
		w = httptest.NewRecorder()
		hs.localHTTPServer().Handler.ServeHTTP(w, ingressRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), b.Ticket) || strings.Contains(w.Body.String(), got.Token) {
			t.Fatal("static UI became unavailable or embedded authority credentials", path, w.Code)
		}
	}
}

func TestLocalAuthorityActualBootstrapRejectsInvalidIngressAndJSON(t *testing.T) {
	tests := []struct {
		name   string
		method string
		body   func(string) string
		change func(*http.Request)
		status int
	}{
		{"method", http.MethodGet, func(s string) string { return `{"ticket":"` + s + `"}` }, nil, http.StatusMethodNotAllowed},
		{"host", http.MethodPost, func(s string) string { return `{"ticket":"` + s + `"}` }, func(r *http.Request) { r.Host = "attacker.example:43880" }, http.StatusForbidden},
		{"origin", http.MethodPost, func(s string) string { return `{"ticket":"` + s + `"}` }, func(r *http.Request) { r.Header.Set("Origin", "https://attacker.example") }, http.StatusForbidden},
		{"invalid_json", http.MethodPost, func(string) string { return `{` }, nil, http.StatusBadRequest},
		{"unknown_field", http.MethodPost, func(s string) string { return `{"ticket":"` + s + `","approved":true}` }, nil, http.StatusBadRequest},
		{"trailing_json", http.MethodPost, func(s string) string { return `{"ticket":"` + s + `"}{}` }, nil, http.StatusBadRequest},
		{"oversize_valid_prefix", http.MethodPost, func(s string) string { return `{"ticket":"` + s + `"}` + strings.Repeat(" ", 1024) }, nil, http.StatusRequestEntityTooLarge},
		{"missing_ticket", http.MethodPost, func(string) string { return `{}` }, nil, http.StatusUnauthorized},
		{"wrong_ticket", http.MethodPost, func(string) string { return `{"ticket":"` + strings.Repeat("f", 64) + `"}` }, nil, http.StatusUnauthorized},
		{"wrong_type", http.MethodPost, func(string) string { return `{"ticket":42}` }, nil, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newLocalAuthorityFixture()
			b := f.a.bootstrap()
			r := ingressRequest(tt.method, "/api/local/session", strings.NewReader(tt.body(b.Ticket)))
			if tt.change != nil {
				tt.change(r)
			}
			w := httptest.NewRecorder()
			f.server().localHTTPServer().Handler.ServeHTTP(w, r)
			if w.Code != tt.status || len(f.a.sessions) != 0 || strings.Contains(w.Body.String(), b.Ticket) {
				t.Fatal("invalid request created or disclosed authority", w.Code, "want", tt.status)
			}
		})
	}
	for _, scenario := range []string{"expired", "cancelled"} {
		t.Run(scenario, func(t *testing.T) {
			f := newLocalAuthorityFixture()
			b := f.a.bootstrap()
			r := ingressRequest(http.MethodPost, "/api/local/session", strings.NewReader(`{"ticket":"`+b.Ticket+`"}`))
			if scenario == "expired" {
				f.at = b.ExpiresAt
			} else {
				ctx, cancel := context.WithCancel(r.Context())
				cancel()
				r = r.WithContext(ctx)
			}
			w := httptest.NewRecorder()
			f.server().localHTTPServer().Handler.ServeHTTP(w, r)
			if len(f.a.sessions) != 0 || strings.Contains(w.Body.String(), b.Ticket) {
				t.Fatal("expired/cancelled bootstrap created or disclosed authority")
			}
			if scenario == "expired" && w.Code != http.StatusUnauthorized {
				t.Fatal("expired HTTP bootstrap was not rejected", w.Code)
			}
		})
	}
}

func TestLocalAuthorityLauncherAndEarlyScriptDoNotExposeUnauthenticatedAccess(t *testing.T) {
	mainSource, err := os.ReadFile("../../main.go")
	if err != nil {
		t.Fatal(err)
	}
	bootstrapAt := strings.Index(string(mainSource), "ui.ExistingAppURL(")
	dialAt := strings.Index(string(mainSource), "net.DialTimeout(")
	if bootstrapAt < 0 || dialAt <= bootstrapAt || strings.Contains(string(mainSource), `ui.LaunchStandaloneWindow("http://127.0.0.1:43880")`) {
		t.Fatal("single-instance path trusts a bare TCP listener instead of same-user bootstrap")
	}
	f, err := parser.ParseFile(token.NewFileSet(), "launcher.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	launcherFound := false
	for _, declaration := range f.Decls {
		fn, ok := declaration.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "LaunchStandaloneWindow" {
			continue
		}
		launcherFound = true
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := selector.X.(*ast.Ident)
			if !ok || pkg.Name != "log" {
				return true
			}
			for _, arg := range call.Args {
				ast.Inspect(arg, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok && (id.Name == "args" || id.Name == "appURL" || id.Name == "authenticatedURL") {
						t.Error("browser launch log exposes ticket-bearing URL or arguments")
					}
					return true
				})
			}
			return true
		})
	}
	if !launcherFound {
		t.Fatal("browser launch function moved; review the credential logging boundary")
	}
	index, err := fs.ReadFile(webFS, "web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	indexText := string(index)
	sessionAt := strings.Index(indexText, "local-session.js")
	appAt := strings.Index(indexText, "app.js")
	if sessionAt < 0 || appAt <= sessionAt {
		t.Fatal("browser authority is not installed before API-using application scripts")
	}
}

func (f *localAuthorityFixture) commandSession(t *testing.T) localSession {
	t.Helper()
	b := f.a.bootstrap()
	if !b.Available {
		t.Fatal("fixture command bootstrap unavailable")
	}
	s, err := f.a.exchangeForPurpose(b.Ticket, b.Origin, localCommandSessionPurpose)
	if err != nil {
		t.Fatal("fixture command ticket exchange failed", err)
	}
	return s
}

func TestLocalSessionPurposePreservesBrowserV1AndScopesCommandLifetime(t *testing.T) {
	for _, purpose := range []string{"", `,"purpose":"command"`} {
		t.Run("purpose="+purpose, func(t *testing.T) {
			f := newLocalAuthorityFixture()
			b := f.a.bootstrap()
			body := `{"ticket":"` + b.Ticket + `"` + purpose + `}`
			w := httptest.NewRecorder()
			f.server().localHTTPServer().Handler.ServeHTTP(w, ingressRequest(http.MethodPost, "/api/local/session", strings.NewReader(body)))
			var session localSession
			var fields map[string]json.RawMessage
			if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &session) != nil || json.Unmarshal(w.Body.Bytes(), &fields) != nil {
				t.Fatal("valid session purpose was rejected", w.Code)
			}
			if len(fields) != 3 || fields["version"] == nil || fields["token"] == nil || fields["expires_at"] == nil || session.Version != 1 {
				t.Fatal("v1 session response fields changed")
			}
			lifetime := 8 * time.Hour
			if purpose != "" {
				lifetime = 30 * time.Second
			}
			if !session.ExpiresAt.Equal(f.at.Add(lifetime)) || session.Token == "" || session.Token == b.Ticket {
				t.Fatal("session lifetime or credential separation changed")
			}
			if len(f.a.tickets) != 0 || len(f.a.sessions) != 1 || strings.Contains(w.Body.String(), b.Ticket) {
				t.Fatal("session exchange did not consume exactly its ticket")
			}
			if purpose == "" && !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", session.Token)) {
				t.Fatal("default browser session lost existing API access")
			}
		})
	}
}

func TestLocalSessionRejectsInvalidPurposeBeforeConsumingTicket(t *testing.T) {
	tests := []struct {
		name  string
		field string
	}{
		{"null", `"purpose":null`},
		{"empty", `"purpose":""`},
		{"browser_alias", `"purpose":"browser"`},
		{"case_value", `"purpose":"Command"`},
		{"unknown", `"purpose":"admin"`},
		{"whitespace", `"purpose":" command"`},
		{"number", `"purpose":1`},
		{"boolean", `"purpose":true`},
		{"array", `"purpose":["command"]`},
		{"object", `"purpose":{"value":"command"}`},
		{"malformed", `"purpose":"command`},
		{"duplicate", `"purpose":"command","purpose":"command"`},
		{"duplicate_changed", `"purpose":"command","purpose":""`},
		{"duplicate_escaped", `"purpose":"command","pur\u0070ose":"command"`},
		{"case_field", `"Purpose":"command"`},
		{"uppercase_field", `"PURPOSE":"command"`},
		{"case_duplicate", `"purpose":"command","Purpose":"command"`},
		{"case_first", `"Purpose":"command","purpose":"command"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newLocalAuthorityFixture()
			b := f.a.bootstrap()
			body := `{"ticket":"` + b.Ticket + `",` + tt.field + `}`
			w := httptest.NewRecorder()
			f.server().localHTTPServer().Handler.ServeHTTP(w, ingressRequest(http.MethodPost, "/api/local/session", strings.NewReader(body)))
			if w.Code != http.StatusBadRequest || len(f.a.tickets) != 1 || len(f.a.sessions) != 0 || strings.Contains(w.Body.String(), b.Ticket) {
				t.Fatal("invalid purpose consumed or disclosed bootstrap authority", w.Code)
			}
			if _, err := f.a.exchange(b.Ticket, b.Origin); err != nil {
				t.Fatal("invalid purpose prevented a later valid browser exchange", err)
			}
		})
	}
	for _, purpose := range []string{"browser", "Command", "admin"} {
		f := newLocalAuthorityFixture()
		b := f.a.bootstrap()
		if _, err := f.a.exchangeForPurpose(b.Ticket, b.Origin, purpose); err == nil || len(f.a.tickets) != 1 || len(f.a.sessions) != 0 {
			t.Fatal("internal exchange accepted an unknown purpose or consumed its ticket")
		}
	}
}

func TestLocalCommandSessionOneUseExpiryAndNonrenewal(t *testing.T) {
	f := newLocalAuthorityFixture()
	b := f.a.bootstrap()
	s, err := f.a.exchangeForPurpose(b.Ticket, b.Origin, localCommandSessionPurpose)
	if err != nil {
		t.Fatal("command session exchange failed", err)
	}
	if _, err := f.a.exchangeForPurpose(b.Ticket, b.Origin, localCommandSessionPurpose); err == nil || len(f.a.sessions) != 1 {
		t.Fatal("command exchange accepted a consumed ticket")
	}
	f.at = s.ExpiresAt.Add(-time.Nanosecond)
	if !f.a.authorized(authorityRequest(http.MethodPost, localRuntimeCommandPath, s.Token)) {
		t.Fatal("unexpired command session rejected")
	}
	if got := f.a.sessions[sha256.Sum256([]byte(s.Token))]; !got.expiresAt.Equal(s.ExpiresAt) || got.purpose != localCommandSessionPurpose {
		t.Fatal("command use renewed the session or lost its purpose")
	}
	f.at = s.ExpiresAt
	r := authorityRequest(http.MethodPost, localRuntimeCommandPath, s.Token)
	if f.a.authorized(r) || f.a.detach(r) || len(f.a.sessions) != 0 {
		t.Fatal("command session survived its exact expiry boundary")
	}
}

func TestLocalCommandSessionOnlyAuthorizesCanonicalCommandRoute(t *testing.T) {
	f := newLocalAuthorityFixture()
	s := f.commandSession(t)
	if localRouteMethods(localRuntimeCommandPath) != http.MethodPost || !f.a.authorized(authorityRequest(http.MethodPost, localRuntimeCommandPath, s.Token)) {
		t.Fatal("command route is missing its POST-only authority policy")
	}
	tests := []struct {
		name   string
		method string
		path   string
		change func(*http.Request)
	}{
		{"state", http.MethodGet, "/api/state", nil},
		{"mutation", http.MethodPost, "/api/chat/send", nil},
		{"bootstrap", http.MethodPost, "/api/local/session", nil},
		{"root", http.MethodGet, "/", nil},
		{"asset", http.MethodGet, "/app.js", nil},
		{"get", http.MethodGet, localRuntimeCommandPath, nil},
		{"head", http.MethodHead, localRuntimeCommandPath, nil},
		{"delete", http.MethodDelete, localRuntimeCommandPath, nil},
		{"trailing_slash", http.MethodPost, localRuntimeCommandPath + "/", nil},
		{"query", http.MethodPost, localRuntimeCommandPath + "?action=detach", nil},
		{"empty_query", http.MethodPost, localRuntimeCommandPath + "?", nil},
		{"escaped_path", http.MethodPost, "/api/runtime/v1/%63ommand", nil},
		{"raw_path", http.MethodPost, localRuntimeCommandPath, func(r *http.Request) { r.URL.RawPath = localRuntimeCommandPath }},
		{"absolute_target", http.MethodPost, "http://127.0.0.1:43880" + localRuntimeCommandPath, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := authorityRequest(tt.method, tt.path, s.Token)
			if tt.change != nil {
				tt.change(r)
			}
			if f.a.authorized(r) || f.a.detach(r) || len(f.a.sessions) != 1 {
				t.Fatal("command authority escaped its canonical route or invalid detach changed state")
			}
		})
	}
	calls := 0
	guarded := localIngressWithAuthority(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }), ingressTestPort, f.a.authorized)
	for _, path := range []string{"/api/state", "/api/chat/send", localRuntimeCommandPath + "?action=detach", localRuntimeCommandPath + "?"} {
		method := http.MethodPost
		if path == "/api/state" {
			method = http.MethodGet
		}
		w := httptest.NewRecorder()
		guarded.ServeHTTP(w, authorityRequest(method, path, s.Token))
		if w.Code != http.StatusUnauthorized || calls != 0 {
			t.Fatal("scoped command session reached an unrelated provider", w.Code)
		}
	}
	w := httptest.NewRecorder()
	guarded.ServeHTTP(w, authorityRequest(http.MethodPost, localRuntimeCommandPath, s.Token))
	if w.Code != http.StatusNoContent || calls != 1 {
		t.Fatal("canonical command request failed ingress", w.Code)
	}
}

func TestLocalCommandDetachOnlyRemovesAuthenticatedCaller(t *testing.T) {
	f := newLocalAuthorityFixture()
	a, b := f.commandSession(t), f.commandSession(t)
	browser := f.session(t)
	tests := []struct {
		name   string
		token  string
		change func(*http.Request)
	}{
		{"missing", "", nil},
		{"forged", strings.Repeat("f", 64), nil},
		{"browser", browser.Token, nil},
		{"duplicate", a.Token, func(r *http.Request) { r.Header.Add(localSessionHeader, a.Token) }},
		{"comma_joined", a.Token, func(r *http.Request) { r.Header.Set(localSessionHeader, a.Token+", "+b.Token) }},
		{"wrong_host", a.Token, func(r *http.Request) { r.Host = "localhost:43880" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := authorityRequest(http.MethodPost, localRuntimeCommandPath, tt.token)
			if tt.change != nil {
				tt.change(r)
			}
			if f.a.detach(r) || len(f.a.sessions) != 3 {
				t.Fatal("unauthenticated or wrong-purpose detach removed a session")
			}
		})
	}
	r := authorityRequest(http.MethodPost, localRuntimeCommandPath, a.Token)
	r.Body = io.NopCloser(strings.NewReader(`{"token":"` + b.Token + `"}`))
	if !f.a.detach(r) || f.a.detach(r) || len(f.a.sessions) != 2 {
		t.Fatal("authenticated caller was not detached exactly once")
	}
	if f.a.authorized(r) || !f.a.authorized(authorityRequest(http.MethodPost, localRuntimeCommandPath, b.Token)) || !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", browser.Token)) {
		t.Fatal("detach removed another command client or browser session")
	}
}

func TestLocalCommandDetachAvoidsSequentialSessionCapacityExhaustion(t *testing.T) {
	f := newLocalAuthorityFixture()
	for i := 0; i < 128; i++ {
		s := f.commandSession(t)
		r := authorityRequest(http.MethodPost, localRuntimeCommandPath, s.Token)
		if len(f.a.sessions) != 1 || !f.a.authorized(r) || !f.a.detach(r) || len(f.a.sessions) != 0 || len(f.a.tickets) != 0 {
			t.Fatal("sequential command retained bootstrap or session authority", i)
		}
	}
}
