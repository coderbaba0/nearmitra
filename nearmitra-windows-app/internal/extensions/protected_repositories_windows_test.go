//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var errProtectedRepositoryFixture = errors.New("generated protected repository failure")

type protectedAccessFixtureRepository struct {
	value            externalConfig
	loadErr, saveErr error
	loads            int
	saved            []externalConfig
}

func (r *protectedAccessFixtureRepository) Load() (externalConfig, error) {
	r.loads++
	return r.value, r.loadErr
}

func (r *protectedAccessFixtureRepository) Save(value externalConfig) error {
	r.saved = append(r.saved, value)
	if r.saveErr == nil {
		r.value = value
	}
	return r.saveErr
}

type protectedIdentityFixtureRepository struct {
	value            simulatorIdentity
	loadErr, saveErr error
	loads            int
	saved            []simulatorIdentity
	onSave           func(simulatorIdentity)
}

func (r *protectedIdentityFixtureRepository) Load() (simulatorIdentity, error) {
	r.loads++
	return r.value, r.loadErr
}

func (r *protectedIdentityFixtureRepository) Save(value simulatorIdentity) error {
	r.saved = append(r.saved, value) // deliberately retain the argument's slices
	if r.saveErr == nil {
		r.value = cloneRepositoryIdentity(value)
		r.loadErr = nil
	}
	if r.onSave != nil {
		r.onSave(value)
	}
	return r.saveErr
}

func protectedAccessFixture() externalConfig {
	return externalConfig{Version: 1, Host: "127.0.0.1", Port: 43917,
		Pin: strings.Repeat("a", 64), Token: strings.Repeat("b", 64), OperationID: ExternalTemperatureID}
}

func protectedIdentityServer(t *testing.T, repository adapterIdentityRepository) *AdapterServer {
	t.Helper()
	definition, err := TemperatureAdapter("online")
	if err != nil {
		t.Fatal("cannot construct generated adapter definition")
	}
	server, err := newAdapterServerWithIdentityRepository("generated-no-file", definition, nil, repository)
	if err != nil {
		t.Fatal("generated identity repository did not construct the adapter")
	}
	return server
}

func TestProtectedAccessRepositoryLoadPreservesValidationAndAbsence(t *testing.T) {
	for _, scenario := range []string{"missing", "missing-with-value", "failure", "legacy-temperature", "job", "bad-token", "bad-pin", "bad-scope"} {
		t.Run(scenario, func(t *testing.T) {
			repository := &protectedAccessFixtureRepository{value: protectedAccessFixture()}
			switch scenario {
			case "missing":
				repository.value, repository.loadErr = externalConfig{}, os.ErrNotExist
			case "missing-with-value":
				repository.loadErr = os.ErrNotExist
			case "failure":
				repository.loadErr = errProtectedRepositoryFixture // even a valid partial value is refused
			case "legacy-temperature":
				repository.value.OperationID = ""
			case "job":
				repository.value.OperationID = LabJobReadID
			case "bad-token":
				repository.value.Token = "invalid"
			case "bad-pin":
				repository.value.Pin = "invalid"
			case "bad-scope":
				repository.value.OperationID = "unsupported"
			}
			manager := newExternalManagerWithAccessRepository("generated-access", repository)
			state := manager.Snapshot()
			wantEnabled := scenario == "legacy-temperature" || scenario == "job"
			if state.Enabled != wantEnabled || repository.loads != 1 || len(repository.saved) != 0 {
				t.Fatal("repository load bypassed validation or wrote a preference")
			}
			if scenario == "failure" && state.PreferenceError == "" {
				t.Fatal("protected load failure was presented as first use")
			}
			if wantEnabled {
				expected := repository.value
				repository.value.Host, repository.value.Token = "127.0.0.2", "changed"
				if manager.config != expected {
					t.Fatal("repository retained mutable access-owner state")
				}
				if scenario == "job" && state.Manifest.Capabilities[0].OperationID != LabJobReadID {
					t.Fatal("saved job grant was changed into temperature access")
				}
			}
		})
	}
}

func TestProtectedAccessRepositoryPairRemoveKeepsRuntimeFailureBoundaries(t *testing.T) {
	repository := &protectedAccessFixtureRepository{loadErr: os.ErrNotExist, saveErr: errProtectedRepositoryFixture}
	manager := newExternalManagerWithAccessRepository("generated-access", repository)
	requests := 0
	manager.call = simulatedVerifiedAdapterTransport(func(_ context.Context, cfg externalConfig, _ string, _ any) (externalReply, error) {
		requests++
		manifest := ExternalManifest()
		return externalReply{Version: 1, InstanceID: adapterInstanceID(cfg.Pin, selectedOperation(cfg)),
			OperationID: selectedOperation(cfg), Manifest: &manifest, GrantToken: strings.Repeat("d", 64)}, nil
	})
	cfg := protectedAccessFixture()
	state, err := manager.Pair(context.Background(), cfg.Host, cfg.Port, cfg.Pin, strings.Repeat("c", 64))
	if err != ErrPreference || state.Enabled || state.LastCheck.Status != "failed" || len(repository.saved) != 1 || requests != 1 {
		t.Fatal("failed protected pair save published access or changed request admission")
	}
	if _, err := manager.Read(context.Background()); err != ErrDisabled || requests != 1 {
		t.Fatal("failed pair save allowed a sensor request")
	}
	repository.saveErr = nil
	state, err = manager.Pair(context.Background(), cfg.Host, cfg.Port, cfg.Pin, strings.Repeat("c", 64))
	if err != nil || !state.Enabled || manager.config.Token != strings.Repeat("d", 64) || len(repository.saved) != 2 {
		t.Fatal("explicit successful pair no longer publishes the saved scoped grant")
	}
	savedGrant := repository.value
	repository.saveErr = errProtectedRepositoryFixture
	state, err = manager.Remove(context.Background())
	if err != errProtectedRepositoryFixture || state.Enabled || state.Pairing != "unpaired" || state.PreferenceError == "" || len(repository.saved) != 3 || repository.saved[2] != (externalConfig{Version: 1}) || requests != 3 {
		t.Fatal("failed removal save undid RAM revocation or changed the remote revoke attempt")
	}
	if _, err := manager.Read(context.Background()); err != ErrDisabled || requests != 3 || repository.value != savedGrant {
		t.Fatal("removed access made a read or the failed save claimed durable deletion")
	}
}

func TestProtectedIdentityRepositoryClonesAcrossLoadAndSave(t *testing.T) {
	repository := &protectedIdentityFixtureRepository{loadErr: os.ErrNotExist}
	first := protectedIdentityServer(t, repository)
	key, certificate := bytes.Clone(first.identity.Key), bytes.Clone(first.identity.Certificate)
	if repository.loads != 1 || len(repository.saved) != 1 {
		t.Fatal("true first use did not create exactly one identity")
	}
	repository.saved[0].Key[0] ^= 1
	repository.saved[0].Certificate[0] ^= 1
	if !bytes.Equal(first.identity.Key, key) || !bytes.Equal(first.identity.Certificate, certificate) {
		t.Fatal("save repository retained the live generated TLS buffers")
	}
	loaded := protectedIdentityServer(t, repository)
	if loaded.Fingerprint() != first.Fingerprint() || loaded.Identity() != first.Identity() || len(repository.saved) != 1 {
		t.Fatal("saved identity was regenerated or changed on reload")
	}
	repository.value.Key[0] ^= 1
	repository.value.Certificate[0] ^= 1
	if !bytes.Equal(loaded.identity.Key, key) || !bytes.Equal(loaded.identity.Certificate, certificate) {
		t.Fatal("load repository retained the live TLS identity buffers")
	}
	loaded.identity.GrantHash = tokenHash(strings.Repeat("e", 64))
	oldGrant := loaded.identity.GrantHash
	repository.saveErr = errProtectedRepositoryFixture
	repository.onSave = func(value simulatorIdentity) { value.Key[0] ^= 1; value.Certificate[0] ^= 1 }
	if err := loaded.ResetAccess(); err != errProtectedRepositoryFixture || loaded.identity.GrantHash != oldGrant || !bytes.Equal(loaded.identity.Key, key) || !bytes.Equal(loaded.identity.Certificate, certificate) {
		t.Fatal("failed/mutating save changed the current identity or claimed revoked access")
	}
}

func TestProtectedIdentityRepositoryFailureNeverRegeneratesExistingIdentity(t *testing.T) {
	definition, _ := TemperatureAdapter("online")
	for _, scenario := range []string{"load-error", "invalid-identity", "first-save-error"} {
		t.Run(scenario, func(t *testing.T) {
			repository := &protectedIdentityFixtureRepository{}
			switch scenario {
			case "load-error":
				repository.loadErr = errProtectedRepositoryFixture
			case "invalid-identity":
				repository.value = simulatorIdentity{Version: 2}
			case "first-save-error":
				repository.loadErr, repository.saveErr = os.ErrNotExist, errProtectedRepositoryFixture
			}
			server, err := newAdapterServerWithIdentityRepository("generated-no-file", definition, nil, repository)
			wantSaves := 0
			if scenario == "first-save-error" {
				wantSaves = 1
			}
			if err == nil || server != nil || repository.loads != 1 || len(repository.saved) != wantSaves {
				t.Fatal("failed/corrupt identity was replaced or published")
			}
		})
	}
}

func protectedRepositoryRequest(server *AdapterServer, method, action, token string, body any) *httptest.ResponseRecorder {
	encoded, _ := json.Marshal(body)
	request := httptest.NewRequest(method, externalPrefix+action, bytes.NewReader(encoded))
	if method == http.MethodGet {
		request = httptest.NewRequest(method, externalPrefix+action, nil)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	return recorder
}

func TestProtectedIdentityRepositoryGrantRevokeAndResetUseTheSamePort(t *testing.T) {
	repository := &protectedIdentityFixtureRepository{loadErr: os.ErrNotExist}
	server := protectedIdentityServer(t, repository)
	code := server.PairingCode()
	request := pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: code}
	repository.saveErr = errProtectedRepositoryFixture
	failed := protectedRepositoryRequest(server, http.MethodPost, "pair", "", request)
	if failed.Code != http.StatusInternalServerError || server.identity.GrantHash != "" || server.PairingCode() != code {
		t.Fatal("failed grant save published or consumed pairing state")
	}
	repository.saveErr = nil
	paired := protectedRepositoryRequest(server, http.MethodPost, "pair", "", request)
	var reply externalReply
	if json.Unmarshal(paired.Body.Bytes(), &reply) != nil || paired.Code != http.StatusOK || !validSecret(reply.GrantToken) || server.PairingCode() != "" || server.identity.GrantOperation != ExternalTemperatureID {
		t.Fatal("grant persistence changed the scoped pairing contract")
	}
	grant := server.identity.GrantHash
	repository.saveErr = errProtectedRepositoryFixture
	revoked := protectedRepositoryRequest(server, http.MethodPost, "revoke", reply.GrantToken, struct{}{})
	if revoked.Code != http.StatusInternalServerError || server.identity.GrantHash != grant || protectedRepositoryRequest(server, http.MethodGet, "read", reply.GrantToken, nil).Code != http.StatusOK {
		t.Fatal("failed revoke save falsely claimed a durable or active revocation")
	}
	repository.saveErr = nil
	if server.ResetAccess() != nil || server.identity.GrantHash != "" || server.identity.GrantOperation != ExternalTemperatureID || protectedRepositoryRequest(server, http.MethodGet, "read", reply.GrantToken, nil).Code != http.StatusUnauthorized {
		t.Fatal("explicit reset did not save and enforce the existing scoped revocation")
	}
}

func TestProtectedRepositoryNativeDPAPICompatibilityAndLatePaths(t *testing.T) {
	directory := t.TempDir()
	accessPath := filepath.Join(directory, "access.dpapi")
	access := protectedExternalAccessFile{path: accessPath}
	if _, err := access.Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing protected access was not first use")
	}
	cfg := protectedAccessFixture()
	if err := protectedSave(accessPath, cfg); err != nil {
		t.Fatal("cannot prepare generated legacy protected access")
	}
	loaded, err := access.Load()
	if err != nil || loaded != cfg || bytes.Contains(mustReadProtectedFixture(t, accessPath), []byte(cfg.Token)) {
		t.Fatal("typed access adapter changed legacy DPAPI/JSON encoding")
	}
	cfg.OperationID = LabJobReadID
	if access.Save(cfg) != nil {
		t.Fatal("typed access save failed")
	}
	var legacy externalConfig
	if protectedLoad(accessPath, &legacy) != nil || legacy != cfg || !NewExternalManager(accessPath).Snapshot().Enabled {
		t.Fatal("typed access save cannot be loaded by legacy decoder/actual constructor")
	}
	identityPath := filepath.Join(directory, "identity.dpapi")
	server, err := NewExternalSimulator(identityPath, "online", nil)
	if err != nil {
		t.Fatal("cannot prepare generated native DPAPI identity")
	}
	identity := protectedAdapterIdentityFile{path: identityPath}
	stored, err := identity.Load()
	if err != nil || !reflect.DeepEqual(stored, server.identity) || bytes.Contains(mustReadProtectedFixture(t, identityPath), server.identity.Key) {
		t.Fatal("typed identity adapter changed native protected identity")
	}
	stored.GrantOperation, stored.GrantHash = ExternalTemperatureID, tokenHash(strings.Repeat("f", 64))
	if identity.Save(stored) != nil {
		t.Fatal("typed protected identity save failed")
	}
	reloaded, err := NewExternalSimulator(identityPath, "online", nil)
	if err != nil || reloaded.Fingerprint() != server.Fingerprint() || reloaded.identity.GrantHash != stored.GrantHash {
		t.Fatal("saved identity/grant did not survive native constructor reload")
	}
	// Keep the legacy owner's late path selection: no retained default adapter
	// may silently save to the path from construction after path changes.
	newAccess := filepath.Join(directory, "late-access.dpapi")
	manager := NewExternalManager(filepath.Join(directory, "missing-access.dpapi"))
	manager.path = newAccess
	if _, err := manager.Remove(context.Background()); err != nil {
		t.Fatal("late default access path did not use existing save semantics")
	}
	if _, err := os.Stat(newAccess); err != nil {
		t.Fatal("default access adapter cached its original path")
	}
	before := mustReadProtectedFixture(t, identityPath)
	newIdentity := filepath.Join(directory, "late-identity.dpapi")
	reloaded.path = newIdentity
	if reloaded.ResetAccess() != nil || !bytes.Equal(before, mustReadProtectedFixture(t, identityPath)) {
		t.Fatal("late identity path changed the previous identity file")
	}
	var copied simulatorIdentity
	if protectedLoad(newIdentity, &copied) != nil || copied.GrantHash != "" || !bytes.Equal(copied.Key, server.identity.Key) {
		t.Fatal("default identity adapter cached its original path or changed its key")
	}
}

func mustReadProtectedFixture(t *testing.T, path string) []byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot read generated protected fixture")
	}
	return body
}
