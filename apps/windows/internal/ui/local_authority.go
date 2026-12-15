package ui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/runtime/localapi"
	"nearmitra-windows-app/runtime/localauthority"
)

const localSessionHeader = localauthority.SessionHeader
const localTicketLifetime = localauthority.TicketLifetime
const localSessionLifetime = localauthority.SessionLifetime
const localCommandSessionLifetime = localauthority.CommandSessionLifetime
const localAuthorityCapacity = localauthority.Capacity
const localRuntimeCommandPath = localauthority.CommandPath
const localCommandSessionPurpose = localauthority.CommandPurpose

// Only transport adaptation lives here. The per-process maps and all session
// decisions belong to the one authority constructed by HTTPServer.sync.Once.
type localAuthority struct{ owner *localauthority.Authority }

func newLocalAuthority(port int) *localAuthority {
	return &localAuthority{owner: localauthority.New(port)}
}

// Shared opaque-token helpers retain the existing signaling/audio format.
// A valid shape or digest is not a session, resource grant or peer identity.
func randomLocalToken() string                    { return localauthority.RandomToken() }
func localTokenKey(token string) ([32]byte, bool) { return localauthority.TokenKey(token) }

func (a *localAuthority) bootstrap() audioipc.UIBootstrap {
	return localapi.Bootstrap(a.owner)
}

type localSession = localapi.Session

func (a *localAuthority) exchange(ticket, origin string) (localSession, error) {
	return a.exchangeForPurpose(ticket, origin, "")
}

func (a *localAuthority) exchangeForPurpose(ticket, origin, purpose string) (localSession, error) {
	session, err := a.owner.ExchangeForPurpose(ticket, origin, purpose)
	if err != nil {
		return localSession{}, err
	}
	return localSession{Version: 1, Token: session.Value, ExpiresAt: session.ExpiresAt}, nil
}

func (a *localAuthority) authorized(r *http.Request) bool { return a.owner.Authorized(r) }
func (a *localAuthority) detach(r *http.Request) bool     { return a.owner.Detach(r) }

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

type localSessionRequest = localapi.SessionRequest

func (hs *HTTPServer) handleLocalSession(w http.ResponseWriter, r *http.Request) {
	localapi.HandleSession(w, r, func() *localauthority.Authority { return hs.localAuthority().owner })
}
