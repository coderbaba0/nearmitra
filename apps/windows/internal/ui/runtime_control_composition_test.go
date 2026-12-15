//go:build windows

package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/protocols/runtimeapi"
)

type runtimeControlCountedBody struct {
	reader io.Reader
	reads  int
}

func (b *runtimeControlCountedBody) Read(p []byte) (int, error) {
	b.reads++
	return b.reader.Read(p)
}

func TestRuntimeControlCompositionAuthorizationBeforeLazyOwners(t *testing.T) {
	for _, scenario := range []string{"absent", "expired", "different host"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("APPDATA", t.TempDir())
			f := newLocalAuthorityFixture()
			hs := f.server()
			hs.resourceMode = true
			session := runtimeCommandSession(t, f, localCommandSessionPurpose)
			credential := session.Token
			switch scenario {
			case "absent":
				credential = ""
			case "expired":
				f.at = session.ExpiresAt // The exact expiry instant is no longer authorized.
			}
			data, err := json.Marshal(runtimeCommandRequest(901, "shutdown", nil))
			if err != nil {
				t.Fatal(err)
			}
			body := &runtimeControlCountedBody{reader: bytes.NewReader(data)}
			r := ingressRequest(http.MethodPost, runtimeapi.CommandPath, body)
			r.Header.Set(localSessionHeader, credential)
			if scenario == "different host" {
				r.Host = "127.0.0.1:43881"
			}
			var stops atomic.Int32
			hs.runtimeShutdown = func() { stops.Add(1) }
			w := httptest.NewRecorder()
			hs.handleRuntimeCommand(w, r)
			var response runtimeapi.Response
			if json.Unmarshal(w.Body.Bytes(), &response) != nil || w.Code != http.StatusUnauthorized || response.Status != "unauthorized" || response.Mode != "headless" {
				t.Fatal("the existing authority was bypassed")
			}
			if body.reads != 0 || stops.Load() != 0 || hs.extensionManager != nil || hs.workspace != nil || hs.runtimeCommands != nil {
				t.Fatal("authorization failure read the body or initialized a downstream owner")
			}
			if strings.Contains(w.Body.String(), session.Token) {
				t.Fatal("authorization failure exposed its synthetic credential")
			}
		})
	}
}

func TestRuntimeControlCompositionCancelledRequestHasNoDispatch(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	f := newLocalAuthorityFixture()
	hs := f.server()
	session := runtimeCommandSession(t, f, localCommandSessionPurpose)
	data, err := json.Marshal(runtimeCommandRequest(902, "shutdown", nil))
	if err != nil {
		t.Fatal(err)
	}
	r := ingressRequest(http.MethodPost, runtimeapi.CommandPath, bytes.NewReader(data))
	r.Header.Set(localSessionHeader, session.Token)
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	r = r.WithContext(ctx)
	var stops atomic.Int32
	hs.runtimeShutdown = func() { stops.Add(1) }
	w := httptest.NewRecorder()
	hs.handleRuntimeCommand(w, r)
	if w.Body.Len() != 0 || stops.Load() != 0 || hs.extensionManager != nil || hs.workspace != nil || hs.runtimeCommands != nil {
		t.Fatal("a cancelled command acquired dispatch state or claimed a result")
	}
}

func TestRuntimeControlCompositionPreservesBrowserAndCommandScopes(t *testing.T) {
	hs, f, preferences, access := runtimeCommandFixture(t)
	browser := runtimeCommandSession(t, f, "")
	if w, reply := runtimeCommandCall(t, hs, browser.Token, runtimeCommandRequest(904, "status", nil)); w.Code != http.StatusOK || reply.Status != "ok" {
		t.Fatal("extraction changed the existing browser session's command access")
	}
	if w, reply := runtimeCommandCall(t, hs, browser.Token, runtimeCommandRequest(905, "detach", nil)); w.Code != http.StatusUnauthorized || reply.Status != "unauthorized" {
		t.Fatal("command detach accepted a browser-purpose session")
	}
	if !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", browser.Token)) {
		t.Fatal("failed detach removed browser access")
	}
	command := runtimeCommandSession(t, f, localCommandSessionPurpose)
	if f.a.authorized(authorityRequest(http.MethodGet, "/api/state", command.Token)) {
		t.Fatal("command-purpose token escaped its existing route scope")
	}
	if hs.runtimeCommands != nil || preferences.reads != 1 || access.reads != 1 || preferences.writes+access.writes != 0 {
		t.Fatal("scope checks consumed mutation IDs or changed saved settings")
	}
}

func TestRuntimeControlCompositionConcurrentReplayUsesOneFence(t *testing.T) {
	hs, f, preferences, access := runtimeCommandFixture(t)
	existingManager := hs.extensionManager
	session := runtimeCommandSession(t, f, localCommandSessionPurpose)
	data, err := json.Marshal(runtimeCommandRequest(903, "shutdown", nil))
	if err != nil {
		t.Fatal(err)
	}
	var stops atomic.Int32
	hs.runtimeShutdown = func() { stops.Add(1) }
	type outcome struct {
		code   int
		status string
	}
	outcomes := make(chan outcome, 16)
	var callers sync.WaitGroup
	for i := 0; i < cap(outcomes); i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			r := ingressRequest(http.MethodPost, runtimeapi.CommandPath, bytes.NewReader(data))
			r.Header.Set(localSessionHeader, session.Token)
			w := httptest.NewRecorder()
			hs.handleRuntimeCommand(w, r)
			var response runtimeapi.Response
			if json.Unmarshal(w.Body.Bytes(), &response) != nil {
				outcomes <- outcome{code: w.Code, status: "invalid JSON"}
				return
			}
			outcomes <- outcome{code: w.Code, status: response.Status}
		}()
	}
	callers.Wait()
	close(outcomes)
	accepted, duplicate := 0, 0
	for result := range outcomes {
		switch {
		case result.code == http.StatusOK && result.status == "shutdown_requested":
			accepted++
		case result.code == http.StatusConflict && result.status == "duplicate_request":
			duplicate++
		default:
			t.Fatal("unexpected concurrent command result", result)
		}
	}
	if accepted != 1 || duplicate != 15 || stops.Load() != 1 || hs.runtimeCommands == nil || hs.commandService() != hs.runtimeCommands {
		t.Fatal("concurrent requests acquired different fences or repeated shutdown")
	}
	if hs.extensionManager != existingManager || hs.workspace != nil || preferences.reads != 1 || access.reads != 1 || preferences.writes+access.writes != 0 {
		t.Fatal("command delegation replaced a resource owner or changed saved stores")
	}
}
