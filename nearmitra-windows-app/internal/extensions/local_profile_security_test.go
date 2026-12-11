//go:build windows

package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Only the response projection is mutable. Identity, pairing, bearer checks and
// TLS execute through the real adapter implementation and a temporary test key.
type localProfileSecurityFixture struct {
	adapter *AdapterServer
	config  externalConfig
	manager *Manager
	catalog *LocalAdapterCatalog
	stop    func()
	mode    atomic.Value
}

func newLocalProfileSecurityFixture(t *testing.T, provider AdapterProvider) *localProfileSecurityFixture {
	t.Helper()
	profile := httpProfileFixture("http://127.0.0.1:1/reading")
	catalog, err := NewLocalHTTPProfileCatalog([]HTTPProfile{profile})
	if err != nil {
		t.Fatal(err)
	}
	definition := httpProfileDefinition(t, profile)
	definition.Provider = provider
	adapter := httpProfileSessionServer(t, filepath.Join(t.TempDir(), "identity.dpapi"), definition)
	f := &localProfileSecurityFixture{adapter: adapter, catalog: catalog}
	f.mode.Store("")
	host := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		out := httptest.NewRecorder()
		adapter.ServeHTTP(out, r)
		data := out.Body.Bytes()
		if out.Code == http.StatusOK && r.URL.Path == externalPrefix+"read" {
			var wire map[string]any
			if json.Unmarshal(data, &wire) != nil {
				t.Error("fixture could not decode its own reply")
				return
			}
			observation, ok := wire["observation"].(map[string]any)
			if !ok {
				t.Error("fixture lost its observation")
				return
			}
			switch f.mode.Load().(string) {
			case "missing":
				delete(observation, "value")
			case "null":
				observation["value"] = nil
			case "string":
				observation["value"] = "0"
			case "zero":
				observation["value"] = 0
			case "source kind":
				observation["source_kind"] = "operator_status_file"
			case "source suffix":
				observation["source_id"] = adapter.Identity() + ".another-source"
			case "unit":
				observation["unit"] = "percent"
			case "provenance":
				observation["simulated"] = false
			case "operation":
				observation["operation_id"] = ExternalTemperatureID
			}
			data, _ = json.Marshal(wire)
		}
		for key, values := range out.Header() {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(out.Code)
		_, _ = w.Write(data)
	}))
	host.Config.ErrorLog = log.New(io.Discard, "", 0)
	host.TLS = adapter.TLSConfig()
	host.StartTLS()
	f.stop = host.Close
	t.Cleanup(host.Close)
	ip, portText, err := net.SplitHostPort(host.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(portText)
	f.config = externalConfig{Version: 1, Host: ip, Port: port, Pin: adapter.Fingerprint(), OperationID: definition.Manifest.Capabilities[0].OperationID}
	f.manager = localProfileManager(t, catalog, &localProfileStore{})
	localProfilePair(t, f.manager, adapter, f.config)
	return f
}

func localProfileSecurityNumber(context.Context) (AdapterValue, error) {
	value := 22.5
	return AdapterValue{Number: &value}, nil
}

func TestLocalHTTPProfileSecurityInvalidScopeRetainsOnlyStaleHistory(t *testing.T) {
	for _, mode := range []string{"missing", "null", "source kind", "source suffix", "unit", "provenance", "operation"} {
		t.Run(mode, func(t *testing.T) {
			f := newLocalProfileSecurityFixture(t, AdapterProviderFunc(localProfileSecurityNumber))
			initial, err := f.manager.External().Read(context.Background())
			if err != nil || initial.LastObservation == nil || initial.Stale {
				t.Fatal("initial approved observation failed")
			}
			f.mode.Store(mode)
			failed, err := f.manager.External().Read(context.Background())
			if err != nil || failed.LastCheck.Status != "failed" || failed.LastObservation == nil || failed.LastObservation.Value != 22.5 || !failed.Stale || !failed.LastObservation.ObservedAt.Equal(initial.LastObservation.ObservedAt) || failed.Pairing != "paired" {
				t.Fatal("invalid scoped reply replaced history, remained fresh or altered identity")
			}
			caps := f.manager.Capabilities()
			if len(caps) != 1 || !caps[0].Stale || caps[0].LastObservation.SourceKind != "configured_http_report" {
				t.Fatal("shared saved projection promoted rejected provenance")
			}
		})
	}
}

func TestLocalHTTPProfileSecurityReplacementIdentityRejectedBeforeHTTPRequest(t *testing.T) {
	f := newLocalProfileSecurityFixture(t, AdapterProviderFunc(localProfileSecurityNumber))
	replacement := newLocalProfileSecurityFixture(t, AdapterProviderFunc(localProfileSecurityNumber))
	if f.adapter.Fingerprint() == replacement.adapter.Fingerprint() {
		t.Fatal("fixture keys were not independent")
	}
	before := replacement.adapter.Counts()
	c := f.manager.External().config
	c.Host, c.Port = replacement.config.Host, replacement.config.Port
	catalog, _ := catalogFromLocal(f.catalog)
	request := newAdapterRequestWithCatalog(c, "read", nil, catalog)
	result, err := externalCall(context.Background(), request)
	if err == nil || err.Error() != "identity_mismatch" || result.binding != nil || replacement.adapter.Counts().Requests != before.Requests {
		t.Fatal("replacement received a saved bearer or acquired transport authority")
	}
}

func TestLocalHTTPProfileSecurityCancelRemoveAndBusyDiscardLateResults(t *testing.T) {
	for _, remove := range []bool{false, true} {
		name := "cancel"
		if remove {
			name = "remove"
		}
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			started, release, completed := make(chan struct{}), make(chan struct{}), make(chan struct{})
			var releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(release) }) }
			provider := AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
				if calls.Add(1) > 1 {
					close(started)
					<-release // Deliberately ignores cancellation to prove late result rejection.
					defer close(completed)
				}
				return localProfileSecurityNumber(context.Background())
			})
			f := newLocalProfileSecurityFixture(t, provider)
			t.Cleanup(unblock)
			initial, err := f.manager.External().Read(context.Background())
			if err != nil || initial.LastObservation == nil {
				t.Fatal("initial observation failed")
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan ExternalState, 1)
			go func() { state, _ := f.manager.External().Read(ctx); done <- state }()
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("provider did not start")
			}
			if _, err := f.manager.External().Read(context.Background()); !errors.Is(err, ErrBusy) || calls.Load() != 2 {
				t.Fatal("busy attempt started duplicate work")
			}
			if remove {
				if _, err := f.manager.External().Remove(context.Background()); err != nil {
					t.Fatal("remove failed")
				}
			} else {
				cancel()
			}
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("cancel/remove waited for uncooperative provider")
			}
			unblock()
			select {
			case <-completed:
			case <-time.After(2 * time.Second):
				t.Fatal("fixture provider failed to drain")
			}
			state := f.manager.External().Snapshot()
			if !state.Stale || state.LastObservation == nil || !state.LastObservation.ObservedAt.Equal(initial.LastObservation.ObservedAt) || state.Enabled == remove {
				t.Fatal("late read replaced saved history or escaped removal")
			}
			if remove {
				if _, err := f.manager.External().Read(context.Background()); !errors.Is(err, ErrDisabled) || len(f.manager.Capabilities()) != 0 || calls.Load() != 2 {
					t.Fatal("removed scope remained readable")
				}
			}
		})
	}
}

func TestLocalHTTPProfileSecurityOfflineRetainsOnlyStaleHistory(t *testing.T) {
	f := newLocalProfileSecurityFixture(t, AdapterProviderFunc(localProfileSecurityNumber))
	initial, err := f.manager.External().Read(context.Background())
	if err != nil || initial.LastObservation == nil || initial.Stale {
		t.Fatal("initial observation failed")
	}
	f.stop()
	state, err := f.manager.External().Read(context.Background())
	if err != nil || state.LastCheck.Status != "offline" || state.Connected != "offline" || !state.Stale || state.LastObservation == nil || !state.LastObservation.ObservedAt.Equal(initial.LastObservation.ObservedAt) || state.LastObservation.Value != 22.5 {
		t.Fatal("unreachable adapter replaced saved reading or remained fresh")
	}
}
