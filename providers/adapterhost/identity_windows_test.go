//go:build windows

package adapterhost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/usersecret"
	"nearmitra-windows-app/runtime/extensions"
)

func hostedIdentityRequest(handler http.Handler, action, token string, body any) *httptest.ResponseRecorder {
	method := http.MethodGet
	var data []byte
	if body != nil {
		method = http.MethodPost
		data, _ = json.Marshal(body)
	}
	request := httptest.NewRequest(method, "/extension/v1/"+action, bytes.NewReader(data))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func hostedIdentityToken(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var reply map[string]any
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &reply) != nil {
		t.Fatal("hosted adapter pairing failed")
	}
	token, _ := reply["grant_token"].(string)
	if token == "" {
		t.Fatal("hosted adapter pairing returned no grant")
	}
	return token
}

func TestHostedIdentityActualFactorySupportsBothAdapters(t *testing.T) {
	for _, kind := range []string{"temperature", "job"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "profile", "identity.dpapi")
			definition, _ := extensions.TemperatureAdapter("online")
			if kind == "job" {
				file := filepath.Join(root, "status.json")
				data, _ := json.Marshal(map[string]any{"schema_version": 1, "job_id": "generated-job", "status": "running", "source_timestamp": time.Now().UTC()})
				if os.WriteFile(file, data, 0600) != nil {
					t.Fatal("cannot write generated job input")
				}
				var err error
				definition, err = extensions.NewJobFileAdapter(file)
				if err != nil {
					t.Fatal("cannot construct generated job definition")
				}
			}
			server, err := newHostedAdapter(path, definition, nil)
			if err != nil || checkHostedIdentityStorage(server) != nil {
				t.Fatal("actual standalone composition did not create a healthy identity")
			}
			if _, err := os.Stat(path + ".lock-v1"); err != nil {
				t.Fatal("standalone composition used the legacy identity writer")
			}
			before, _ := os.ReadFile(path)
			pin := server.Fingerprint()
			token := hostedIdentityToken(t, hostedIdentityRequest(server, "pair", "", map[string]any{"version": 1, "operation_id": definition.Manifest.Capabilities[0].OperationID, "pairing_code": server.PairingCode()}))
			if server.Counts().Reads != 0 {
				t.Fatal("identity startup or pairing read the provider")
			}
			fresh, err := newHostedAdapter(path, definition, nil)
			if err != nil || fresh.Fingerprint() != pin {
				t.Fatal("shared host restart replaced identity")
			}
			for i := 0; i < 3; i++ {
				if hostedIdentityRequest(fresh, "manifest", token, nil).Code != 200 {
					t.Fatal("saved authenticated grant was lost on restart")
				}
			}
			if fresh.Counts().Reads != 0 {
				t.Fatal("metadata checks read sensor or job file")
			}
			response := hostedIdentityRequest(fresh, "read", token, nil)
			if response.Code != 200 || fresh.Counts().Reads != 1 {
				t.Fatal("explicit hosted provider read failed or duplicated")
			}
			if kind == "temperature" && !strings.Contains(response.Body.String(), "\"simulated\":true") {
				t.Fatal("hosted temperature lost simulated provenance")
			}
			if kind == "job" && (!strings.Contains(response.Body.String(), "\"status\":\"running\"") || !strings.Contains(response.Body.String(), "\"source_kind\":\"operator_status_file\"")) {
				t.Fatal("hosted job source/status changed")
			}
			if bytes.Contains(response.Body.Bytes(), []byte(path)) || bytes.Contains(response.Body.Bytes(), []byte(token)) {
				t.Fatal("provider observation exposed identity storage or token")
			}
			if fresh.ResetAccess() != nil || hostedIdentityRequest(fresh, "read", token, nil).Code != 401 {
				t.Fatal("explicit hosted reset did not save/enforce removal")
			}
			after, _ := os.ReadFile(path)
			if len(before) == 0 || len(after) == 0 || bytes.Equal(before, after) {
				t.Fatal("explicit grant updates did not reach the native identity file")
			}
			final, err := newHostedAdapter(path, definition, nil)
			if err != nil || final.Fingerprint() != pin || hostedIdentityRequest(final, "read", token, nil).Code != 401 {
				t.Fatal("cleared hosted grant was not preserved after restart")
			}
		})
	}
}

type hostedIdentityFixtureStore struct {
	data          []byte
	reads, writes int
}

func (s *hostedIdentityFixtureStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{Exists: true, Data: bytes.Clone(s.data)}, nil
}
func (s *hostedIdentityFixtureStore) Write(data []byte) localfile.WriteResult {
	s.writes++
	s.data = bytes.Clone(data)
	return localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("private-generated-host-detail")}
}

func TestHostedIdentityWarningConsumerIsLocalOnceAndOutsideRequestLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "identity.dpapi")
	definition, _ := extensions.TemperatureAdapter("online")
	if _, err := extensions.NewAdapterServer(path, definition, nil); err != nil {
		t.Fatal("cannot seed generated legacy identity")
	}
	data, _ := os.ReadFile(path)
	store := &hostedIdentityFixtureStore{data: data}
	server, err := extensions.NewAdapterServerWithIdentityStore(path, definition, nil, func(string) (localfile.Store, error) { return store, nil })
	if err != nil {
		t.Fatal("cannot load generated identity through injected store")
	}
	notices := []string{}
	handler := withIdentityStorageNotice(server, func(message string) {
		// These lock the real server; reporting under its request lock deadlocks.
		if server.IdentityStorageWarning() != message || server.Counts().Requests == 0 {
			t.Error("host storage notice was not the real server observation")
		}
		notices = append(notices, message)
	})
	done := make(chan *httptest.ResponseRecorder, 1)
	body := map[string]any{"version": 1, "operation_id": extensions.ExternalTemperatureID, "pairing_code": server.PairingCode()}
	go func() { done <- hostedIdentityRequest(handler, "pair", "", body) }()
	var response *httptest.ResponseRecorder
	select {
	case response = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("host warning consumer blocked the server request lock")
	}
	token := hostedIdentityToken(t, response)
	if len(notices) != 1 || !strings.Contains(notices[0], "saved locally") || strings.Contains(notices[0], path) || strings.Contains(notices[0], "private-generated") || strings.Contains(notices[0], token) {
		t.Fatal("host warning was absent, duplicated or disclosed private data")
	}
	for i := 0; i < 3; i++ {
		if hostedIdentityRequest(handler, "manifest", token, nil).Code != 200 {
			t.Fatal("warning changed the authenticated metadata response")
		}
	}
	if hostedIdentityRequest(handler, "revoke", token, struct{}{}).Code != 500 || store.writes != 1 || store.reads != 1 || len(notices) != 1 || server.Counts().Reads != 0 {
		t.Fatal("blocked owner rewrote storage, read provider or repeated notice")
	}
	if checkHostedIdentityStorage(server) == nil {
		t.Fatal("unresolved storage warning would be accepted at startup")
	}
}

func TestHostedIdentityUses64KiBRoleAndPinnedTLSPath(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "identity.dpapi")
	definition, _ := extensions.TemperatureAdapter("online")
	if _, err := extensions.NewAdapterServer(path, definition, nil); err != nil {
		t.Fatal("cannot seed generated legacy identity")
	}
	data, _ := os.ReadFile(path)
	plain, err := usersecret.Unprotect(data)
	if err != nil {
		t.Fatal("cannot inspect generated identity fixture")
	}
	defer clear(plain)
	var value map[string]any
	if json.Unmarshal(plain, &value) != nil {
		t.Fatal("cannot decode generated identity fixture")
	}
	// Synthetic storage-only field, not a valid pairing token or normal grant.
	value["GrantHash"] = strings.Repeat("x", 10*1024)
	expanded, _ := json.Marshal(value)
	defer clear(expanded)
	data, err = usersecret.Protect(expanded)
	if err != nil || len(data) <= extensions.BundledPreferenceMaxBytes || len(data) > extensions.IdentityMaxBytes || os.WriteFile(path, data, 0600) != nil {
		t.Fatal("cannot prepare generated ciphertext between role limits")
	}
	server, err := newHostedAdapter(path, definition, nil)
	if err != nil {
		t.Fatal("actual host reused the smaller bundled preference limit")
	}
	httpServer := httptest.NewUnstartedServer(withIdentityStorageNotice(server, func(string) { t.Error("healthy save reported a warning") }))
	httpServer.TLS = server.TLSConfig()
	httpServer.StartTLS()
	defer httpServer.Close()
	host, portText, _ := net.SplitHostPort(httpServer.Listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	client := extensions.NewExternalManager(filepath.Join(root, "generated-desktop-access.dpapi"))
	state, err := client.Pair(context.Background(), host, port, server.Fingerprint(), server.PairingCode())
	if err != nil || !state.Enabled || server.Counts().Reads != 0 {
		t.Fatal("actual host pinned TLS pairing did not save scoped access")
	}
	for i := 0; i < 3; i++ {
		if _, err := client.Test(context.Background()); err != nil {
			t.Fatal("actual host authenticated metadata path failed")
		}
	}
	if server.Counts().Reads != 0 {
		t.Fatal("TLS metadata check triggered a sensor read")
	}
	state, err = client.Read(context.Background())
	if err != nil || state.LastObservation == nil || state.LastObservation.Value != 22.5 || !state.LastObservation.Simulated || server.Counts().Reads != 1 {
		t.Fatal("one explicit TLS read did not return the simulated value")
	}
	before := server.Counts()
	for i := 0; i < 4; i++ {
		client.Snapshot()
	}
	if server.Counts() != before {
		t.Fatal("saved snapshot initiated adapter traffic")
	}
	if _, err := client.Remove(context.Background()); err != nil || server.Counts().Revokes != 1 {
		t.Fatal("TLS removal did not save/revoke existing scoped access")
	}
}

func TestHostedIdentityRunRefusesBeforeListen(t *testing.T) {
	if os.Getenv("NEARMITRA_IDENTITY_STARTUP_FIXTURE") == "1" {
		profile := os.Getenv("NEARMITRA_IDENTITY_STARTUP_PROFILE")
		if profile == "" {
			t.Fatal("explicit generated profile is required")
		}
		flag.CommandLine = flag.NewFlagSet("generated-adapter", flag.ContinueOnError)
		// Invalid port zero ensures even a broken guard cannot open a listener.
		os.Args = []string{"generated-adapter", "--profile", profile, "--listen", "127.0.0.1:0"}
		err := Run("unused-generated-profile", "127.0.0.1:0", func(Options) (extensions.AdapterDefinition, error) { return extensions.TemperatureAdapter("online") })
		if err == nil || !strings.Contains(err.Error(), "Cannot load simulator identity") {
			t.Fatal("Run did not refuse identity before validating/opening listener")
		}
		return
	}
	for _, kind := range []string{"pending valid", "pending absent", "readonly"} {
		t.Run(kind, func(t *testing.T) {
			profile := t.TempDir()
			path := filepath.Join(profile, "identity.dpapi")
			var before []byte
			if kind != "pending absent" {
				definition, _ := extensions.TemperatureAdapter("online")
				if _, err := extensions.NewAdapterServer(path, definition, nil); err != nil {
					t.Fatal("cannot seed generated startup identity")
				}
				before, _ = os.ReadFile(path)
			}
			if kind == "readonly" {
				if os.Chmod(path, 0400) != nil {
					t.Fatal("cannot set generated readonly identity")
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			} else if os.WriteFile(path+".pending-v1", []byte("generated startup barrier"), 0600) != nil {
				t.Fatal("cannot seed generated startup recovery evidence")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestHostedIdentityRunRefusesBeforeListen$")
			command.Env = append(os.Environ(), "NEARMITRA_IDENTITY_STARTUP_FIXTURE=1", "NEARMITRA_IDENTITY_STARTUP_PROFILE="+profile)
			if result, err := command.CombinedOutput(); err != nil || ctx.Err() != nil {
				_ = result // Do not print unexpected child diagnostics.
				t.Fatal("actual shared host did not refuse unsupported startup")
			}
			after, err := os.ReadFile(path)
			if kind == "pending absent" {
				if !os.IsNotExist(err) {
					t.Fatal("failed startup generated a replacement identity")
				}
			} else if err != nil || !bytes.Equal(before, after) {
				t.Fatal("failed startup replaced or rewrote generated identity")
			}
			if kind != "readonly" {
				marker, err := os.ReadFile(path + ".pending-v1")
				if err != nil || string(marker) != "generated startup barrier" {
					t.Fatal("failed startup removed recovery evidence")
				}
			}
		})
	}
}
