package ui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/capabilities"
	"nearmitra-windows-app/runtime/credentials"
)

type credentialNoNetwork func(*http.Request) (*http.Response, error)

func (f credentialNoNetwork) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func credentialRecordTree(t *testing.T, directory string) map[string]string {
	t.Helper()
	result := map[string]string{}
	err := filepath.WalkDir(directory, func(path string, entry os.DirEntry, err error) error {
		if os.IsNotExist(err) && path == directory {
			return nil
		}
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(data)
		name, _ := filepath.Rel(directory, path)
		result[name] = hex.EncodeToString(digest[:])
		return nil
	})
	if err != nil {
		t.Fatal("could not inspect generated credential fixture")
	}
	return result
}

func TestAICredentialHTTPBoundary(t *testing.T) {
	phase := os.Getenv("NEARMITRA_AI_CREDENTIAL_HTTP_CHILD")
	if phase == "" {
		profile := t.TempDir()
		for _, mode := range []string{"seed", "restart", "missing"} {
			if mode == "missing" {
				if err := os.Rename(filepath.Join(profile, "NearMitra", "ai-credentials-v1"), filepath.Join(profile, "held-generated-credentials")); err != nil {
					t.Fatal("cannot prepare missing-record fixture")
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
			command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAICredentialHTTPBoundary$", "-test.count=1")
			command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			command.Env = os.Environ()
			for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
				command.Env = append(command.Env, key+"="+profile)
			}
			command.Env = append(command.Env, "PATH="+filepath.Join(profile, "no-executables"), "NEARMITRA_FIREBASE_RTDB_URL=", "NEARMITRA_AI_CREDENTIAL_HTTP_CHILD="+mode)
			output, err := command.CombinedOutput()
			cancel()
			if err != nil {
				t.Fatalf("isolated credential HTTP phase %s failed: %v\n%s", mode, err, output)
			}
		}
		return
	}
	requests := 0
	previousTransport := http.DefaultTransport
	http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("network is disabled for this generated fixture")
	})
	t.Cleanup(func() {
		http.DefaultTransport = previousTransport
		if requests != 0 {
			t.Error("credential handling attempted a model/network request")
		}
	})
	configPath := filepath.Join(os.Getenv("APPDATA"), "NearMitra", "config.json")
	expectedDevice := ""
	if phase != "seed" {
		data, err := os.ReadFile(configPath)
		var before struct {
			DeviceID string `json:"device_id"`
		}
		if err != nil || json.Unmarshal(data, &before) != nil || before.DeviceID == "" {
			t.Fatal("could not read generated identity before credential startup")
		}
		expectedDevice = before.DeviceID
	}
	cm := config.Get()
	if cm.StartupError() != nil {
		t.Fatal("credential data broke unrelated configuration startup")
	}
	if expectedDevice != "" && cm.GetConfig().DeviceID != expectedDevice {
		t.Fatal("credential resolution regenerated or replaced the device identity")
	}
	records := filepath.Join(filepath.Dir(configPath), "ai-credentials-v1")
	key := "generated-private-gemini-credential"
	hs := &HTTPServer{cfgMgr: cm, aiService: ai.Get()}
	post := func(handler func(http.ResponseWriter, *http.Request), body string) *httptest.ResponseRecorder {
		out := httptest.NewRecorder()
		handler(out, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		return out
	}
	checkMask := func(available bool) {
		t.Helper()
		out := httptest.NewRecorder()
		hs.handleAIGetConfig(out, httptest.NewRequest("GET", "/", nil))
		var body map[string]interface{}
		if out.Code != 200 || json.Unmarshal(out.Body.Bytes(), &body) != nil || body["gemini_set"] != available || bytes.Contains(out.Body.Bytes(), []byte(key)) || bytes.Contains(out.Body.Bytes(), []byte("ai_credentials")) || bytes.Contains(out.Body.Bytes(), []byte("dpapi")) {
			t.Fatal("masked My AI response leaked credentials/references or changed shape")
		}
		if available && body["gemini_key"] != key[:8]+"••••••••" {
			t.Fatal("existing masked-key hint contract changed")
		}
	}
	checkAgentDenial := func(expected int, token string, consent bool) {
		t.Helper()
		reads, generations := 0, 0
		hs.agents = &agentConnections{config: func() models.AIConfig { return cm.GetConfig().AIConfig }, read: func(context.Context) (capabilities.ResourceWorkspace, error) {
			reads++
			return capabilities.ResourceWorkspace{}, nil
		}, generate: func(context.Context, models.AIConfig, string) (string, error) {
			generations++
			return "unexpected", nil
		}}
		hs.agentConnectionsOnce.Do(func() {})
		data, _ := json.Marshal(map[string]interface{}{"question": "generated question", "profile_token": token, "cloud_consent": consent})
		request := httptest.NewRequest("POST", "/", bytes.NewReader(data))
		request.Header.Set("X-NearMitra-Workspace", "user-action")
		out := httptest.NewRecorder()
		hs.handleAgentAsk(out, request)
		if out.Code != expected || reads != 0 || generations != 0 {
			t.Fatal("credential change bypassed Agent profile/consent or initiated a read")
		}
	}
	if phase == "seed" {
		cfg := cm.GetConfig().AIConfig
		cfg.Enabled, cfg.Provider = true, "gemini"
		cfg.GeminiAPIKey, cfg.OpenAIAPIKey, cfg.GroqAPIKey = "legacy-generated-gemini", "legacy-generated-openai", "legacy-generated-groq"
		if err := cm.SetAIConfig(cfg); err != nil {
			t.Fatal("cannot prepare generated legacy configuration")
		}
		if _, err := os.Lstat(records); !os.IsNotExist(err) {
			t.Fatal("legacy setter silently migrated credentials")
		}
		body, _ := json.Marshal(map[string]interface{}{"provider": "gemini", "gemini_model": "fixture-model", "gemini_api_key": key, "ollama_url": "http://127.0.0.1:1", "ai_credentials": "ignored-untrusted-reference"})
		out := post(hs.handleAISetConfig, string(body))
		if out.Code != 200 || bytes.Contains(out.Body.Bytes(), []byte(key)) || cm.GetConfig().AIConfig.GeminiAPIKey != key {
			t.Fatal("explicit key save did not use the credential boundary")
		}
		data, err := os.ReadFile(configPath)
		if err != nil || bytes.Contains(data, []byte(key)) || bytes.Contains(data, []byte("legacy-generated-gemini")) || !bytes.Contains(data, []byte("legacy-generated-openai")) || !bytes.Contains(data, []byte("legacy-generated-groq")) || !bytes.Contains(data, []byte("ai_credentials")) {
			t.Fatal("reference save migrated unrelated keys or persisted the new plaintext")
		}
		checkMask(true)
		before := credentialRecordTree(t, records)
		if post(hs.handleAISetModel, `{"provider":"ollama","model":"fixture-model"}`).Code != 200 || cm.SetThemeMode("light") != nil || post(hs.handleAISetConfig, `{"provider":"gemini","gemini_api_key":""}`).Code != 200 || !reflect.DeepEqual(before, credentialRecordTree(t, records)) {
			t.Fatal("theme/provider/empty key update created or changed records")
		}
		data, _ = os.ReadFile(configPath)
		if bytes.Contains(data, []byte(key)) {
			t.Fatal("ordinary save serialized a hydrated credential")
		}
		oldToken := ai.AgentModelProfile(cm.GetConfig().AIConfig).Token
		checkAgentDenial(403, oldToken, false)
		if post(hs.handleAISetConfig, string(body)).Code != 200 || reflect.DeepEqual(before, credentialRecordTree(t, records)) {
			t.Fatal("same-key explicit submission reused or overwrote its old record")
		}
		checkAgentDenial(409, oldToken, true)
		checkMask(true)
	} else if phase == "restart" {
		if cfg := cm.GetConfig().AIConfig; cfg.GeminiAPIKey != key || cfg.CredentialUnavailable || cfg.CredentialRevision == "" {
			t.Fatal("restart did not resolve the committed credential reference")
		}
		before := credentialRecordTree(t, records)
		checkMask(true)
		if metadata, err := config.ReadAIConfig(); err != nil || metadata.GeminiAPIKey != "" || !reflect.DeepEqual(before, credentialRecordTree(t, records)) {
			t.Fatal("metadata-only config path hydrated or altered credential records")
		}
	} else if phase == "missing" {
		cfg := cm.GetConfig().AIConfig
		if cfg.GeminiAPIKey != "" || !cfg.CredentialUnavailable || cm.GetConfig().DeviceID == "" || cfg.OpenAIAPIKey != "legacy-generated-openai" {
			t.Fatal("missing record fell back or damaged unrelated provider/identity state")
		}
		checkMask(false)
		checkAgentDenial(503, ai.AgentModelProfile(cfg).Token, true)
		for _, provider := range []string{"gemini", "legacy-default"} {
			cfg.Provider = provider
			if cm.SetAIConfig(cfg) != nil {
				t.Fatal("provider-only save could not preserve unavailable references")
			}
			if answer, err := hs.aiService.GenerateResponse("generated question"); err != credentials.ErrUnavailable || answer != "" {
				t.Fatal("authoritative missing reference reached simulated/network generation")
			}
			if answer, err := hs.aiService.GenerateSharedResponse("generated question"); err != credentials.ErrUnavailable || answer != "" {
				t.Fatal("authoritative missing reference reached shared generation")
			}
			if err := hs.aiService.StreamSharedResponse(context.Background(), "generated question", func(string) error { t.Error("unexpected stream data"); return nil }); err != credentials.ErrUnavailable {
				t.Fatal("authoritative missing reference reached stream output")
			}
		}
		if _, err := config.ReadAIConfig(); err != nil {
			t.Fatal("unrelated cloud-secret failure broke metadata discovery")
		}
		if _, err := os.Lstat(records); !os.IsNotExist(err) {
			t.Fatal("read or failed generation recreated credential storage")
		}
		data, _ := os.ReadFile(configPath)
		if bytes.Contains(data, []byte(key)) || !bytes.Contains(data, []byte("ai_credentials")) {
			t.Fatal("broken-reference save lost metadata or serialized plaintext")
		}
	} else {
		t.Fatal("unknown generated credential test phase")
	}
}
