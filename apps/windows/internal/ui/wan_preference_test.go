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

	"nearmitra-windows-app/transports/wan"
)

type wanPreferenceFixture struct {
	state  wan.WanState
	err    error
	sets   int
	reads  int
	enable bool
	mode   wan.WanDiscoveryMode
}

func (s *wanPreferenceFixture) SetInternetMode(value bool) error {
	s.sets++
	s.enable = value
	return s.err
}
func (s *wanPreferenceFixture) SetDiscoveryMode(value wan.WanDiscoveryMode) error {
	s.sets++
	s.mode = value
	return s.err
}
func (s *wanPreferenceFixture) GetState() *wan.WanState { s.reads++; return &s.state }

func TestWANPreferenceHandlersPreserveSuccessAndReportStaticFailure(t *testing.T) {
	for _, failure := range []bool{false, true} {
		for _, action := range []string{"on", "off", "mode"} {
			t.Run(action+map[bool]string{false: " success", true: " failure"}[failure], func(t *testing.T) {
				service := &wanPreferenceFixture{state: wan.WanState{InternetModeEnabled: false, DiscoveryMode: wan.ModePrivateGhost, MyDeviceName: "Generated"}}
				if failure {
					service.err = errors.New("private generated native path/error")
				}
				hs := &HTTPServer{}
				out := httptest.NewRecorder()
				if action == "mode" {
					hs.handleWanModeWithService(out, httptest.NewRequest("POST", "/", strings.NewReader(`{"mode":"privateGhost"}`)), service)
					if service.mode != wan.ModePrivateGhost {
						t.Fatal("mode selection changed")
					}
				} else {
					body := `{"enable":false}`
					if action == "on" {
						body = `{"enable":true}`
					}
					hs.handleWanToggleWithService(out, httptest.NewRequest("POST", "/", strings.NewReader(body)), service)
					if service.enable != (action == "on") {
						t.Fatal("toggle selection changed")
					}
				}
				if service.sets != 1 || len(hs.logs) != 0 {
					t.Fatal("preference attempt repeated or logged success")
				}
				if failure {
					if out.Code != 500 || service.reads != 0 || strings.TrimSpace(out.Body.String()) != wan.ErrPreference.Error() || strings.Contains(out.Body.String(), "private generated") {
						t.Fatal("failed preference action returned success or raw failure data")
					}
				} else {
					want, _ := json.Marshal(&service.state)
					if out.Code != 200 || service.reads != 1 || out.Header().Get("Content-Type") != "application/json" || !bytes.Equal(bytes.TrimSpace(out.Body.Bytes()), want) {
						t.Fatal("successful preference response shape changed")
					}
				}
			})
		}
	}
}

func TestWANPreferenceActualHandlersUseStickyOwnerAndLiveRAMState(t *testing.T) {
	if os.Getenv("NEARMITRA_WAN_PREFERENCE_HTTP_CHILD") != "1" {
		root := t.TempDir()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWANPreferenceActualHandlersUseStickyOwnerAndLiveRAMState$", "-test.count=1")
		command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		command.Env = os.Environ()
		for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
			command.Env = append(command.Env, key+"="+root)
		}
		command.Env = append(command.Env, "PATH="+filepath.Join(root, "no-executables"), "NEARMITRA_FIREBASE_RTDB_URL=", "NEARMITRA_WAN_PREFERENCE_HTTP_CHILD=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("isolated WAN preference handler failed: %v\n%s", err, output)
		}
		return
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "NearMitra")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "wan_config.json")
	before := []byte(`{"internet_mode_enabled":false,"discovery_mode":"publicRadar","firebase_rtdb_url":"http://127.0.0.1:1"}`)
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	owner := wan.GetWanService()
	owner.Init()
	t.Cleanup(owner.Shutdown)
	hs := &HTTPServer{}
	unlock := shareDenyChat(t, path)
	failed := httptest.NewRecorder()
	hs.handleWanMode(failed, httptest.NewRequest("POST", "/", strings.NewReader(`{"mode":"privateGhost"}`)))
	unlock()
	if failed.Code != 500 || strings.TrimSpace(failed.Body.String()) != wan.ErrPreference.Error() {
		t.Fatal("actual mode handler hid a native sharing failure")
	}
	for _, body := range []string{`{"enable":true}`, `{"enable":false}`} {
		out := httptest.NewRecorder()
		hs.handleWanToggle(out, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		if out.Code != 500 {
			t.Fatal("actual toggle handler retried or claimed persistence after failure")
		}
	}
	stateResponse := httptest.NewRecorder()
	hs.handleWanState(stateResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	var state wan.WanState
	if stateResponse.Code != 200 || json.Unmarshal(stateResponse.Body.Bytes(), &state) != nil || state.InternetModeEnabled || state.DiscoveryMode != wan.ModePrivateGhost {
		t.Fatal("state refresh failed to reflect actual RAM OFF/privacy mode")
	}
	owner.Shutdown()
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("failed action or shutdown rewrote saved preferences")
	}
}
