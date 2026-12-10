//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

// These tests exercise the actual authenticated server and provider worker.
// Only synthetic local HTTP readings and temporary DPAPI records are used.
func httpProfileSessionServer(t *testing.T, path string, definition AdapterDefinition) *AdapterServer {
	t.Helper()
	server, err := NewAdapterServer(path, definition, nil)
	if err != nil {
		t.Fatal("profile server construction failed", err)
	}
	return server
}
func httpProfileSessionRequest(server *AdapterServer, method, action, token string, body any) *httptest.ResponseRecorder {
	var encoded []byte
	if body != nil {
		encoded, _ = json.Marshal(body)
	}
	request := httptest.NewRequest(method, externalPrefix+action, bytes.NewReader(encoded))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}
func httpProfileSessionPair(t *testing.T, server *AdapterServer) string {
	t.Helper()
	operation := server.definition.Manifest.Capabilities[0].OperationID
	response := httpProfileSessionRequest(server, http.MethodPost, "pair", "", pairRequest{Version: 1, OperationID: operation, PairingCode: server.PairingCode()})
	reply := readDispatchReply(t, response)
	if response.Code != 200 || reply.OperationID != operation || reply.InstanceID != server.Identity() || !validSecret(reply.GrantToken) {
		t.Fatal("explicit profile pairing failed", response.Code)
	}
	return reply.GrantToken
}
func httpProfileSessionRead(t *testing.T, server *AdapterServer, token string, want float64) *Observation {
	t.Helper()
	response := httpProfileSessionRequest(server, http.MethodGet, "read", token, nil)
	reply := readDispatchReply(t, response)
	if response.Code != 200 || reply.Observation == nil || reply.Observation.Value != want {
		t.Fatal("profile reading failed", response.Code)
	}
	if reply.Observation.SourceKind != "configured_http_report" || reply.Observation.ValueType != "number" || reply.Observation.ObservedAt.IsZero() || reply.Observation.Job != nil {
		t.Fatal("profile observation invented or lost its provenance")
	}
	return reply.Observation
}

func TestHTTPProfileSessionTwoInstancesRequireIndependentGrantsAndPreserveProvenance(t *testing.T) {
	var readsA, readsB atomic.Int32
	upstreamA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		readsA.Add(1)
		io.WriteString(w, `{"sensor":{"value":0},"unrelated":"PRIVATE_SENSOR_BODY"}`)
	}))
	defer upstreamA.Close()
	upstreamB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		readsB.Add(1)
		io.WriteString(w, `{"sensor":{"value":55.5}}`)
	}))
	defer upstreamB.Close()
	aProfile, bProfile := httpProfileFixture(upstreamA.URL), httpProfileFixture(upstreamB.URL)
	bProfile.ID = "lab-humidity"
	bProfile.Unit = "%"
	bProfile.Simulated = false
	aDefinition, bDefinition := httpProfileDefinition(t, aProfile), httpProfileDefinition(t, bProfile)
	a := httpProfileSessionServer(t, filepath.Join(t.TempDir(), "a.dpapi"), aDefinition)
	b := httpProfileSessionServer(t, filepath.Join(t.TempDir(), "b.dpapi"), bDefinition)
	if a.Fingerprint() == b.Fingerprint() || a.Identity() == b.Identity() {
		t.Fatal("separate profile instances reused identity")
	}
	for _, server := range []*AdapterServer{a, b} {
		denied := httpProfileSessionRequest(server, http.MethodGet, "read", "", nil)
		if denied.Code != 401 || readDispatchReply(t, denied).Observation != nil {
			t.Fatal("unapproved profile read was not withheld", denied.Code)
		}
	}
	aToken, bToken := httpProfileSessionPair(t, a), httpProfileSessionPair(t, b)
	if aToken == bToken {
		t.Fatal("separate profile instances reused a grant")
	}
	for _, entry := range []struct {
		server *AdapterServer
		token  string
	}{{a, aToken}, {b, bToken}} {
		response := httpProfileSessionRequest(entry.server, http.MethodGet, "manifest", entry.token, nil)
		if response.Code != 200 || readDispatchReply(t, response).Manifest == nil {
			t.Fatal("profile metadata check failed", response.Code)
		}
	}
	if readsA.Load() != 0 || readsB.Load() != 0 {
		t.Fatal("construction, pairing or metadata read a sensor")
	}
	if response := httpProfileSessionRequest(b, http.MethodGet, "read", aToken, nil); response.Code != 401 || readsB.Load() != 0 {
		t.Fatal("one instance inherited another instance grant", response.Code)
	}
	aObservation := httpProfileSessionRead(t, a, aToken, 0)
	bObservation := httpProfileSessionRead(t, b, bToken, 55.5)
	if aObservation.Unit != "degC" || !aObservation.Simulated || bObservation.Unit != "%" || bObservation.Simulated {
		t.Fatal("unit/provenance crossed instance boundaries")
	}
	for _, entry := range []struct {
		server      *AdapterServer
		observation *Observation
	}{{a, aObservation}, {b, bObservation}} {
		capability := entry.server.definition.Manifest.Capabilities[0]
		want := resource.OperationRef{ExtensionID: entry.server.definition.Manifest.ID, OperationID: capability.OperationID, DeviceID: entry.server.Identity(), SourceID: entry.server.Identity() + entry.server.sourceSuffix(capability.OperationID)}
		if resource.ValidateObservationReference(want, entry.observation) != nil || !strings.HasPrefix(entry.observation.SourceID, entry.server.Identity()+".") || entry.observation.SourceID == entry.observation.DeviceID {
			t.Fatal("resolved profile reference omitted its identity/source scope")
		}
	}
	response := httpProfileSessionRequest(a, http.MethodGet, "read", aToken, nil)
	if response.Code != 200 || !bytes.Contains(response.Body.Bytes(), []byte(`"value":0`)) || bytes.Contains(response.Body.Bytes(), []byte(upstreamA.URL)) || bytes.Contains(response.Body.Bytes(), []byte("PRIVATE_SENSOR_BODY")) {
		t.Fatal("profile response lost zero or exposed raw endpoint/body")
	}
	if readsA.Load() != 2 || readsB.Load() != 1 {
		t.Fatal("explicit reads did not map one-to-one to upstream requests")
	}
}

func TestHTTPProfileSessionConfigurationChangeRejectsOldGrantAndRestorationIsExplicit(t *testing.T) {
	var reads atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		io.WriteString(w, `{"sensor":{"value":12.5}}`)
	}))
	defer upstream.Close()
	aProfile := httpProfileFixture(upstream.URL)
	bProfile := aProfile
	bProfile.Unit = "%"
	aDefinition, bDefinition := httpProfileDefinition(t, aProfile), httpProfileDefinition(t, bProfile)
	path := filepath.Join(t.TempDir(), "identity.dpapi")
	a := httpProfileSessionServer(t, path, aDefinition)
	oldToken := httpProfileSessionPair(t, a)
	b := httpProfileSessionServer(t, path, bDefinition)
	if a.Fingerprint() != b.Fingerprint() || aDefinition.Manifest.Capabilities[0].OperationID == bDefinition.Manifest.Capabilities[0].OperationID {
		t.Fatal("configuration scope or stable key binding is incorrect")
	}
	response := httpProfileSessionRequest(b, http.MethodGet, "read", oldToken, nil)
	if response.Code != 401 || readDispatchReply(t, response).Observation != nil || reads.Load() != 0 {
		t.Fatal("old grant followed a different configured resource")
	}
	// Equivalent original scope can retain its original durable permission until
	// explicitly revoked/replaced. An edit is not claimed to permanently revoke it.
	restored := httpProfileSessionServer(t, path, aDefinition)
	httpProfileSessionRead(t, restored, oldToken, 12.5)
	if reads.Load() != 1 {
		t.Fatal("original scope restoration changed durable grant semantics")
	}
	bToken := httpProfileSessionPair(t, b)
	httpProfileSessionRead(t, b, bToken, 12.5)
	afterReplacement := httpProfileSessionServer(t, path, aDefinition)
	response = httpProfileSessionRequest(afterReplacement, http.MethodGet, "read", oldToken, nil)
	if response.Code != 401 || reads.Load() != 2 {
		t.Fatal("replaced grant reappeared in an older scope")
	}
}

func TestHTTPProfileSessionDefaultDesktopRejectsCustomOperationBeforeTransport(t *testing.T) {
	definition := httpProfileDefinition(t, httpProfileFixture("http://127.0.0.1:43999/reading"))
	if validateExternalManifest(&definition.Manifest) == nil {
		t.Fatal("server factory silently widened default desktop approval")
	}
	calls := 0
	manager := NewExternalManager(filepath.Join(t.TempDir(), "desktop-access.dpapi"))
	manager.call = func(context.Context, adapterRequest) (adapterCallResult, error) {
		calls++
		return adapterCallResult{}, errors.New("must not contact profile")
	}
	state, err := manager.PairForOperation(context.Background(), "127.0.0.1", 43999, strings.Repeat("a", 64), strings.Repeat("b", 64), definition.Manifest.Capabilities[0].OperationID)
	if err == nil || calls != 0 || state.Enabled || state.LastObservation != nil {
		t.Fatal("unapproved profile reached desktop transport or became enabled")
	}
	for i := 0; i < 3; i++ {
		manager.Snapshot()
		manager.Capabilities()
	}
	if calls != 0 {
		t.Fatal("saved desktop projection contacted an unapproved provider")
	}
}

func TestHTTPProfileSessionRevokeCancelsReadWithoutReleasingRetainedWorker(t *testing.T) {
	var upstreamReads atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamReads.Add(1)
		io.WriteString(w, `{"sensor":{"value":999}}`)
	}))
	defer upstream.Close()
	definition := httpProfileDefinition(t, httpProfileFixture(upstream.URL))
	original := definition.Provider
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	definition.Provider = AdapterProviderFunc(func(ctx context.Context) (AdapterValue, error) { close(entered); <-release; return original.Read(ctx) })
	server := httpProfileSessionServer(t, filepath.Join(t.TempDir(), "identity.dpapi"), definition)
	token := httpProfileSessionPair(t, server)
	readDone := readDispatchStart(server, context.Background(), token)
	readDispatchAwaitSignal(t, entered)
	workerDone := readDispatchWorkerDone(t, server)
	response := httpProfileSessionRequest(server, http.MethodPost, "revoke", token, nil)
	if response.Code != 200 {
		t.Fatal("revoke was blocked by the provider", response.Code)
	}
	stale := readDispatchAwait(t, readDone, time.Second)
	if stale.Code != 422 || readDispatchReply(t, stale).Observation != nil {
		t.Fatal("revoked read published an observation")
	}
	scope := resource.AdmissionScope{Principal: resource.PrincipalRef{Namespace: "synthetic-contender", Key: [32]byte{1}}, RequestID: "after-revoke", OperationID: definition.Manifest.Capabilities[0].OperationID, Action: "read", RequestedResourceID: "synthetic-source"}
	decision := resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scope}
	if lease, err := server.readAdmission.Acquire(context.Background(), scope, decision); !errors.Is(err, resource.ErrAdmissionBusy) {
		if lease != nil {
			lease.Release()
		}
		t.Fatal("revoke falsely released an unfinished provider")
	}
	if denied := httpProfileSessionRequest(server, http.MethodGet, "read", token, nil); denied.Code != 401 {
		t.Fatal("revoked token remained readable", denied.Code)
	}
	unblock()
	readDispatchAwaitSignal(t, workerDone)
	if upstreamReads.Load() != 0 {
		t.Fatal("cancelled configured HTTP provider opened a late connection")
	}
	lease, err := server.readAdmission.Acquire(context.Background(), scope, decision)
	if err != nil || lease == nil {
		t.Fatal("settled provider kept capacity reserved", err)
	}
	lease.Release()
}

func TestHTTPProfileSessionSemanticMutationRejectedBeforeIdentityStorage(t *testing.T) {
	definition := httpProfileDefinition(t, httpProfileFixture("http://127.0.0.1:43999/reading"))
	definition.Manifest.Capabilities[0].Unit = "%"
	path := filepath.Join(t.TempDir(), "must-not-exist.dpapi")
	if server, err := NewAdapterServer(path, definition, nil); err == nil || server != nil {
		t.Fatal("caller metadata mutation escaped its installed profile registration")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("rejected profile touched identity storage")
	}
}
