package ui

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/runtime/credentials"
)

const localAIPrivacyChild = "NEARMITRA_LOCAL_AI_PRIVACY_CHILD"
const localAIPrivacyGeneric = "Error: The selected model provider request failed; no answer was accepted."
const localAIPrivacySavedPrompt = "generated saved question"
const localAIPrivacySavedAnswer = "generated saved answer"
const localAIPrivacyQuery = "generated handler question"

type localAIPrivacyTransportError struct{ text string }

func (e *localAIPrivacyTransportError) Error() string   { return e.text }
func (e *localAIPrivacyTransportError) Timeout() bool   { return true }
func (e *localAIPrivacyTransportError) Temporary() bool { return false }

type localAIPrivacyBody struct {
	io.Reader
	closed *int
}

func (b *localAIPrivacyBody) Close() error { *b.closed++; return nil }

// Configuration and AI services are process-owned singletons. Each mode uses a
// child of this same test executable, retaining race instrumentation while never
// inheriting another test's selected config path or a real user profile.
func TestLocalAIQueryErrorPrivacy(t *testing.T) {
	if mode := os.Getenv(localAIPrivacyChild); mode != "" {
		runLocalAIQueryErrorPrivacy(t, mode)
		return
	}
	for _, mode := range []string{"regular", "protected", "unavailable"} {
		t.Run(mode, func(t *testing.T) {
			profile := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 28*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLocalAIQueryErrorPrivacy$", "-test.count=1", "-test.timeout=24s", "-test.v")
			command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			command.Env = os.Environ()
			for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
				command.Env = append(command.Env, key+"="+profile)
			}
			command.Env = append(command.Env, "PATH="+filepath.Join(profile, "no-executables"), "NEARMITRA_FIREBASE_RTDB_URL=", localAIPrivacyChild+"="+mode)
			output, err := command.CombinedOutput()
			if err != nil {
				t.Errorf("isolated local AI projection mode failed: %v\n%s", err, output)
				return
			}
			t.Logf("isolated local AI projection mode:\n%s", output)
		})
	}
}

func localAIPrivacyConfig(provider string) models.AIConfig {
	return models.AIConfig{Enabled: true, Provider: provider, GeminiAPIKey: "PRIVATE-generated-key", OpenAIAPIKey: "PRIVATE-generated-key", GroqAPIKey: "PRIVATE-generated-key", GeminiModel: "generated-model", OpenAIModel: "generated-model", GroqModel: "generated-model", OllamaModel: "generated-model", OllamaURL: "http://fixture.invalid", SystemPrompt: "generated system"}
}

func localAIPrivacyResponse(provider, answer string, closed *int) *http.Response {
	var value any = map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}}
	if provider == "gemini" {
		value = map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]string{"text": answer}}}}}}
	} else if provider == "ollama" {
		value = map[string]string{"response": answer}
	}
	body, err := json.Marshal(value)
	if err != nil {
		panic("generated response JSON is invalid")
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: &localAIPrivacyBody{Reader: strings.NewReader(string(body)), closed: closed}}
}

func localAIPrivacyPost(t *testing.T, hs *HTTPServer) (string, int) {
	t.Helper()
	out := httptest.NewRecorder()
	hs.handleAIQuery(out, httptest.NewRequest(http.MethodPost, "/api/ai/query", strings.NewReader(`{"prompt":"`+localAIPrivacyQuery+`"}`)))
	var fields map[string]json.RawMessage
	if out.Code != http.StatusOK || out.Header().Get("Content-Type") != "application/json" || json.Unmarshal(out.Body.Bytes(), &fields) != nil || len(fields) != 1 || fields["response"] == nil {
		t.Fatal("local AI response status, content type or single-field JSON contract changed")
	}
	var response string
	if json.Unmarshal(fields["response"], &response) != nil {
		t.Fatal("local AI response is no longer text")
	}
	return response, out.Body.Len()
}

func localAIPrivacyRequireFailure(t *testing.T, response string, bytes int, want string) {
	t.Helper()
	if response != want || bytes > 256 || strings.ContainsAny(response, "\r\n") || strings.Contains(response, "PRIVATE") || strings.Contains(response, "fixture.invalid") {
		t.Error("failed query disclosed generated details, exceeded its bound or lost its safe message")
	}
}

func localAIPrivacyRequireState(t *testing.T, service *ai.AIService, query, answer string, count int64) {
	t.Helper()
	actualQuery, actualAnswer, busy := service.GetLastState()
	if actualQuery != query || actualAnswer != answer || busy || service.GetPromptsServed() != count {
		t.Error("query/answer/busy/accepted-count lifecycle changed")
	}
}

func runLocalAIQueryErrorPrivacy(t *testing.T, mode string) {
	if mode == "unavailable" {
		// Invalid authoritative credential metadata is a fail-closed, no-store
		// fixture; it neither resolves nor creates a DPAPI credential record.
		directory := filepath.Join(os.Getenv("APPDATA"), "NearMitra")
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal("could not prepare generated unavailable profile")
		}
		body, err := json.Marshal(map[string]any{"device_id": "generated-local-ai-profile", "ai_config": localAIPrivacyConfig("gemini"), "ai_credentials": map[string]any{"version": -1, "providers": map[string]any{}}})
		if err != nil || os.WriteFile(filepath.Join(directory, "config.json"), body, 0600) != nil {
			t.Fatal("could not prepare generated unavailable metadata")
		}
	}
	cm := config.Get()
	if cm.StartupError() != nil {
		t.Fatal("generated configuration could not start")
	}
	service := ai.Get()
	hs := &HTTPServer{cfgMgr: cm, aiService: service}
	previous := http.DefaultTransport
	http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
		t.Error("unexpected provider transport dispatch")
		return nil, errors.New("generated transport is disabled")
	})
	t.Cleanup(func() { http.DefaultTransport = previous })
	setConfig := func(t *testing.T, cfg models.AIConfig) {
		t.Helper()
		if cm.SetAIConfig(cfg) != nil {
			t.Fatal("could not set generated provider config")
		}
	}
	seed := func(t *testing.T, provider string) {
		t.Helper()
		closed := 0
		before := service.GetPromptsServed()
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			return localAIPrivacyResponse(provider, localAIPrivacySavedAnswer, &closed), nil
		})
		answer, err := service.GenerateResponse(localAIPrivacySavedPrompt)
		if err != nil || answer != localAIPrivacySavedAnswer || closed != 1 || service.GetPromptsServed() != before+1 {
			t.Fatal("could not seed generated saved answer through actual generation")
		}
	}
	if mode == "unavailable" {
		t.Run("unavailable_advice", func(t *testing.T) {
			requests := 0
			http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
				requests++
				return nil, errors.New("unexpected unavailable request")
			})
			if !cm.GetConfig().AIConfig.CredentialUnavailable {
				t.Fatal("generated authoritative metadata did not fail closed")
			}
			answer, err := service.GenerateResponse("generated internal question")
			if answer != "" || err != credentials.ErrUnavailable {
				t.Fatal("internal missing-credential sentinel changed")
			}
			response, size := localAIPrivacyPost(t, hs)
			localAIPrivacyRequireFailure(t, response, size, "Error: "+credentials.ErrUnavailable.Error())
			localAIPrivacyRequireState(t, service, localAIPrivacyQuery, "", 0)
			if requests != 0 {
				t.Error("unavailable credentials dispatched provider work")
			}
		})
		return
	}
	if mode == "protected" {
		t.Run("protected_generic", func(t *testing.T) {
			cfg := localAIPrivacyConfig("gemini")
			if cm.SetAIConfigWithKeys(cfg, map[string]string{"gemini": cfg.GeminiAPIKey}) != nil || cm.GetConfig().AIConfig.CredentialRevision == "" {
				t.Fatal("could not seed generated protected credential")
			}
			seed(t, "gemini")
			count := service.GetPromptsServed()
			requests := 0
			http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
				requests++
				return nil, &localAIPrivacyTransportError{text: "PRIVATE-protected-request\nhttps://fixture.invalid/?key=PRIVATE-generated-key"}
			})
			response, size := localAIPrivacyPost(t, hs)
			localAIPrivacyRequireFailure(t, response, size, localAIPrivacyGeneric)
			localAIPrivacyRequireState(t, service, localAIPrivacyQuery, localAIPrivacySavedAnswer, count)
			if requests != 1 {
				t.Error("protected failed query changed request count")
			}
		})
		return
	}
	if mode != "regular" {
		t.Fatal("unknown generated local AI mode")
	}
	for _, provider := range []string{"gemini", "openai", "groq"} {
		t.Run("transport_"+provider, func(t *testing.T) {
			setConfig(t, localAIPrivacyConfig(provider))
			seed(t, provider)
			count := service.GetPromptsServed()
			requests := 0
			sentinel := &localAIPrivacyTransportError{text: "PRIVATE-transport\nhttps://PRIVATE-user:PRIVATE-pass@fixture.invalid/?key=PRIVATE-generated-key"}
			http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) { requests++; return nil, sentinel })
			answer, err := service.GenerateResponse("generated internal question")
			var typed *localAIPrivacyTransportError
			var network net.Error
			var request *url.Error
			if answer != "" || !errors.Is(err, sentinel) || !errors.As(err, &typed) || typed != sentinel || !errors.As(err, &network) || !network.Timeout() || !errors.As(err, &request) || !strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("internal typed transport error was replaced, detached or lost")
			}
			response, size := localAIPrivacyPost(t, hs)
			localAIPrivacyRequireFailure(t, response, size, localAIPrivacyGeneric)
			localAIPrivacyRequireState(t, service, localAIPrivacyQuery, localAIPrivacySavedAnswer, count)
			if requests != 2 || sentinel.text == "" {
				t.Error("failed query changed transport count or internal fixture")
			}
		})
	}
	t.Run("large_transport_error", func(t *testing.T) {
		setConfig(t, localAIPrivacyConfig("openai"))
		seed(t, "openai")
		count, requests := service.GetPromptsServed(), 0
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			requests++
			return nil, errors.New(strings.Repeat("PRIVATE-generated-detail", 4096))
		})
		response, size := localAIPrivacyPost(t, hs)
		localAIPrivacyRequireFailure(t, response, size, localAIPrivacyGeneric)
		localAIPrivacyRequireState(t, service, localAIPrivacyQuery, localAIPrivacySavedAnswer, count)
		if requests != 1 {
			t.Error("large-error projection retried provider work")
		}
	})
	t.Run("malformed_gemini_before_transport", func(t *testing.T) {
		cfg := localAIPrivacyConfig("gemini")
		setConfig(t, cfg)
		seed(t, "gemini")
		count, requests := service.GetPromptsServed(), 0
		cfg.GeminiModel = "generated-%zz"
		setConfig(t, cfg)
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			requests++
			return nil, errors.New("unexpected malformed request")
		})
		answer, err := service.GenerateResponse("generated internal question")
		var request *url.Error
		if answer != "" || !errors.As(err, &request) || !strings.Contains(err.Error(), cfg.GeminiAPIKey) {
			t.Fatal("actual malformed request did not retain its internal parse error")
		}
		response, size := localAIPrivacyPost(t, hs)
		localAIPrivacyRequireFailure(t, response, size, localAIPrivacyGeneric)
		localAIPrivacyRequireState(t, service, localAIPrivacyQuery, localAIPrivacySavedAnswer, count)
		if requests != 0 {
			t.Error("malformed request reached provider transport")
		}
	})
	for _, provider := range []string{"gemini", "openai", "groq"} {
		t.Run("success_"+provider, func(t *testing.T) {
			const intentional = "Error: intentional PRIVATE answer"
			setConfig(t, localAIPrivacyConfig(provider))
			count, requests, closed := service.GetPromptsServed(), 0, 0
			http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
				requests++
				return localAIPrivacyResponse(provider, intentional, &closed), nil
			})
			response, _ := localAIPrivacyPost(t, hs)
			if response != intentional || requests != 1 || closed != 1 {
				t.Error("valid intentional answer was filtered, changed or not closed exactly once")
			}
			localAIPrivacyRequireState(t, service, localAIPrivacyQuery, intentional, count+1)
		})
	}
	t.Run("manual_ollama_offline", func(t *testing.T) {
		setConfig(t, localAIPrivacyConfig("ollama"))
		count, requests := service.GetPromptsServed(), 0
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			requests++
			return nil, errors.New("generated offline fixture")
		})
		answer, err := service.GenerateResponse("generated internal question")
		if err != nil || !strings.HasPrefix(answer, "Ollama Offline:") {
			t.Fatal("manual Offline nil-error compatibility changed")
		}
		response, _ := localAIPrivacyPost(t, hs)
		if response != answer || requests != 2 {
			t.Error("manual Offline answer was rewritten or request count changed")
		}
		localAIPrivacyRequireState(t, service, localAIPrivacyQuery, answer, count+2)
	})
}
