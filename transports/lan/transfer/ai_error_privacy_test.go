package transfer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

const aiPrivacyChild = "NEARMITRA_AI_ERROR_PRIVACY_CHILD"
const aiPrivacyPeer = "generated-ai-privacy-peer"
const aiPrivacyPublicFailure = "Host AI request did not complete."

// The config singleton owns a file location for its whole process. Isolate this
// group so its temporary profile never reuses another test's deleted config root.
func TestNearbyAIErrorPrivacy(t *testing.T) {
	if os.Getenv(aiPrivacyChild) == "1" {
		runNearbyAIErrorPrivacy(t)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	paths := map[string]string{
		"APPDATA": filepath.Join(root, "appdata"), "LOCALAPPDATA": filepath.Join(root, "local"),
		"USERPROFILE": filepath.Join(root, "profile"), "TEMP": filepath.Join(root, "temp"), "TMP": filepath.Join(root, "temp"),
	}
	env := append(os.Environ(), aiPrivacyChild+"=1")
	for key, path := range paths {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		env = append(env, key+"="+path)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestNearbyAIErrorPrivacy$", "-test.count=1", "-test.timeout=15s", "-test.v")
	cmd.Env = env
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("isolated peer-error fixture failed: %v\n%s", err, output)
	}
	t.Logf("isolated peer-error fixture:\n%s", output)
}

func runNearbyAIErrorPrivacy(t *testing.T) {
	cm := config.Get()
	if err := cm.SetDeviceName("Generated AI privacy host"); err != nil {
		t.Fatal("synthetic config setup failed", err)
	}
	initial := cm.GetConfig().AIConfig
	t.Cleanup(func() {
		if err := cm.SetAIConfig(initial); err != nil {
			t.Error("synthetic config restore failed", err)
		}
	})
	cfg := initial
	cfg.Enabled, cfg.ShareAI, cfg.Provider = true, true, "ollama"
	cfg.OllamaModel = "generated-model"
	cfg.OllamaURL = "http://fixture.invalid"
	cfg.AllowedPeers, cfg.RevokedPeers = []string{aiPrivacyPeer}, nil
	cfg.CredentialUnavailable, cfg.CredentialRevision = false, ""
	setConfig := func(t *testing.T, value models.AIConfig) {
		t.Helper()
		if err := cm.SetAIConfig(value); err != nil {
			t.Fatal("synthetic AI config setup failed", err)
		}
	}
	setConfig(t, cfg)
	var httpCalls atomic.Int32
	originalTransport := http.DefaultTransport
	http.DefaultTransport = cloudContextTransport(func(*http.Request) (*http.Response, error) {
		httpCalls.Add(1)
		return nil, errors.New("unexpected synthetic HTTP dispatch")
	})
	t.Cleanup(func() { http.DefaultTransport = originalTransport })

	poison := []struct {
		name string
		err  error
	}{
		{"url_query_and_userinfo", &url.Error{Op: "Post", URL: "https://PRIVATE-user:PRIVATE-pass@fixture.invalid/api/generate?token=PRIVATE-query", Err: errors.New("PRIVATE-transport")}},
		{"provider_body_and_newline", errors.New("Ollama error (503): PRIVATE-provider-body\nforged diagnostic")},
		{"wrapped_provider_error", fmt.Errorf("PRIVATE-provider-wrapper: %w", errors.New("PRIVATE-nested-error"))},
		{"large_provider_error", errors.New(strings.Repeat("PRIVATE-large-provider-error\n", 4096))},
	}
	for _, tc := range poison {
		t.Run(tc.name, func(t *testing.T) {
			setConfig(t, cfg)
			var calls atomic.Int32
			original := tc.err.Error()
			packets := aiPrivacyExchange(t, &TransferServer{}, transferPorts{stream: func(context.Context, string, func(string) error) error {
				calls.Add(1)
				return tc.err
			}}, models.WireHeader{Type: "ai_request", SenderID: aiPrivacyPeer, Prompt: "generated question"})
			if len(packets) != 1 || calls.Load() != 1 || tc.err.Error() != original {
				t.Fatal("provider call or internal error changed")
			}
			assertAIPrivacyFailure(t, packets[0], cm)
		})
	}

	t.Run("default_stream_malformed_credential_url", func(t *testing.T) {
		malformed := cfg
		malformed.OllamaURL = "https://PRIVATE-user:PRIVATE-pass@fixture.invalid/%zz?token=PRIVATE-query"
		setConfig(t, malformed)
		before := httpCalls.Load()
		packets := aiPrivacyExchange(t, &TransferServer{}, transferPorts{}, models.WireHeader{Type: "ai_request", SenderID: aiPrivacyPeer, Prompt: "generated question"})
		if len(packets) != 1 || httpCalls.Load() != before {
			t.Fatal("malformed URL reached HTTP or changed final packet count")
		}
		assertAIPrivacyFailure(t, packets[0], cm)
	})

	for _, fail := range []bool{false, true} {
		name := "success_keeps_shared_content"
		if fail {
			name = "partial_content_then_private_failure"
		}
		t.Run(name, func(t *testing.T) {
			setConfig(t, cfg)
			const answer = "Intentional shared answer: PRIVATE-ANSWER"
			var calls atomic.Int32
			packets := aiPrivacyExchange(t, &TransferServer{}, transferPorts{stream: func(_ context.Context, prompt string, emit func(string) error) error {
				calls.Add(1)
				if prompt != "generated question" {
					return errors.New("fixture prompt changed")
				}
				if err := emit(answer); err != nil {
					return err
				}
				if fail {
					return errors.New("PRIVATE-final-provider-error")
				}
				return nil
			}}, models.WireHeader{Type: "ai_request", SenderID: aiPrivacyPeer, Prompt: "generated question"})
			if len(packets) != 2 || calls.Load() != 1 {
				t.Fatal("stream call/chunk/final count changed")
			}
			chunk := packets[0]
			if chunk["type"] != "ai_stream" || chunk["status"] != "streaming" || chunk["done"] != false || chunk["reply"] != answer || chunk["provider"] != "ollama" {
				t.Fatal("intentional shared response content changed")
			}
			if fail {
				assertAIPrivacyFailure(t, packets[1], cm)
			} else {
				final := packets[1]
				_, hasError := final["error"]
				if len(final) != 6 || final["type"] != "ai_response" || final["status"] != "done" || final["done"] != true || final["reply"] != "" || hasError {
					t.Fatal("successful final response contract changed")
				}
			}
		})
	}

	t.Run("denied_peer_never_dispatches", func(t *testing.T) {
		denied := cfg
		denied.AllowedPeers = nil
		setConfig(t, denied)
		var calls atomic.Int32
		packets := aiPrivacyExchange(t, &TransferServer{}, transferPorts{stream: func(context.Context, string, func(string) error) error {
			calls.Add(1)
			return errors.New("PRIVATE-unexpected-provider")
		}}, models.WireHeader{Type: "ai_request", SenderID: aiPrivacyPeer, Prompt: "generated question"})
		if len(packets) != 1 || calls.Load() != 0 || packets[0]["status"] != "disabled" || packets[0]["error_code"] != "ai_disabled" || packets[0]["done"] != true {
			t.Fatal("legacy denial/zero-provider-call contract changed")
		}
	})

	t.Run("custom_callback_keeps_its_contract", func(t *testing.T) {
		setConfig(t, cfg)
		var callbacks, streams atomic.Int32
		ts := &TransferServer{callbacks: TransferCallbacks{OnAIRequest: func(prompt, id, _ string, conn net.Conn) {
			callbacks.Add(1)
			if prompt != "generated question" || id != aiPrivacyPeer {
				t.Error("custom callback arguments changed")
			}
			if err := json.NewEncoder(conn).Encode(map[string]any{"type": "ai_response", "status": "success", "reply": "callback-owned response", "done": true}); err != nil {
				t.Error("custom callback write failed", err)
			}
		}}}
		packets := aiPrivacyExchange(t, ts, transferPorts{stream: func(context.Context, string, func(string) error) error {
			streams.Add(1)
			return errors.New("unexpected default dispatch")
		}}, models.WireHeader{Type: "ai_request", SenderID: aiPrivacyPeer, Prompt: "generated question"})
		if len(packets) != 1 || callbacks.Load() != 1 || streams.Load() != 0 || packets[0]["status"] != "success" || packets[0]["reply"] != "callback-owned response" {
			t.Fatal("custom callback response changed")
		}
	})
	if httpCalls.Load() != 0 {
		t.Fatal("privacy fixtures unexpectedly attempted provider HTTP")
	}
}

func aiPrivacyExchange(t *testing.T, ts *TransferServer, ports transferPorts, header models.WireHeader) []map[string]any {
	t.Helper()
	ports.loadingInterval = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	client, server := net.Pipe()
	_ = client.SetDeadline(time.Now().Add(3 * time.Second))
	done := make(chan struct{})
	go func() {
		defer close(done)
		ts.handleConnectionObserved(ctx, server, func(models.WireHeader, string) {}, ports)
	}()
	t.Cleanup(func() {
		cancel()
		_ = client.Close()
		_ = server.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("owned peer handler cleanup remains pending")
		}
	})
	if err := json.NewEncoder(client).Encode(header); err != nil {
		t.Fatal("synthetic header write failed", err)
	}
	wire, err := io.ReadAll(client)
	if err != nil {
		t.Fatal("owned peer response/EOF failed", err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("owned peer handler did not retire after EOF")
	}
	decoder := json.NewDecoder(bytes.NewReader(wire))
	var packets []map[string]any
	for {
		var packet map[string]any
		if err := decoder.Decode(&packet); err != nil {
			if err == io.EOF {
				return packets
			}
			t.Fatal("synthetic peer response was not JSON", err)
		}
		packets = append(packets, packet)
	}
}

func assertAIPrivacyFailure(t *testing.T, packet map[string]any, cm *config.ConfigManager) {
	t.Helper()
	encoded, err := json.Marshal(packet)
	if err != nil {
		t.Fatal(err)
	}
	if len(packet) != 7 || packet["type"] != "ai_response" || packet["status"] != "error" || packet["done"] != true || packet["reply"] != "" {
		t.Fatal("final AI failure envelope changed")
	}
	cfg := cm.GetConfig()
	if packet["sender"] != cfg.DeviceName+" AI" || packet["sender_id"] != cfg.DeviceID {
		t.Fatal("final AI sender metadata changed")
	}
	if packet["error"] != aiPrivacyPublicFailure || strings.Contains(string(encoded), "PRIVATE") || len(encoded) > 512 {
		t.Fatal("final peer error forwarded provider detail or exceeded its public bound")
	}
}
