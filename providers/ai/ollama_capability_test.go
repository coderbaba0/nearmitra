package ai

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func localProbeConfig(endpoint string) models.AIConfig {
	return models.AIConfig{Enabled: true, Provider: "ollama", OllamaURL: endpoint, OllamaModel: "qwen2.5", AllowedPeers: []string{"allowed"}, RevokedPeers: []string{"revoked"}}
}

func TestLocalOllamaMetadataAvailability(t *testing.T) {
	for _, tc := range []struct {
		name, body, status string
		found              bool
	}{
		{"present", `{"models":[{"name":"other:latest"},{"name":"qwen2.5:latest"}]}`, "available", true},
		{"model field", `{"models":[{"model":"qwen2.5:latest"}]}`, "available", true},
		{"missing", `{"models":[{"name":"other:latest"}]}`, "unavailable", false},
		{"empty", `{"models":[]}`, "unavailable", false},
		{"invalid json", `secret raw body`, "unknown", false},
		{"missing models", `{}`, "unknown", false},
		{"null models", `{"models":null}`, "unknown", false},
		{"bad entry", `{"models":[{"name":"qwen2.5:latest"},{}]}`, "unknown", false},
		{"trailing body", `{"models":[]}secret`, "unknown", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != "GET" || r.URL.Path != "/api/tags" || r.ContentLength > 0 {
					t.Errorf("non-metadata request: %s %s", r.Method, r.URL)
				}
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			cfg := localProbeConfig(server.URL)
			before := cfg
			beforeTime := time.Now()
			got := DiscoverLocalOllama(context.Background(), cfg)
			if got.Status != tc.status || got.ModelFound != tc.found || got.Model != cfg.OllamaModel || got.OperationID != LocalOllamaInferenceID || !got.LocalEndpoint || got.ObservedAt.Before(beforeTime) || got.Reason == "" || requests.Load() != 1 {
				t.Fatalf("incorrect observation: %+v requests=%d", got, requests.Load())
			}
			if !reflect.DeepEqual(cfg, before) {
				t.Fatal("discovery changed configuration")
			}
			if ok, _ := SharedAccess(cfg, "ungranted"); ok {
				t.Fatal("probe granted sharing")
			}
			if strings.Contains(got.Reason, "secret") {
				t.Fatal("raw response leaked")
			}
		})
	}
}

func TestLocalOllamaConfigurationScopeAndRedirects(t *testing.T) {
	var calls atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); _, _ = w.Write([]byte(`{"models":[]}`)) }))
	defer destination.Close()
	for _, target := range []string{destination.URL, "http://192.0.2.1:11434/api/tags"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target, http.StatusFound) }))
		got := DiscoverLocalOllama(context.Background(), localProbeConfig(server.URL))
		server.Close()
		if got.Status != "unknown" || calls.Load() != 0 {
			t.Fatalf("redirect followed: %+v calls=%d", got, calls.Load())
		}
	}
	for _, endpoint := range []string{"http://example.com:11434", "http://192.0.2.1:11434", "http://127.0.0.1.example.com", "http://[::ffff:192.0.2.1]:11434"} {
		got := DiscoverLocalOllama(context.Background(), localProbeConfig(endpoint))
		if got.Status != "unknown" || got.LocalEndpoint {
			t.Fatalf("remote labeled local: %+v", got)
		}
	}
	for _, mutate := range []func(*models.AIConfig){
		func(c *models.AIConfig) { c.Provider = "groq" },
		func(c *models.AIConfig) { c.Enabled = false },
		func(c *models.AIConfig) { c.OllamaModel = "" },
		func(c *models.AIConfig) { c.OllamaURL = "http://secret:credential@127.0.0.1" },
	} {
		cfg := localProbeConfig(destination.URL)
		mutate(&cfg)
		got := DiscoverLocalOllama(context.Background(), cfg)
		encoded, _ := json.Marshal(got)
		if got.Status != "unavailable" || calls.Load() != 0 || strings.Contains(string(encoded), "credential") {
			t.Fatalf("invalid config contacted runtime/leaked data: %+v", got)
		}
	}
}

func TestLocalOllamaUnreachableTimeoutAndCancellation(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	endpoint := "http://" + listener.Addr().String()
	listener.Close()
	got := DiscoverLocalOllama(context.Background(), localProbeConfig(endpoint))
	if got.Status != "unavailable" || got.RuntimeAnswered {
		t.Fatalf("connection refusal misclassified: %+v", got)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer server.Close()
	for _, cancelled := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		if cancelled {
			cancel()
		}
		started := time.Now()
		got = DiscoverLocalOllama(ctx, localProbeConfig(server.URL))
		cancel()
		if got.Status != "unknown" || time.Since(started) > time.Second || got.ModelFound {
			t.Fatalf("timeout/cancellation misclassified: %+v", got)
		}
	}
}

func TestOllamaModelNaming(t *testing.T) {
	for input, want := range map[string]string{"qwen2.5": "qwen2.5:latest", "qwen2.5:7b": "qwen2.5:7b", "registry:5000/team/model": "registry:5000/team/model:latest"} {
		if got := ollamaModelName(input); got != want {
			t.Fatalf("%s normalized to %s", input, got)
		}
	}
}

func TestLocalOllamaProbeOwnDeadline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer server.Close()
	started := time.Now()
	got := DiscoverLocalOllama(context.Background(), localProbeConfig(server.URL))
	if got.Status != "unknown" || time.Since(started) > localOllamaProbeTimeout+time.Second {
		t.Fatalf("probe did not honor its own bound: %+v elapsed=%v", got, time.Since(started))
	}
}

func TestLocalOllamaLocalhostDoesNotUseProxy(t *testing.T) {
	var proxyCalls atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { proxyCalls.Add(1) }))
	defer proxy.Close()
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("HTTPS_PROXY", proxy.URL)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen2.5:latest"}]}`))
	}))
	defer server.Close()
	endpoint := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
	got := DiscoverLocalOllama(context.Background(), localProbeConfig(endpoint))
	if got.Status != "available" || proxyCalls.Load() != 0 {
		t.Fatalf("local probe escaped through proxy: %+v", got)
	}
}

func TestLocalOllamaLiveMetadata(t *testing.T) {
	if os.Getenv("NEARMITRA_OLLAMA_LIVE_TEST") != "1" {
		t.Skip("opt-in local metadata check")
	}
	cfg := localProbeConfig(os.Getenv("NEARMITRA_OLLAMA_URL"))
	cfg.OllamaModel = os.Getenv("NEARMITRA_OLLAMA_MODEL")
	got := DiscoverLocalOllama(context.Background(), cfg)
	t.Logf("installed model observation: %+v", got)
	if got.Status != "available" {
		t.Fatalf("installed model not available: %+v", got)
	}
	cfg.OllamaModel = "nearmitra-intentionally-missing-capability-check:missing"
	missing := DiscoverLocalOllama(context.Background(), cfg)
	t.Logf("missing model observation: %+v", missing)
	if missing.Status != "unavailable" || !missing.RuntimeAnswered || missing.ModelFound {
		t.Fatalf("missing model misclassified: %+v", missing)
	}
}
