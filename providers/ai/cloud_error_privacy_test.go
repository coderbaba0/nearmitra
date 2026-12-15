package ai

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const cloudPrivacySavedQuery = "saved cloud question"
const cloudPrivacySavedAnswer = "saved cloud answer"
const cloudPrivacySeededCount int64 = 7

func cloudPrivacyRequireFailure(t *testing.T, answer string, err error) {
	t.Helper()
	if answer != "" || err == nil {
		t.Error("failed provider response was accepted as an answer")
	}
	if err != nil {
		text := err.Error()
		if len(text) == 0 || len(text) > 256 || strings.ContainsAny(text, "\r\n") || strings.Contains(text, "PRIVATE") || strings.Contains(text, "fixture.invalid") {
			t.Error("provider error was empty, unbounded or disclosed generated request/body details")
		}
	}
}

func cloudPrivacyRequireState(t *testing.T, service *AIService, count int64) {
	t.Helper()
	query, answer, busy := service.GetLastState()
	if query != cloudPrivacySavedQuery || answer != cloudPrivacySavedAnswer || busy || service.GetPromptsServed() != count {
		t.Error("configured/shared generation replaced saved local state or miscounted accepted answers")
	}
}

// These fixtures use injected memory-only transports and config snapshots, so
// they cannot reuse the process-global config singleton or dispatch provider I/O.
func TestCloudProviderHTTPTerminalErrorPrivacy(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq"} {
		for _, protected := range []bool{false, true} {
			for _, mode := range []string{"configured", "shared_stream"} {
				t.Run(fmt.Sprintf("%s/protected_%t/%s", provider, protected, mode), func(t *testing.T) {
					cfg := contextFixtureConfig(provider)
					if protected {
						cfg.CredentialRevision = "generated-protected-revision"
					}
					var requests, closed atomic.Int32
					service := &AIService{
						lastQuery: cloudPrivacySavedQuery, lastResponse: cloudPrivacySavedAnswer, promptsServed: cloudPrivacySeededCount,
						client: &http.Client{Transport: agentRoundTrip(func(*http.Request) (*http.Response, error) {
							requests.Add(1)
							return &http.Response{
								StatusCode: http.StatusServiceUnavailable, Header: make(http.Header),
								Body: &contextClosingBody{Reader: strings.NewReader("PRIVATE-provider-body\r\nhttps://fixture.invalid/request?key=PRIVATE-fixture"), closeFn: func() error { closed.Add(1); return nil }},
							}, nil
						})},
					}
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
					defer cancel()
					var answer string
					var err error
					emits := 0
					if mode == "configured" {
						answer, err = service.generateConfiguredContext(ctx, "generated question", cfg)
					} else {
						err = service.streamSharedConfigured(ctx, "generated question", func(string) error { emits++; return nil }, cfg)
					}
					cloudPrivacyRequireFailure(t, answer, err)
					cloudPrivacyRequireState(t, service, cloudPrivacySeededCount)
					if requests.Load() != 1 || closed.Load() != 1 || emits != 0 {
						t.Error("terminal failure retried, emitted body text or did not close its response exactly once")
					}
				})
			}
		}
	}
}

func TestCloudProviderHTTPSuccessKeepsIntentionalText(t *testing.T) {
	const intentional = "Error: intentional PRIVATE shared answer"
	for _, provider := range []string{"gemini", "openai", "groq"} {
		for _, protected := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/protected_%t", provider, protected), func(t *testing.T) {
				cfg := contextFixtureConfig(provider)
				if protected {
					cfg.CredentialRevision = "generated-protected-revision"
				}
				var requests, closed atomic.Int32
				service := &AIService{
					lastQuery: cloudPrivacySavedQuery, lastResponse: cloudPrivacySavedAnswer, promptsServed: cloudPrivacySeededCount,
					client: &http.Client{Transport: agentRoundTrip(func(*http.Request) (*http.Response, error) {
						requests.Add(1)
						body := strings.Replace(contextFixtureResponse(provider), "fixture answer", intentional, 1)
						return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: &contextClosingBody{Reader: strings.NewReader(body), closeFn: func() error { closed.Add(1); return nil }}}, nil
					})},
				}
				var emitted []string
				err := service.streamSharedConfigured(context.Background(), "generated question", func(text string) error { emitted = append(emitted, text); return nil }, cfg)
				if err != nil || len(emitted) != 1 || emitted[0] != intentional || requests.Load() != 1 || closed.Load() != 1 {
					t.Error("valid provider content was filtered, changed, retried or not closed exactly once")
				}
				cloudPrivacyRequireState(t, service, cloudPrivacySeededCount+1)
			})
		}
	}
}

func TestCloudProviderHTTPGeminiFallbackTerminalPrivacy(t *testing.T) {
	for _, protected := range []bool{false, true} {
		for _, mode := range []string{"configured", "shared_stream"} {
			t.Run(fmt.Sprintf("protected_%t/%s", protected, mode), func(t *testing.T) {
				cfg := contextFixtureConfig("gemini")
				if protected {
					cfg.CredentialRevision = "generated-protected-revision"
				}
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				deadline, _ := ctx.Deadline()
				var requests atomic.Int32
				var closed [3]atomic.Int32
				paths := [3]string{"/v1beta/models/chosen:generateContent", "/v1beta/models/gemini-2.5-flash:generateContent", "/v1beta/models/gemini-2.0-flash:generateContent"}
				service := &AIService{
					lastQuery: cloudPrivacySavedQuery, lastResponse: cloudPrivacySavedAnswer, promptsServed: cloudPrivacySeededCount,
					client: &http.Client{Transport: agentRoundTrip(func(request *http.Request) (*http.Response, error) {
						index := int(requests.Add(1)) - 1
						if index >= len(paths) {
							return nil, fmt.Errorf("unexpected extra fallback request")
						}
						d, hasDeadline := request.Context().Deadline()
						if !hasDeadline || !d.Equal(deadline) || request.URL.Path != paths[index] {
							t.Error("fallback changed model order or caller deadline")
						}
						status, body := http.StatusNotFound, "not found PRIVATE-fallback-body"
						if index == 2 {
							status, body = http.StatusServiceUnavailable, "PRIVATE-terminal-provider-body\nhttps://fixture.invalid/?key=PRIVATE-fixture"
						}
						return &http.Response{StatusCode: status, Header: make(http.Header), Body: &contextClosingBody{Reader: strings.NewReader(body), closeFn: func() error { closed[index].Add(1); return nil }}}, nil
					})},
				}
				var answer string
				var err error
				emits := 0
				if mode == "configured" {
					answer, err = service.generateConfiguredContext(ctx, "generated question", cfg)
				} else {
					err = service.streamSharedConfigured(ctx, "generated question", func(string) error { emits++; return nil }, cfg)
				}
				cloudPrivacyRequireFailure(t, answer, err)
				cloudPrivacyRequireState(t, service, cloudPrivacySeededCount)
				if requests.Load() != 3 || emits != 0 {
					t.Error("terminal fallback failure escaped, emitted body text or skipped the existing chain")
				}
				for i := range closed {
					if closed[i].Load() != 1 {
						t.Error("fallback response did not close exactly once")
					}
				}
			})
		}
	}
}
