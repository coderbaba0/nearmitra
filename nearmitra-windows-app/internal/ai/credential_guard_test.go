package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"nearmitra-windows-app/internal/credentials"
	"nearmitra-windows-app/internal/models"
)

func TestUnavailableCredentialBlocksEveryGenerationPathBeforeIO(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq", "", "legacy-default"} {
		t.Run(provider, func(t *testing.T) {
			calls, emits := 0, 0
			service := &AIService{client: &http.Client{Transport: agentRoundTrip(func(*http.Request) (*http.Response, error) {
				calls++
				return nil, errors.New("unexpected synthetic request")
			})}}
			cfg := models.AIConfig{Enabled: true, Provider: provider, CredentialUnavailable: true, CredentialRevision: "private-reference-revision", GeminiModel: "fixture"}
			if answer, err := service.generateConfigured("generated question", cfg); err != credentials.ErrUnavailable || answer != "" {
				t.Fatal("broken reference reached generation or Gemini simulated fallback")
			}
			if err := service.streamSharedConfigured(context.Background(), "generated question", func(string) error { emits++; return nil }, cfg); err != credentials.ErrUnavailable {
				t.Fatal("broken reference reached shared streaming")
			}
			if answer, err := service.GenerateAgentResponse(context.Background(), cfg, "generated question"); err != credentials.ErrUnavailable || answer != "" {
				t.Fatal("broken reference reached Agent generation")
			}
			if profile := AgentModelProfile(cfg); profile.Configured || (provider == "gemini" && profile.Reason != credentials.ErrUnavailable.Error()) {
				t.Fatal("broken reference appeared configured to the Agent")
			}
			if calls != 0 || emits != 0 || service.GetPromptsServed() != 0 {
				t.Fatal("credential denial performed provider I/O or emitted an answer")
			}
		})
	}
}

func TestLegacyAbsentGeminiKeyStillUsesExistingBehavior(t *testing.T) {
	service := &AIService{}
	answer, err := service.generateConfigured("generated question", models.AIConfig{Provider: "gemini"})
	if err != nil || answer == "" {
		t.Fatal("legacy missing-key behavior changed outside credential references")
	}
}

func TestCredentialRevisionChangesOnlyOpaqueAgentToken(t *testing.T) {
	cfg := models.AIConfig{Enabled: true, Provider: "gemini", GeminiModel: "fixture", GeminiAPIKey: "generated-private-key"}
	legacy := AgentModelProfile(cfg)
	expected := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%t\x00%t\x00%s", legacy.Provider, legacy.Model, legacy.Enabled, legacy.Configured, cfg.OllamaURL)))
	if legacy.Token != hex.EncodeToString(expected[:]) {
		t.Fatal("legacy Agent token contract changed")
	}
	cfg.CredentialRevision = "private-reference-a"
	first := AgentModelProfile(cfg)
	cfg.CredentialRevision = "private-reference-b"
	second := AgentModelProfile(cfg)
	if !first.Configured || !second.Configured || first.Token == second.Token || len(second.Token) != 64 {
		t.Fatal("a new credential did not invalidate the old Agent profile token")
	}
	encoded, err := json.Marshal(second)
	if err != nil || strings.Contains(string(encoded), "private-reference") || strings.Contains(string(encoded), cfg.GeminiAPIKey) {
		t.Fatal("Agent profile exposed credential or reference internals")
	}
	encoded, err = json.Marshal(cfg)
	if err != nil || strings.Contains(string(encoded), "CredentialRevision") || strings.Contains(string(encoded), "private-reference") {
		t.Fatal("runtime-only revision was serialized")
	}
}

func TestProtectedProviderErrorsDoNotExposeRequestKeys(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq"} {
		t.Run(provider, func(t *testing.T) {
			calls := 0
			key := "generated-private-provider-key"
			cfg := models.AIConfig{Provider: provider, GeminiAPIKey: key, OpenAIAPIKey: key, GroqAPIKey: key, CredentialRevision: "generated-revision"}
			service := &AIService{client: &http.Client{Transport: agentRoundTrip(func(*http.Request) (*http.Response, error) {
				calls++
				return nil, errors.New("generated private provider error: " + key)
			})}}
			answer, err := service.generateConfigured("generated question", cfg)
			if answer != "" || err == nil || strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "generated private provider") || calls != 1 {
				t.Fatal("protected provider failure leaked key/URL/body or retried")
			}
		})
	}
}

func TestProtectedKeysReachOnlyTheSelectedFakeProvider(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq"} {
		t.Run(provider, func(t *testing.T) {
			calls := 0
			key := "generated-credential"
			cfg := models.AIConfig{Provider: provider, GeminiAPIKey: key, OpenAIAPIKey: key, GroqAPIKey: key, CredentialRevision: "generated-revision"}
			service := &AIService{client: &http.Client{Transport: agentRoundTrip(func(request *http.Request) (*http.Response, error) {
				calls++
				response := `{"choices":[{"message":{"content":"generated stub answer"}}]}`
				if provider == "gemini" {
					if request.URL.Query().Get("key") != key {
						t.Error("Gemini key was not resolved")
					}
					response = `{"candidates":[{"content":{"parts":[{"text":"generated stub answer"}]}}]}`
				} else if request.Header.Get("Authorization") != "Bearer "+key {
					t.Error("selected provider key was not resolved")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response)), Header: http.Header{}}, nil
			})}}
			answer, err := service.generateConfigured("generated question", cfg)
			if err != nil || answer != "generated stub answer" || calls != 1 {
				t.Fatal("protected credential changed valid provider behavior")
			}
		})
	}
}
