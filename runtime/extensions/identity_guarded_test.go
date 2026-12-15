//go:build windows

package extensions

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
)

func guardedIdentityFixture(t *testing.T) simulatorIdentity {
	t.Helper()
	definition, _ := TemperatureAdapter("online")
	server, err := NewAdapterServer(filepath.Join(t.TempDir(), "generated-legacy.dpapi"), definition, nil)
	if err != nil {
		t.Fatal("cannot prepare generated legacy identity")
	}
	return cloneRepositoryIdentity(server.identity)
}

func identityGuardedDecode(t *testing.T, data []byte) simulatorIdentity {
	t.Helper()
	plain := legacyUnprotectedBytes(t, data)
	defer clear(plain)
	var value simulatorIdentity
	if json.Unmarshal(plain, &value) != nil {
		t.Fatal("identity write is not legacy current-user DPAPI/JSON")
	}
	return value
}

func identityGuardedServer(t *testing.T, value simulatorIdentity, result localfile.WriteResult) (*AdapterServer, *accessGuardedStore) {
	t.Helper()
	store := &accessGuardedStore{read: localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, value)}, result: result}
	definition, _ := TemperatureAdapter("online")
	server, err := NewAdapterServerWithIdentityStore("generated-no-file", definition, nil, func(string) (localfile.Store, error) { return store, nil })
	if err != nil {
		t.Fatal("generated guarded identity did not start")
	}
	return server, store
}

func identityGuardedPair(t *testing.T, server *AdapterServer) (int, externalReply) {
	t.Helper()
	response := protectedRepositoryRequest(server, http.MethodPost, "pair", "", pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: server.PairingCode()})
	var reply externalReply
	if json.Unmarshal(response.Body.Bytes(), &reply) != nil {
		t.Fatal("adapter pairing response is not JSON")
	}
	return response.Code, reply
}

func TestIdentityGuardedLoadUsesExistingIdentityRules(t *testing.T) {
	original := guardedIdentityFixture(t)
	other := guardedIdentityFixture(t)
	for _, kind := range []string{"valid", "legacy grant", "cleared grant", "unknown grant scope", "absence", "read error with bytes", "absence with bytes", "oversize", "empty", "invalid DPAPI", "invalid JSON", "null", "version", "key", "certificate", "key mismatch"} {
		t.Run(kind, func(t *testing.T) {
			value := cloneRepositoryIdentity(original)
			store := &accessGuardedStore{result: localfile.WriteResult{Outcome: localfile.Committed}}
			wantError, missing := false, kind == "absence"
			switch kind {
			case "legacy grant":
				value.GrantHash = tokenHash(strings.Repeat("a", 64))
			case "cleared grant":
				value.GrantOperation = ExternalTemperatureID
			case "unknown grant scope":
				// Keep existing identity validation separate from authorization.
				value.GrantHash, value.GrantOperation = tokenHash(strings.Repeat("a", 64)), "unsupported.operation"
			case "version":
				value.Version, wantError = 2, true
			case "key":
				value.Key, wantError = []byte("short generated key"), true
			case "certificate":
				value.Certificate, wantError = []byte("invalid generated certificate"), true
			case "key mismatch":
				value.Key, wantError = bytes.Clone(other.Key), true
			}
			store.read = localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, value)}
			switch kind {
			case "absence":
				store.read = localfile.ReadResult{}
			case "read error with bytes":
				store.readErr, wantError = errors.New("private-generated-identity-detail"), true
			case "absence with bytes":
				store.read.Exists, wantError = false, true
			case "oversize":
				store.read.Data, wantError = bytes.Repeat([]byte{'x'}, IdentityMaxBytes+1), true
			case "empty":
				store.read.Data, wantError = nil, true
			case "invalid DPAPI":
				store.read.Data, wantError = []byte("generated unencrypted bytes"), true
			case "invalid JSON":
				store.read.Data, wantError = legacyProtectedBytes(t, []byte("{")), true
			case "null":
				store.read.Data, wantError = accessGuardedCipher(t, nil), true
			}
			factories := 0
			repository := &guardedAdapterIdentity{path: "generated-no-file", factory: func(string) (localfile.Store, error) { factories++; return store, nil }}
			got, err := repository.Load()
			if wantError {
				if err != errIdentityStorage || got.Version != 0 || len(got.Key) != 0 || len(got.Certificate) != 0 {
					t.Fatal("inconclusive identity load exposed data or a nonstatic error")
				}
				if repository.Save(original) == nil {
					t.Fatal("failed identity load permitted a save")
				}
				_, _ = repository.Load()
			} else if missing {
				if !errors.Is(err, os.ErrNotExist) || !reflect.DeepEqual(got, simulatorIdentity{}) || repository.Save(original) != nil {
					t.Fatal("genuine first use was not distinct from invalid metadata")
				}
			} else if err != nil || !reflect.DeepEqual(got, value) {
				t.Fatal("valid legacy identity was changed by guarded loading")
			}
			if store.reads != 1 || factories != 1 || wantError && len(store.writes) != 0 {
				t.Fatal("identity owner retried or fell back after failed load")
			}
		})
	}
}

func TestIdentityGuardedFactoryFailureNeverFallsBackOrRegenerates(t *testing.T) {
	value := guardedIdentityFixture(t)
	definition, _ := TemperatureAdapter("online")
	for _, kind := range []string{"nil factory", "nil store", "factory error", "premature save", "empty path"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "identity.dpapi")
			if protectedSave(path, value) != nil {
				t.Fatal("cannot prepare fallback trap")
			}
			before := mustReadProtectedFixture(t, path)
			calls := 0
			store := &accessGuardedStore{}
			factory := IdentityStoreFactory(func(string) (localfile.Store, error) {
				calls++
				if kind == "factory error" {
					return store, errors.New("private-generated-identity-detail")
				}
				if kind == "nil store" {
					return nil, nil
				}
				return store, nil
			})
			if kind == "nil factory" {
				factory = nil
			}
			if kind == "empty path" {
				path = ""
			}
			repository := &guardedAdapterIdentity{path: path, factory: factory}
			if kind == "premature save" && repository.Save(value) == nil {
				t.Fatal("save before identity load was accepted")
			}
			server, err := newAdapterServerWithIdentityRepository(path, definition, nil, repository)
			if err == nil || server != nil || store.reads != 0 || len(store.writes) != 0 {
				t.Fatal("invalid factory read legacy data or generated a replacement identity")
			}
			if repository.Save(value) == nil {
				t.Fatal("invalid factory failure did not remain blocked")
			}
			_, _ = repository.Load()
			wantCalls := 0
			if kind == "nil store" || kind == "factory error" {
				wantCalls = 1
			}
			if calls != wantCalls || kind != "empty path" && !bytes.Equal(before, mustReadProtectedFixture(t, path)) {
				t.Fatal("failed owner recreated its factory or changed the fallback trap")
			}
		})
	}
}

func TestIdentityGuardedStartupNeedsProvenSaveWithoutWarning(t *testing.T) {
	definition, _ := TemperatureAdapter("online")
	for _, kind := range []string{"committed", "warning", "failed", "unknown", "contradictory"} {
		t.Run(kind, func(t *testing.T) {
			result := localfile.WriteResult{Outcome: localfile.Committed}
			switch kind {
			case "warning":
				result.Warning = errors.New("private-generated-identity-detail")
			case "failed":
				result = localfile.WriteResult{Err: errors.New("private-generated-identity-detail")}
			case "unknown":
				result.Outcome = localfile.RecoveryRequired
			case "contradictory":
				result.Err = errors.New("private-generated-identity-detail")
			}
			store := &accessGuardedStore{result: result}
			server, err := NewAdapterServerWithIdentityStore("generated-no-file", definition, nil, func(string) (localfile.Store, error) { return store, nil })
			if (err == nil) != (kind == "committed") || (server != nil) != (kind == "committed") || store.reads != 1 || len(store.writes) != 1 {
				t.Fatal("startup accepted uncertain identity storage or duplicated generation")
			}
			if err != nil && strings.Contains(err.Error(), "private-generated") {
				t.Fatal("startup exposed raw storage details")
			}
			if _, err := validateAdapterIdentity(identityGuardedDecode(t, store.writes[0])); err != nil {
				t.Fatal("first-use write was not a valid generated legacy identity")
			}
		})
	}
}

func TestIdentityGuardedPairKeepsPublicationAndExactOutcomes(t *testing.T) {
	value := guardedIdentityFixture(t)
	cases := []struct {
		name      string
		result    localfile.WriteResult
		committed bool
	}{
		{"committed", localfile.WriteResult{Outcome: localfile.Committed}, true},
		{"cleanup warning", localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("private-generated-identity-detail")}, true},
		{"failure", localfile.WriteResult{Err: errors.New("private-generated-identity-detail")}, false},
		{"not committed", localfile.WriteResult{}, false},
		{"recovery", localfile.WriteResult{Outcome: localfile.RecoveryRequired}, false},
		{"contradictory", localfile.WriteResult{Outcome: localfile.Committed, Err: errors.New("private-generated-identity-detail")}, false},
		{"unknown outcome", localfile.WriteResult{Outcome: localfile.Outcome(99)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server, store := identityGuardedServer(t, value, tc.result)
			code := server.PairingCode()
			store.beforeWrite = func(data []byte) {
				if server.identity.GrantHash != "" || server.code != code {
					t.Error("pairing state was published before file save")
				}
			}
			status, reply := identityGuardedPair(t, server)
			store.beforeWrite = nil
			if len(store.writes) != 1 || store.reads != 1 {
				t.Fatal("pairing did not use one retained identity store")
			}
			saved := identityGuardedDecode(t, store.writes[0])
			if !bytes.Equal(saved.Key, value.Key) || !bytes.Equal(saved.Certificate, value.Certificate) || saved.GrantOperation != ExternalTemperatureID {
				t.Fatal("pairing replaced identity or changed scoped grant data")
			}
			if tc.committed {
				if status != 200 || !validSecret(reply.GrantToken) || saved.GrantHash != tokenHash(reply.GrantToken) || server.identity.GrantHash != saved.GrantHash || server.PairingCode() != "" {
					t.Fatal("proven pairing save was not applied")
				}
				if (server.IdentityStorageWarning() != "") != (tc.result.Warning != nil) {
					t.Fatal("known cleanup warning was hidden or invented")
				}
				response := protectedRepositoryRequest(server, http.MethodGet, "read", reply.GrantToken, nil)
				if response.Code != 200 || server.Counts().Reads != 1 {
					t.Fatal("paired read path or request count changed")
				}
				if tc.result.Warning != nil && (server.ResetAccess() == nil || len(store.writes) != 1) {
					t.Fatal("cleanup-warning owner performed another file write")
				}
			} else {
				if status != 500 || reply.Error != "credential_storage_failed" || reply.GrantToken != "" || server.identity.GrantHash != "" || server.PairingCode() != code {
					t.Fatal("failed pairing save enabled access or consumed approval")
				}
				if status, _ := identityGuardedPair(t, server); status != 500 || len(store.writes) != 1 {
					t.Fatal("failed owner retried storage")
				}
			}
		})
	}
}

func TestIdentityGuardedRevokeAndResetPreserveSaveBeforePublication(t *testing.T) {
	value := guardedIdentityFixture(t)
	for _, action := range []string{"revoke", "reset"} {
		for _, outcome := range []string{"committed", "warning", "failure", "unknown"} {
			t.Run(action+"/"+outcome, func(t *testing.T) {
				server, store := identityGuardedServer(t, value, localfile.WriteResult{Outcome: localfile.Committed})
				_, paired := identityGuardedPair(t, server)
				prior := server.identity.GrantHash
				store.beforeWrite = func([]byte) {
					if server.identity.GrantHash != prior {
						t.Error("revoke/reset changed RAM grant before saving")
					}
				}
				switch outcome {
				case "warning":
					store.result.Warning = errors.New("private-generated-identity-detail")
				case "failure":
					store.result = localfile.WriteResult{Err: errors.New("private-generated-identity-detail")}
				case "unknown":
					store.result.Outcome = localfile.RecoveryRequired
				}
				var err error
				if action == "reset" {
					err = server.ResetAccess()
				} else {
					response := protectedRepositoryRequest(server, http.MethodPost, "revoke", paired.GrantToken, struct{}{})
					if response.Code != 200 {
						if response.Code != 500 || !strings.Contains(response.Body.String(), "credential_storage_failed") {
							t.Fatal("revoke error contract changed")
						}
						err = errors.New("expected unsuccessful revoke")
					}
				}
				store.beforeWrite = nil
				committed := outcome == "committed" || outcome == "warning"
				if (err == nil) != committed || (server.identity.GrantHash == "") != committed || len(store.writes) != 2 {
					t.Fatal("revoke/reset did not follow the proven save result")
				}
				response := protectedRepositoryRequest(server, http.MethodGet, "read", paired.GrantToken, nil)
				want := 200
				if committed {
					want = 401
				}
				if response.Code != want {
					t.Fatal("saved grant state was not enforced")
				}
				if outcome != "committed" && (server.ResetAccess() == nil || len(store.writes) != 2) {
					t.Fatal("blocked identity owner retried save")
				}
			})
		}
	}
}

func TestIdentityGuardedRejectsOversizeAndWrappedCommitWarning(t *testing.T) {
	value := guardedIdentityFixture(t)
	store := &accessGuardedStore{read: localfile.ReadResult{Exists: true, Data: accessGuardedCipher(t, value)}}
	repository := &guardedAdapterIdentity{path: "generated-no-file", factory: func(string) (localfile.Store, error) { return store, nil }}
	if _, err := repository.Load(); err != nil {
		t.Fatal("cannot load generated identity")
	}
	value.GrantHash = strings.Repeat("x", IdentityMaxBytes)
	if repository.Save(value) == nil || len(store.writes) != 0 {
		t.Fatal("oversized ciphertext reached the file store")
	}
	if repository.Save(guardedIdentityFixture(t)) == nil || len(store.writes) != 0 {
		t.Fatal("oversize failure did not block later saves")
	}
	legacy := &protectedIdentityFixtureRepository{value: guardedIdentityFixture(t), saveErr: fmt.Errorf("unproven wrapped result: %w", errIdentityCommittedWarning)}
	server := protectedIdentityServer(t, legacy)
	if status, _ := identityGuardedPair(t, server); status != 500 || server.IdentityStorageWarning() != "" {
		t.Fatal("a wrapped error was treated as an exact known commit")
	}
}
