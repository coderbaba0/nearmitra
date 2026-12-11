//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/internal/localfile"
	"nearmitra-windows-app/internal/resource"
)

// Storage contains only synthetic current-user DPAPI records. The fixture
// commits the exact existing format, letting a second owner test restart rules.
type localProfileStore struct{ data []byte }

func (s *localProfileStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{Exists: len(s.data) != 0, Data: bytes.Clone(s.data)}, nil
}
func (s *localProfileStore) Write(data []byte) localfile.WriteResult {
	s.data = bytes.Clone(data)
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func localProfileManager(t *testing.T, catalog *LocalAdapterCatalog, store *localProfileStore) *Manager {
	t.Helper()
	m, err := NewWithStoresAndCatalog(filepath.Join(t.TempDir(), "extensions.json"),
		func(string) localfile.Store { return &localProfileStore{} },
		func(string) (localfile.Store, error) { return store, nil }, catalog)
	if err != nil {
		t.Fatal("trusted local composition failed", err)
	}
	return m
}

func localProfileTLS(t *testing.T, path string, profile HTTPProfile) (*AdapterServer, externalConfig) {
	t.Helper()
	s := httpProfileSessionServer(t, path, httpProfileDefinition(t, profile))
	host := httptest.NewUnstartedServer(s)
	host.TLS = s.TLSConfig()
	host.StartTLS()
	t.Cleanup(host.Close)
	ip, portText, err := net.SplitHostPort(host.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(portText)
	return s, externalConfig{Version: 1, Host: ip, Port: port, Pin: s.Fingerprint(), OperationID: s.definition.Manifest.Capabilities[0].OperationID}
}

func localProfilePair(t *testing.T, m *Manager, server *AdapterServer, c externalConfig) {
	t.Helper()
	s, err := m.External().PairForOperation(context.Background(), c.Host, c.Port, c.Pin, server.PairingCode(), c.OperationID)
	if err != nil || !s.Enabled || s.Pairing != "paired" || s.LastObservation != nil {
		t.Fatal("explicit exact-profile pairing failed or inherited another reading", err)
	}
}

func TestLocalHTTPProfileManagerUsesPinnedReadsAndSavedWorkspace(t *testing.T) {
	var readsA, readsB atomic.Int32
	var failA atomic.Bool
	a := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		readsA.Add(1)
		if failA.Load() {
			io.WriteString(w, `{"sensor":{"value":null}}`)
			return
		}
		io.WriteString(w, `{"sensor":{"value":22.5},"private":"NOT_EXPORTED"}`)
	}))
	defer a.Close()
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		readsB.Add(1)
		io.WriteString(w, `{"sensor":{"value":60}}`)
	}))
	defer b.Close()
	pa, pb := httpProfileFixture(a.URL), httpProfileFixture(b.URL)
	pb.ID, pb.Unit, pb.Simulated = "lab-humidity", "percent", false
	catalog, err := NewLocalHTTPProfileCatalog([]HTTPProfile{pa, pb})
	if err != nil {
		t.Fatal(err)
	}
	tsa, ca := localProfileTLS(t, filepath.Join(t.TempDir(), "a.dpapi"), pa)
	tsb, cb := localProfileTLS(t, filepath.Join(t.TempDir(), "b.dpapi"), pb)
	plain := localProfileManager(t, nil, &localProfileStore{})
	if _, err = plain.External().PairForOperation(context.Background(), ca.Host, ca.Port, ca.Pin, tsa.PairingCode(), ca.OperationID); err == nil || tsa.Counts().PairAttempts != 0 {
		t.Fatal("remote manifest or operation registered itself in the default client")
	}
	ma, mb := localProfileManager(t, catalog, &localProfileStore{}), localProfileManager(t, catalog, &localProfileStore{})
	localProfilePair(t, ma, tsa, ca)
	localProfilePair(t, mb, tsb, cb)
	for _, m := range []*Manager{ma, mb} {
		if _, err = m.External().Test(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if readsA.Load() != 0 || readsB.Load() != 0 {
		t.Fatal("construction, approval or metadata initiated an upstream read")
	}
	for i, m := range []*Manager{ma, mb} {
		s, err := m.External().Read(context.Background())
		want := []float64{22.5, 60}[i]
		if err != nil || s.LastObservation == nil || s.LastObservation.Value != want || s.LastObservation.SourceKind != "configured_http_report" || s.LastObservation.Simulated != (i == 0) || s.Stale {
			t.Fatal("pinned read lost typed value, source or declared provenance", err)
		}
		workspace := resource.NewWorkspace(resource.WorkspacePorts{
			Peers: func() resource.PeerSnapshot { return nil },
			Audio: func() resource.AudioSnapshot { return resource.AudioSnapshot{} },
			Scale: func() resource.ScaleResource { return resource.ScaleResource{} }, Extensions: m,
		})
		for n := 0; n < 20; n++ {
			view := workspace.Snapshot()
			if len(view.ExtensionCapabilities) != 1 || view.ExtensionCapabilities[0].LastObservation.Value != want {
				t.Fatal("shared saved Workspace disagreed with the explicit read")
			}
			data, _ := json.Marshal(view)
			for _, private := range []string{"127.0.0.1", "NOT_EXPORTED", `"value_path":`, `"endpoint":`, m.External().config.Token} {
				if private != "" && bytes.Contains(data, []byte(private)) {
					t.Fatal("saved shared projection exposed configuration, token or raw upstream data")
				}
			}
		}
	}
	if readsA.Load() != 1 || readsB.Load() != 1 || ca.Pin == cb.Pin {
		t.Fatal("cached consumers triggered a read or separate instances shared a key")
	}
	failA.Store(true)
	s, err := ma.External().Read(context.Background())
	if err != nil || s.LastCheck.Status != "read_error" || s.LastObservation == nil || s.LastObservation.Value != 22.5 || !s.Stale || readsA.Load() != 2 {
		t.Fatal("failed read replaced a prior value or failed to mark it stale", err)
	}
	if _, err = ma.External().Remove(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = ma.External().Read(context.Background()); err == nil || readsA.Load() != 2 || len(ma.Capabilities()) != 0 {
		t.Fatal("removed access remained readable")
	}
}

func TestLocalHTTPProfileSavedGrantRequiresExactStartupCatalog(t *testing.T) {
	var reads atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		io.WriteString(w, `{"sensor":{"value":0}}`)
	}))
	defer upstream.Close()
	profile := httpProfileFixture(upstream.URL)
	catalog, err := NewLocalHTTPProfileCatalog([]HTTPProfile{profile})
	if err != nil {
		t.Fatal(err)
	}
	server, c := localProfileTLS(t, filepath.Join(t.TempDir(), "server.dpapi"), profile)
	store := &localProfileStore{}
	m := localProfileManager(t, catalog, store)
	localProfilePair(t, m, server, c)
	ciphertext := bytes.Clone(store.data)
	if validExternalAccess(accessGuardedDecode(t, ciphertext)) {
		t.Fatal("default v1 reader accepted an unregistered custom operation")
	}
	for _, tc := range []struct {
		name        string
		catalog     *LocalAdapterCatalog
		wantEnabled bool
	}{
		{name: "same approved profile", catalog: catalog, wantEnabled: true},
		{name: "profile absent", catalog: nil},
		{name: "changed unit", catalog: func() *LocalAdapterCatalog {
			p := profile
			p.Unit = "percent"
			v, e := NewLocalHTTPProfileCatalog([]HTTPProfile{p})
			if e != nil {
				t.Fatal(e)
			}
			return v
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copyStore := &localProfileStore{data: bytes.Clone(ciphertext)}
			reloaded := localProfileManager(t, tc.catalog, copyStore)
			state := reloaded.External().Snapshot()
			if state.Enabled != tc.wantEnabled || state.LastObservation != nil || !bytes.Equal(copyStore.data, ciphertext) || reads.Load() != 0 {
				t.Fatal("reload expanded authority, wrote the record or restored live readings")
			}
			if !tc.wantEnabled {
				if _, err := reloaded.External().Read(context.Background()); err == nil || reads.Load() != 0 {
					t.Fatal("unregistered saved scope reached the network")
				}
				return
			}
			state, err := reloaded.External().Read(context.Background())
			if err != nil || state.LastObservation == nil || state.LastObservation.Value != 0 || state.Stale {
				t.Fatal("valid zero was not accepted after authenticated explicit read", err)
			}
		})
		// Each subcase's startup/no-I/O assertion uses its own initial count.
		reads.Store(0)
	}
	profile.Enabled = false
	if _, err := NewLocalHTTPProfileCatalog([]HTTPProfile{profile}); err == nil {
		t.Fatal("disabled local profile became selectable")
	}
	var calls int
	if _, err := NewWithStoresAndCatalog("unused", func(string) localfile.Store { calls++; return nil }, func(string) (localfile.Store, error) { calls++; return nil, nil }, &LocalAdapterCatalog{}); err == nil || calls != 0 {
		t.Fatal("invalid opaque catalog reached stores or silently used defaults")
	}
}

func TestLocalHTTPProfileSameKeyDifferentScopeClearsSavedReading(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, `{"sensor":{"value":22.5}}`) }))
	defer upstream.Close()
	a, b := httpProfileFixture(upstream.URL), httpProfileFixture(upstream.URL)
	b.ID, b.Unit = "other-reading", "percent"
	catalog, err := NewLocalHTTPProfileCatalog([]HTTPProfile{a, b})
	if err != nil {
		t.Fatal(err)
	}
	identityPath := filepath.Join(t.TempDir(), "same-key.dpapi")
	serverA, ca := localProfileTLS(t, identityPath, a)
	m := localProfileManager(t, catalog, &localProfileStore{})
	localProfilePair(t, m, serverA, ca)
	s, _ := m.External().Read(context.Background())
	if s.LastObservation == nil {
		t.Fatal("first scope had no observation")
	}
	if _, err = m.External().Remove(context.Background()); err != nil {
		t.Fatal(err)
	}
	serverB, cb := localProfileTLS(t, identityPath, b)
	if ca.Pin != cb.Pin || ca.OperationID == cb.OperationID {
		t.Fatal("fixture did not retain its key while changing scope")
	}
	localProfilePair(t, m, serverB, cb)
	s = m.External().Snapshot()
	if s.LastObservation != nil || s.LastObservationReceivedAt != nil || s.Manifest.Capabilities[0].OperationID != cb.OperationID || len(m.Capabilities()) != 1 {
		t.Fatal("same key transferred another resource's previous observation")
	}
	serialized, _ := json.Marshal(m.Capabilities())
	if strings.Contains(string(serialized), ca.OperationID) {
		t.Fatal("old scope survived in shared capability state")
	}
}
