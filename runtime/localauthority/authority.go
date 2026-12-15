// Package localauthority owns the existing per-process local-client tickets
// and sessions. It is not a peer identity or resource permission authority.
package localauthority

import (
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const SessionHeader = "X-NearMitra-Session"
const TicketLifetime = 30 * time.Second
const SessionLifetime = 8 * time.Hour
const CommandSessionLifetime = 30 * time.Second
const Capacity = 64
const CommandPath = "/api/runtime/v1/command"
const CommandPurpose = "command"

// Ticket and Session are internal values, separate from HTTP and IPC envelopes.
type Ticket struct {
	Origin    string
	Value     string
	ExpiresAt time.Time
}

type Session struct {
	Value     string
	ExpiresAt time.Time
}

// Dependencies supplies only the existing clock and token-generation seams.
// Construction copies these functions; session policy is not configurable.
type Dependencies struct {
	Now   func() time.Time
	Token func() string
}

type sessionState struct {
	expiresAt time.Time
	purpose   string
}

type Authority struct {
	mu       sync.Mutex
	now      func() time.Time
	token    func() string
	origin   string
	tickets  map[[32]byte]time.Time
	sessions map[[32]byte]sessionState
}

func New(port int) *Authority { return NewWithDependencies(port, Dependencies{}) }

func NewWithDependencies(port int, dependencies Dependencies) *Authority {
	origin := ""
	if port > 0 && port <= 65535 {
		origin = "http://127.0.0.1:" + strconv.Itoa(port)
	}
	if dependencies.Now == nil {
		dependencies.Now = time.Now
	}
	if dependencies.Token == nil {
		dependencies.Token = RandomToken
	}
	return &Authority{
		now: dependencies.Now, token: dependencies.Token, origin: origin,
		tickets: make(map[[32]byte]time.Time), sessions: make(map[[32]byte]sessionState),
	}
}

func (a *Authority) purgeLocked() {
	now := a.now()
	for key, until := range a.tickets {
		if !now.Before(until) {
			delete(a.tickets, key)
		}
	}
	for key, session := range a.sessions {
		if !now.Before(session.expiresAt) {
			delete(a.sessions, key)
		}
	}
}

func (a *Authority) uniqueTokenLocked(exclude [32]byte) (string, [32]byte) {
	for i := 0; i < 3; i++ {
		token := a.token()
		key, valid := TokenKey(token)
		_, ticketExists := a.tickets[key]
		_, sessionExists := a.sessions[key]
		if valid && key != exclude && !ticketExists && !sessionExists {
			return token, key
		}
	}
	return "", [32]byte{}
}

// IssueTicket is called only by existing trusted launcher/current-user IPC
// bindings. Merely visiting a loopback HTTP address does not issue a ticket.
func (a *Authority) IssueTicket() (Ticket, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeLocked()
	if a.origin == "" || len(a.tickets) >= Capacity || len(a.sessions) >= Capacity {
		return Ticket{}, false
	}
	token, key := a.uniqueTokenLocked([32]byte{})
	if token == "" {
		return Ticket{}, false
	}
	expires := a.now().Add(TicketLifetime)
	a.tickets[key] = expires
	return Ticket{Origin: a.origin, Value: token, ExpiresAt: expires}, true
}

func (a *Authority) ExchangeForPurpose(ticket, origin, purpose string) (Session, error) {
	if purpose != "" && purpose != CommandPurpose {
		return Session{}, errors.New("Invalid local session purpose")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeLocked()
	key, valid := TokenKey(ticket)
	_, exists := a.tickets[key]
	if !valid || !exists || origin != a.origin || a.origin == "" {
		return Session{}, errors.New("Local bootstrap ticket is invalid, expired or already consumed; reopen the app from its trusted launcher")
	}
	delete(a.tickets, key) // One eligible attempt consumes the ticket, including entropy/capacity failure.
	if len(a.sessions) >= Capacity {
		return Session{}, errors.New("Local session capacity reached; close unused clients and restart when safe")
	}
	token, sessionKey := a.uniqueTokenLocked(key)
	if token == "" {
		return Session{}, errors.New("Local session could not be created")
	}
	lifetime := SessionLifetime
	if purpose == CommandPurpose {
		lifetime = CommandSessionLifetime
	}
	expires := a.now().Add(lifetime)
	a.sessions[sessionKey] = sessionState{expiresAt: expires, purpose: purpose}
	return Session{Value: token, ExpiresAt: expires}, nil
}

func (a *Authority) requestSessionKey(r *http.Request) ([32]byte, bool) {
	values := r.Header.Values(SessionHeader)
	if len(values) != 1 || a.origin == "" || "http://"+r.Host != a.origin {
		return [32]byte{}, false
	}
	return TokenKey(values[0])
}

func commandRequest(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == CommandPath &&
		r.URL.RawPath == "" && r.URL.RawQuery == "" && !r.URL.ForceQuery &&
		!r.URL.IsAbs() && r.URL.Host == "" && r.URL.User == nil
}

func (a *Authority) Authorized(r *http.Request) bool {
	key, valid := a.requestSessionKey(r)
	if !valid {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeLocked()
	session, exists := a.sessions[key]
	if !exists {
		return false
	}
	switch session.purpose {
	case "":
		return true
	case CommandPurpose:
		return commandRequest(r)
	default:
		return false
	}
}

// Detach removes only the command session on this authenticated request. A
// request body cannot select another client's command or browser session.
func (a *Authority) Detach(r *http.Request) bool {
	if !commandRequest(r) {
		return false
	}
	key, valid := a.requestSessionKey(r)
	if !valid {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeLocked()
	session, exists := a.sessions[key]
	if !exists || session.purpose != CommandPurpose {
		return false
	}
	delete(a.sessions, key)
	return true
}
