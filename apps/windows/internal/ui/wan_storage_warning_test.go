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
	"strings"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/transports/wan"
)

type wanWarningHTTPStore struct {
	result localfile.WriteResult
	reads  int
	writes [][]byte
}

func (s *wanWarningHTTPStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return localfile.ReadResult{Exists: true, Data: []byte(`{"internet_mode_enabled":false,"discovery_mode":"publicRadar","firebase_rtdb_url":"http://127.0.0.1:1"}`)}, nil
}

func (s *wanWarningHTTPStore) Write(data []byte) localfile.WriteResult {
	s.writes = append(s.writes, bytes.Clone(data))
	return s.result
}

// Each child owns a fresh singleton and only temporary profile files. The fake
// store reports publication outcomes; no WAN worker or transport is started.
func TestWANPreferenceWarningActualHandlersKeepPublicationAndFailureDistinct(t *testing.T) {
	const childKey = "NEARMITRA_WAN_STORAGE_WARNING_HTTP_CHILD"
	variant := os.Getenv(childKey)
	if variant == "" {
		for _, name := range []string{"clean", "warning", "failure", "recovery"} {
			t.Run(name, func(t *testing.T) {
				root := t.TempDir()
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWANPreferenceWarningActualHandlersKeepPublicationAndFailureDistinct$", "-test.count=1")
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
					t.Fatalf("isolated WAN storage response failed: %v\n%s", err, output)
				}
			})
		}
		return
	}
	private := errors.New("private-provider-body C:/private/generated/wan_config.json secret-fixture")
	store := &wanWarningHTTPStore{result: localfile.WriteResult{Outcome: localfile.Committed}}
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
	if err := owner.ConfigurePreferenceStore(filepath.Join(os.Getenv("LOCALAPPDATA"), "NearMitra", "wan_config.json"), func(string) (localfile.Store, error) {
		factories++
		return store, nil
	}); err != nil {
		t.Fatal("cannot bind generated WAN preference owner")
	}
	owner.Init()
	t.Cleanup(owner.Shutdown)
	hs := &HTTPServer{}
	readState := func() map[string]json.RawMessage {
		t.Helper()
		out := httptest.NewRecorder()
		hs.handleWanState(out, httptest.NewRequest(http.MethodGet, "/api/wan/state", nil))
		if out.Code != http.StatusOK || out.Header().Get("Content-Type") != "application/json" {
			t.Fatal("state HTTP contract changed")
		}
		for _, token := range []string{"private-provider-body", "C:/private", "secret-fixture"} {
			if strings.Contains(out.Body.String(), token) {
				t.Fatal("state exposed provider failure data")
			}
		}
		var state map[string]json.RawMessage
		if json.Unmarshal(out.Body.Bytes(), &state) != nil {
			t.Fatal("state was not JSON")
		}
		return state
	}
	healthy := readState()
	if healthy["preference_error"] != nil || healthy["preference_warning"] != nil || string(healthy["internet_mode_enabled"]) != "false" {
		t.Fatal("healthy state added diagnostics or activated WAN")
	}
	out := httptest.NewRecorder()
	hs.handleWanToggle(out, httptest.NewRequest(http.MethodPost, "/api/wan/toggle", strings.NewReader(`{"enable":false}`)))
	accepted := variant == "clean" || variant == "warning"
	if accepted {
		var state wan.WanState
		if out.Code != http.StatusOK || out.Header().Get("Content-Type") != "application/json" || json.Unmarshal(out.Body.Bytes(), &state) != nil || state.InternetModeEnabled || state.PreferenceError != "" {
			t.Fatal("proven publication lost the existing successful toggle response")
		}
		if (state.PreferenceWarning != "") != (variant == "warning") || strings.Contains(out.Body.String(), "private-provider-body") {
			t.Fatal("committed warning was missing or raw")
		}
	} else if out.Code != http.StatusInternalServerError || strings.TrimSpace(out.Body.String()) != wan.ErrPreference.Error() {
		t.Fatal("failed or uncertain publication claimed success or exposed a raw body")
	}
	if factories != 1 || store.reads != 1 || len(store.writes) != 1 {
		t.Fatal("one preference action repeated initialization or its write")
	}
	state := readState()
	if variant == "clean" {
		if state["preference_error"] != nil || state["preference_warning"] != nil {
			t.Fatal("clean save changed healthy response fields")
		}
		return
	}
	if variant == "warning" {
		if state["preference_warning"] == nil || state["preference_error"] != nil {
			t.Fatal("proven commit warning was presented as a failed save")
		}
	} else if state["preference_error"] == nil {
		t.Fatal("state omitted the persistent storage failure")
	}
	// A committed warning blocks later writes too; RAM OFF/privacy still apply.
	for _, enable := range []string{"true", "false"} {
		failed := httptest.NewRecorder()
		hs.handleWanToggle(failed, httptest.NewRequest(http.MethodPost, "/api/wan/toggle", strings.NewReader(`{"enable":`+enable+`}`)))
		if failed.Code != http.StatusInternalServerError || strings.TrimSpace(failed.Body.String()) != wan.ErrPreference.Error() {
			t.Fatal("blocked owner allowed another save or hid uncertain persistence")
		}
	}
	mode := httptest.NewRecorder()
	hs.handleWanMode(mode, httptest.NewRequest(http.MethodPost, "/api/wan/mode", strings.NewReader(`{"mode":"privateGhost"}`)))
	if mode.Code != http.StatusInternalServerError {
		t.Fatal("privacy RAM change hid its failed persistence")
	}
	state = readState()
	if string(state["internet_mode_enabled"]) != "false" || string(state["discovery_mode"]) != `"privateGhost"` || state["preference_error"] == nil || factories != 1 || store.reads != 1 || len(store.writes) != 1 {
		t.Fatal("failed actions changed owner identity, retried storage, or lost effective RAM OFF/privacy")
	}
}
