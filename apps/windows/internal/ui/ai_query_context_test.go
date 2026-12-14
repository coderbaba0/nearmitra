package ui

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/providers/ai"
)

const aiQueryContextChild = "NEARMITRA_AI_QUERY_CONTEXT_CHILD"

// Both services retain their profile path for the life of a process. A child of
// the same test binary isolates those singletons and inherits race instrumentation.
func TestAIQueryRequestContext(t *testing.T) {
	if os.Getenv(aiQueryContextChild) == "1" {
		runAIQueryRequestContext(t)
		return
	}
	profile := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 28*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAIQueryRequestContext$", "-test.count=1", "-test.timeout=24s", "-test.v")
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	command.Env = os.Environ()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE", "TEMP", "TMP"} {
		command.Env = append(command.Env, key+"="+profile)
	}
	command.Env = append(command.Env, "PATH="+filepath.Join(profile, "no-executables"), "NEARMITRA_FIREBASE_RTDB_URL=", aiQueryContextChild+"=1")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("isolated AI request-context fixture failed: %v\n%s", err, output)
	}
	t.Logf("isolated AI request-context fixture:\n%s", output)
}

func aiQueryContextRequest(ctx context.Context) *http.Request {
	return httptest.NewRequest(http.MethodPost, "/api/ai/query", strings.NewReader(`{"prompt":"`+localAIPrivacyQuery+`"}`)).WithContext(ctx)
}

func aiQueryContextStart(hs *HTTPServer, ctx context.Context) (*httptest.ResponseRecorder, <-chan struct{}) {
	out := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		hs.handleAIQuery(out, aiQueryContextRequest(ctx))
	}()
	return out, done
}

func aiQueryContextWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(2 * time.Second):
		t.Fatal("owned request-context fixture did not reach its gate")
		var zero T
		return zero
	}
}

func aiQueryContextResponse(t *testing.T, out *httptest.ResponseRecorder) string {
	t.Helper()
	var fields map[string]json.RawMessage
	var response string
	if out.Code != http.StatusOK || out.Header().Get("Content-Type") != "application/json" || json.Unmarshal(out.Body.Bytes(), &fields) != nil || len(fields) != 1 || json.Unmarshal(fields["response"], &response) != nil {
		t.Fatal("AI query response changed its existing JSON/status contract")
	}
	return response
}

func aiQueryContextCleanup(t *testing.T, cancel context.CancelFunc, release func(), done <-chan struct{}) {
	t.Helper()
	cancel()
	release()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Error("owned query handler did not retire after fixture release")
	}
}

func aiQueryContextRequirePending(t *testing.T, done <-chan struct{}, service *ai.AIService, count int64) {
	t.Helper()
	select {
	case <-done:
		t.Error("query detached owned work before its actual completion")
	case <-time.After(20 * time.Millisecond):
	}
	query, answer, busy := service.GetLastState()
	if query != localAIPrivacyQuery || answer != localAIPrivacySavedAnswer || !busy || service.GetPromptsServed() != count {
		t.Error("pending work lost busy ownership or published an answer/count")
	}
}

func aiQueryContextRequireCancelled(t *testing.T, out *httptest.ResponseRecorder, service *ai.AIService, count int64) {
	t.Helper()
	if aiQueryContextResponse(t, out) != localAIPrivacyGeneric {
		t.Error("cancelled generation was accepted as a successful answer")
	}
	localAIPrivacyRequireState(t, service, localAIPrivacyQuery, localAIPrivacySavedAnswer, count)
}

type aiQueryContextCloseBody struct {
	io.Reader
	close func() error
}

func (body *aiQueryContextCloseBody) Close() error { return body.close() }

func runAIQueryRequestContext(t *testing.T) {
	cm, service := config.Get(), ai.Get()
	if cm.StartupError() != nil {
		t.Fatal("generated query-context profile could not start")
	}
	hs := &HTTPServer{cfgMgr: cm, aiService: service}
	previous := http.DefaultTransport
	http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
		t.Error("unexpected transport outside a generated fixture")
		return nil, context.Canceled
	})
	t.Cleanup(func() { http.DefaultTransport = previous })
	seed := func(t *testing.T, provider string) int64 {
		t.Helper()
		if cm.SetAIConfig(localAIPrivacyConfig(provider)) != nil {
			t.Fatal("could not select generated query-context provider")
		}
		closed := 0
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			return localAIPrivacyResponse(provider, localAIPrivacySavedAnswer, &closed), nil
		})
		answer, err := service.GenerateResponse(localAIPrivacySavedPrompt)
		if err != nil || answer != localAIPrivacySavedAnswer || closed != 1 {
			t.Fatal("could not seed a saved answer through actual generation")
		}
		return service.GetPromptsServed()
	}

	t.Run("pre_cancelled_or_expired_parent", func(t *testing.T) {
		for _, expired := range []bool{false, true} {
			count := seed(t, "openai")
			var requests atomic.Int32
			closed := 0
			http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
				requests.Add(1)
				return localAIPrivacyResponse("openai", "generated late answer", &closed), nil
			})
			ctx, cancel := context.WithCancel(context.Background())
			if expired {
				cancel()
				ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			} else {
				cancel()
			}
			out := httptest.NewRecorder()
			hs.handleAIQuery(out, aiQueryContextRequest(ctx))
			cancel()
			if requests.Load() != 0 || closed != 0 || aiQueryContextResponse(t, out) != localAIPrivacyGeneric {
				t.Error("already cancelled/expired request dispatched or accepted provider work")
			}
			localAIPrivacyRequireState(t, service, localAIPrivacySavedPrompt, localAIPrivacySavedAnswer, count)
		}
	})

	for _, provider := range []string{"gemini", "openai", "groq"} {
		t.Run("cooperative_"+provider, func(t *testing.T) {
			count := seed(t, provider)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			deadline, _ := ctx.Deadline()
			entered := make(chan *http.Request, 1)
			cancelObserved, fallback := make(chan struct{}), make(chan struct{})
			var fallbackOnce sync.Once
			release := func() { fallbackOnce.Do(func() { close(fallback) }) }
			closed := 0
			var requests atomic.Int32
			http.DefaultTransport = credentialNoNetwork(func(request *http.Request) (*http.Response, error) {
				requests.Add(1)
				entered <- request
				select {
				case <-request.Context().Done():
					close(cancelObserved)
					return nil, request.Context().Err()
				case <-fallback:
					return localAIPrivacyResponse(provider, "generated late answer", &closed), nil
				}
			})
			out, done := aiQueryContextStart(hs, ctx)
			defer aiQueryContextCleanup(t, cancel, release, done)
			request := aiQueryContextWait(t, entered)
			if got, ok := request.Context().Deadline(); !ok || !got.Equal(deadline) {
				t.Error("provider request did not retain the HTTP caller deadline")
			}
			cancel()
			select {
			case <-cancelObserved:
			case <-time.After(200 * time.Millisecond):
				t.Error("provider request did not observe HTTP caller cancellation")
			}
			release() // Bounds RED cleanup even when old code substituted Background.
			aiQueryContextWait(t, done)
			aiQueryContextRequireCancelled(t, out, service, count)
			if requests.Load() != 1 {
				t.Error("cancellation retried or escaped the owned provider request")
			}
		})
	}

	t.Run("uncooperative_late_200", func(t *testing.T) {
		count := seed(t, "openai")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		entered, releaseGate := make(chan struct{}), make(chan struct{})
		var releaseOnce sync.Once
		release := func() { releaseOnce.Do(func() { close(releaseGate) }) }
		closed := 0
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			close(entered)
			<-releaseGate // Deliberately ignores request cancellation.
			return localAIPrivacyResponse("openai", "generated late answer", &closed), nil
		})
		out, done := aiQueryContextStart(hs, ctx)
		defer aiQueryContextCleanup(t, cancel, release, done)
		aiQueryContextWait(t, entered)
		cancel()
		aiQueryContextRequirePending(t, done, service, count)
		release()
		aiQueryContextWait(t, done)
		aiQueryContextRequireCancelled(t, out, service, count)
		if closed != 1 {
			t.Error("late response did not close exactly once before handler retirement")
		}
	})

	t.Run("body_close_pending", func(t *testing.T) {
		count := seed(t, "openai")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		closeEntered, releaseGate := make(chan struct{}), make(chan struct{})
		var releaseOnce sync.Once
		release := func() { releaseOnce.Do(func() { close(releaseGate) }) }
		var closed atomic.Int32
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: &aiQueryContextCloseBody{
				Reader: strings.NewReader(`{"choices":[{"message":{"content":"generated late answer"}}]}`),
				close: func() error {
					close(closeEntered)
					<-releaseGate
					closed.Add(1)
					return nil
				},
			}}, nil
		})
		out, done := aiQueryContextStart(hs, ctx)
		defer aiQueryContextCleanup(t, cancel, release, done)
		aiQueryContextWait(t, closeEntered)
		cancel()
		aiQueryContextRequirePending(t, done, service, count)
		if closed.Load() != 0 {
			t.Error("blocked response cleanup was reported complete")
		}
		release()
		aiQueryContextWait(t, done)
		aiQueryContextRequireCancelled(t, out, service, count)
		if closed.Load() != 1 {
			t.Error("response cleanup did not complete exactly once")
		}
	})

	t.Run("success_live_parent", func(t *testing.T) {
		count := seed(t, "groq")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		const intentional = "Error: intentional PRIVATE successful answer"
		closed := 0
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			return localAIPrivacyResponse("groq", intentional, &closed), nil
		})
		out := httptest.NewRecorder()
		hs.handleAIQuery(out, aiQueryContextRequest(ctx))
		if ctx.Err() != nil || aiQueryContextResponse(t, out) != intentional || closed != 1 {
			t.Error("live HTTP parent changed successful content or response cleanup")
		}
		localAIPrivacyRequireState(t, service, localAIPrivacyQuery, intentional, count+1)
	})

	t.Run("manual_offline_transport_timeout", func(t *testing.T) {
		count := seed(t, "ollama")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// A timeout-shaped transport error is independent of caller cancellation.
		// The AI package also exercises its real short Client.Timeout separately.
		http.DefaultTransport = credentialNoNetwork(func(*http.Request) (*http.Response, error) {
			return nil, &localAIPrivacyTransportError{text: "generated client timeout"}
		})
		out := httptest.NewRecorder()
		hs.handleAIQuery(out, aiQueryContextRequest(ctx))
		answer := aiQueryContextResponse(t, out)
		if ctx.Err() != nil || !strings.HasPrefix(answer, "Ollama Offline:") || !strings.Contains(answer, "generated client timeout") {
			t.Error("live-parent manual Offline compatibility became caller cancellation")
		}
		localAIPrivacyRequireState(t, service, localAIPrivacyQuery, answer, count+1)
	})
}
