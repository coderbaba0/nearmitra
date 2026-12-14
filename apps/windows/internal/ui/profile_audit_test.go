package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
)

// Every child owns a temporary ConfigManager singleton and only a mocked
// rescan callback. No real profile, discovery, media or hardware is used.
func TestProfileAuditActualHandlersKeepIdentityOutsideDiagnostics(t *testing.T) {
	const childKey = "NEARMITRA_PROFILE_AUDIT_CHILD"
	variant := os.Getenv(childKey)
	if variant == "" {
		for _, name := range []string{"hostile update", "name only", "emoji only", "reset", "empty object", "empty fields", "null", "malformed", "partial type error", "update method", "reset method", "update save failure", "reset save failure"} {
			t.Run(name, func(t *testing.T) {
				root := t.TempDir()
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProfileAuditActualHandlersKeepIdentityOutsideDiagnostics$", "-test.count=1")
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
					t.Fatalf("isolated profile audit fixture failed: %v\n%s", err, output)
				}
			})
		}
		return
	}

	profile := os.Getenv("APPDATA")
	path := filepath.Join(profile, "NearMitra", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal("cannot prepare generated profile directory")
	}
	fixture := config.AppConfig{DeviceID: "profile-audit-synthetic", DeviceName: "private-baseline-name", AvatarEmoji: "private-baseline-avatar", ThemeMode: "dark", SaveDirectory: filepath.Join(profile, "downloads")}
	data, err := json.Marshal(fixture)
	if err != nil || os.WriteFile(path, data, 0600) != nil {
		t.Fatal("cannot prepare generated profile settings")
	}
	cm := config.Get()
	if cm.StartupError() != nil {
		t.Fatal("generated profile did not initialize")
	}
	baseline := cm.GetConfig()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot inspect generated canonical settings")
	}
	name := "private-profile-name\r\nforged-profile-entry" + strings.Repeat("x", 4096)
	emoji := "private-profile-avatar\nforged-avatar-entry" + strings.Repeat("🧪", 128)
	body, _ := json.Marshal(map[string]string{"name": name, "emoji": emoji})
	wantName, wantEmoji := name, emoji
	wantCode, wantMutation := http.StatusOK, true
	method, reset, failure := http.MethodPost, false, false
	switch variant {
	case "hostile update":
	case "name only":
		body, _ = json.Marshal(map[string]string{"name": name})
		wantEmoji = baseline.AvatarEmoji
	case "emoji only":
		body, _ = json.Marshal(map[string]string{"emoji": emoji})
		wantName = baseline.DeviceName
	case "reset":
		reset = true
	case "empty object", "empty fields", "null", "malformed":
		body = []byte(map[string]string{"empty object": `{}`, "empty fields": `{"name":"","emoji":""}`, "null": `null`, "malformed": `{"name":`}[variant])
		wantName, wantEmoji, wantMutation = baseline.DeviceName, baseline.AvatarEmoji, false
	case "partial type error":
		// The existing handler ignores Decode errors. Preserve its already
		// decoded valid name instead of silently changing parsing policy here.
		body = []byte(`{"name":"private-partially-decoded-name","emoji":42}`)
		wantName, wantEmoji = "private-partially-decoded-name", baseline.AvatarEmoji
	case "update method", "reset method":
		method, wantCode, wantMutation = http.MethodGet, http.StatusMethodNotAllowed, false
		reset = variant == "reset method"
		wantName, wantEmoji = baseline.DeviceName, baseline.AvatarEmoji
	case "update save failure", "reset save failure":
		failure, wantCode = true, http.StatusInternalServerError
		reset = variant == "reset save failure"
	default:
		t.Fatal("unknown generated profile audit variant")
	}

	var scans atomic.Int32
	rescanned := make(chan struct{}, 2)
	rescan := func() {
		scans.Add(1)
		rescanned <- struct{}{}
	}
	hs := &HTTPServer{cfgMgr: cm, logs: []string{"existing unrelated audit"}}
	standard := captureMediaAudit(t)
	var unlock func()
	if failure {
		unlock = shareDenyChat(t, path)
		defer unlock()
	}
	out := httptest.NewRecorder()
	request := httptest.NewRequest(method, "/fixture-profile", bytes.NewReader(body))
	if reset {
		hs.handleProfileResetWithRescan(out, request, rescan)
	} else {
		hs.handleProfileUpdateWithRescan(out, request, rescan)
	}
	if out.Code != wantCode {
		t.Fatal("profile audit changed the existing HTTP status")
	}
	current := cm.GetConfig()
	if reset && wantMutation {
		// Do not print the machine hostname returned by the existing reset.
		wantName, wantEmoji = current.DeviceName, current.AvatarEmoji
		if wantName == "" || wantEmoji != "💻" || current.DeviceID != baseline.DeviceID {
			t.Fatal("reset changed existing identity-default behavior")
		}
	}
	if current.DeviceName != wantName || current.AvatarEmoji != wantEmoji || current.DeviceID != baseline.DeviceID {
		t.Fatal("profile audit changed selected identity values or RAM-first save ordering")
	}
	if failure {
		if strings.Contains(out.Body.String(), profile) || strings.Contains(out.Body.String(), "private-") || strings.Contains(out.Body.String(), `"success":true`) {
			t.Fatal("failed profile save exposed values or claimed success")
		}
	} else if wantCode == http.StatusOK {
		var reply struct {
			Success bool   `json:"success"`
			Name    string `json:"device_name"`
			Emoji   string `json:"avatar_emoji"`
		}
		var fields map[string]json.RawMessage
		if out.Header().Get("Content-Type") != "application/json" || json.Unmarshal(out.Body.Bytes(), &reply) != nil || json.Unmarshal(out.Body.Bytes(), &fields) != nil || len(fields) != 3 || !reply.Success || reply.Name != wantName || reply.Emoji != wantEmoji {
			t.Fatal("profile audit changed successful response fields or values")
		}
	}
	wantAction := wantMutation && !failure
	if wantAction {
		select {
		case <-rescanned:
		case <-time.After(2 * time.Second):
			t.Fatal("successful profile action did not schedule its existing rescan")
		}
	}
	if scans.Load() != map[bool]int32{false: 0, true: 1}[wantAction] {
		t.Fatal("profile action repeated its rescan or ran one before a rejected/no-op save")
	}
	if failure {
		unlock() // Inspect only after releasing this generated sharing denial.
	}
	if len(hs.logs) != 1+map[bool]int{false: 0, true: 1}[wantAction] || hs.logs[0] != "existing unrelated audit" {
		t.Fatal("profile action changed unrelated logs or emitted a false success")
	}
	if wantAction {
		message := "[PROFILE] Device identity updated."
		if reset {
			message = "[PROFILE] Device identity reset to hardware defaults."
		}
		if !strings.HasSuffix(hs.logs[1], message) || strings.ContainsAny(hs.logs[1], "\r\n") || len(hs.logs[1]) != len("[15:04:05] ")+len(message) {
			t.Error("profile success audit must contain one bounded static outcome without identity values")
		}
	}
	if strings.Contains(standard.String(), "private-") || strings.Contains(standard.String(), "forged-") || wantAction && reset && strings.Contains(standard.String(), wantName) {
		t.Error("profile identity entered standard diagnostics")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot inspect saved generated profile")
	}
	if !wantMutation || failure {
		if !bytes.Equal(after, before) {
			t.Fatal("failed, no-op or rejected action changed canonical settings")
		}
	} else {
		var saved config.AppConfig
		if json.Unmarshal(after, &saved) != nil || saved.DeviceName != wantName || saved.AvatarEmoji != wantEmoji || saved.DeviceID != baseline.DeviceID {
			t.Fatal("profile audit changed canonical identity values")
		}
	}
}
