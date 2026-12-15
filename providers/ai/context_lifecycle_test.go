package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

func contextFixtureConfig(provider string) models.AIConfig {
	return models.AIConfig{Enabled: true, Provider: provider, OpenAIAPIKey: "PRIVATE-fixture", GeminiAPIKey: "PRIVATE-fixture", GroqAPIKey: "PRIVATE-fixture", OpenAIModel: "chosen", GeminiModel: "chosen", GroqModel: "chosen", OllamaURL: "http://127.0.0.1:1", OllamaModel: "chosen", SystemPrompt: "fixture-system", Temperature: 0.4}
}
func contextFixtureResponse(provider string) string {
	if provider == "gemini" {
		return `{"candidates":[{"content":{"parts":[{"text":"fixture answer"}]}}]}`
	}
	if provider == "ollama" {
		return `{"response":"fixture answer"}`
	}
	return `{"choices":[{"message":{"content":"fixture answer"}}]}`
}
func contextFixtureHTTP(provider string) *http.Response {
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(contextFixtureResponse(provider)))}
}
func contextWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(time.Second):
		t.Fatal("context fixture timed out")
		var zero T
		return zero
	}
}

func TestProviderContextPrecancelledNeverRequestsOrEmits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, provider := range []string{"gemini", "openai", "groq", "ollama"} {
		t.Run(provider, func(t *testing.T) {
			calls, emits := 0, 0
			s := &AIService{lastQuery: "saved question", lastResponse: "saved answer", client: &http.Client{Transport: agentRoundTrip(func(*http.Request) (*http.Response, error) {
				calls++
				t.Error("cancelled request dispatched")
				return contextFixtureHTTP(provider), nil
			})}}
			if answer, err := s.generateConfiguredContext(ctx, "question", contextFixtureConfig(provider)); answer != "" || !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled generation accepted", answer, err)
			}
			if err := s.streamSharedConfigured(ctx, "question", func(string) error { emits++; return nil }, contextFixtureConfig(provider)); !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled stream", err)
			}
			if answer, err := s.GenerateResponseContext(ctx, "question"); answer != "" || !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled local API", err)
			}
			if answer, err := s.GenerateSharedResponseContext(ctx, "question"); answer != "" || !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled shared API", err)
			}
			q, a, busy := s.GetLastState()
			if calls != 0 || emits != 0 || q != "saved question" || a != "saved answer" || busy || s.GetPromptsServed() != 0 {
				t.Fatal("cancelled work mutated state")
			}
		})
	}
}

func TestProviderContextCarriesPayloadAndSharedSnapshot(t *testing.T) {
	// Deliberately different global settings catch the old non-Ollama stream's
	// config reread. They are fixture settings only, restored by this test.
	cfgMgr := config.Get()
	old := cfgMgr.GetConfig().AIConfig
	defer cfgMgr.SetAIConfig(old)
	disabled := old
	disabled.Enabled = false
	cfgMgr.SetAIConfig(disabled)
	for _, provider := range []string{"gemini", "openai", "groq"} {
		t.Run(provider, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			deadline, _ := ctx.Deadline()
			cfg := contextFixtureConfig(provider)
			calls := 0
			s := &AIService{lastQuery: "saved", lastResponse: "saved answer", client: &http.Client{Timeout: 30 * time.Second, Transport: agentRoundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				d, ok := r.Context().Deadline()
				if !ok || !d.Equal(deadline) || r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
					t.Error("caller deadline/request lost")
				}
				body, _ := io.ReadAll(r.Body)
				var data map[string]any
				if json.Unmarshal(body, &data) != nil || !strings.Contains(string(body), "fixture-system") || !strings.Contains(string(body), "question") {
					t.Error("provider payload changed")
				}
				if provider == "gemini" {
					if !strings.Contains(r.URL.Path, "chosen") || r.URL.Query().Get("key") != cfg.GeminiAPIKey {
						t.Error("Gemini config lost")
					}
				} else if data["model"] != "chosen" || r.Header.Get("Authorization") != "Bearer PRIVATE-fixture" {
					t.Error("provider model/key changed")
				}
				return contextFixtureHTTP(provider), nil
			})}}
			var emitted []string
			if err := s.streamSharedConfigured(ctx, "question", func(text string) error { emitted = append(emitted, text); return nil }, cfg); err != nil {
				t.Fatal(err)
			}
			q, a, busy := s.GetLastState()
			if calls != 1 || !reflect.DeepEqual(emitted, []string{"fixture answer"}) || q != "saved" || a != "saved answer" || busy || s.GetPromptsServed() != 1 {
				t.Fatal("snapshot/counter/MyAI contract", calls, emitted, q, a, busy, s.GetPromptsServed())
			}
		})
	}
}

type cancellationBody struct {
	data   string
	cancel context.CancelFunc
	closed *atomic.Int32
}

func (b *cancellationBody) Read(p []byte) (int, error) {
	b.cancel()
	n := copy(p, b.data)
	b.data = b.data[n:]
	return n, io.EOF
}
func (b *cancellationBody) Close() error { b.closed.Add(1); return nil }

func TestProviderContextCancelledHeaderOrBodyCannotAcceptLateValidResponse(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq", "ollama"} {
		for _, where := range []string{"headers", "body"} {
			t.Run(provider+"/"+where, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				var closed atomic.Int32
				s := &AIService{client: &http.Client{Transport: agentRoundTrip(func(r *http.Request) (*http.Response, error) {
					response := contextFixtureHTTP(provider)
					body := &cancellationBody{data: contextFixtureResponse(provider), cancel: cancel, closed: &closed}
					if where == "headers" {
						cancel()
						body.cancel = func() {}
					}
					response.Body = body
					return response, nil
				})}}
				cfg := contextFixtureConfig(provider)
				cfg.CredentialRevision = "protected-fixture"
				answer, err := s.generateConfiguredContext(ctx, "question", cfg)
				if answer != "" || !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "PRIVATE") || closed.Load() != 1 || s.GetPromptsServed() != 0 {
					t.Fatal("late response accepted/leaked/not closed", answer, err, closed.Load())
				}
			})
		}
	}
}

func TestProviderContextDeadlineAndClientTimeoutRemainDistinct(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq", "ollama"} {
		t.Run(provider, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
			defer cancel()
			s := &AIService{client: &http.Client{Timeout: time.Second, Transport: agentRoundTrip(func(r *http.Request) (*http.Response, error) { <-r.Context().Done(); return nil, r.Context().Err() })}}
			answer, err := s.generateConfiguredContext(ctx, "question", contextFixtureConfig(provider))
			if answer != "" || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("caller timeout not preserved", answer, err)
			}
		})
	}
	// Existing manual Ollama treats its own client timeout as an Offline answer.
	s := &AIService{client: &http.Client{Timeout: 15 * time.Millisecond, Transport: agentRoundTrip(func(r *http.Request) (*http.Response, error) { <-r.Context().Done(); return nil, r.Context().Err() })}}
	answer, err := s.queryOllama("question", "http://127.0.0.1:1", "chosen", "")
	if err != nil || !strings.HasPrefix(answer, "Ollama Offline:") {
		t.Fatal("Background compatibility changed", answer, err)
	}
}

func TestProviderContextGeminiFallbackRetainsDeadlineAndStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	var paths []string
	s := &AIService{client: &http.Client{Transport: agentRoundTrip(func(r *http.Request) (*http.Response, error) {
		d, _ := r.Context().Deadline()
		if !d.Equal(deadline) {
			t.Error("fallback reset deadline")
		}
		paths = append(paths, r.URL.Path)
		if len(paths) < 3 {
			return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("not found")), Header: make(http.Header)}, nil
		}
		return contextFixtureHTTP("gemini"), nil
	})}}
	if answer, err := s.generateConfiguredContext(ctx, "question", contextFixtureConfig("gemini")); err != nil || answer != "fixture answer" || len(paths) != 3 || !strings.Contains(paths[1], "gemini-2.5-flash") || !strings.Contains(paths[2], "gemini-2.0-flash") {
		t.Fatal("fallback contract", paths, answer, err)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	calls := 0
	s.client.Transport = agentRoundTrip(func(*http.Request) (*http.Response, error) {
		calls++
		cancel2()
		return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("not found")), Header: make(http.Header)}, nil
	})
	if answer, err := s.generateConfiguredContext(ctx2, "question", contextFixtureConfig("gemini")); answer != "" || !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal("cancelled fallback sent another request", calls, answer, err)
	}
}

func TestProviderContextLocalBusyClearsWithoutPublishingCancelledAnswer(t *testing.T) {
	cfgMgr := config.Get()
	old := cfgMgr.GetConfig().AIConfig
	defer cfgMgr.SetAIConfig(old)
	cfgMgr.SetAIConfig(contextFixtureConfig("openai"))
	entered := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &AIService{lastQuery: "old", lastResponse: "saved answer", client: &http.Client{Transport: agentRoundTrip(func(r *http.Request) (*http.Response, error) {
		close(entered)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})}}
	result := make(chan error, 1)
	go func() { _, err := s.GenerateResponseContext(ctx, "new question"); result <- err }()
	contextWait(t, entered)
	q, _, busy := s.GetLastState()
	if !busy || q != "new question" {
		t.Fatal("local in-flight state lost")
	}
	cancel()
	if err := contextWait(t, result); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	q, answer, busy := s.GetLastState()
	if busy || q != "new question" || answer != "saved answer" || s.GetPromptsServed() != 0 {
		t.Fatal("cancelled local success published")
	}
}

func TestProviderContextUncooperativeTransportStaysPendingUntilReturn(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &AIService{client: &http.Client{Transport: agentRoundTrip(func(*http.Request) (*http.Response, error) {
		close(entered)
		<-release
		return contextFixtureHTTP("openai"), nil
	})}}
	done := make(chan error, 1)
	go func() {
		_, err := s.generateConfiguredContext(ctx, "question", contextFixtureConfig("openai"))
		done <- err
	}()
	contextWait(t, entered)
	cancel()
	select {
	case err := <-done:
		t.Fatal("uncooperative work detached", err)
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	if err := contextWait(t, done); !errors.Is(err, context.Canceled) {
		t.Fatal("late result accepted", err)
	}
}

func TestProviderContextEmitCancellationAndLegacyErrorCounts(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq", "ollama"} {
		for _, cancelEmit := range []bool{false, true} {
			t.Run(provider+map[bool]string{false: "/emit_error", true: "/cancel_emit"}[cancelEmit], func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				fixture := agentRoundTrip(func(*http.Request) (*http.Response, error) {
					response := contextFixtureHTTP(provider)
					if provider == "ollama" {
						response.Body = io.NopCloser(strings.NewReader(`{"response":"fixture answer","done":true}`))
					}
					return response, nil
				})
				original := http.DefaultTransport
				http.DefaultTransport = fixture
				defer func() { http.DefaultTransport = original }()
				s := &AIService{client: &http.Client{Transport: fixture}}
				emitFailure := errors.New("fixture write failed")
				err := s.streamSharedConfigured(ctx, "question", func(string) error {
					if cancelEmit {
						cancel()
						return nil
					}
					return emitFailure
				}, contextFixtureConfig(provider))
				if cancelEmit {
					if !errors.Is(err, context.Canceled) || s.GetPromptsServed() != 0 {
						t.Fatal("cancelled emit counted as success", err)
					}
				} else {
					want := int64(1)
					if provider == "ollama" {
						want = 0
					}
					if err != emitFailure || s.GetPromptsServed() != want {
						t.Fatal("legacy emit failure count changed", err, s.GetPromptsServed())
					}
				}
			})
		}
	}
}

type contextClosingBody struct {
	io.Reader
	closeFn func() error
}

func (b *contextClosingBody) Close() error { return b.closeFn() }

func TestProviderContextOllamaCleanupRemainsPendingAndCannotCountAfterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	finished := make(chan struct{})
	original := http.DefaultTransport
	http.DefaultTransport = agentRoundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: &contextClosingBody{Reader: strings.NewReader(`{"response":"fixture answer","done":true}`), closeFn: func() error { close(entered); <-release; return nil }}}, nil
	})
	defer func() {
		cancel()
		unblock()
		select {
		case <-finished:
			http.DefaultTransport = original
		case <-time.After(time.Second):
			t.Error("fixture response cleanup still pending; real transport not restored")
		}
	}()
	s := &AIService{}
	result := make(chan error, 1)
	go func() {
		defer close(finished)
		result <- s.streamSharedConfigured(ctx, "question", func(string) error { return nil }, contextFixtureConfig("ollama"))
	}()
	contextWait(t, entered)
	cancel()
	if s.GetPromptsServed() != 0 {
		t.Fatal("count preceded response cleanup")
	}
	select {
	case err := <-result:
		t.Fatal("response cleanup detached", err)
	case <-time.After(20 * time.Millisecond):
	}
	unblock()
	if err := contextWait(t, result); !errors.Is(err, context.Canceled) || s.GetPromptsServed() != 0 {
		t.Fatal("cancelled response cleanup counted", err)
	}
}

func TestProviderContextNilFailsWithoutStartingWork(t *testing.T) {
	s := &AIService{lastQuery: "saved", lastResponse: "answer"}
	if _, err := s.GenerateResponseContext(nil, "question"); err == nil {
		t.Fatal("nil local context accepted")
	}
	if _, err := s.GenerateSharedResponseContext(nil, "question"); err == nil {
		t.Fatal("nil shared context accepted")
	}
	if err := s.StreamSharedResponse(nil, "question", func(string) error { t.Fatal("nil context emitted"); return nil }); err == nil {
		t.Fatal("nil stream context accepted")
	}
	q, a, busy := s.GetLastState()
	if q != "saved" || a != "answer" || busy || s.GetPromptsServed() != 0 {
		t.Fatal("nil caller changed state")
	}
}
