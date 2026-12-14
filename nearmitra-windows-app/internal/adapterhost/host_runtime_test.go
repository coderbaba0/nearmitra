//go:build windows

package adapterhost

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/identity"
)

type hostedRuntimeFixture struct {
	adapter *extensions.AdapterServer
	address string
	cancel  context.CancelFunc
	done    chan struct{}
	err     error
	client  *http.Client
}

func startHostedRuntime(t *testing.T, identityPath, address string, provider extensions.AdapterProvider, announce func(context.Context) error, budget time.Duration) *hostedRuntimeFixture {
	return startHostedRuntimeWithCounts(t, identityPath, address, provider, announce, budget, nil)
}

func startHostedRuntimeWithCounts(t *testing.T, identityPath, address string, provider extensions.AdapterProvider, announce func(context.Context) error, budget time.Duration, counts func(extensions.SimulatorCounts)) *hostedRuntimeFixture {
	t.Helper()
	definition, err := extensions.TemperatureAdapter("online")
	if err != nil {
		t.Fatal(err)
	}
	if provider != nil {
		definition.Provider = provider
	}
	sim, err := extensions.NewAdapterServer(identityPath, definition, counts)
	if err != nil {
		t.Fatal("temporary adapter could not be constructed", err)
	}
	listener, err := net.Listen("tcp4", address)
	if err != nil {
		t.Fatal("temporary adapter listener failed", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	f := &hostedRuntimeFixture{adapter: sim, address: listener.Addr().String(), cancel: cancel, done: make(chan struct{})}
	f.client = &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true,
			VerifyConnection: func(state tls.ConnectionState) error {
				if state.Version != tls.VersionTLS13 || len(state.PeerCertificates) == 0 || identity.FingerprintSPKI(state.PeerCertificates[0].RawSubjectPublicKeyInfo) != sim.Fingerprint() {
					return errors.New("temporary fixture identity mismatch")
				}
				return nil
			}}}}
	go func() { f.err = serveHostedAdapterWithin(ctx, listener, sim, sim, announce, budget); close(f.done) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-f.done:
		case <-time.After(time.Second):
			t.Error("owned test runtime failed to return")
		}
		f.client.CloseIdleConnections()
	})
	return f
}

func hostedRuntimeJSON(t *testing.T, f *hostedRuntimeFixture, action, token string, body any) (int, map[string]json.RawMessage) {
	t.Helper()
	method := http.MethodGet
	var data []byte
	if body != nil {
		method = http.MethodPost
		data, _ = json.Marshal(body)
	}
	r, err := http.NewRequest(method, "https://"+f.address+"/extension/v1/"+action, bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := f.client.Do(r)
	if err != nil {
		t.Fatal("actual pinned TLS fixture failed", err)
	}
	defer response.Body.Close()
	if response.TLS == nil || !response.TLS.HandshakeComplete || response.TLS.Version != tls.VersionTLS13 {
		t.Fatal("listener wrapper lost TLS handshake evidence")
	}
	encoded, err := io.ReadAll(io.LimitReader(response.Body, 16385))
	var reply map[string]json.RawMessage
	if err != nil || len(encoded) > 16384 || json.Unmarshal(encoded, &reply) != nil || bytes.Contains(encoded, []byte("PRIVATE_PROVIDER_PANIC")) {
		t.Fatal("runtime returned invalid/private protocol metadata")
	}
	return response.StatusCode, reply
}

func hostedRuntimePair(t *testing.T, f *hostedRuntimeFixture) string {
	t.Helper()
	status, reply := hostedRuntimeJSON(t, f, "pair", "", map[string]any{"version": 1, "operation_id": extensions.ExternalTemperatureID, "pairing_code": f.adapter.PairingCode()})
	var token string
	_ = json.Unmarshal(reply["grant_token"], &token)
	if status != 200 || len(token) != 64 {
		t.Fatal("actual host pairing failed")
	}
	return token
}

func stopHostedRuntime(t *testing.T, f *hostedRuntimeFixture, want error) {
	t.Helper()
	f.cancel()
	select {
	case <-f.done:
	case <-time.After(time.Second):
		t.Fatal("host runtime exceeded its bounded test shutdown")
	}
	if !errors.Is(f.err, want) {
		t.Fatalf("shutdown category = %v, want %v", f.err, want)
	}
}

func TestHostedRuntimeActualTLSStopAndRestartPreservesGrant(t *testing.T) {
	path := filepath.Join(t.TempDir(), "identity.dpapi")
	first := startHostedRuntime(t, path, "127.0.0.1:0", nil, nil, 500*time.Millisecond)
	token := hostedRuntimePair(t, first)
	status, reply := hostedRuntimeJSON(t, first, "read", token, nil)
	if status != 200 || reply["observation"] == nil {
		t.Fatal("authenticated runtime did not read")
	}
	stopHostedRuntime(t, first, nil)
	if conn, err := net.DialTimeout("tcp4", first.address, 100*time.Millisecond); err == nil {
		conn.Close()
		t.Fatal("stopped runtime still accepts connections")
	}
	second := startHostedRuntime(t, path, first.address, nil, nil, 500*time.Millisecond)
	if second.adapter.Fingerprint() != first.adapter.Fingerprint() {
		t.Fatal("restart regenerated an existing identity")
	}
	status, reply = hostedRuntimeJSON(t, second, "read", token, nil)
	if status != 200 || reply["observation"] == nil {
		t.Fatal("stopping was incorrectly treated as durable grant revocation")
	}
	stopHostedRuntime(t, second, nil)
}

func TestHostedRuntimeProviderPanicDoesNotCrashHostOrPoisonSequentialRead(t *testing.T) {
	var calls atomic.Int32
	provider := extensions.AdapterProviderFunc(func(context.Context) (extensions.AdapterValue, error) {
		if calls.Add(1) == 1 {
			panic("PRIVATE_PROVIDER_PANIC")
		}
		value := 22.5
		return extensions.AdapterValue{Number: &value}, nil
	})
	f := startHostedRuntime(t, filepath.Join(t.TempDir(), "identity.dpapi"), "127.0.0.1:0", provider, nil, 500*time.Millisecond)
	token := hostedRuntimePair(t, f)
	status, reply := hostedRuntimeJSON(t, f, "read", token, nil)
	if status != 422 || reply["observation"] != nil {
		t.Fatal("provider panic produced an observation")
	}
	status, reply = hostedRuntimeJSON(t, f, "read", token, nil)
	if status != 200 || reply["observation"] == nil || calls.Load() != 2 {
		t.Fatal("provider panic retained capacity or lost the running host")
	}
	stopHostedRuntime(t, f, nil)
}

func TestHostedRuntimeObserverFailureIsNotReportedAsDeadline(t *testing.T) {
	entered := make(chan struct{})
	f := startHostedRuntimeWithCounts(t, filepath.Join(t.TempDir(), "identity.dpapi"), "127.0.0.1:0", nil, nil, 500*time.Millisecond, func(extensions.SimulatorCounts) {
		close(entered)
		panic("PRIVATE_OBSERVER_PANIC")
	})
	f.adapter.PublishCounts()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("test observer did not start")
	}
	_ = hostedRuntimePair(t, f) // Failed optional statistics do not grant or block access.
	stopHostedRuntime(t, f, errHostedCleanup)
	if errors.Is(f.err, errHostedShutdownPending) || strings.Contains(f.err.Error(), "PRIVATE_") {
		t.Fatal("completed observer failure was mislabeled as a timeout or leaked details")
	}
}

func TestHostedRuntimeCancellationDrainsCooperativeProvider(t *testing.T) {
	entered, providerDone := make(chan struct{}), make(chan struct{})
	f := startHostedRuntime(t, filepath.Join(t.TempDir(), "identity.dpapi"), "127.0.0.1:0", extensions.AdapterProviderFunc(func(ctx context.Context) (extensions.AdapterValue, error) {
		close(entered)
		<-ctx.Done()
		close(providerDone)
		return extensions.AdapterValue{}, ctx.Err()
	}), nil, 500*time.Millisecond)
	token := hostedRuntimePair(t, f)
	readDone := make(chan bool, 1)
	go func() {
		r, _ := http.NewRequest(http.MethodGet, "https://"+f.address+"/extension/v1/read", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		response, err := f.client.Do(r)
		if err != nil {
			readDone <- false
			return
		}
		defer response.Body.Close()
		readDone <- response.StatusCode == 200
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("provider did not start")
	}
	stopHostedRuntime(t, f, nil)
	select {
	case <-providerDone:
	default:
		t.Fatal("host returned success before cooperative cleanup completed")
	}
	select {
	case success := <-readDone:
		if success {
			t.Fatal("cancelled provider returned a successful read")
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled HTTP request remained pending")
	}
}

func TestHostedRuntimeUncooperativeProviderReportsPendingAndStopsHTTP(t *testing.T) {
	entered, release, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
	f := startHostedRuntime(t, filepath.Join(t.TempDir(), "identity.dpapi"), "127.0.0.1:0", extensions.AdapterProviderFunc(func(context.Context) (extensions.AdapterValue, error) {
		close(entered)
		<-release
		close(returned)
		value := 22.5
		return extensions.AdapterValue{Number: &value}, nil
	}), nil, 80*time.Millisecond)
	defer func() {
		close(release)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := f.adapter.Close(ctx); err != nil {
			t.Error("released test provider did not drain", err)
		}
	}()
	token := hostedRuntimePair(t, f)
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		r, _ := http.NewRequest(http.MethodGet, "https://"+f.address+"/extension/v1/read", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		response, err := f.client.Do(r)
		if err == nil {
			response.Body.Close()
		}
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("provider did not start")
	}
	stopHostedRuntime(t, f, errHostedShutdownPending)
	select {
	case <-returned:
		t.Fatal("fixture did not retain uncooperative provider work")
	default:
	}
	if conn, err := net.DialTimeout("tcp4", f.address, 100*time.Millisecond); err == nil {
		conn.Close()
		t.Fatal("pending provider allowed new HTTP connections")
	}
	select {
	case <-readDone:
	case <-time.After(time.Second):
		t.Fatal("deadline did not terminate the HTTP request")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if !errors.Is(f.adapter.Close(ctx), context.DeadlineExceeded) {
		t.Fatal("host reported an uncooperative provider as stopped")
	}
}

func TestHostedRuntimeWaitsForAnnouncementOrReportsDeadline(t *testing.T) {
	for _, mode := range []string{"cooperative", "failure", "uncooperative"} {
		t.Run(mode, func(t *testing.T) {
			entered, returned, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
			defer close(release)
			announce := func(ctx context.Context) error {
				close(entered)
				defer close(returned)
				switch mode {
				case "failure":
					return errors.New("PRIVATE_DISCOVERY_ERROR")
				case "uncooperative":
					<-release
					return nil
				default:
					<-ctx.Done()
					return nil
				}
			}
			f := startHostedRuntime(t, filepath.Join(t.TempDir(), "identity.dpapi"), "127.0.0.1:0", nil, announce, 80*time.Millisecond)
			select {
			case <-entered:
			case <-time.After(time.Second):
				t.Fatal("announcement did not start")
			}
			want := error(nil)
			if mode == "failure" {
				want = errHostedAnnouncement
				// Establish announcement-driven shutdown before requesting root
				// cancellation. Entering the callback does not publish its error;
				// cancelling there can legitimately win the runtime's select.
				select {
				case <-f.done:
				case <-time.After(time.Second):
					t.Fatal("announcement failure did not shut down its runtime")
				}
			}
			if mode == "uncooperative" {
				want = errHostedShutdownPending
			}
			stopHostedRuntime(t, f, want)
			if f.err != nil && strings.Contains(f.err.Error(), "PRIVATE_") {
				t.Fatal("native discovery error leaked through runtime status")
			}
			select {
			case <-returned:
				if mode == "uncooperative" {
					t.Fatal("uncooperative announcement was not retained")
				}
			default:
				if mode != "uncooperative" {
					t.Fatal("host returned before announcement exited")
				}
			}
		})
	}
}

type failedHostedListener struct {
	address net.Addr
	closed  atomic.Bool
}

func (l *failedHostedListener) Accept() (net.Conn, error) {
	return nil, errors.New("PRIVATE_ACCEPT_ERROR")
}
func (l *failedHostedListener) Close() error   { l.closed.Store(true); return nil }
func (l *failedHostedListener) Addr() net.Addr { return l.address }

func TestHostedRuntimeServeFailureDrainsBeforeReturning(t *testing.T) {
	definition, _ := extensions.TemperatureAdapter("online")
	sim, err := extensions.NewAdapterServer(filepath.Join(t.TempDir(), "identity.dpapi"), definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &failedHostedListener{address: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1}}
	err = serveHostedAdapterWithin(context.Background(), l, sim, sim, nil, 100*time.Millisecond)
	if !errors.Is(err, errHostedServe) || !l.closed.Load() || strings.Contains(err.Error(), "PRIVATE_") {
		t.Fatal("listener failure was not contained and normalized", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if sim.Close(ctx) != nil {
		t.Fatal("failed listener returned before provider cleanup")
	}
}

type blockedConnectionObserver struct {
	adapter  *extensions.AdapterServer
	entered  chan struct{}
	release  chan struct{}
	returned chan struct{}
}

func (a *blockedConnectionObserver) TLSConfig() *tls.Config          { return a.adapter.TLSConfig() }
func (a *blockedConnectionObserver) Close(ctx context.Context) error { return a.adapter.Close(ctx) }
func (a *blockedConnectionObserver) ConnectionObserved() {
	close(a.entered)
	<-a.release
	close(a.returned)
}

func TestHostedRuntimeForceCloseCannotBypassDeadlineOnBlockedConnState(t *testing.T) {
	definition, _ := extensions.TemperatureAdapter("online")
	sim, err := extensions.NewAdapterServer(filepath.Join(t.TempDir(), "identity.dpapi"), definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	observer := &blockedConnectionObserver{adapter: sim, entered: make(chan struct{}), release: make(chan struct{}), returned: make(chan struct{})}
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(observer.release) }) }
	defer release()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- serveHostedAdapterWithin(ctx, listener, observer, sim, nil, 80*time.Millisecond) }()
	client, err := net.DialTimeout("tcp4", listener.Addr().String(), time.Second)
	if err != nil {
		release()
		cancel()
		t.Fatal(err)
	}
	defer client.Close()
	select {
	case <-observer.entered:
	case <-time.After(time.Second):
		release()
		cancel()
		t.Fatal("actual HTTP accept loop did not enter ConnState")
	}
	cancel()
	select {
	case err = <-done:
		if !errors.Is(err, errHostedShutdownPending) {
			t.Fatal("blocked network cleanup was not reported as pending", err)
		}
	case <-time.After(time.Second):
		// Release the fixture before failing, so the old synchronous Close
		// regression cannot hang the test process or leave an owned socket.
		release()
		select {
		case <-done:
		case <-time.After(time.Second):
		}
		t.Fatal("synchronous force-close bypassed the shared shutdown deadline")
	}
	select {
	case <-observer.returned:
		t.Fatal("fixture was not still blocking cleanup")
	default:
	}
	if retry, e := net.DialTimeout("tcp4", listener.Addr().String(), 100*time.Millisecond); e == nil {
		retry.Close()
		t.Fatal("deadline-pending runtime continued accepting connections")
	}
	release()
	select {
	case <-observer.returned:
	case <-time.After(time.Second):
		t.Fatal("released connection observer did not return")
	}
	_ = client.SetReadDeadline(time.Now().Add(time.Second))
	if _, e := client.Read(make([]byte, 1)); e == nil {
		t.Fatal("forced shutdown did not close the admitted connection after release")
	} else if n, ok := e.(net.Error); ok && n.Timeout() {
		t.Fatal("connection cleanup remained blocked after its observer returned")
	}
	rebound, err := net.Listen("tcp4", listener.Addr().String())
	if err != nil {
		t.Fatal("released host port could not be reused", err)
	}
	_ = rebound.Close()
}
