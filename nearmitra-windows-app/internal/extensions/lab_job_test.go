package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/google/jsonschema-go/jsonschema"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeJob(t *testing.T, path, status string) {
	t.Helper()
	data, _ := json.Marshal(map[string]any{"schema_version": 1, "job_id": "job-001", "status": status, "source_timestamp": time.Now().UTC()})
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func startJob(t *testing.T, file, profile, addr string) (*AdapterServer, *httptest.Server, externalConfig) {
	t.Helper()
	definition, err := NewJobFileAdapter(file)
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewAdapterServer(profile, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	http := httptest.NewUnstartedServer(server)
	if addr != "" {
		http.Listener.Close()
		http.Listener, err = net.Listen("tcp4", addr)
		if err != nil {
			t.Fatal(err)
		}
	}
	http.TLS = server.TLSConfig()
	http.StartTLS()
	t.Cleanup(http.Close)
	host, p, _ := net.SplitHostPort(http.Listener.Addr().String())
	port, _ := strconv.Atoi(p)
	return server, http, externalConfig{Version: 1, Host: host, Port: port, Pin: server.Fingerprint(), OperationID: LabJobReadID}
}
func TestJobProviderValidationAndWhitelistedData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "status.json")
	definition, err := NewJobFileAdapter(path)
	if err != nil {
		t.Fatal(err)
	}
	writeJob(t, path, "running")
	value, err := definition.Provider.Read(context.Background())
	if err != nil || value.Job.Status != "running" || value.Number != nil {
		t.Fatal(value, err)
	}
	valid, _ := os.ReadFile(path)
	for name, body := range map[string][]byte{"malformed": []byte("{"), "oversized": bytes.Repeat([]byte("x"), JobFileLimit+1), "unknown": []byte(strings.Replace(string(valid), `"schema_version":1`, `"raw_path":"PRIVATE_FILE","schema_version":1`, 1)), "invalid_status": []byte(strings.Replace(string(valid), "running", "execute-command", 1)), "missing": []byte(`{"schema_version":1,"job_id":"job","status":"running"}`), "extra_json": append(valid, []byte(" {}")...)} {
		t.Run(name, func(t *testing.T) {
			os.WriteFile(path, body, 0600)
			if _, err := definition.Provider.Read(context.Background()); err == nil || strings.Contains(err.Error(), path) || strings.Contains(err.Error(), "PRIVATE_FILE") {
				t.Fatal("invalid file accepted or private diagnostic leaked", err)
			}
		})
	}
	os.Remove(path)
	if _, err = definition.Provider.Read(context.Background()); err == nil {
		t.Fatal("unreadable file accepted")
	}
	if _, err = NewJobFileAdapter(`\\server\share\file.json`); err == nil {
		t.Fatal("network file configured")
	}
}
func TestJobAdapterScopeLifecycleAndNoReadOnMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "status.json")
	writeJob(t, path, "running")
	server, http, c := startJob(t, path, filepath.Join(t.TempDir(), "identity"), "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	// The temperature permission cannot pair or authorize this operation.
	state, err := m.Pair(context.Background(), c.Host, c.Port, c.Pin, server.PairingCode())
	if err != nil || state.Enabled {
		t.Fatal("wrong capability granted")
	}
	state, err = m.PairForOperation(context.Background(), c.Host, c.Port, c.Pin, server.PairingCode(), LabJobReadID)
	if err != nil || !state.Enabled || server.Counts().Reads != 0 {
		t.Fatal(state, err)
	}
	m.Test(context.Background())
	if server.Counts().Reads != 0 {
		t.Fatal("metadata read the file")
	}
	state, _ = m.Read(context.Background())
	if state.LastObservation == nil || state.LastObservation.Job.Status != "running" || state.LastObservation.Simulated || state.Stale {
		t.Fatal(state)
	}
	data, _ := json.Marshal(m.Capabilities())
	if bytes.Contains(data, []byte(`"value":`)) || bytes.Contains(data, []byte(path)) || !bytes.Contains(data, []byte(JobReadPermission)) {
		t.Fatal("bad typed/private projection", string(data))
	}
	before := server.Counts()
	m.Snapshot()
	m.Capabilities()
	if before != server.Counts() {
		t.Fatal("saved view performed a request")
	}
	writeJob(t, path, "completed")
	state, _ = m.Read(context.Background())
	if state.LastObservation.Job.Status != "completed" {
		t.Fatal("explicit read did not update")
	}
	os.WriteFile(path, []byte(`{"schema_version":1,"secret":"DO_NOT_EXPORT"}`), 0600)
	state, _ = m.Read(context.Background())
	if !state.Stale || state.LastObservation.Job.Status != "completed" || state.LastCheck.Status != "read_error" {
		t.Fatal("failure fabricated/lost result", state)
	}
	serialized, _ := json.Marshal(state)
	if bytes.Contains(serialized, []byte("DO_NOT_EXPORT")) {
		t.Fatal("raw file leaked")
	}
	old := m.config
	state, err = m.Remove(context.Background())
	if err != nil || state.Enabled || len(m.Capabilities()) != 0 {
		t.Fatal(state, err)
	}
	if _, err = externalCall(context.Background(), newAdapterRequest(old, "read", nil)); err == nil {
		t.Fatal("revoked grant still authorized")
	}
	http.Close()
}

func TestTypedObservationMCPSerializationAndNumericCompatibility(t *testing.T) {
	schema, err := jsonschema.For[Observation](nil)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range []Observation{{ValueType: "number", Value: 0, Unit: "degC", ObservedAt: time.Now(), Simulated: true}, {ValueType: "job_status", Job: &JobStatus{JobID: "job", Status: "completed", SourceTimestamp: time.Now()}, Unit: "status", ObservedAt: time.Now(), SourceKind: "operator_status_file"}} {
		data, err := json.Marshal(o)
		if err != nil {
			t.Fatal(err)
		}
		var value map[string]any
		json.Unmarshal(data, &value)
		if err = resolved.Validate(value); err != nil {
			t.Fatal("MCP output schema rejected typed payload", err)
		}
		_, hasNumber := value["value"]
		if hasNumber != (o.ValueType == "number") {
			t.Fatal("numeric compatibility/structured payload changed", string(data))
		}
	}
}

func TestReusingAnIdentityProfileDoesNotExpandCapabilityGrant(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "same-key")
	temp, http, c := startExternal(t, profile, "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "client"))
	pairExternal(t, m, temp, c)
	old := m.config
	addr := http.Listener.Addr().String()
	http.Close()
	file := filepath.Join(t.TempDir(), "job.json")
	writeJob(t, file, "running")
	job, _, _ := startJob(t, file, profile, addr)
	if _, err := externalCall(context.Background(), newAdapterRequest(old, "read", nil)); err == nil || job.Counts().Reads != 0 {
		t.Fatal("temperature token expanded to software file permission")
	}
}
func TestJobReplacementIdentityAndPersistedOperation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "status.json")
	writeJob(t, path, "running")
	server, http, c := startJob(t, path, filepath.Join(t.TempDir(), "a"), "")
	client := filepath.Join(t.TempDir(), "client")
	m := NewExternalManager(client)
	m.PairForOperation(context.Background(), c.Host, c.Port, c.Pin, server.PairingCode(), LabJobReadID)
	m.Read(context.Background())
	before := server.Counts()
	reloaded := NewExternalManager(client)
	if reloaded.Snapshot().Manifest.ID != LabJobID || server.Counts() != before {
		t.Fatal("scope/persistence changed or probed")
	}
	addr := http.Listener.Addr().String()
	http.Close()
	other, _, _ := startJob(t, path, filepath.Join(t.TempDir(), "b"), addr)
	state, _ := m.Read(context.Background())
	if state.Pairing != "identity_mismatch" || !state.Stale || other.Counts().Requests != 0 {
		t.Fatal("replacement inherited grant", state)
	}
}
