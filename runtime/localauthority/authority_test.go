package localauthority

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testPort = 43880
const invalidTicketError = "Local bootstrap ticket is invalid, expired or already consumed; reopen the app from its trusted launcher"

type authorityFixture struct {
	a        *Authority
	at       time.Time
	n        uint64
	calls    int
	override *string
}

func newAuthorityFixture() *authorityFixture {
	f := &authorityFixture{at: time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)}
	f.a = NewWithDependencies(testPort, Dependencies{
		Now: func() time.Time { return f.at },
		Token: func() string {
			f.calls++
			if f.override != nil {
				return *f.override
			}
			f.n++
			return fmt.Sprintf("%064x", f.n)
		},
	})
	return f
}

func (f *authorityFixture) ticket(t *testing.T) Ticket {
	t.Helper()
	ticket, ok := f.a.IssueTicket()
	if !ok {
		t.Fatal("fixture ticket unavailable")
	}
	return ticket
}

func (f *authorityFixture) session(t *testing.T, purpose string) Session {
	t.Helper()
	ticket := f.ticket(t)
	session, err := f.a.ExchangeForPurpose(ticket.Value, ticket.Origin, purpose)
	if err != nil {
		t.Fatal("fixture exchange failed", err)
	}
	return session
}

func authorityRequest(method, target, credential string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	r.Host = "127.0.0.1:43880"
	if credential != "" {
		r.Header.Set(SessionHeader, credential)
	}
	return r
}

func requireError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Fatalf("wrong static failure: got %v, want %q", err, want)
	}
}

func TestAuthorityExchangesOneUseTicketsAndStoresOnlyDigests(t *testing.T) {
	f := newAuthorityFixture()
	b := f.ticket(t)
	if b.Origin != "http://127.0.0.1:43880" || !b.ExpiresAt.Equal(f.at.Add(30*time.Second)) {
		t.Fatal("ticket origin or thirty-second lifetime changed")
	}
	if _, ok := f.a.tickets[sha256.Sum256([]byte(b.Value))]; !ok || len(f.a.tickets) != 1 {
		t.Fatal("ticket was not retained by digest")
	}
	_, err := f.a.ExchangeForPurpose(b.Value, "http://127.0.0.1:43881", "")
	requireError(t, err, invalidTicketError)
	if len(f.a.tickets) != 1 || len(f.a.sessions) != 0 {
		t.Fatal("wrong origin consumed a ticket or created a session")
	}
	s, err := f.a.ExchangeForPurpose(b.Value, b.Origin, "")
	if err != nil || s.Value == b.Value || !s.ExpiresAt.Equal(f.at.Add(8*time.Hour)) {
		t.Fatal("valid ticket did not yield a distinct bounded browser session", err)
	}
	if len(f.a.tickets) != 0 || len(f.a.sessions) != 1 {
		t.Fatal("exchange did not consume exactly one ticket")
	}
	if _, ok := f.a.sessions[sha256.Sum256([]byte(s.Value))]; !ok {
		t.Fatal("session was not retained by digest")
	}
	_, err = f.a.ExchangeForPurpose(b.Value, b.Origin, "")
	requireError(t, err, invalidTicketError)
	if !f.a.Authorized(authorityRequest(http.MethodGet, "/api/state", s.Value)) || f.a.Authorized(authorityRequest(http.MethodGet, "/api/state", b.Value)) || len(f.a.sessions) != 1 {
		t.Fatal("ticket replay or ticket/session interchange was accepted")
	}
}

func TestAuthorityFailsClosedForEntropyFailureAndDuplicateTokens(t *testing.T) {
	for _, token := range []string{"", "short", strings.Repeat("A", 64), strings.Repeat("g", 64)} {
		f := newAuthorityFixture()
		f.override = &token
		if ticket, ok := f.a.IssueTicket(); ok || ticket != (Ticket{}) || f.calls != 3 || len(f.a.tickets) != 0 {
			t.Fatal("invalid entropy authorized a ticket or exceeded three attempts")
		}
	}
	f := newAuthorityFixture()
	b := f.ticket(t)
	f.override = &b.Value
	f.calls = 0
	if duplicate, ok := f.a.IssueTicket(); ok || duplicate != (Ticket{}) || len(f.a.tickets) != 1 || f.calls != 3 {
		t.Fatal("duplicate entropy overwrote a ticket or changed the retry bound")
	}
	f.calls = 0
	s, err := f.a.ExchangeForPurpose(b.Value, b.Origin, "")
	requireError(t, err, "Local session could not be created")
	if s != (Session{}) || len(f.a.tickets) != 0 || len(f.a.sessions) != 0 || f.calls != 3 {
		t.Fatal("exchange reused its own ticket or retained failed authority")
	}
	f.override = nil
	_, err = f.a.ExchangeForPurpose(b.Value, b.Origin, "")
	requireError(t, err, invalidTicketError)
	for _, port := range []int{0, -1, 65536} {
		if ticket, ok := New(port).IssueTicket(); ok || ticket != (Ticket{}) {
			t.Fatal("invalid configured port issued a ticket", port)
		}
	}
	f = newAuthorityFixture()
	s = f.session(t, "")
	f.override = &s.Value
	f.calls = 0
	if _, ok := f.a.IssueTicket(); ok || f.calls != 3 || len(f.a.sessions) != 1 || len(f.a.tickets) != 0 {
		t.Fatal("an existing session token was reused as a ticket")
	}
}

func TestAuthorityConcurrentTicketExchangeSucceedsOnce(t *testing.T) {
	f := newAuthorityFixture()
	b := f.ticket(t)
	var successful atomic.Uint32
	var workers sync.WaitGroup
	for i := 0; i < 32; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if _, err := f.a.ExchangeForPurpose(b.Value, b.Origin, ""); err == nil {
				successful.Add(1)
			}
		}()
	}
	workers.Wait()
	if successful.Load() != 1 || len(f.a.sessions) != 1 || len(f.a.tickets) != 0 {
		t.Fatal("concurrent ticket replay created duplicate sessions", successful.Load())
	}
}

func TestAuthorityRejectsWrongScopeAndAmbiguousCredentials(t *testing.T) {
	f := newAuthorityFixture()
	s := f.session(t, "")
	for _, testCase := range []struct {
		name   string
		change func(*http.Request)
	}{
		{"missing", func(r *http.Request) { r.Header.Del(SessionHeader) }},
		{"wrong", func(r *http.Request) { r.Header.Set(SessionHeader, strings.Repeat("f", 64)) }},
		{"short", func(r *http.Request) { r.Header.Set(SessionHeader, "short") }},
		{"uppercase", func(r *http.Request) { r.Header.Set(SessionHeader, "A"+s.Value[1:]) }},
		{"comma-joined", func(r *http.Request) { r.Header.Set(SessionHeader, s.Value+", "+s.Value) }},
		{"duplicate", func(r *http.Request) { r.Header.Add(SessionHeader, s.Value) }},
		{"wrong-host", func(r *http.Request) { r.Host = "attacker.example:43880" }},
		{"loopback-alias", func(r *http.Request) { r.Host = "localhost:43880" }},
		{"different-port", func(r *http.Request) { r.Host = "127.0.0.1:43881" }},
		{"cookie-only", func(r *http.Request) { r.Header.Del(SessionHeader); r.Header.Set("Cookie", SessionHeader+"="+s.Value) }},
		{"query-only", func(r *http.Request) { r.Header.Del(SessionHeader); r.URL.RawQuery = "token=" + s.Value }},
		{"action-header-only", func(r *http.Request) {
			r.Header.Del(SessionHeader)
			r.Header.Set("X-NearMitra-Workspace", "user-action")
		}},
		{"other-auth-header", func(r *http.Request) { r.Header.Del(SessionHeader); r.Header.Set("Authorization", "Bearer "+s.Value) }},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			r := authorityRequest(http.MethodGet, "/api/state", s.Value)
			testCase.change(r)
			if f.a.Authorized(r) {
				t.Fatal("wrong scope or ambiguous credential authorized a request")
			}
		})
	}
	if !f.a.Authorized(authorityRequest(http.MethodGet, "/api/state", s.Value)) {
		t.Fatal("failed credential attempts invalidated an independent valid session")
	}
}

func TestAuthorityExpiryRestartAndCapacityPurge(t *testing.T) {
	t.Run("ticket-expiry", func(t *testing.T) {
		f := newAuthorityFixture()
		b := f.ticket(t)
		f.at = b.ExpiresAt
		_, err := f.a.ExchangeForPurpose(b.Value, b.Origin, "")
		requireError(t, err, invalidTicketError)
		if len(f.a.sessions) != 0 || len(f.a.tickets) != 0 {
			t.Fatal("ticket survived its exact expiration boundary")
		}
	})
	t.Run("nonrenewing-session-and-restart", func(t *testing.T) {
		f := newAuthorityFixture()
		s := f.session(t, "")
		f.at = f.at.Add(7 * time.Hour)
		if !f.a.Authorized(authorityRequest(http.MethodGet, "/api/state", s.Value)) || !f.a.sessions[sha256.Sum256([]byte(s.Value))].expiresAt.Equal(s.ExpiresAt) {
			t.Fatal("ordinary API read rejected or renewed an unexpired session")
		}
		restarted := NewWithDependencies(testPort, Dependencies{Now: func() time.Time { return f.at }})
		if restarted.Authorized(authorityRequest(http.MethodGet, "/api/state", s.Value)) {
			t.Fatal("an earlier process's session survived restart")
		}
		f.at = s.ExpiresAt
		if f.a.Authorized(authorityRequest(http.MethodGet, "/api/state", s.Value)) || len(f.a.sessions) != 0 {
			t.Fatal("session survived its exact expiration boundary")
		}
	})
	t.Run("bounded-tickets", func(t *testing.T) {
		f := newAuthorityFixture()
		for i := 0; i < Capacity; i++ {
			f.ticket(t)
		}
		if _, ok := f.a.IssueTicket(); ok || len(f.a.tickets) != 64 {
			t.Fatal("pending tickets exceeded the reviewed capacity")
		}
		f.at = f.at.Add(30 * time.Second)
		if _, ok := f.a.IssueTicket(); !ok || len(f.a.tickets) != 1 {
			t.Fatal("expired tickets were not purged before attachment")
		}
	})
	t.Run("bounded-sessions", func(t *testing.T) {
		f := newAuthorityFixture()
		for i := 0; i < Capacity; i++ {
			f.session(t, "")
		}
		if _, ok := f.a.IssueTicket(); ok || len(f.a.sessions) != 64 {
			t.Fatal("active sessions exceeded the reviewed capacity")
		}
		f.at = f.at.Add(8 * time.Hour)
		if _, ok := f.a.IssueTicket(); !ok || len(f.a.sessions) != 0 {
			t.Fatal("expired sessions were not purged before attachment")
		}
	})
}

func TestCommandSessionOneUseExpiryAndNonrenewal(t *testing.T) {
	f := newAuthorityFixture()
	b := f.ticket(t)
	s, err := f.a.ExchangeForPurpose(b.Value, b.Origin, CommandPurpose)
	if err != nil || !s.ExpiresAt.Equal(f.at.Add(30*time.Second)) {
		t.Fatal("command exchange or lifetime changed", err)
	}
	_, err = f.a.ExchangeForPurpose(b.Value, b.Origin, CommandPurpose)
	requireError(t, err, invalidTicketError)
	f.at = s.ExpiresAt.Add(-time.Nanosecond)
	stored := f.a.sessions[sha256.Sum256([]byte(s.Value))]
	if !f.a.Authorized(authorityRequest(http.MethodPost, CommandPath, s.Value)) || stored.purpose != CommandPurpose || !stored.expiresAt.Equal(s.ExpiresAt) {
		t.Fatal("command use rejected or renewed an unexpired session")
	}
	if !f.a.sessions[sha256.Sum256([]byte(s.Value))].expiresAt.Equal(s.ExpiresAt) {
		t.Fatal("command authorization renewed the expiry")
	}
	f.at = s.ExpiresAt
	r := authorityRequest(http.MethodPost, CommandPath, s.Value)
	if f.a.Authorized(r) || f.a.Detach(r) || len(f.a.sessions) != 0 {
		t.Fatal("command session survived its exact expiry boundary")
	}
}

func TestCommandSessionOnlyAuthorizesCanonicalCommandRoute(t *testing.T) {
	f := newAuthorityFixture()
	s := f.session(t, CommandPurpose)
	if !f.a.Authorized(authorityRequest(http.MethodPost, CommandPath, s.Value)) {
		t.Fatal("canonical command request rejected")
	}
	for _, testCase := range []struct {
		name, method, target string
		change               func(*http.Request)
	}{
		{"state", http.MethodGet, "/api/state", nil},
		{"mutation", http.MethodPost, "/api/chat/send", nil},
		{"bootstrap", http.MethodPost, "/api/local/session", nil},
		{"root", http.MethodGet, "/", nil},
		{"asset", http.MethodGet, "/app.js", nil},
		{"get", http.MethodGet, CommandPath, nil},
		{"head", http.MethodHead, CommandPath, nil},
		{"delete", http.MethodDelete, CommandPath, nil},
		{"trailing-slash", http.MethodPost, CommandPath + "/", nil},
		{"query", http.MethodPost, CommandPath + "?action=detach", nil},
		{"empty-query", http.MethodPost, CommandPath + "?", nil},
		{"escaped-path", http.MethodPost, "/api/runtime/v1/%63ommand", nil},
		{"raw-path", http.MethodPost, CommandPath, func(r *http.Request) { r.URL.RawPath = CommandPath }},
		{"absolute-target", http.MethodPost, "http://127.0.0.1:43880" + CommandPath, nil},
		{"url-host", http.MethodPost, CommandPath, func(r *http.Request) { r.URL.Host = "127.0.0.1:43880" }},
		{"url-user", http.MethodPost, CommandPath, func(r *http.Request) { r.URL.User = url.User("claimed") }},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			r := authorityRequest(testCase.method, testCase.target, s.Value)
			if testCase.change != nil {
				testCase.change(r)
			}
			if f.a.Authorized(r) || f.a.Detach(r) || len(f.a.sessions) != 1 {
				t.Fatal("command scope escaped its canonical target or changed state")
			}
		})
	}
	browser := f.session(t, "")
	if !f.a.Authorized(authorityRequest(http.MethodPost, CommandPath, browser.Value)) || f.a.Detach(authorityRequest(http.MethodPost, CommandPath, browser.Value)) {
		t.Fatal("existing browser command access or purpose-restricted detach changed")
	}
}

func TestCommandDetachOnlyRemovesAuthenticatedCaller(t *testing.T) {
	f := newAuthorityFixture()
	a, b, browser := f.session(t, CommandPurpose), f.session(t, CommandPurpose), f.session(t, "")
	for _, testCase := range []struct {
		name, token string
		change      func(*http.Request)
	}{
		{"missing", "", nil},
		{"forged", strings.Repeat("f", 64), nil},
		{"browser", browser.Value, nil},
		{"duplicate", a.Value, func(r *http.Request) { r.Header.Add(SessionHeader, a.Value) }},
		{"comma-joined", a.Value, func(r *http.Request) { r.Header.Set(SessionHeader, a.Value+", "+b.Value) }},
		{"wrong-host", a.Value, func(r *http.Request) { r.Host = "localhost:43880" }},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			r := authorityRequest(http.MethodPost, CommandPath, testCase.token)
			if testCase.change != nil {
				testCase.change(r)
			}
			if f.a.Detach(r) || len(f.a.sessions) != 3 {
				t.Fatal("unauthenticated or wrong-purpose detach removed a session")
			}
		})
	}
	r := authorityRequest(http.MethodPost, CommandPath, a.Value)
	r.Body = io.NopCloser(strings.NewReader(`{"token":"` + b.Value + `"}`))
	if !f.a.Detach(r) || f.a.Detach(r) || len(f.a.sessions) != 2 || f.a.Authorized(r) ||
		!f.a.Authorized(authorityRequest(http.MethodPost, CommandPath, b.Value)) || !f.a.Authorized(authorityRequest(http.MethodGet, "/api/state", browser.Value)) {
		t.Fatal("detach did not remove exactly the authenticated caller")
	}
}

func TestCommandDetachAvoidsSequentialSessionCapacityExhaustion(t *testing.T) {
	f := newAuthorityFixture()
	for i := 0; i < 128; i++ {
		s := f.session(t, CommandPurpose)
		r := authorityRequest(http.MethodPost, CommandPath, s.Value)
		if len(f.a.sessions) != 1 || !f.a.Authorized(r) || !f.a.Detach(r) || len(f.a.sessions) != 0 || len(f.a.tickets) != 0 {
			t.Fatal("sequential command retained ticket or session authority", i)
		}
	}
}

func TestAuthorityInvalidPurposeAndUnsupportedStoredPurposeFailClosed(t *testing.T) {
	for _, purpose := range []string{"browser", "Command", "admin", " command", "command\x00"} {
		f := newAuthorityFixture()
		b := f.ticket(t)
		_, err := f.a.ExchangeForPurpose(b.Value, b.Origin, purpose)
		requireError(t, err, "Invalid local session purpose")
		if len(f.a.tickets) != 1 || len(f.a.sessions) != 0 {
			t.Fatal("invalid purpose consumed a ticket or created authority")
		}
		if _, err := f.a.ExchangeForPurpose(b.Value, b.Origin, ""); err != nil {
			t.Fatal("invalid purpose prevented a later valid browser exchange", err)
		}
	}
	f := newAuthorityFixture()
	s := f.session(t, CommandPurpose)
	key := sha256.Sum256([]byte(s.Value))
	stored := f.a.sessions[key]
	stored.purpose = "unsupported"
	f.a.sessions[key] = stored
	r := authorityRequest(http.MethodPost, CommandPath, s.Value)
	if f.a.Authorized(r) || f.a.Detach(r) || len(f.a.sessions) != 1 {
		t.Fatal("unsupported stored purpose was authorized or detached")
	}
}

func TestAuthorityEligibleExchangeConsumesTicketOnCapacityOrEntropyFailure(t *testing.T) {
	t.Run("capacity-after-issue", func(t *testing.T) {
		f := newAuthorityFixture()
		held := f.ticket(t)
		for i := 0; i < Capacity; i++ {
			f.session(t, "")
		}
		if len(f.a.tickets) != 1 || len(f.a.sessions) != Capacity {
			t.Fatal("fixture failed to fill sessions while retaining the earlier ticket")
		}
		s, err := f.a.ExchangeForPurpose(held.Value, held.Origin, "")
		requireError(t, err, "Local session capacity reached; close unused clients and restart when safe")
		if s != (Session{}) || len(f.a.tickets) != 0 || len(f.a.sessions) != Capacity {
			t.Fatal("eligible capacity failure retained a reusable ticket")
		}
		_, err = f.a.ExchangeForPurpose(held.Value, held.Origin, "")
		requireError(t, err, invalidTicketError)
	})
	t.Run("entropy-after-issue", func(t *testing.T) {
		f := newAuthorityFixture()
		b := f.ticket(t)
		invalid := ""
		f.override = &invalid
		f.calls = 0
		s, err := f.a.ExchangeForPurpose(b.Value, b.Origin, CommandPurpose)
		requireError(t, err, "Local session could not be created")
		if s != (Session{}) || len(f.a.tickets) != 0 || len(f.a.sessions) != 0 || f.calls != 3 {
			t.Fatal("eligible entropy failure retained authority or changed retry bound")
		}
		f.override = nil
		_, err = f.a.ExchangeForPurpose(b.Value, b.Origin, CommandPurpose)
		requireError(t, err, invalidTicketError)
	})
}

func TestAuthorityDependenciesAndTokenHelpersPreserveFixedPolicy(t *testing.T) {
	if SessionHeader != "X-NearMitra-Session" || TicketLifetime != 30*time.Second || SessionLifetime != 8*time.Hour || CommandSessionLifetime != 30*time.Second || Capacity != 64 || CommandPath != "/api/runtime/v1/command" || CommandPurpose != "command" {
		t.Fatal("existing local authority constants changed")
	}
	at := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	dependencies := Dependencies{Now: func() time.Time { return at }, Token: func() string { return strings.Repeat("a", 64) }}
	a := NewWithDependencies(testPort, dependencies)
	dependencies.Now = func() time.Time { t.Error("constructor retained mutable dependency struct"); return time.Time{} }
	dependencies.Token = func() string { t.Error("constructor retained mutable dependency struct"); return "" }
	if ticket, ok := a.IssueTicket(); !ok || ticket.Value != strings.Repeat("a", 64) || !ticket.ExpiresAt.Equal(at.Add(TicketLifetime)) {
		t.Fatal("constructor did not copy the original dependency functions")
	}
	for _, defaults := range []Dependencies{{}, {Now: func() time.Time { return at }}, {Token: func() string { return strings.Repeat("b", 64) }}} {
		if ticket, ok := NewWithDependencies(testPort, defaults).IssueTicket(); !ok || ticket.Value == "" || ticket.Origin != "http://127.0.0.1:43880" {
			t.Fatal("nil dependencies lost their existing defaults")
		}
	}
	token := RandomToken()
	key, valid := TokenKey(token)
	if !valid || key != sha256.Sum256([]byte(token)) {
		t.Fatal("random token or digest no longer uses the canonical format")
	}
	for _, invalid := range []string{"", "short", strings.Repeat("a", 63), strings.Repeat("a", 65), strings.Repeat("A", 64), strings.Repeat("g", 64), token + ","} {
		if key, valid := TokenKey(invalid); valid || key != [32]byte{} {
			t.Fatal("malformed token produced a valid storage key")
		}
	}
}
