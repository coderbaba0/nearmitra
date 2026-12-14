package transfer

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/providers/ai"
)

type cloudContextTransport func(*http.Request) (*http.Response, error)

func (f cloudContextTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Use the actual listener/dispatcher/default AI service path. Only provider HTTP
// is intercepted; no cloud, discovery, model or physical media is contacted.
func TestNearbyAICloudStopReachesActualProviderContext(t *testing.T) {
	for _, provider := range []string{"gemini", "openai", "groq"} {
		t.Run(provider, func(t *testing.T) {
			ts := lifecycleTransfer(t)
			cfgMgr := config.Get()
			oldCfg := cfgMgr.GetConfig().AIConfig
			defer cfgMgr.SetAIConfig(oldCfg)
			cfg := oldCfg
			cfg.Enabled = true
			cfg.ShareAI = true
			cfg.Provider = provider
			cfg.AllowedPeers = nil
			cfg.RevokedPeers = nil
			cfg.CredentialUnavailable = false
			cfg.CredentialRevision = ""
			cfg.GeminiAPIKey = "generated-fixture"
			cfg.OpenAIAPIKey = "generated-fixture"
			cfg.GroqAPIKey = "generated-fixture"
			cfg.GeminiModel = "fixture"
			cfg.OpenAIModel = "fixture"
			cfg.GroqModel = "fixture"
			cfgMgr.SetAIConfig(cfg)
			entered, cancelled := make(chan struct{}), make(chan struct{})
			cleanupRelease := make(chan struct{})
			var enteredOnce, cancelledOnce sync.Once
			var calls atomic.Int32
			originalTransport := http.DefaultTransport
			http.DefaultTransport = cloudContextTransport(func(r *http.Request) (*http.Response, error) {
				calls.Add(1)
				enteredOnce.Do(func() { close(entered) })
				select {
				case <-r.Context().Done():
				case <-cleanupRelease:
				}
				cancelledOnce.Do(func() { close(cancelled) })
				return nil, context.Canceled
			})
			var h *Runtime
			defer func() {
				if h != nil {
					h.run.cancel()
				}
				close(cleanupRelease)
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				if h != nil {
					if err := h.Shutdown(ctx); err != nil {
						t.Error(err)
						return // Keep the fixture transport until all owned work has returned.
					}
				}
				http.DefaultTransport = originalTransport
			}()
			before := ai.Get().GetPromptsServed()
			h = startTransferLife(t, ts)
			ts.mu.RLock()
			address := ts.listener.Addr().String()
			ts.mu.RUnlock()
			request := func() net.Conn {
				client, err := net.DialTimeout("tcp", address, time.Second)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { client.Close() })
				client.SetDeadline(time.Now().Add(2 * time.Second))
				if err := json.NewEncoder(client).Encode(map[string]string{"type": "ai_request", "sender_id": "cloud-context-fixture", "prompt": "fixture question"}); err != nil {
					t.Fatal(err)
				}
				return client
			}
			denied := request()
			var packet map[string]any
			if err := json.NewDecoder(denied).Decode(&packet); err != nil {
				t.Fatal(err)
			}
			denied.Close()
			if packet["status"] != "disabled" || calls.Load() != 0 {
				t.Fatal("permission denial reached provider", packet)
			}
			cfg.AllowedPeers = []string{"cloud-context-fixture"}
			cfgMgr.SetAIConfig(cfg)
			client := request()
			waitTransferLife(t, entered)
			client.Close()
			waitTransferLife(t, cancelled)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if err := h.Shutdown(ctx); err != nil {
				t.Fatal("actual provider/handler did not drain", err)
			}
			if calls.Load() != 1 || ai.Get().GetPromptsServed() != before {
				t.Fatal("cancelled provider counted as success or duplicate request")
			}
		})
	}
}
