//go:build windows

package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/usersecret"
	"nearmitra-windows-app/runtime/extensions"
)

type externalAccessHTTPStore struct {
	result localfile.WriteResult
	reads  int
	writes int
	onSave func()
}

func (s *externalAccessHTTPStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{}, nil
}

func (s *externalAccessHTTPStore) Write([]byte) localfile.WriteResult {
	s.writes++
	if s.onSave != nil {
		s.onSave()
	}
	return s.result
}

func externalAccessUIProfile(t *testing.T) (string, string) {
	t.Helper()
	profile := t.TempDir()
	t.Setenv("APPDATA", profile)
	directory := filepath.Join(profile, "NearMitra")
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal("cannot prepare generated extension profile")
	}
	return directory, filepath.Join(directory, "external-extension.dpapi")
}

func externalAccessUIWriteClear(t *testing.T, path string, padding int) []byte {
	t.Helper()
	plain := append([]byte(`{"Version":1}`), bytes.Repeat([]byte(" "), padding)...)
	defer clear(plain)
	ciphertext, err := usersecret.Protect(plain)
	if err != nil || os.WriteFile(path, ciphertext, 0600) != nil {
		t.Fatal("cannot prepare generated protected clear record")
	}
	return ciphertext
}

func TestExternalAccessStorageProductionCompositionKeepsCiphertextRoleLimit(t *testing.T) {
	_, path := externalAccessUIProfile(t)
	before := externalAccessUIWriteClear(t, path, 10000)
	if len(before) <= extensions.BundledPreferenceMaxBytes || len(before) > extensions.AccessMaxBytes {
		t.Fatal("generated ciphertext does not distinguish the two file roles")
	}
	hs := &HTTPServer{}
	manager := hs.extensionCenter()
	external := manager.External()
	if external.Snapshot().Enabled || external.Snapshot().PreferenceError != "" || manager.Snapshot().PreferenceError != "" {
		t.Fatal("production composition applied the bundled ceiling to valid access ciphertext")
	}
	if _, err := os.Stat(path + ".lock-v1"); err != nil {
		t.Fatal("production access load did not use the native guarded store")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("production access load changed the existing ciphertext")
	}
	// An independent later mutation cannot turn metadata reads into a reload.
	if err := os.WriteFile(path, []byte("generated later corruption"), 0600); err != nil {
		t.Fatal("cannot prepare generated external mutation")
	}
	if hs.extensionCenter() != manager || hs.extensionCenter().External() != external || external.Snapshot().PreferenceError != "" {
		t.Fatal("cached UI reads reconstructed the owner or reread credentials")
	}
}

func TestExternalAccessStorageProductionReadOnlyRefusalUsesExistingState(t *testing.T) {
	_, path := externalAccessUIProfile(t)
	before := externalAccessUIWriteClear(t, path, 0)
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal("cannot prepare temporary read-only access file")
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0600) })
	hs := &HTTPServer{}
	out := httptest.NewRecorder()
	hs.handleExternalExtension(out, httptest.NewRequest(http.MethodGet, "/api/extensions/external", nil))
	var reply struct {
		Version   int                      `json:"version"`
		Extension extensions.ExternalState `json:"extension"`
		Error     string                   `json:"error"`
	}
	var fields map[string]json.RawMessage
	if out.Code != http.StatusOK || json.Unmarshal(out.Body.Bytes(), &reply) != nil || json.Unmarshal(out.Body.Bytes(), &fields) != nil || len(fields) != 3 || reply.Version != 1 || reply.Error != "" || reply.Extension.Enabled || reply.Extension.PreferenceError == "" {
		t.Fatal("unavailable access storage changed the existing read-only HTTP/state contract")
	}
	if strings.Contains(out.Body.String(), filepath.Dir(path)) {
		t.Fatal("state exposed the generated credential path")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("read-only refusal rewrote protected access")
	}
}

func TestExternalAccessStorageActionsKeepHTTPAndGrantOrdering(t *testing.T) {
	for _, variant := range []string{"clean", "warning", "failure", "recovery"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			provider, err := extensions.NewExternalSimulator(filepath.Join(root, "adapter-identity.dpapi"), "online", nil)
			if err != nil {
				t.Fatal("cannot prepare generated authenticated adapter")
			}
			server := httptest.NewUnstartedServer(provider)
			server.TLS = provider.TLSConfig()
			server.StartTLS()
			defer server.Close()
			host, portText, _ := net.SplitHostPort(server.Listener.Addr().String())
			port, _ := strconv.Atoi(portText)
			private := errors.New("private-generated-access-provider/path/token")
			store := &externalAccessHTTPStore{result: localfile.WriteResult{Outcome: localfile.Committed}}
			switch variant {
			case "warning":
				store.result.Warning = private
			case "failure":
				store.result = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: private}
			case "recovery":
				store.result = localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: private}
			}
			store.onSave = func() {
				counts := provider.Counts()
				if counts.PairAttempts != 1 || counts.Reads != 0 || counts.Revokes != 0 {
					t.Error("local access save moved before the remote pair or after remote revoke")
				}
			}
			factories := 0
			manager := extensions.NewWithStores(filepath.Join(root, "extensions.json"), func(string) localfile.Store { return &externalAccessHTTPStore{} }, func(string) (localfile.Store, error) {
				factories++
				return store, nil
			})
			hs := &HTTPServer{}
			hs.extensionCenterOnce.Do(func() { hs.extensionManager = manager })
			action := func(route string, body []byte) *httptest.ResponseRecorder {
				request := httptest.NewRequest(http.MethodPost, route, bytes.NewReader(body))
				request.Header.Set("X-NearMitra-Workspace", "user-action")
				out := httptest.NewRecorder()
				hs.handleExternalExtension(out, request)
				return out
			}
			decode := func(out *httptest.ResponseRecorder) (extensions.ExternalState, string) {
				t.Helper()
				var reply struct {
					Version   int                      `json:"version"`
					Extension extensions.ExternalState `json:"extension"`
					Error     string                   `json:"error"`
				}
				var fields map[string]json.RawMessage
				if out.Header().Get("Content-Type") != "application/json" || json.Unmarshal(out.Body.Bytes(), &reply) != nil || json.Unmarshal(out.Body.Bytes(), &fields) != nil || len(fields) != 3 || reply.Version != 1 || strings.Contains(out.Body.String(), "private-generated") {
					t.Fatal("external action changed the response contract or exposed raw storage failure")
				}
				return reply.Extension, reply.Error
			}
			body, _ := json.Marshal(map[string]any{"host": host, "port": port, "fingerprint": provider.Fingerprint(), "pairing_code": provider.PairingCode(), "approved": true, "operation_id": extensions.ExternalTemperatureID})
			paired := action("/api/extensions/external/pair", body)
			state, reason := decode(paired)
			accepted := variant == "clean" || variant == "warning"
			if paired.Code != map[bool]int{true: 200, false: 400}[accepted] || state.Enabled != accepted || (reason == "") != accepted || factories != 1 || store.reads != 1 || store.writes != 1 {
				t.Fatal("publication result changed pairing status, access admission or single-store ownership")
			}
			if variant == "warning" && state.PreferenceError == "" {
				t.Fatal("proven committed cleanup warning was not observable")
			}
			before := provider.Counts()
			for i := 0; i < 3; i++ {
				manager.Snapshot()
				manager.External().Snapshot()
				manager.Capabilities()
			}
			if provider.Counts() != before || store.reads != 1 {
				t.Fatal("cached queries contacted the provider or reloaded protected access")
			}
			removed := action("/api/extensions/external/remove", []byte(`{}`))
			state, reason = decode(removed)
			clean := variant == "clean"
			if removed.Code != map[bool]int{true: 200, false: 400}[clean] || state.Enabled || state.Pairing != "unpaired" || (reason == "") != clean || store.writes != map[bool]int{true: 2, false: 1}[clean] {
				t.Fatal("removal lost RAM revocation, retried blocked storage or changed HTTP failure contract")
			}
			counts := provider.Counts()
			if counts.PairAttempts != 1 || counts.Reads != 0 || counts.Revokes != map[bool]uint64{true: 1, false: 0}[accepted] {
				t.Fatal("storage outcomes changed the established remote pair/revoke order")
			}
		})
	}
}
