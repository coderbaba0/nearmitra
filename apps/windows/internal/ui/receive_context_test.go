package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/network"
)

type receiveCancelBody struct {
	input  *bytes.Reader
	cancel context.CancelFunc
	reads  int
	closes int
}

func (b *receiveCancelBody) Read(data []byte) (int, error) {
	b.reads++
	if len(data) > 32 {
		data = data[:32]
	}
	n, err := b.input.Read(data)
	if b.cancel != nil {
		b.cancel()
	}
	return n, err
}
func (b *receiveCancelBody) Close() error { b.closes++; return nil }

func receiveContextMultipart(t *testing.T, content []byte) ([]byte, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	msg, err := json.Marshal(models.ChatMessage{ID: "receive-fixture", PeerID: "fixture-peer", FileName: "fixture.bin", Kind: "file", FileSize: int64(len(content)), Status: "Sending"})
	if err != nil || writer.WriteField("message", string(msg)) != nil {
		t.Fatal("cannot prepare synthetic multipart metadata")
	}
	part, err := writer.CreateFormFile("file", "fixture.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil || writer.Close() != nil {
		t.Fatal("cannot complete synthetic multipart body")
	}
	return body.Bytes(), writer.FormDataContentType()
}

func receiveContextHandlers(hs *HTTPServer) []struct {
	name string
	run  func(http.ResponseWriter, *http.Request)
} {
	return []struct {
		name string
		run  func(http.ResponseWriter, *http.Request)
	}{{"upload", hs.handleSendFileUpload}, {"cache", hs.handleChatCacheAttachment}, {"receive", hs.handleChatReceiveFile}}
}

func assertReceiveContextUnchanged(t *testing.T, hs *HTTPServer, historyPath string) {
	t.Helper()
	if len(hs.chatMgr.GetMessages()) != 0 || len(hs.logs) != 0 {
		t.Fatal("cancelled receive saved chat or announced success")
	}
	if _, err := os.Stat(historyPath); !os.IsNotExist(err) {
		t.Fatal("cancelled receive wrote a history file")
	}
	if _, err := os.Stat(hs.chatMgr.AttachmentDirectory()); !os.IsNotExist(err) {
		t.Fatal("cancelled receive created attachment storage")
	}
}

func TestReceiveHTTPPreCancelledDoesNotReadOrUseProviders(t *testing.T) {
	for _, name := range []string{"upload", "cache", "receive"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			hs := &HTTPServer{chatMgr: chat.NewHistory(path)} // Nil providers are intentional.
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			body := &receiveCancelBody{input: bytes.NewReader([]byte("must not be consumed"))}
			request := httptest.NewRequest("POST", "/?ip=192.0.2.17", nil).WithContext(ctx)
			request.Body = body
			response := httptest.NewRecorder()
			for _, handler := range receiveContextHandlers(hs) {
				if handler.name == name {
					handler.run(response, request)
				}
			}
			if response.Code != 500 || !strings.Contains(response.Body.String(), context.Canceled.Error()) || body.reads != 0 {
				t.Fatal("pre-cancelled request consumed a body or returned success")
			}
			assertReceiveContextUnchanged(t, hs, path)
		})
	}
}

func receiveContextDiscovery(t *testing.T) *network.DiscoveryService {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	discovery := network.GetDiscovery()
	// Register metadata only. Discovery/listeners/probes are never started.
	discovery.RegisterPeer("receive-context-fixture", "Fixture", "192.0.2.17", models.TransferPort, false)
	return discovery
}

func isolateReceiveContextTest(t *testing.T, mode string) bool {
	t.Helper()
	if os.Getenv("NEARMITRA_RECEIVE_CONTEXT_CHILD") == mode {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), "NEARMITRA_RECEIVE_CONTEXT_CHILD="+mode)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("isolated receive fixture failed: %v\n%s", err, output)
	}
	return true
}

func TestReceiveHTTPCancelDuringMultipartPreservesFailureBranches(t *testing.T) {
	if isolateReceiveContextTest(t, "ui-multipart") {
		return
	}
	discovery := receiveContextDiscovery(t)
	for _, name := range []string{"upload", "cache", "receive"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			hs := &HTTPServer{chatMgr: chat.NewHistory(path), discovery: discovery}
			data, contentType := receiveContextMultipart(t, []byte("synthetic bytes"))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			body := &receiveCancelBody{input: bytes.NewReader(data), cancel: cancel}
			request := httptest.NewRequest("POST", "/?ip=192.0.2.17&peer_id=receive-context-fixture", nil).WithContext(ctx)
			request.Body = body
			request.Header.Set("Content-Type", contentType)
			response := httptest.NewRecorder()
			for _, handler := range receiveContextHandlers(hs) {
				if handler.name == name {
					handler.run(response, request)
				}
			}
			want := 400
			if name == "upload" {
				want = 200 // Existing parse failure is JSON{error}, not success.
				var legacy map[string]string
				if json.Unmarshal(response.Body.Bytes(), &legacy) != nil || legacy["error"] == "" {
					t.Fatal("upload multipart failure contract changed")
				}
			}
			if response.Code != want || !strings.Contains(response.Body.String(), context.Canceled.Error()) || body.reads != 1 {
				t.Fatal("multipart cancellation lost its failure branch or continued reading")
			}
			assertReceiveContextUnchanged(t, hs, path)
		})
	}
}

func TestReceiveContextBodyDelegatesBytesAndClose(t *testing.T) {
	body := &receiveCancelBody{input: bytes.NewReader([]byte("fixture"))}
	wrapped := &receiveContextBody{ReadCloser: body, ctx: context.Background()}
	got, err := io.ReadAll(wrapped)
	if err != nil || string(got) != "fixture" || wrapped.Close() != nil || body.closes != 1 {
		t.Fatal("context wrapper changed valid bytes or body ownership")
	}
}

func TestReceiveHTTPLiveContextPreservesZeroAndPendingCache(t *testing.T) {
	if isolateReceiveContextTest(t, "ui-live") {
		return
	}
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	for _, outgoing := range []bool{false, true} {
		t.Run(map[bool]string{false: "receive", true: "cache"}[outgoing], func(t *testing.T) {
			dir := t.TempDir()
			cm := config.Get()
			if err := cm.SetSaveDirectory(dir); err != nil {
				t.Fatal("cannot select synthetic receive directory")
			}
			hs := &HTTPServer{chatMgr: chat.NewHistory(filepath.Join(t.TempDir(), "history.json")), cfgMgr: cm}
			data, contentType := receiveContextMultipart(t, nil)
			request := httptest.NewRequest("POST", "/", bytes.NewReader(data))
			request.Header.Set("Content-Type", contentType)
			response := httptest.NewRecorder()
			hs.handleChatFileStorage(response, request, outgoing)
			var saved models.ChatMessage
			want := "Delivered"
			if outgoing {
				want = "Sending"
			}
			if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &saved) != nil || saved.Status != want || saved.Mine != outgoing || !saved.IsWan || saved.FileSize != 0 {
				t.Fatal("successful zero-byte response or pending status changed")
			}
			content, err := os.ReadFile(saved.FilePath)
			if err != nil || len(content) != 0 || len(hs.chatMgr.GetMessages()) != 1 {
				t.Fatal("zero-byte file was not stored once")
			}
		})
	}
}
