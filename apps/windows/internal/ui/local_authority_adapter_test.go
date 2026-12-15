package ui

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/runtime/localauthority"
)

func TestLocalAuthorityAdapterPreservesWireValuesAndSingleOwner(t *testing.T) {
	f := newLocalAuthorityFixture()
	hs := f.server()
	owner := hs.localAuthority()
	if owner != f.a || hs.localAuthority() != owner {
		t.Fatal("server constructed a replacement authority")
	}
	bootstrap := owner.bootstrap()
	if bootstrap.Version != 1 || !bootstrap.Available || bootstrap.Reason != "" || bootstrap.Origin != "http://127.0.0.1:43880" || !bootstrap.ExpiresAt.Equal(f.at.Add(localTicketLifetime)) {
		t.Fatal("neutral ticket was not mapped to the existing bootstrap envelope")
	}
	data, err := json.Marshal(bootstrap)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil || len(fields) != 5 {
		t.Fatal("bootstrap wire field set changed")
	}
	for _, name := range []string{"version", "available", "origin", "ticket", "expires_at"} {
		if fields[name] == nil {
			t.Fatal("missing legacy bootstrap field", name)
		}
	}
	session, err := owner.exchangeForPurpose(bootstrap.Ticket, bootstrap.Origin, localCommandSessionPurpose)
	if err != nil || session.Version != 1 || session.Token == bootstrap.Ticket || !session.ExpiresAt.Equal(f.at.Add(localCommandSessionLifetime)) {
		t.Fatal("neutral session was not mapped to the existing command session", err)
	}
	if _, err := owner.exchange(bootstrap.Ticket, bootstrap.Origin); err == nil {
		t.Fatal("transport adaptation made a consumed ticket reusable")
	}
	if !hs.localAuthority().authorized(authorityRequest(http.MethodPost, localRuntimeCommandPath, session.Token)) {
		t.Fatal("mapped credential did not reach the same issuing owner")
	}
	candidate := strings.Repeat("a", 64)
	key, valid := localTokenKey(candidate)
	if !valid || key != sha256.Sum256([]byte(candidate)) || !validSignalToken(candidate) {
		t.Fatal("shared audio/signaling token format or digest changed")
	}
	generated := randomLocalToken()
	if _, valid := localTokenKey(generated); !valid {
		t.Fatal("default opaque token generation lost its canonical format")
	}
	if hs.localAuthority().authorized(authorityRequest(http.MethodPost, localRuntimeCommandPath, candidate)) {
		t.Fatal("a valid unissued opaque token became session authority")
	}
}

func TestLocalAuthorityAdapterFailureRetainsExistingUnavailableEnvelope(t *testing.T) {
	for _, scenario := range []struct {
		name string
		port int
	}{{"invalid port", 0}, {"entropy failure", 43880}} {
		t.Run(scenario.name, func(t *testing.T) {
			calls := 0
			authority := &localAuthority{owner: localauthority.NewWithDependencies(scenario.port, localauthority.Dependencies{
				Now:   func() time.Time { return time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC) },
				Token: func() string { calls++; return "" },
			})}
			got := authority.bootstrap()
			want := audioipc.UIBootstrap{Version: 1, Reason: "Local bootstrap is unavailable; reopen the app from its trusted launcher."}
			if got != want {
				t.Fatal("failed ticket mapping exposed values or changed the legacy reason")
			}
			if scenario.port == 0 && calls != 0 || scenario.port != 0 && calls != 3 {
				t.Fatal("adapter retried issuance or changed the core's entropy budget")
			}
		})
	}
}

func TestLocalAuthorityAdapterKeepsTransportIngressSeparate(t *testing.T) {
	for _, scenario := range []string{"foreign origin", "remote address", "proxy header"} {
		t.Run(scenario, func(t *testing.T) {
			f := newLocalAuthorityFixture()
			session := f.session(t)
			calls := 0
			guarded := localIngressWithAuthority(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.WriteHeader(http.StatusNoContent)
			}), ingressTestPort, f.a.authorized)
			r := authorityRequest(http.MethodGet, "/api/state", session.Token)
			switch scenario {
			case "foreign origin":
				r.Header.Set("Origin", "https://attacker.example")
			case "remote address":
				r.RemoteAddr = "192.0.2.1:12345"
			case "proxy header":
				r.Header.Set("Forwarded", "for=127.0.0.1")
			}
			w := httptest.NewRecorder()
			guarded.ServeHTTP(w, r)
			if w.Code != http.StatusForbidden || calls != 0 {
				t.Fatal("session ownership was confused with transport ingress authority")
			}
			if !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", session.Token)) {
				t.Fatal("rejected ingress invalidated an independent valid credential")
			}
		})
	}
}
