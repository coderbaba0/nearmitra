//go:build windows

package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func TestExternalReadRetainsCapacityWhileWorkerCleanupWaits(t *testing.T) {
	block := newReadDispatchBlock(t)
	server, _, token := readDispatchFixture(t, block)
	response := readDispatchStart(server, context.Background(), token)
	readDispatchEntered(t, block)
	workerDone := readDispatchWorkerDone(t, server)
	func() {
		server.mu.Lock()
		defer server.mu.Unlock()
		block.unblock()
		readDispatchAwaitSignal(t, block.returned)
		scope := resource.AdmissionScope{
			Principal: resource.PrincipalRef{Namespace: "generated-contender", Key: [32]byte{1}},
			RequestID: "cleanup-contention", OperationID: ExternalTemperatureID, Action: "read", RequestedResourceID: "generated-source",
		}
		decision := resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scope}
		// Yield to the actual worker repeatedly while its final state cleanup
		// is deliberately blocked. A second reservation must never be admitted.
		until := time.Now().Add(150 * time.Millisecond)
		for time.Now().Before(until) {
			runtime.Gosched()
			lease, err := server.readAdmission.Acquire(context.Background(), scope, decision)
			if lease != nil {
				lease.Release()
			}
			if !errors.Is(err, resource.ErrAdmissionBusy) {
				t.Fatal("a finishing worker released admission before its blocking cleanup returned")
			}
		}
	}()
	readDispatchAwaitSignal(t, workerDone)
	if got := readDispatchAwait(t, response, time.Second); got.Code != http.StatusOK {
		t.Fatal("settled worker changed its successful response")
	}
	if next := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); next.Code != http.StatusOK || block.calls.Load() != 2 {
		t.Fatal("settled cleanup did not admit the next provider read")
	}
}

// The first call deliberately ignores cancellation until the test releases it.
// No network, file, command, camera or other physical provider is involved.
type readDispatchBlock struct {
	entered  chan context.Context
	release  chan struct{}
	returned chan struct{}
	once     sync.Once
	calls    atomic.Int32
}

func newReadDispatchBlock(t *testing.T) *readDispatchBlock {
	t.Helper()
	b := &readDispatchBlock{entered: make(chan context.Context, 1), release: make(chan struct{}), returned: make(chan struct{})}
	t.Cleanup(b.unblock)
	return b
}

func (b *readDispatchBlock) unblock() { b.once.Do(func() { close(b.release) }) }

func (b *readDispatchBlock) Read(ctx context.Context) (AdapterValue, error) {
	value := 22.5
	if b.calls.Add(1) == 1 {
		b.entered <- ctx
		<-b.release
		value = 99.5 // A late old value must not become a later grant's result.
		close(b.returned)
	}
	return AdapterValue{Number: &value}, nil
}

func readDispatchFixture(t *testing.T, provider AdapterProvider) (*AdapterServer, *protectedIdentityFixtureRepository, string) {
	t.Helper()
	repository := &protectedIdentityFixtureRepository{loadErr: os.ErrNotExist}
	definition, err := TemperatureAdapter("online")
	if err != nil {
		t.Fatal("cannot construct generated adapter metadata")
	}
	definition.Provider = provider
	server, err := newAdapterServerWithIdentityRepository("generated-no-file", definition, nil, repository)
	if err != nil {
		t.Fatal("cannot construct generated in-memory adapter identity")
	}
	code, paired := identityGuardedPair(t, server)
	if code != http.StatusOK || !validSecret(paired.GrantToken) {
		t.Fatal("cannot pair generated adapter fixture")
	}
	return server, repository, paired.GrantToken
}

func readDispatchStart(server *AdapterServer, ctx context.Context, token string) <-chan *httptest.ResponseRecorder {
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		request := httptest.NewRequest(http.MethodGet, externalPrefix+"read", nil).WithContext(ctx)
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		done <- response
	}()
	return done
}

func readDispatchAwait(t *testing.T, done <-chan *httptest.ResponseRecorder, limit time.Duration) *httptest.ResponseRecorder {
	t.Helper()
	select {
	case response := <-done:
		return response
	case <-time.After(limit):
		t.Fatal("generated adapter request did not finish within its test deadline")
		return nil
	}
}

func readDispatchAwaitSignal(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("generated provider lifecycle did not settle")
	}
}

func readDispatchEntered(t *testing.T, block *readDispatchBlock) context.Context {
	t.Helper()
	select {
	case ctx := <-block.entered:
		return ctx
	case <-time.After(time.Second):
		t.Fatal("generated read was not dispatched")
		return nil
	}
}

func readDispatchWorkerDone(t *testing.T, server *AdapterServer) <-chan struct{} {
	t.Helper()
	server.mu.Lock()
	defer server.mu.Unlock()
	if server.activeRead == nil {
		t.Fatal("provider has no retained read-session owner")
	}
	return server.activeRead.done
}

func readDispatchReply(t *testing.T, response *httptest.ResponseRecorder) externalReply {
	t.Helper()
	var reply externalReply
	if json.Unmarshal(response.Body.Bytes(), &reply) != nil || reply.Version != 1 || response.Header().Get("Content-Type") != "application/json" {
		t.Fatal("adapter response changed its existing JSON contract")
	}
	return reply
}

func readDispatchQuickRequest(t *testing.T, server *AdapterServer, method, action, token string) *httptest.ResponseRecorder {
	t.Helper()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- protectedRepositoryRequest(server, method, action, token, nil) }()
	return readDispatchAwait(t, done, time.Second)
}

func TestExternalReadDispatchKeepsMetadataAndRevokeResponsive(t *testing.T) {
	for _, warning := range []bool{false, true} {
		t.Run(map[bool]string{false: "saved revoke", true: "known committed warning"}[warning], func(t *testing.T) {
			block := newReadDispatchBlock(t)
			server, repository, token := readDispatchFixture(t, block)
			readDone := readDispatchStart(server, context.Background(), token)
			providerCtx := readDispatchEntered(t, block)
			workerDone := readDispatchWorkerDone(t, server)
			countsDone := make(chan SimulatorCounts, 1)
			go func() { countsDone <- server.Counts() }()
			select {
			case counts := <-countsDone:
				if counts.Reads != 1 {
					t.Fatal("read attempt counter changed")
				}
			case <-time.After(time.Second):
				t.Fatal("provider held the adapter state mutex")
			}
			manifest := readDispatchQuickRequest(t, server, http.MethodGet, "manifest", token)
			if manifest.Code != http.StatusOK || readDispatchReply(t, manifest).Manifest == nil {
				t.Fatal("blocked read prevented metadata access")
			}
			if warning {
				repository.saveErr = errIdentityCommittedWarning
				repository.onSave = func(value simulatorIdentity) { repository.value = cloneRepositoryIdentity(value) }
			}
			revoked := readDispatchQuickRequest(t, server, http.MethodPost, "revoke", token)
			if revoked.Code != http.StatusOK {
				t.Fatal("blocked provider prevented an acknowledged revoke")
			}
			readDispatchAwaitSignal(t, providerCtx.Done())
			oldReply := readDispatchAwait(t, readDone, time.Second)
			if oldReply.Code != http.StatusUnprocessableEntity || readDispatchReply(t, oldReply).Observation != nil {
				t.Fatal("revoked in-flight read published a successful observation")
			}
			if denied := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); denied.Code != http.StatusUnauthorized || block.calls.Load() != 1 {
				t.Fatal("old grant invoked another provider read")
			}
			block.unblock()
			readDispatchAwaitSignal(t, workerDone)
		})
	}
}

func TestExternalReadFailedRevokeOrResetDoesNotCancelExistingGrant(t *testing.T) {
	for _, operation := range []string{"revoke", "reset"} {
		t.Run(operation, func(t *testing.T) {
			block := newReadDispatchBlock(t)
			server, repository, token := readDispatchFixture(t, block)
			readDone := readDispatchStart(server, context.Background(), token)
			providerCtx := readDispatchEntered(t, block)
			workerDone := readDispatchWorkerDone(t, server)
			repository.saveErr = errProtectedRepositoryFixture
			if operation == "revoke" {
				response := readDispatchQuickRequest(t, server, http.MethodPost, "revoke", token)
				if response.Code != http.StatusInternalServerError || readDispatchReply(t, response).Error != "credential_storage_failed" {
					t.Fatal("failed revoke changed its existing storage-error response")
				}
			} else {
				done := make(chan error, 1)
				go func() { done <- server.ResetAccess() }()
				select {
				case err := <-done:
					if err == nil {
						t.Fatal("failed reset claimed success")
					}
				case <-time.After(time.Second):
					t.Fatal("provider held the reset operation behind its read")
				}
			}
			select {
			case <-providerCtx.Done():
				t.Fatal("failed persistence cancelled an existing granted read")
			default:
			}
			if manifest := readDispatchQuickRequest(t, server, http.MethodGet, "manifest", token); manifest.Code != http.StatusOK {
				t.Fatal("failed revoke removed the prior grant")
			}
			block.unblock()
			response := readDispatchAwait(t, readDone, time.Second)
			reply := readDispatchReply(t, response)
			if response.Code != http.StatusOK || reply.Observation == nil || reply.Observation.Value != 99.5 {
				t.Fatal("failed revoke/reset discarded the still-authorized read")
			}
			readDispatchAwaitSignal(t, workerDone)
		})
	}
}

func TestExternalReadTimeoutRetainsCapacityUntilProviderReturns(t *testing.T) {
	for _, kind := range []string{"request cancellation", "request deadline", "server timeout"} {
		t.Run(kind, func(t *testing.T) {
			block := newReadDispatchBlock(t)
			server, _, token := readDispatchFixture(t, block)
			ctx, cancel := context.WithCancel(context.Background())
			if kind == "request deadline" {
				cancel()
				ctx, cancel = context.WithTimeout(context.Background(), 200*time.Millisecond)
			}
			defer cancel()
			readDone := readDispatchStart(server, ctx, token)
			providerCtx := readDispatchEntered(t, block)
			workerDone := readDispatchWorkerDone(t, server)
			if kind == "request cancellation" {
				cancel()
			}
			response := readDispatchAwait(t, readDone, externalTimeout+time.Second)
			reply := readDispatchReply(t, response)
			if response.Code != http.StatusUnprocessableEntity || reply.Error != "provider_read_error" || reply.Observation != nil {
				t.Fatal("inconclusive read fabricated a result or changed error contract")
			}
			readDispatchAwaitSignal(t, providerCtx.Done())
			for i := 0; i < 3; i++ {
				busy := readDispatchQuickRequest(t, server, http.MethodGet, "read", token)
				if busy.Code != http.StatusUnprocessableEntity || readDispatchReply(t, busy).Error != "provider_read_error" || block.calls.Load() != 1 {
					t.Fatal("timed-out native/provider work released capacity or spawned another read")
				}
			}
			if metadata := readDispatchQuickRequest(t, server, http.MethodGet, "manifest", token); metadata.Code != http.StatusOK {
				t.Fatal("timed-out provider blocked unrelated metadata")
			}
			block.unblock()
			readDispatchAwaitSignal(t, workerDone)
			fresh := readDispatchQuickRequest(t, server, http.MethodGet, "read", token)
			freshReply := readDispatchReply(t, fresh)
			if fresh.Code != http.StatusOK || freshReply.Observation == nil || freshReply.Observation.Value != 22.5 || block.calls.Load() != 2 {
				t.Fatal("settled provider did not admit a fresh independent read")
			}
		})
	}
}

func TestExternalReadNewGrantDiscardsOldLateResult(t *testing.T) {
	block := newReadDispatchBlock(t)
	seed, repository, oldToken := readDispatchFixture(t, block)
	// A real restart retains its saved grant but has a new owner-visible pairing
	// code. Exercise that existing replacement path, rather than inventing a
	// remote reset endpoint or mutating the live grant under the test.
	definition := seed.definition
	server, err := newAdapterServerWithIdentityRepository("generated-no-file", definition, nil, repository)
	if err != nil {
		t.Fatal("cannot restart generated in-memory adapter")
	}
	oldDone := readDispatchStart(server, context.Background(), oldToken)
	providerCtx := readDispatchEntered(t, block)
	workerDone := readDispatchWorkerDone(t, server)
	pairedDone := make(chan *httptest.ResponseRecorder, 1)
	code := server.PairingCode()
	go func() {
		pairedDone <- protectedRepositoryRequest(server, http.MethodPost, "pair", "", pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: code})
	}()
	paired := readDispatchAwait(t, pairedDone, time.Second)
	newReply := readDispatchReply(t, paired)
	if paired.Code != http.StatusOK || !validSecret(newReply.GrantToken) || newReply.GrantToken == oldToken {
		t.Fatal("blocked provider prevented new scoped pairing")
	}
	readDispatchAwaitSignal(t, providerCtx.Done())
	old := readDispatchAwait(t, oldDone, time.Second)
	if old.Code != http.StatusUnprocessableEntity || readDispatchReply(t, old).Observation != nil {
		t.Fatal("old grant result survived successful replacement")
	}
	if rejected := readDispatchQuickRequest(t, server, http.MethodGet, "read", oldToken); rejected.Code != http.StatusUnauthorized {
		t.Fatal("replacement grant retained the old bearer")
	}
	if busy := readDispatchQuickRequest(t, server, http.MethodGet, "read", newReply.GrantToken); busy.Code != http.StatusUnprocessableEntity || block.calls.Load() != 1 {
		t.Fatal("grant replacement bypassed still-running provider capacity")
	}
	block.unblock()
	readDispatchAwaitSignal(t, workerDone)
	fresh := readDispatchQuickRequest(t, server, http.MethodGet, "read", newReply.GrantToken)
	reply := readDispatchReply(t, fresh)
	if fresh.Code != http.StatusOK || reply.Observation == nil || reply.Observation.Value != 22.5 || block.calls.Load() != 2 || reply.Observation.DeviceID != server.Identity() {
		t.Fatal("new scoped read reused a late prior-grant observation")
	}
}

func TestExternalReadProviderTerminationDoesNotCrashOrRetainCapacity(t *testing.T) {
	for _, kind := range []string{"panic", "goroutine exit"} {
		t.Run(kind, func(t *testing.T) {
			const private = "PRIVATE_GENERATED_PROVIDER_PANIC_PAYLOAD"
			var calls atomic.Int32
			provider := AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
				if calls.Add(1) == 1 {
					if kind == "panic" {
						panic(private)
					}
					runtime.Goexit()
				}
				value := 22.5
				return AdapterValue{Number: &value}, nil
			})
			server, _, token := readDispatchFixture(t, provider)
			first := readDispatchQuickRequest(t, server, http.MethodGet, "read", token)
			reply := readDispatchReply(t, first)
			if first.Code != http.StatusUnprocessableEntity || reply.Error != "provider_read_error" || reply.Observation != nil || strings.Contains(first.Body.String(), private) {
				t.Fatal("provider termination escaped containment or leaked private content")
			}
			// Completion is published only after release; an immediate sequential
			// request must not encounter a leftover busy slot from the first call.
			second := readDispatchQuickRequest(t, server, http.MethodGet, "read", token)
			fresh := readDispatchReply(t, second)
			if second.Code != http.StatusOK || fresh.Observation == nil || fresh.Observation.Value != 22.5 || calls.Load() != 2 {
				t.Fatal("terminated provider retained capacity or contaminated the next result")
			}
		})
	}
}

type readDispatchBlockingError struct {
	entered chan struct{}
	release <-chan struct{}
	once    sync.Once
}

func (e *readDispatchBlockingError) Error() string {
	e.once.Do(func() { close(e.entered) })
	<-e.release
	return "simulated_read_error"
}

func TestExternalReadProviderErrorFormattingDoesNotHoldStateLock(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	privateError := &readDispatchBlockingError{entered: entered, release: release}
	var calls atomic.Int32
	provider := AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
		if calls.Add(1) == 1 {
			return AdapterValue{}, privateError
		}
		value := 22.5
		return AdapterValue{Number: &value}, nil
	})
	server, _, token := readDispatchFixture(t, provider)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	read := readDispatchStart(server, ctx, token)
	readDispatchAwaitSignal(t, entered)
	workerDone := readDispatchWorkerDone(t, server)
	if metadata := readDispatchQuickRequest(t, server, http.MethodGet, "manifest", token); metadata.Code != http.StatusOK {
		t.Fatal("provider error formatting blocked unrelated metadata")
	}
	response := readDispatchAwait(t, read, time.Second)
	if response.Code != http.StatusUnprocessableEntity || readDispatchReply(t, response).Observation != nil {
		t.Fatal("blocked provider error escaped the request deadline")
	}
	if busy := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); busy.Code != http.StatusUnprocessableEntity || calls.Load() != 1 {
		t.Fatal("unfinished provider error formatting released worker capacity")
	}
	unblock()
	readDispatchAwaitSignal(t, workerDone)
	fresh := readDispatchQuickRequest(t, server, http.MethodGet, "read", token)
	if fresh.Code != http.StatusOK || readDispatchReply(t, fresh).Observation == nil || calls.Load() != 2 {
		t.Fatal("provider error completion did not release its own capacity")
	}
}
