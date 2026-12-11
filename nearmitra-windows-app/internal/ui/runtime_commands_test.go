//go:build windows

package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/localfile"
	"nearmitra-windows-app/internal/resource"
	"nearmitra-windows-app/internal/runtimeapi"
)

type runtimeCommandMemoryStore struct {
	reads, writes int
}

func (s *runtimeCommandMemoryStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{}, nil
}

func (s *runtimeCommandMemoryStore) Write([]byte) localfile.WriteResult {
	s.writes++
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func runtimeCommandFixture(t *testing.T) (*HTTPServer, *localAuthorityFixture, *runtimeCommandMemoryStore, *runtimeCommandMemoryStore) {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	f := newLocalAuthorityFixture()
	hs := f.server()
	hs.resourceMode = true
	preferences, access := &runtimeCommandMemoryStore{}, &runtimeCommandMemoryStore{}
	m := extensions.NewWithStores("synthetic-command-store-never-opened", func(string) localfile.Store { return preferences },
		func(string) (localfile.Store, error) { return access, nil })
	hs.extensionCenterOnce.Do(func() { hs.extensionManager = m })
	return hs, f, preferences, access
}

func runtimeCommandSession(t *testing.T, f *localAuthorityFixture, purpose string) localSession {
	t.Helper()
	bootstrap := f.a.bootstrap()
	session, err := f.a.exchangeForPurpose(bootstrap.Ticket, bootstrap.Origin, purpose)
	if !bootstrap.Available || err != nil {
		t.Fatal("cannot attach synthetic command session", err)
	}
	return session
}

func runtimeCommandRequest(id int, operation string, selection *extensions.ExternalSelection) runtimeapi.Request {
	return runtimeapi.Request{Version: 1, RequestID: fmt.Sprintf("%064x", id), Operation: operation, Selection: selection}
}

func runtimeCommandCall(t *testing.T, hs *HTTPServer, token string, request runtimeapi.Request) (*httptest.ResponseRecorder, runtimeapi.Response) {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	r := ingressRequest(http.MethodPost, runtimeapi.CommandPath, bytes.NewReader(body))
	r.Header.Set(localSessionHeader, token)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	hs.handleRuntimeCommand(w, r)
	var reply runtimeapi.Response
	if json.Unmarshal(w.Body.Bytes(), &reply) != nil {
		t.Fatal("runtime command did not return its versioned envelope")
	}
	return w, reply
}

func TestRuntimeCommandCachedQueriesDoNotInvokeFreshPorts(t *testing.T) {
	hs, f, preferences, access := runtimeCommandFixture(t)
	session := runtimeCommandSession(t, f, localCommandSessionPurpose)
	var fresh, peers, audio, scale atomic.Int32
	hs.resourceWorkspaceOnce.Do(func() {
		hs.workspace = resource.NewWorkspace(resource.WorkspacePorts{
			Peers: func() resource.PeerSnapshot { peers.Add(1); return nil },
			Phone: func(context.Context, string) resource.PhoneBatteryCompletion { fresh.Add(1); return nil },
			Local: func(context.Context) resource.LocalOllamaObservation {
				fresh.Add(1)
				return resource.LocalOllamaObservation{}
			},
			Audio:      func() resource.AudioSnapshot { audio.Add(1); return resource.AudioSnapshot{Version: 1} },
			Scale:      func() resource.ScaleResource { scale.Add(1); return resource.ScaleResource{} },
			Extensions: hs.extensionCenter(),
		})
	})
	for _, operation := range []string{"status", "read_cached", "read_cached", "status"} {
		w, reply := runtimeCommandCall(t, hs, session.Token, runtimeCommandRequest(1, operation, nil))
		if w.Code != 200 || reply.Version != 1 || reply.Mode != "headless" || reply.Status != "ok" || reply.Workspace == nil || !reply.Workspace.Available || reply.Selection != nil {
			t.Fatal("cached command did not return saved unavailable/unpaired state")
		}
	}
	if fresh.Load() != 0 || peers.Load() != 4 || audio.Load() != 4 || scale.Load() != 4 || preferences.reads != 1 || access.reads != 1 || preferences.writes+access.writes != 0 || hs.runtimeCommands != nil {
		t.Fatal("cached command acquired fresh work, reread settings, wrote preferences or consumed a mutation ID")
	}
}

func TestRuntimeCommandAuthenticationReplayAndCallerDetach(t *testing.T) {
	hs, f, _, _ := runtimeCommandFixture(t)
	caller, other := runtimeCommandSession(t, f, localCommandSessionPurpose), runtimeCommandSession(t, f, localCommandSessionPurpose)
	var shutdowns atomic.Int32
	hs.runtimeShutdown = func() { shutdowns.Add(1) }
	request := runtimeCommandRequest(10, "shutdown", nil)
	if w, reply := runtimeCommandCall(t, hs, "", request); w.Code != 401 || reply.Status != "unauthorized" || shutdowns.Load() != 0 || hs.runtimeCommands != nil {
		t.Fatal("unauthenticated command acquired runtime authority")
	}
	if w, reply := runtimeCommandCall(t, hs, caller.Token, request); w.Code != 200 || reply.Status != "shutdown_requested" || shutdowns.Load() != 1 {
		t.Fatal("authenticated shutdown did not request root cancellation once")
	}
	if w, reply := runtimeCommandCall(t, hs, other.Token, request); w.Code != 409 || reply.Status != "duplicate_request" || shutdowns.Load() != 1 {
		t.Fatal("a second caller replayed the same mutation ID")
	}
	if w, reply := runtimeCommandCall(t, hs, caller.Token, runtimeCommandRequest(11, "detach", nil)); w.Code != 200 || reply.Status != "detached" {
		t.Fatal("caller could not detach its command session")
	}
	if w, _ := runtimeCommandCall(t, hs, caller.Token, runtimeCommandRequest(12, "status", nil)); w.Code != 401 {
		t.Fatal("detached command session remained authorized")
	}
	if w, reply := runtimeCommandCall(t, hs, other.Token, runtimeCommandRequest(13, "status", nil)); w.Code != 200 || reply.Status != "ok" {
		t.Fatal("caller detach removed another client's session")
	}
	browser := runtimeCommandSession(t, f, "")
	if w, _ := runtimeCommandCall(t, hs, browser.Token, runtimeCommandRequest(14, "detach", nil)); w.Code != 401 || !f.a.authorized(authorityRequest(http.MethodGet, "/api/state", browser.Token)) {
		t.Fatal("command detach removed a browser session")
	}
}

func TestRuntimeCommandDuplicateFenceBoundsExpiryAndConcurrency(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	c := &runtimeCommandService{used: make(map[string]time.Time), now: func() time.Time { return now }}
	for i := 0; i < 64; i++ {
		if status := c.consume(fmt.Sprintf("%064x", i)); status != "" {
			t.Fatal("bounded command fence rejected an unused slot", status)
		}
	}
	if c.consume(fmt.Sprintf("%064x", 64)) != "busy" || c.consume(fmt.Sprintf("%064x", 0)) != "duplicate_request" || len(c.used) != 64 {
		t.Fatal("mutation fence capacity or duplicate precedence changed")
	}
	now = now.Add(time.Minute)
	var accepted atomic.Int32
	var workers sync.WaitGroup
	for i := 0; i < 16; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if c.consume(fmt.Sprintf("%064x", 64)) == "" {
				accepted.Add(1)
			}
		}()
	}
	workers.Wait()
	if accepted.Load() != 1 || len(c.used) != 1 {
		t.Fatal("expiry failed to purge or simultaneous duplicate mutations were admitted")
	}
}

func runtimeCommandAdapter(t *testing.T, manager *extensions.ExternalManager, definition extensions.AdapterDefinition) *extensions.AdapterServer {
	t.Helper()
	adapter, err := extensions.NewAdapterServer(filepath.Join(t.TempDir(), "synthetic-identity.dpapi"), definition, nil)
	if err != nil {
		t.Fatal("cannot construct synthetic adapter", err)
	}
	server := httptest.NewUnstartedServer(adapter)
	server.TLS = adapter.TLSConfig()
	server.StartTLS()
	t.Cleanup(server.Close)
	host, textPort, err := net.SplitHostPort(server.Listener.Addr().String())
	port, portErr := strconv.Atoi(textPort)
	if err != nil || portErr != nil {
		t.Fatal("cannot inspect synthetic adapter endpoint")
	}
	state, err := manager.PairForOperation(context.Background(), host, port, adapter.Fingerprint(), adapter.PairingCode(), definition.Manifest.Capabilities[0].OperationID)
	if err != nil || !state.Enabled || state.Pairing != "paired" {
		t.Fatal("explicit synthetic adapter pairing failed", err)
	}
	return adapter
}

func TestRuntimeCommandSelectedReadCachedReplayAndRevoke(t *testing.T) {
	hs, f, _, access := runtimeCommandFixture(t)
	definition, err := extensions.TemperatureAdapter("online")
	if err != nil {
		t.Fatal(err)
	}
	adapter := runtimeCommandAdapter(t, hs.extensionCenter().External(), definition)
	session := runtimeCommandSession(t, f, localCommandSessionPurpose)
	_, status := runtimeCommandCall(t, hs, session.Token, runtimeCommandRequest(20, "status", nil))
	if status.Selection == nil || adapter.Counts().Reads != 0 {
		t.Fatal("status omitted the selected pairing or read its provider")
	}
	selection := *status.Selection
	changed := selection
	changed.Operation.SourceID += ".other"
	for i, operation := range []string{"read_selected", "revoke_selected"} {
		if w, reply := runtimeCommandCall(t, hs, session.Token, runtimeCommandRequest(21+i, operation, &changed)); w.Code != 409 || reply.Status != "selection_changed" || adapter.Counts().Reads != 0 || adapter.Counts().Revokes != 0 || access.writes != 1 {
			t.Fatal("runtime handler ignored selected target binding")
		}
	}
	read := runtimeCommandRequest(23, "read_selected", &selection)
	w, observed := runtimeCommandCall(t, hs, session.Token, read)
	if w.Code != 200 || observed.Status != "observed" || observed.Observation == nil || observed.Observation.OperationRef() != selection.Operation || adapter.Counts().Reads != 1 {
		t.Fatal("explicit selected read failed to retain its observation reference")
	}
	if w, reply := runtimeCommandCall(t, hs, session.Token, read); w.Code != 409 || reply.Status != "duplicate_request" || adapter.Counts().Reads != 1 {
		t.Fatal("replayed fresh command read again")
	}
	for i := 0; i < 3; i++ {
		_, cached := runtimeCommandCall(t, hs, session.Token, runtimeCommandRequest(24+i, "read_cached", nil))
		if cached.Workspace == nil || len(cached.Workspace.ExtensionCapabilities) != 1 || cached.Workspace.ExtensionCapabilities[0].LastObservation == nil || !cached.Workspace.ExtensionCapabilities[0].LastObservation.ObservedAt.Equal(observed.Observation.ObservedAt) || adapter.Counts().Reads != 1 {
			t.Fatal("cached command contacted the adapter or changed original source time")
		}
	}
	if w, reply := runtimeCommandCall(t, hs, session.Token, runtimeCommandRequest(27, "revoke_selected", &selection)); w.Code != 200 || reply.Status != "revoked_local" || adapter.Counts().Revokes != 1 || access.writes != 2 {
		t.Fatal("selected command did not revoke the original pairing")
	}
	if w, reply := runtimeCommandCall(t, hs, session.Token, runtimeCommandRequest(28, "read_selected", &selection)); w.Code != 409 || reply.Status != "selection_changed" || adapter.Counts().Reads != 1 {
		t.Fatal("revoked selection retained read access")
	}
}

func TestRuntimeCommandLabJobApprovalCannotBeBypassed(t *testing.T) {
	hs, f, _, access := runtimeCommandFixture(t)
	var providerReads atomic.Int32
	definition := extensions.AdapterDefinition{Manifest: extensions.LabJobManifest(), Provider: extensions.AdapterProviderFunc(func(context.Context) (extensions.AdapterValue, error) {
		providerReads.Add(1)
		return extensions.AdapterValue{}, nil
	})}
	adapter := runtimeCommandAdapter(t, hs.extensionCenter().External(), definition)
	selection, err := hs.extensionCenter().External().Selection()
	if err != nil {
		t.Fatal(err)
	}
	session := runtimeCommandSession(t, f, localCommandSessionPurpose)
	if w, reply := runtimeCommandCall(t, hs, session.Token, runtimeCommandRequest(30, "read_selected", &selection)); w.Code != 409 || reply.Status != "approval_required" || providerReads.Load() != 0 || adapter.Counts().Reads != 0 || access.writes != 1 {
		t.Fatal("headless selected command bypassed existing Lab Job approval")
	}
}

func TestRuntimeCommandStrictContractRejectsUnsupportedShapesBeforeEffects(t *testing.T) {
	hs, f, preferences, access := runtimeCommandFixture(t)
	session := runtimeCommandSession(t, f, localCommandSessionPurpose)
	var shutdowns atomic.Int32
	hs.runtimeShutdown = func() { shutdowns.Add(1) }
	id := strings.Repeat("a", 64)
	for _, body := range []string{
		`{"version":1,"request_id":"` + id + `","operation":"arbitrary_url"}`,
		`{"version":1,"request_id":"` + id + `","operation":"shutdown","operation":"status"}`,
		`{"version":1,"request_id":"` + id + `","operation":"shutdown","extra":true}`,
		`{"version":1,"request_id":"` + id + `","operation":"read_selected"}`,
		`{"version":1,"request_id":"` + id + `","operation":"shutdown","selection":null}`,
		`{"version":1,"request_id":"` + id + `","operation":"shutdown"} {}`,
		strings.Repeat(" ", runtimeapi.RequestLimit+1),
	} {
		r := ingressRequest(http.MethodPost, runtimeapi.CommandPath, strings.NewReader(body))
		r.Header.Set(localSessionHeader, session.Token)
		w := httptest.NewRecorder()
		hs.handleRuntimeCommand(w, r)
		if w.Code != 400 {
			t.Fatal("unsupported command shape reached an action", w.Code)
		}
	}
	if shutdowns.Load() != 0 || preferences.writes+access.writes != 0 || hs.runtimeCommands != nil {
		t.Fatal("invalid command consumed mutation state or performed a side effect")
	}
}
