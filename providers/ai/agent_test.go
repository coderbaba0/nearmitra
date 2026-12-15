package ai

import (
	"context"
	"io"
	"nearmitra-windows-app/protocols/models"
	"net/http"
	"strings"
	"testing"
)

type agentRoundTrip func(*http.Request) (*http.Response, error)

func (f agentRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestAgentUsesConfiguredProvidersWithoutLegacyFallbackOrSecrets(t *testing.T) {
	for _, provider := range []string{"ollama", "gemini", "openai", "groq"} {
		t.Run(provider, func(t *testing.T) {
			cfg := models.AIConfig{Enabled: true, Provider: provider, OllamaURL: "http://127.0.0.1:11434", OllamaModel: "selected", GeminiModel: "selected", OpenAIModel: "selected", GroqModel: "selected", GeminiAPIKey: "PRIVATEKEY", OpenAIAPIKey: "PRIVATEKEY", GroqAPIKey: "PRIVATEKEY", SystemPrompt: "UNRELATED_PRIVATE_PROMPT"}
			calls := 0
			s := &AIService{client: &http.Client{Transport: agentRoundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				body, _ := io.ReadAll(r.Body)
				if strings.Contains(string(body), "PRIVATE") || !(strings.Contains(string(body), "selected") || strings.Contains(r.URL.Path, "selected")) || r.Method != "POST" {
					t.Fatal("payload leaked config or lost selection")
				}
				if provider != "ollama" && r.Header.Get("Authorization") == "" && r.Header.Get("x-goog-api-key") == "" {
					t.Fatal("provider auth missing")
				}
				response := `{"response":"SIMULATED 22.5 degC"}`
				if provider == "gemini" {
					response = `{"candidates":[{"content":{"parts":[{"text":"SIMULATED 22.5 degC"}]}}]}`
				} else if provider != "ollama" {
					response = `{"choices":[{"message":{"content":"SIMULATED 22.5 degC"}}]}`
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response)), Header: http.Header{}}, nil
			})}}
			answer, err := s.GenerateAgentResponse(context.Background(), cfg, "Saved SIMULATED observation")
			if err != nil || answer != "SIMULATED 22.5 degC" || calls != 1 {
				t.Fatalf("provider %s failed %v", provider, err)
			}
			cfg.GeminiAPIKey = ""
			if provider == "gemini" {
				if _, err = s.GenerateAgentResponse(context.Background(), cfg, "q"); err == nil || calls != 1 {
					t.Fatal("missing key produced legacy simulated answer")
				}
			}
		})
	}
}
func TestAgentProviderErrorsAreBoundedAndSanitized(t *testing.T) {
	cfg := models.AIConfig{Enabled: true, Provider: "ollama", OllamaModel: "chosen"}
	for _, tc := range []struct {
		status int
		body   string
	}{{503, "PRIVATE_RAW_ERROR"}, {200, `bad JSON`}, {200, `{"response":""}`}, {302, "PRIVATE_REDIRECT"}} {
		s := &AIService{client: &http.Client{Transport: agentRoundTrip(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: http.Header{}}, nil
		})}}
		_, err := s.GenerateAgentResponse(context.Background(), cfg, "q")
		if err == nil || strings.Contains(err.Error(), "PRIVATE") {
			t.Fatal("provider failure accepted or leaked")
		}
	}
}
