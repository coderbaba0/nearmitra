//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Only the test's own writer/body block. No socket, disk, hardware, or private
// input is stalled. These barriers expose ownership rather than timing guesses.
type adapterHTTPBlockedWriter struct {
	header  http.Header
	entered chan struct{}
	release chan struct{}
	once    sync.Once
	status  int
	body    bytes.Buffer
}

func newAdapterHTTPWriter(t *testing.T) *adapterHTTPBlockedWriter {
	t.Helper()
	w := &adapterHTTPBlockedWriter{header: make(http.Header), entered: make(chan struct{}), release: make(chan struct{})}
	t.Cleanup(w.unblock)
	return w
}
func (w *adapterHTTPBlockedWriter) Header() http.Header { return w.header }
func (w *adapterHTTPBlockedWriter) WriteHeader(status int) {
	w.status = status
	close(w.entered)
	<-w.release
}
func (w *adapterHTTPBlockedWriter) Write(data []byte) (int, error) { return w.body.Write(data) }
func (w *adapterHTTPBlockedWriter) unblock()                       { w.once.Do(func() { close(w.release) }) }

type adapterHTTPBlockedBody struct {
	entered chan struct{}
	release chan struct{}
	reader  io.Reader
	started sync.Once
	once    sync.Once
}

func newAdapterHTTPBody(t *testing.T, body []byte) *adapterHTTPBlockedBody {
	t.Helper()
	b := &adapterHTTPBlockedBody{entered: make(chan struct{}), release: make(chan struct{}), reader: bytes.NewReader(body)}
	t.Cleanup(b.unblock)
	return b
}
func (b *adapterHTTPBlockedBody) Read(data []byte) (int, error) {
	b.started.Do(func() { close(b.entered) })
	<-b.release
	return b.reader.Read(data)
}
func (b *adapterHTTPBlockedBody) Close() error { return nil }
func (b *adapterHTTPBlockedBody) unblock()     { b.once.Do(func() { close(b.release) }) }

func adapterHTTPFresh(t *testing.T) (*AdapterServer, *protectedIdentityFixtureRepository) {
	t.Helper()
	repository := &protectedIdentityFixtureRepository{loadErr: os.ErrNotExist}
	return protectedIdentityServer(t, repository), repository
}

func adapterHTTPCounts(t *testing.T, server *AdapterServer) SimulatorCounts {
	t.Helper()
	done := make(chan SimulatorCounts, 1)
	go func() { done <- server.Counts() }()
	select {
	case counts := <-done:
		return counts
	case <-time.After(time.Second):
		t.Fatal("untrusted HTTP I/O retained the adapter state mutex")
		return SimulatorCounts{}
	}
}

func TestAdapterHTTPBlockedResponseDoesNotRetainStateOrReadCapacity(t *testing.T) {
	var calls atomic.Int32
	provider := AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
		calls.Add(1)
		number := 22.5
		return AdapterValue{Number: &number}, nil
	})
	server, _, token := readDispatchFixture(t, provider)
	w := newAdapterHTTPWriter(t)
	request := httptest.NewRequest(http.MethodGet, externalPrefix+"read", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	done := make(chan struct{})
	go func() { server.ServeHTTP(w, request); close(done) }()
	readDispatchAwaitSignal(t, w.entered)
	if adapterHTTPCounts(t, server).Reads != 1 || calls.Load() != 1 {
		t.Fatal("first authorized read did not reach response composition")
	}
	if metadata := readDispatchQuickRequest(t, server, http.MethodGet, "manifest", token); metadata.Code != http.StatusOK {
		t.Fatal("backpressured response prevented metadata access")
	}
	if next := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); next.Code != http.StatusOK || calls.Load() != 2 {
		t.Fatal("completed provider retained capacity until a client consumed bytes")
	}
	if revoked := readDispatchQuickRequest(t, server, http.MethodPost, "revoke", token); revoked.Code != http.StatusOK {
		t.Fatal("backpressured response prevented acknowledged revocation")
	}
	if denied := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); denied.Code != http.StatusUnauthorized || calls.Load() != 2 {
		t.Fatal("revoked access invoked a new provider")
	}
	w.unblock()
	readDispatchAwaitSignal(t, done)
	var reply externalReply
	if w.status != http.StatusOK || json.Unmarshal(w.body.Bytes(), &reply) != nil || reply.Observation == nil || reply.Observation.Value != 22.5 {
		t.Fatal("an already composed response changed its original v1 payload")
	}
}

func TestAdapterHTTPBlockedPairBodyDoesNotRetainStateOrCleanup(t *testing.T) {
	provider := newReadDispatchBlock(t)
	server, _, token := readDispatchFixture(t, provider)
	active := readDispatchStart(server, context.Background(), token)
	readDispatchEntered(t, provider)
	workerDone := readDispatchWorkerDone(t, server)
	body := newAdapterHTTPBody(t, []byte(`{"version":1}`))
	request := httptest.NewRequest(http.MethodPost, externalPrefix+"pair", body)
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { server.ServeHTTP(response, request); close(done) }()
	readDispatchAwaitSignal(t, body.entered)
	if adapterHTTPCounts(t, server).PairAttempts != 2 {
		t.Fatal("pending pairing did not reserve its own attempt ordinal")
	}
	if metadata := readDispatchQuickRequest(t, server, http.MethodGet, "manifest", token); metadata.Code != http.StatusOK {
		t.Fatal("slow pair body prevented existing-grant metadata access")
	}
	if revoked := readDispatchQuickRequest(t, server, http.MethodPost, "revoke", token); revoked.Code != http.StatusOK {
		t.Fatal("slow pair body prevented existing-grant revocation")
	}
	if old := readDispatchAwait(t, active, time.Second); old.Code != http.StatusUnprocessableEntity || readDispatchReply(t, old).Observation != nil {
		t.Fatal("revoked provider completion became a fresh reading")
	}
	provider.unblock()
	readDispatchAwaitSignal(t, workerDone)
	body.unblock()
	readDispatchAwaitSignal(t, done)
	if response.Code != http.StatusForbidden || readDispatchReply(t, response).Error != "pairing_rejected" {
		t.Fatal("incomplete pair request changed its existing rejection contract")
	}
}

func TestAdapterHTTPConcurrentPairCodeIsConsumedOnce(t *testing.T) {
	server, repository := adapterHTTPFresh(t)
	code := server.PairingCode()
	request := pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: code}
	start := make(chan struct{})
	done := make(chan *httptest.ResponseRecorder, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			done <- protectedRepositoryRequest(server, http.MethodPost, "pair", "", request)
		}()
	}
	close(start)
	success, denied := 0, 0
	for i := 0; i < 2; i++ {
		response := readDispatchAwait(t, done, time.Second)
		switch response.Code {
		case http.StatusOK:
			if !validSecret(readDispatchReply(t, response).GrantToken) {
				t.Fatal("successful pair omitted its scoped bearer")
			}
			success++
		case http.StatusForbidden:
			denied++
		default:
			t.Fatal("concurrent pair changed its existing status")
		}
	}
	if success != 1 || denied != 1 || len(repository.saved) != 2 || adapterHTTPCounts(t, server).PairAttempts != 2 {
		t.Fatal("one-time code published more than one durable grant")
	}
}

func TestAdapterHTTPPairAttemptAllowanceBelongsToReservedOrdinal(t *testing.T) {
	server, _ := adapterHTTPFresh(t)
	request := pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: server.PairingCode()}
	encoded, _ := json.Marshal(request)
	body := newAdapterHTTPBody(t, encoded)
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, externalPrefix+"pair", body))
		close(done)
	}()
	readDispatchAwaitSignal(t, body.entered)
	for i := 0; i < 8; i++ {
		invalid := protectedRepositoryRequest(server, http.MethodPost, "pair", "", pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: strings.Repeat("z", 64)})
		if invalid.Code != http.StatusForbidden {
			t.Fatal("invalid concurrent pairing attempt was accepted")
		}
	}
	if adapterHTTPCounts(t, server).PairAttempts != 9 {
		t.Fatal("pair attempt counter lost concurrent requests")
	}
	body.unblock()
	readDispatchAwaitSignal(t, done)
	if response.Code != http.StatusOK || !validSecret(readDispatchReply(t, response).GrantToken) {
		t.Fatal("later rejected attempts retroactively exhausted the first reserved ordinal")
	}
}

func TestAdapterHTTPCancelledPairCannotPublishGrant(t *testing.T) {
	server, repository := adapterHTTPFresh(t)
	request := pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: server.PairingCode()}
	encoded, _ := json.Marshal(request)
	body := newAdapterHTTPBody(t, encoded)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, externalPrefix+"pair", body).WithContext(ctx))
		close(done)
	}()
	readDispatchAwaitSignal(t, body.entered)
	cancel()
	body.unblock()
	readDispatchAwaitSignal(t, done)
	if response.Code != http.StatusForbidden || len(repository.saved) != 1 || server.identity.GrantHash != "" || server.PairingCode() == "" {
		t.Fatal("cancelled pairing consumed approval or published a grant")
	}
}

func TestAdapterHTTPStoppingRefusesRequestsBeforeBodyOrProvider(t *testing.T) {
	var calls atomic.Int32
	server, _, token := readDispatchFixture(t, AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
		calls.Add(1)
		number := 22.5
		return AdapterValue{Number: &number}, nil
	}))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := server.Close(ctx); err != nil {
		t.Fatal("idle adapter runtime did not close", err)
	}
	body := newAdapterHTTPBody(t, nil)
	for _, action := range []string{"pair", "manifest", "read", "revoke"} {
		method := http.MethodGet
		if action == "pair" || action == "revoke" {
			method = http.MethodPost
		}
		request := httptest.NewRequest(method, externalPrefix+action, body)
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusServiceUnavailable || readDispatchReply(t, response).Error != "provider_read_error" || readDispatchReply(t, response).Observation != nil {
			t.Fatal("closed runtime admitted a new operation")
		}
	}
	select {
	case <-body.entered:
		t.Fatal("closed runtime read an untrusted request body")
	default:
	}
	if calls.Load() != 0 {
		t.Fatal("closed runtime invoked a provider")
	}
}

func TestAdapterHTTPStoppingDiscardsPendingPairBody(t *testing.T) {
	server, repository := adapterHTTPFresh(t)
	code := server.PairingCode()
	encoded, _ := json.Marshal(pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: code})
	body := newAdapterHTTPBody(t, encoded)
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, externalPrefix+"pair", body))
		close(done)
	}()
	readDispatchAwaitSignal(t, body.entered)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := server.Close(ctx); err != nil {
		t.Fatal("untrusted body retained runtime shutdown", err)
	}
	body.unblock()
	readDispatchAwaitSignal(t, done)
	if response.Code != http.StatusServiceUnavailable || readDispatchReply(t, response).Error != "provider_read_error" || len(repository.saved) != 1 || server.identity.GrantHash != "" || server.PairingCode() != code {
		t.Fatal("late pairing body revived a stopping runtime or consumed approval")
	}
}

type adapterHTTPPanicBody struct{}

func (adapterHTTPPanicBody) Read([]byte) (int, error) { panic("generated request-body failure") }
func (adapterHTTPPanicBody) Close() error             { return nil }

func TestAdapterHTTPBodyPanicDoesNotRetainState(t *testing.T) {
	server, repository := adapterHTTPFresh(t)
	returned := make(chan struct{})
	go func() {
		defer func() { _ = recover(); close(returned) }()
		server.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, externalPrefix+"pair", adapterHTTPPanicBody{}))
	}()
	readDispatchAwaitSignal(t, returned)
	if adapterHTTPCounts(t, server).PairAttempts != 1 || len(repository.saved) != 1 {
		t.Fatal("panicking request body altered authority or retained its state lock")
	}
	if code, reply := identityGuardedPair(t, server); code != http.StatusOK || !validSecret(reply.GrantToken) {
		t.Fatal("request panic prevented a later authorized pairing")
	}
}

func TestAdapterHTTPStopOrCancelDuringPairSaveSuppressesGrantAcknowledgement(t *testing.T) {
	for _, cause := range []string{"stop", "cancel"} {
		t.Run(cause, func(t *testing.T) {
			server, repository := adapterHTTPFresh(t)
			var providerCalls atomic.Int32
			server.definition.Provider = AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
				providerCalls.Add(1)
				number := 22.5
				return AdapterValue{Number: &number}, nil
			})
			entered, release := make(chan struct{}), make(chan struct{})
			var enterOnce, releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(release) }) }
			t.Cleanup(unblock)
			repository.onSave = func(value simulatorIdentity) {
				if value.GrantHash != "" {
					enterOnce.Do(func() { close(entered) })
					<-release
				}
			}
			code := server.PairingCode()
			body := pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: code}
			encoded, _ := json.Marshal(body)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			response := httptest.NewRecorder()
			done := make(chan struct{})
			go func() {
				server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, externalPrefix+"pair", bytes.NewReader(encoded)).WithContext(ctx))
				close(done)
			}()
			readDispatchAwaitSignal(t, entered)
			if cause == "stop" {
				stopCtx, stopCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
				err := server.Close(stopCtx)
				stopCancel()
				if err != context.DeadlineExceeded {
					t.Fatal("runtime reported completed shutdown while durable pairing save was blocked")
				}
			} else {
				cancel()
			}
			select {
			case <-done:
				t.Fatal("pairing acknowledged a grant before the save returned")
			default:
			}
			unblock()
			readDispatchAwaitSignal(t, done)
			reply := readDispatchReply(t, response)
			wantStatus, wantError := http.StatusForbidden, "pairing_rejected"
			if cause == "stop" {
				wantStatus, wantError = http.StatusServiceUnavailable, "provider_read_error"
			}
			if response.Code != wantStatus || reply.Error != wantError || reply.GrantToken != "" || reply.Manifest != nil || reply.Observation != nil || reply.OperationID != "" {
				t.Fatal("known stop/cancellation acknowledged a fresh grant after the save")
			}
			if len(repository.saved) != 2 || server.identity.GrantHash == "" || server.identity.GrantOperation != ExternalTemperatureID || !reflect.DeepEqual(server.identity, repository.value) || server.PairingCode() != "" || providerCalls.Load() != 0 {
				t.Fatal("completed save was rolled back, repeated, left inconsistent with RAM or activated a provider")
			}
			if cause == "stop" {
				stopCtx, stopCancel := context.WithTimeout(context.Background(), time.Second)
				defer stopCancel()
				if err := server.Close(stopCtx); err != nil {
					t.Fatal("runtime did not acknowledge completion after the save returned", err)
				}
			}
			replay := protectedRepositoryRequest(server, http.MethodPost, "pair", "", body)
			if replay.Code != wantStatus || readDispatchReply(t, replay).GrantToken != "" || len(repository.saved) != 2 || providerCalls.Load() != 0 {
				t.Fatal("consumed pre-save one-time code authorized a replay")
			}
		})
	}
}
