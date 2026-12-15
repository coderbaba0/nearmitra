package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/transports/wan"
)

type wanTrustedHTTPStore struct {
	reads  int
	writes int
	result localfile.WriteResult
	onSave func()
}

func (s *wanTrustedHTTPStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{Exists: true, Data: []byte(`[]`)}, nil
}

func (s *wanTrustedHTTPStore) Write([]byte) localfile.WriteResult {
	s.writes++
	if s.onSave != nil {
		s.onSave()
	}
	return s.result
}

// Fresh child singletons, temporary files and a local fake backend exercise the
// actual existing action handlers. No WAN workers or real backend is started.
func TestWANTrustedStorageHeadersKeepActionBodiesAndCurrentSessionSemantics(t *testing.T) {
	const childKey = "NEARMITRA_WAN_TRUSTED_HTTP_CHILD"
	variant := os.Getenv(childKey)
	if variant == "" {
		for _, name := range []string{"clean", "warning", "failure", "recovery"} {
			t.Run(name, func(t *testing.T) {
				root := t.TempDir()
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWANTrustedStorageHeadersKeepActionBodiesAndCurrentSessionSemantics$", "-test.count=1")
				command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				keys := map[string]bool{"APPDATA": true, "LOCALAPPDATA": true, "USERPROFILE": true, "TEMP": true, "TMP": true, "PATH": true, "NEARMITRA_FIREBASE_RTDB_URL": true, childKey: true}
				for _, entry := range os.Environ() {
					key, _, _ := strings.Cut(entry, "=")
					if !keys[strings.ToUpper(key)] {
						command.Env = append(command.Env, entry)
					}
				}
				for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
					command.Env = append(command.Env, key+"="+root)
				}
				command.Env = append(command.Env, "PATH="+filepath.Join(root, "no-executables"), "NEARMITRA_FIREBASE_RTDB_URL=", childKey+"="+name)
				if output, err := command.CombinedOutput(); err != nil {
					t.Fatalf("isolated trusted storage fixture failed: %v\n%s", err, output)
				}
			})
		}
		return
	}

	var eventMu sync.Mutex
	var events []string
	record := func(event string) {
		eventMu.Lock()
		defer eventMu.Unlock()
		events = append(events, event)
	}
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record(r.Method)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`null`))
	}))
	defer backend.Close()
	t.Setenv("NEARMITRA_FIREBASE_RTDB_URL", backend.URL)
	dir := filepath.Join(os.Getenv("APPDATA"), "NearMitra")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal("cannot prepare synthetic settings")
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"device_id":"trusted-http-desktop","device_name":"Synthetic desktop","theme_mode":"dark","notifications_enabled":false,"ai_config":{"enabled":false}}`), 0600); err != nil {
		t.Fatal("cannot write synthetic local settings")
	}
	pref, _ := json.Marshal(map[string]any{"internet_mode_enabled": false, "discovery_mode": "publicRadar", "firebase_rtdb_url": backend.URL})
	if err := os.WriteFile(filepath.Join(dir, "wan_config.json"), pref, 0600); err != nil {
		t.Fatal("cannot write synthetic saved WAN OFF")
	}
	private := errors.New("private-trust-provider C:/private/wan_trusted.json secret-fixture")
	store := &wanTrustedHTTPStore{result: localfile.WriteResult{Outcome: localfile.Committed}, onSave: func() { record("SAVE") }}
	switch variant {
	case "clean":
	case "warning":
		store.result.Warning = private
	case "failure":
		store.result = localfile.WriteResult{Outcome: localfile.NotCommitted, Err: private}
	case "recovery":
		store.result = localfile.WriteResult{Outcome: localfile.RecoveryRequired, Err: private}
	default:
		t.Fatal("unknown generated outcome")
	}
	owner := wan.GetWanService()
	factories := 0
	if err := owner.ConfigureTrustedStore(filepath.Join(dir, "wan_trusted.json"), func(string) (localfile.Store, error) {
		factories++
		return store, nil
	}); err != nil {
		t.Fatal("cannot bind synthetic trust store")
	}
	owner.Init()
	t.Cleanup(owner.Shutdown)
	hs := &HTTPServer{}
	assertHealth := func(out *httptest.ResponseRecorder) {
		t.Helper()
		storageError, warning := owner.TrustedStorageHealth()
		if out.Header().Get("X-NearMitra-Trusted-Storage-Error") != storageError || out.Header().Get("X-NearMitra-Trusted-Storage-Warning") != warning {
			t.Fatal("actual action omitted or changed cached local trust diagnostics")
		}
		for _, token := range []string{"private-trust-provider", "C:/private", "secret-fixture"} {
			if strings.Contains(out.Header().Get("X-NearMitra-Trusted-Storage-Error"), token) || strings.Contains(out.Header().Get("X-NearMitra-Trusted-Storage-Warning"), token) || strings.Contains(out.Body.String(), token) {
				t.Fatal("action exposed raw store failure details")
			}
		}
	}
	state := func() wan.WanState {
		t.Helper()
		out := httptest.NewRecorder()
		hs.handleWanState(out, httptest.NewRequest(http.MethodGet, "/api/wan/state", nil))
		var value wan.WanState
		if out.Code != 200 || json.Unmarshal(out.Body.Bytes(), &value) != nil || value.InternetModeEnabled {
			t.Fatal("local state failed or enabled WAN")
		}
		return value
	}
	healthy := state()
	encoded, _ := json.Marshal(healthy)
	if bytes.Contains(encoded, []byte("trusted_storage_")) {
		t.Fatal("healthy state added trust diagnostics")
	}
	accepted := httptest.NewRecorder()
	hs.handleWanRequestRespond(accepted, httptest.NewRequest(http.MethodPost, "/api/wan/request/respond", strings.NewReader(`{"request_id":"fixture-request","from_device_id":"fixture-peer","from_device_name":"Fixture peer","from_platform":"windows","from_avatar":"fixture","accept":true}`)))
	if accepted.Code != 200 || accepted.Header().Get("Content-Type") != "application/json" || strings.TrimSpace(accepted.Body.String()) != `{"status":"success"}` {
		t.Fatal("local persistence changed the existing pairing action contract")
	}
	assertHealth(accepted)
	storageError, warning := owner.TrustedStorageHealth()
	if variant == "clean" && (storageError != "" || warning != "") || variant == "warning" && (storageError != "" || warning == "") || (variant == "failure" || variant == "recovery") && storageError == "" {
		t.Fatal("commit warning and failed/unknown save were not distinct")
	}
	if value := state(); len(value.TrustedDevices) != 1 || value.TrustedDevices[0].ID != "fixture-peer" || !value.TrustedDevices[0].IsTrusted {
		t.Fatal("local save outcome changed existing current-session pairing")
	}
	// Fast validation failures exercise the other actual response paths without
	// starting WAN or polling a remote peer. Cached health still accompanies them.
	claim := httptest.NewRecorder()
	hs.handleWanPairCodeClaim(claim, httptest.NewRequest(http.MethodPost, "/api/wan/pair-code/claim", strings.NewReader(`{"code":"bad"}`)))
	if claim.Code != 400 {
		t.Fatal("claim validation status changed")
	}
	assertHealth(claim)
	direct := httptest.NewRecorder()
	hs.handleWanRequestSend(direct, httptest.NewRequest(http.MethodPost, "/api/wan/request/send", strings.NewReader(`{"target_device_id":"trusted-http-desktop"}`)))
	if direct.Code != 400 {
		t.Fatal("direct self-pair validation status changed")
	}
	assertHealth(direct)
	removed := httptest.NewRecorder()
	hs.handleWanTrustedRemove(removed, httptest.NewRequest(http.MethodPost, "/api/wan/trusted/remove", strings.NewReader(`{"device_id":"fixture-peer"}`)))
	if removed.Code != 200 || strings.TrimSpace(removed.Body.String()) != `{"status":"removed"}` {
		t.Fatal("remove changed the existing current-session response")
	}
	assertHealth(removed)
	if value := state(); len(value.TrustedDevices) != 0 {
		t.Fatal("failed local persistence undid current-session removal")
	}
	wantWrites := 1
	if variant == "clean" {
		wantWrites = 2
	}
	if store.reads != 1 || store.writes != wantWrites || factories != 1 {
		t.Fatal("action headers/state reread storage or repeated a blocked save")
	}
	eventMu.Lock()
	gotEvents := append([]string(nil), events...)
	eventMu.Unlock()
	wantEvents := []string{"PATCH", "PUT", "PUT", "SAVE"}
	if variant == "clean" {
		wantEvents = append(wantEvents, "SAVE")
	}
	wantEvents = append(wantEvents, "DELETE", "DELETE")
	if !reflect.DeepEqual(gotEvents, wantEvents) {
		t.Fatal("health diagnostics changed backend-before-save pairing or RAM/local-save-before-delete removal ordering")
	}
}
