package ui

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/internal/audioipc"
)

const localSessionHeader = "X-NearMitra-Session"
const localTicketLifetime = 30 * time.Second
const localSessionLifetime = 8 * time.Hour
const localCommandSessionLifetime = 30 * time.Second
const localAuthorityCapacity = 64
const localRuntimeCommandPath = "/api/runtime/v1/command"
const localCommandSessionPurpose = "command"

type localSessionState struct {
	expiresAt time.Time
	purpose   string
}

// Per-process local-client authority, not a peer identity or resource grant.
// Opaque tokens are delivered only by the launcher/current-user IPC. Plain
// loopback requests and the embedded index cannot issue bootstrap tickets.
type localAuthority struct {
	mu       sync.Mutex
	now      func() time.Time
	token    func() string
	origin   string
	tickets  map[[32]byte]time.Time
	sessions map[[32]byte]localSessionState
}

func newLocalAuthority(port int) *localAuthority {
	origin := ""
	if port > 0 && port <= 65535 {
		origin = "http://127.0.0.1:" + strconv.Itoa(port)
	}
	return &localAuthority{
		now: time.Now, token: randomLocalToken, origin: origin,
		tickets: make(map[[32]byte]time.Time), sessions: make(map[[32]byte]localSessionState),
	}
}

func randomLocalToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}

func localTokenKey(token string) ([32]byte, bool) {
	if len(token) != 64 {
		return [32]byte{}, false
	}
	for _, c := range token {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return [32]byte{}, false
		}
	}
	return sha256.Sum256([]byte(token)), true
}

func (a *localAuthority) purgeLocked() {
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

func (a *localAuthority) uniqueTokenLocked(exclude [32]byte) (string, [32]byte) {
	for i := 0; i < 3; i++ {
		token := a.token()
		key, valid := localTokenKey(token)
		_, ticketExists := a.tickets[key]
		_, sessionExists := a.sessions[key]
		if valid && key != exclude && !ticketExists && !sessionExists {
			return token, key
		}
	}
	return "", [32]byte{}
}

func (a *localAuthority) bootstrap() audioipc.UIBootstrap {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeLocked()
	unavailable := audioipc.UIBootstrap{Version: 1, Reason: "Local bootstrap is unavailable; reopen the app from its trusted launcher."}
	if a.origin == "" || len(a.tickets) >= localAuthorityCapacity || len(a.sessions) >= localAuthorityCapacity {
		return unavailable
	}
	token, key := a.uniqueTokenLocked([32]byte{})
	if token == "" {
		return unavailable
	}
	expires := a.now().Add(localTicketLifetime)
	a.tickets[key] = expires
	return audioipc.UIBootstrap{Version: 1, Available: true, Origin: a.origin, Ticket: token, ExpiresAt: expires}
}

type localSession struct {
	Version   int       `json:"version"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (a *localAuthority) exchange(ticket, origin string) (localSession, error) {
	return a.exchangeForPurpose(ticket, origin, "")
}

func (a *localAuthority) exchangeForPurpose(ticket, origin, purpose string) (localSession, error) {
	if purpose != "" && purpose != localCommandSessionPurpose {
		return localSession{}, errors.New("Invalid local session purpose")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeLocked()
	key, valid := localTokenKey(ticket)
	_, exists := a.tickets[key]
	if !valid || !exists || origin != a.origin || a.origin == "" {
		return localSession{}, errors.New("Local bootstrap ticket is invalid, expired or already consumed; reopen the app from its trusted launcher")
	}
	delete(a.tickets, key) // One attempt consumes the ticket, including entropy/capacity failure.
	if len(a.sessions) >= localAuthorityCapacity {
		return localSession{}, errors.New("Local session capacity reached; close unused clients and restart when safe")
	}
	token, sessionKey := a.uniqueTokenLocked(key)
	if token == "" {
		return localSession{}, errors.New("Local session could not be created")
	}
	lifetime := localSessionLifetime
	if purpose == localCommandSessionPurpose {
		lifetime = localCommandSessionLifetime
	}
	expires := a.now().Add(lifetime)
	a.sessions[sessionKey] = localSessionState{expiresAt: expires, purpose: purpose}
	return localSession{Version: 1, Token: token, ExpiresAt: expires}, nil
}

func (a *localAuthority) requestSessionKey(r *http.Request) ([32]byte, bool) {
	values := r.Header.Values(localSessionHeader)
	if len(values) != 1 || a.origin == "" || "http://"+r.Host != a.origin {
		return [32]byte{}, false
	}
	return localTokenKey(values[0])
}

func localCommandRequest(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == localRuntimeCommandPath &&
		r.URL.RawPath == "" && r.URL.RawQuery == "" && !r.URL.ForceQuery &&
		!r.URL.IsAbs() && r.URL.Host == "" && r.URL.User == nil
}

func (a *localAuthority) authorized(r *http.Request) bool {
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
	case localCommandSessionPurpose:
		return localCommandRequest(r)
	default:
		return false
	}
}

// Detach only the command session carried by this authenticated request.
// The request body cannot select another session to remove.
func (a *localAuthority) detach(r *http.Request) bool {
	if !localCommandRequest(r) {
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
	if !exists || session.purpose != localCommandSessionPurpose {
		return false
	}
	delete(a.sessions, key)
	return true
}

func (hs *HTTPServer) localAuthority() *localAuthority {
	hs.localAuthorityOnce.Do(func() { hs.localAccess = newLocalAuthority(hs.port) })
	return hs.localAccess
}

// BootstrapURL is available to the local launcher only. No HTTP endpoint or
// existing read-only MCP snapshot calls it. Tickets never belong in logs.
func (hs *HTTPServer) bootstrapURL() (string, error) {
	b := hs.localAuthority().bootstrap()
	return localBootstrapURL(b)
}

func localBootstrapURL(b audioipc.UIBootstrap) (string, error) {
	if !b.Available || b.Version != 1 {
		return "", errors.New("Authenticated local bootstrap unavailable; reopen from the trusted NearMitra launcher")
	}
	origin, err := url.Parse(b.Origin)
	if err != nil {
		return "", errors.New("Invalid local bootstrap response")
	}
	port, err := strconv.Atoi(origin.Port())
	now := time.Now()
	if _, valid := localTokenKey(b.Ticket); !valid || err != nil || port < 1 || port > 65535 ||
		b.Origin != "http://127.0.0.1:"+strconv.Itoa(port) ||
		!b.ExpiresAt.After(now) || b.ExpiresAt.After(now.Add(time.Minute)) || b.Reason != "" {
		return "", errors.New("Invalid local bootstrap response")
	}
	return b.Origin + "/#nm_bootstrap=" + b.Ticket, nil
}

// ExistingAppURL verifies the same-user pipe owner before a second process
// opens a browser. A listener on the usual TCP port alone is not the app.
func ExistingAppURL(ctx context.Context) (string, error) {
	return localBootstrapURL(audioipc.ReadUIBootstrap(ctx))
}

type localSessionRequest struct {
	Ticket  string
	Purpose string
}

func (input *localSessionRequest) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	opening, err := d.Token()
	if err != nil {
		return err
	}
	// Preserve the existing null-body behavior: it reaches ticket validation.
	if opening == nil {
		return nil
	}
	if opening != json.Delim('{') {
		return errors.New("Invalid local bootstrap request")
	}
	purposeSeen := false
	for d.More() {
		field, err := d.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return err
		}
		name, ok := field.(string)
		if !ok {
			return errors.New("Invalid local bootstrap request")
		}
		switch {
		case name == "purpose":
			if purposeSeen || len(value) == 0 || value[0] != '"' || json.Unmarshal(value, &input.Purpose) != nil || input.Purpose != localCommandSessionPurpose {
				return errors.New("Invalid local session purpose")
			}
			purposeSeen = true
		case strings.EqualFold(name, "ticket"):
			if err := json.Unmarshal(value, &input.Ticket); err != nil {
				return err
			}
		default:
			return errors.New("Invalid local bootstrap request field")
		}
	}
	_, err = d.Token()
	return err
}

func (hs *HTTPServer) handleLocalSession(w http.ResponseWriter, r *http.Request) {
	var input localSessionRequest
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil {
		http.Error(w, "Invalid local bootstrap request", http.StatusBadRequest)
		return
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		http.Error(w, "Expected one local bootstrap request", http.StatusBadRequest)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	session, err := hs.localAuthority().exchangeForPurpose(input.Ticket, "http://"+r.Host, input.Purpose)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	agentJSON(w, http.StatusOK, session)
}
