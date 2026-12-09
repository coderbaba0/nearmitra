package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func startExternal(t *testing.T, profile, mode, addr string) (*ExternalSimulator, *httptest.Server, externalConfig) {
	t.Helper()
	sim, err := NewExternalSimulator(profile, mode, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(sim)
	if addr != "" {
		server.Listener.Close()
		server.Listener, err = net.Listen("tcp4", addr)
		if err != nil {
			t.Fatal(err)
		}
	}
	server.TLS = sim.TLSConfig()
	server.StartTLS()
	t.Cleanup(server.Close)
	host, portText, _ := net.SplitHostPort(server.Listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	return sim, server, externalConfig{Version: 1, Host: host, Port: port, Pin: sim.Fingerprint()}
}
func pairExternal(t *testing.T, m *ExternalManager, s *ExternalSimulator, c externalConfig) {
	t.Helper()
	state, err := m.Pair(context.Background(), c.Host, c.Port, c.Pin, s.PairingCode())
	if err != nil || !state.Enabled || state.Pairing != "paired" {
		t.Fatalf("pair: %+v %v", state, err)
	}
}
func TestExternalAuthenticatedLifecycleAndSavedProjection(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "identity.dpapi")
	sim, server, c := startExternal(t, profile, "online", "")
	addr := server.Listener.Addr().String()
	clientFile := filepath.Join(t.TempDir(), "access.dpapi")
	m := NewExternalManager(clientFile)
	state, err := m.Pair(context.Background(), c.Host, c.Port, randomSecret(), sim.PairingCode())
	if err != nil || state.Enabled || sim.Counts().PairAttempts != 0 {
		t.Fatal("unverified TLS identity received pairing secret")
	}
	state, _ = m.Pair(context.Background(), c.Host, c.Port, c.Pin, randomSecret())
	if state.Enabled {
		t.Fatal("wrong code paired")
	}
	pairExternal(t, m, sim, c)
	if sim.Counts().Reads != 0 || m.Snapshot().LastObservation != nil {
		t.Fatal("pairing read a sensor")
	}
	if state, err = m.Test(context.Background()); err != nil || state.Connected != "connected" || sim.Counts().Reads != 0 {
		t.Fatal("metadata test performed sensor read")
	}
	state, err = m.Read(context.Background())
	if err != nil || state.LastObservation == nil || state.LastObservation.Value != 22.5 || !state.LastObservation.Simulated || state.Stale {
		t.Fatal(state, err)
	}
	before := sim.Counts()
	for i := 0; i < 3; i++ {
		m.Snapshot()
		caps := m.Capabilities()
		data, _ := json.Marshal(caps)
		if len(caps) != 1 || bytes.Contains(data, []byte(c.Host)) || bytes.Contains(data, []byte(m.config.Token)) || bytes.Contains(data, []byte("pairing_code")) {
			t.Fatal("endpoint/credential leaked")
		}
	}
	if sim.Counts() != before {
		t.Fatal("saved capability read contacted simulator")
	}
	reloaded := NewExternalManager(clientFile)
	if !reloaded.Snapshot().Enabled || sim.Counts() != before {
		t.Fatal("preference reload performed I/O or lost grant")
	}
	raw, _ := os.ReadFile(clientFile)
	if bytes.Contains(raw, []byte(m.config.Token)) {
		t.Fatal("credential stored in plaintext")
	}
	server.Close()
	state, _ = m.Read(context.Background())
	if !state.Stale || state.LastObservation.Value != 22.5 || state.LastCheck.Status != "offline" {
		t.Fatal("offline fabricated/lost value", state)
	}
	sim2, server2, _ := startExternal(t, profile, "read_error", addr)
	if sim2.Identity() != sim.Identity() {
		t.Fatal("restart changed identity")
	}
	state, _ = m.Read(context.Background())
	if state.LastCheck.Status != "read_error" || !state.Stale || state.Connected != "connected" {
		t.Fatal(state)
	}
	state, _ = m.Test(context.Background())
	if !state.Stale {
		t.Fatal("metadata check refreshed old sensor reading")
	}
	server2.Close()
	sim3, _, _ := startExternal(t, profile, "online", addr)
	state, _ = m.Read(context.Background())
	if state.Stale || state.LastCheck.Status != "success" {
		t.Fatal("restart did not restore authenticated read", state)
	}
	old := m.config
	state, err = m.Remove(context.Background())
	if err != nil || state.Enabled || !state.Stale || len(m.Capabilities()) != 0 {
		t.Fatal(state, err)
	}
	before = sim3.Counts()
	if _, err = m.Read(context.Background()); err != ErrDisabled || sim3.Counts() != before {
		t.Fatal("removed extension contacted server")
	}
	if _, err = externalCall(context.Background(), newAdapterRequest(old, "read", nil)); err == nil {
		t.Fatal("server did not revoke copied token")
	}
	if NewExternalManager(clientFile).Snapshot().Enabled {
		t.Fatal("removal did not persist")
	}
}
func TestDifferentInstanceAtSameAddressNeverInheritsGrantOrReading(t *testing.T) {
	sim, a, c := startExternal(t, filepath.Join(t.TempDir(), "a.dpapi"), "online", "")
	addr := a.Listener.Addr().String()
	m := NewExternalManager(filepath.Join(t.TempDir(), "access"))
	pairExternal(t, m, sim, c)
	m.Read(context.Background())
	a.Close()
	other, _, next := startExternal(t, filepath.Join(t.TempDir(), "b.dpapi"), "online", addr)
	state, _ := m.Read(context.Background())
	if state.Pairing != "identity_mismatch" || !state.Stale || len(m.Capabilities()) != 0 || other.Counts().Reads != 0 {
		t.Fatal("replacement inherited access", state)
	}
	if _, err := m.Pair(context.Background(), next.Host, next.Port, next.Pin, other.PairingCode()); err == nil {
		t.Fatal("re-paired without removing old grant")
	}
	m.Remove(context.Background())
	pairExternal(t, m, other, next)
	if m.Snapshot().LastObservation != nil {
		t.Fatal("replacement inherited previous reading")
	}
	m.Read(context.Background())
	if m.Snapshot().LastObservation.DeviceID != other.Identity() {
		t.Fatal("wrong source identity")
	}
}
func TestExternalRemoveDiscardsInflightRead(t *testing.T) {
	sim, _, c := startExternal(t, filepath.Join(t.TempDir(), "sim"), "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	pairExternal(t, m, sim, c)
	m.Read(context.Background())
	old := *m.Snapshot().LastObservation
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	m.call = simulatedVerifiedAdapterTransport(func(ctx context.Context, c externalConfig, action string, body any) (externalReply, error) {
		if action == "read" {
			close(entered)
			<-release
		}
		return externalReply{Version: 1, InstanceID: sim.Identity(), Observation: &old}, nil
	})
	go func() { m.Read(context.Background()); close(done) }()
	<-entered
	if _, err := m.Read(context.Background()); err != ErrBusy {
		t.Fatal("overlapping read allowed")
	}
	m.Remove(context.Background())
	close(release)
	<-done
	state := m.Snapshot()
	if state.Enabled || !state.Stale || state.LastCheck.Status != "removed" || len(m.Capabilities()) != 0 {
		t.Fatal("late read restored access", state)
	}
}
func TestExternalRedirectDoesNotForwardCredentials(t *testing.T) {
	sim, server, c := startExternal(t, filepath.Join(t.TempDir(), "sim"), "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	pairExternal(t, m, sim, c)
	var received atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { received.Add(1) }))
	defer target.Close()
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 302) })
	state, _ := m.Read(context.Background())
	if received.Load() != 0 || state.LastCheck.Reason != "Redirect refused; no credentials forwarded." {
		t.Fatal("redirect leaked authentication", state)
	}
}
func TestExternalValidationAndCredentialCorruptionFailClosed(t *testing.T) {
	for _, host := range []string{"example.com", "8.8.8.8", "0.0.0.0", "127.0.0.1:9000", "http://127.0.0.1"} {
		if validateEndpoint(host, 43917) == nil {
			t.Fatal(host)
		}
	}
	path := filepath.Join(t.TempDir(), "broken")
	os.WriteFile(path, []byte("not DPAPI"), 0600)
	if NewExternalManager(path).Snapshot().Enabled {
		t.Fatal("invalid access enabled")
	}
	if _, err := NewExternalSimulator(path, "online", nil); err == nil {
		t.Fatal("corrupt identity silently regenerated")
	}
	sim, _, c := startExternal(t, filepath.Join(t.TempDir(), "sim"), "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	pairExternal(t, m, sim, c)
	m.Read(context.Background())
	o := *m.Snapshot().LastObservation
	o.Simulated = false
	// This simulated transport still supplies the expected wire identity; only
	// observation provenance/value changes below, never transport authentication.
	m.call = simulatedVerifiedAdapterTransport(func(_ context.Context, c externalConfig, _ string, _ any) (externalReply, error) {
		return externalReply{Version: 1, InstanceID: adapterInstanceID(c.Pin, selectedOperation(c)), Observation: &o}, nil
	})
	state, _ := m.Read(context.Background())
	if !state.Stale || state.LastCheck.Status == "success" {
		t.Fatal("unmarked physical data accepted")
	}
	o.Simulated = true
	o.Value = 0
	o.ObservedAt = time.Now()
	state, _ = m.Read(context.Background())
	if state.LastObservation.Value != 0 || state.Stale {
		t.Fatal("valid typed zero rejected")
	}
}

func TestExternalWireRejectsMissingNumberAndBoundsCancellation(t *testing.T) {
	sim, server, c := startExternal(t, filepath.Join(t.TempDir(), "sim"), "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	pairExternal(t, m, sim, c)
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"version": 1, "instance_id": sim.Identity(), "observation": map[string]any{"extension_id": ExternalSimulatorID, "operation_id": ExternalTemperatureID, "device_id": sim.Identity(), "source_id": sim.Identity() + ".temperature", "value_type": "number", "unit": "degC", "observed_at": time.Now(), "simulated": true}})
	})
	state, _ := m.Read(context.Background())
	if state.LastObservation != nil || state.LastCheck.Status == "success" {
		t.Fatal("missing number became zero")
	}
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	start := time.Now()
	state, _ = m.Read(ctx)
	if state.LastCheck.Status != "timeout" || time.Since(start) > time.Second {
		t.Fatal("cancellation not bounded", state)
	}
}
