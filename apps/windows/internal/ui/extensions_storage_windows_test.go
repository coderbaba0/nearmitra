//go:build windows

package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/runtime/extensions"
)

func bundledPreferenceAction(hs *HTTPServer, enabled bool) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]any{"id": extensions.SimulatorID, "enabled": enabled})
	r := httptest.NewRequest(http.MethodPost, "/api/extensions/enabled", bytes.NewReader(body))
	r.Header.Set("X-NearMitra-Workspace", "user-action")
	out := httptest.NewRecorder()
	hs.routes().ServeHTTP(out, r)
	return out
}

func TestBundledPreferenceProductionRoutesUseGuardedStorage(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("APPDATA", profile)
	parent := filepath.Join(profile, "NearMitra")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(parent, "extensions.json")
	hs := &HTTPServer{}
	if state := hs.extensionCenter().Snapshot(); state.Enabled || state.PreferenceError != "" {
		t.Fatal("first-use production store unavailable or enabled")
	}
	if out := bundledPreferenceAction(hs, true); out.Code != http.StatusOK {
		t.Fatal("production guarded save failed", out.Code)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	marker := []byte("generated recovery evidence")
	if err := os.WriteFile(path+".pending-v1", marker, 0600); err != nil {
		t.Fatal(err)
	}
	out := bundledPreferenceAction(hs, false)
	if out.Code != http.StatusInternalServerError || hs.extensionCenter().Snapshot().Enabled || !strings.Contains(out.Body.String(), "recovery") || strings.Contains(out.Body.String(), profile) {
		t.Fatal("uncertain production save lost RAM disable/static response contract")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("blocked save changed canonical bytes")
	}
	evidence, err := os.ReadFile(path + ".pending-v1")
	if err != nil || !bytes.Equal(evidence, marker) {
		t.Fatal("blocked save removed recovery evidence")
	}
	restarted := (&HTTPServer{}).extensionCenter().Snapshot()
	if restarted.Enabled || restarted.PreferenceError == "" || restarted.LastObservation != nil {
		t.Fatal("new production owner ignored recovery barrier")
	}
}

type bundledHTTPWarningStore struct{ writes int }

func (*bundledHTTPWarningStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{}, nil
}
func (s *bundledHTTPWarningStore) Write([]byte) localfile.WriteResult {
	s.writes++
	return localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("private cleanup fixture path")}
}

func TestBundledPreferenceHTTPKnownCommitWarningRemainsSuccess(t *testing.T) {
	store := &bundledHTTPWarningStore{}
	manager := extensions.NewWithPreferenceStore(filepath.Join(t.TempDir(), "extensions.json"), func(string) localfile.Store { return store })
	hs := &HTTPServer{}
	hs.extensionCenterOnce.Do(func() { hs.extensionManager = manager })
	out := bundledPreferenceAction(hs, true)
	if out.Code != http.StatusOK || !manager.Snapshot().Enabled || manager.Snapshot().PreferenceError == "" || strings.Contains(out.Body.String(), "private") || store.writes != 1 {
		t.Fatal("known committed choice was reported as a failed save or exposed native details")
	}
	out = bundledPreferenceAction(hs, false)
	if out.Code != http.StatusInternalServerError || manager.Snapshot().Enabled || store.writes != 1 {
		t.Fatal("warning barrier retried storage or prevented RAM disable")
	}
}
