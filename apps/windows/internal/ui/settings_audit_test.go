package ui

import (
	"bytes"
	"context"
	"encoding/json"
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
	"nearmitra-windows-app/providers/streaming"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/network"
)

func TestSettingsAuditKeepsOperatorValuesOutOfLogs(t *testing.T) {
	const child = "NEARMITRA_SETTINGS_AUDIT_FIXTURE"
	mode := os.Getenv(child)
	if mode == "" {
		for _, kind := range []string{"provider", "model", "config", "grant", "revoke", "filter", "clear conversation", "model failed save", "grant failed save", "recording upload", "snapshot upload", "empty recording"} {
			t.Run(kind, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSettingsAuditKeepsOperatorValuesOutOfLogs$")
				cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				cmd.Env = append(os.Environ(), child+"="+kind)
				if output, err := cmd.CombinedOutput(); err != nil || ctx.Err() != nil {
					_ = output
					t.Fatal("isolated generated settings-audit case failed")
				}
			})
		}
		return
	}
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("LOCALAPPDATA", root)
	path := filepath.Join(root, "NearMitra", "config.json")
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		t.Fatal("cannot create generated settings directory")
	}
	fixture := config.AppConfig{DeviceID: "settings-audit-fixture", DeviceName: "Fixture", ThemeMode: "dark", SaveDirectory: filepath.Join(root, "downloads")}
	fixture.AIConfig.Provider = "ollama"
	data, _ := json.Marshal(fixture)
	if os.WriteFile(path, data, 0600) != nil {
		t.Fatal("cannot write generated settings")
	}
	cm := config.Get()
	if cm.StartupError() != nil {
		t.Fatal("generated settings could not initialize")
	}
	service := &ai.AIService{}
	stream := &streaming.StreamState{}
	historyPath := filepath.Join(root, "NearMitra", "chat_history.json")
	history := chat.NewHistoryWithStorage(historyPath, config.NewBoundedLocalFileStore(historyPath, 32<<20))
	hostile := "private-settings-value\r\nforged-settings-entry" + strings.Repeat("x", 256)
	if err := history.AddMessage(models.ChatMessage{ID: "fixture-msg", PeerID: hostile, Sender: hostile, Text: "private-chat-value"}); err != nil {
		t.Fatal("cannot prepare generated history")
	}
	server := &HTTPServer{cfgMgr: cm, aiService: service, discovery: &network.DiscoveryService{}, cctv: stream, chatMgr: history}
	body := map[string]any{}
	route := "/fixture"
	handler := server.handleAISetModel
	wantLog, wantCode := "[AI] Model settings saved.", 200
	switch mode {
	case "provider":
		body["provider"] = hostile
	case "model", "model failed save":
		body["provider"], body["model"] = "ollama", hostile
	case "config":
		handler = server.handleAISetConfig
		body["provider"], body["ollama_model"], body["system_prompt"] = hostile, hostile, hostile
		wantLog = "[AI] Configuration saved."
	case "grant", "revoke", "grant failed save":
		handler = server.handleAIPeerPermission
		body["peer_id"], body["allow"] = hostile, mode != "revoke"
		wantLog = "[AI] Peer access approval requested."
		if mode == "revoke" {
			wantLog = "[AI] Peer access removal requested."
		}
	case "filter":
		handler = server.handleCCTVFilter
		body["filter"], wantLog = hostile, "[CCTV] Filter setting updated."
	case "clear conversation":
		handler = server.handleChatClear
		body["peer_id"], body["peer_ip"], body["sender"] = hostile, hostile, hostile
		wantLog = "[CHAT] Selected conversation history cleared."
	case "recording upload", "empty recording":
		handler = server.handleUploadRecording
		route += "?ext=webm&dur=" + url.QueryEscape(hostile)
		wantLog = "[CCTV] Recording saved; bytes=21."
		if mode == "empty recording" {
			wantCode = 400
		}
	case "snapshot upload":
		handler = server.handleUploadSnapshot
		wantLog = "[SNAPSHOT] Snapshot saved; bytes=21."
	}
	if strings.HasSuffix(mode, "failed save") {
		if os.Chmod(path, 0400) != nil {
			t.Fatal("cannot prepare native save refusal")
		}
		t.Cleanup(func() { _ = os.Chmod(path, 0600) })
		wantCode = 500
	}
	requestData, _ := json.Marshal(body)
	if strings.HasSuffix(mode, "upload") {
		requestData = []byte("generated-media-bytes")
	}
	if mode == "empty recording" {
		requestData = nil
	}
	response := httptest.NewRecorder()
	handler(response, httptest.NewRequest(http.MethodPost, route, bytes.NewReader(requestData)))
	if response.Code != wantCode {
		t.Fatal("audit projection changed the existing action response")
	}
	logs := strings.Join(server.logs, "\n")
	if strings.Contains(logs, hostile) || strings.Contains(logs, "private-settings-") || strings.Contains(logs, "forged-settings-") || strings.Contains(logs, "private-chat-") {
		t.Fatal("operator-controlled value reached Activity Logs")
	}
	// Model saves log only after success; permission logs still describe the
	// requested action before the existing save, without claiming completion.
	if mode == "model failed save" || mode == "empty recording" {
		if len(server.logs) != 0 {
			t.Fatal("failed model save emitted a success diagnostic")
		}
	} else if len(server.logs) != 1 || !strings.HasSuffix(server.logs[0], wantLog) {
		t.Fatal("action did not retain one static audit outcome")
	}
	current := cm.GetConfig().AIConfig
	switch mode {
	case "provider", "config":
		if current.Provider != hostile {
			t.Fatal("audit redaction changed actual configured provider")
		}
	case "model", "model failed save":
		if current.OllamaModel != hostile {
			t.Fatal("audit redaction changed existing model/RAM-save ordering")
		}
	case "grant", "grant failed save":
		if len(current.AllowedPeers) != 1 || current.AllowedPeers[0] != hostile {
			t.Fatal("audit redaction changed actual peer permission/RAM ordering")
		}
	case "revoke":
		if len(current.RevokedPeers) != 1 || current.RevokedPeers[0] != hostile {
			t.Fatal("audit redaction changed actual revoked peer")
		}
	case "filter":
		if stream.SelectedFilter != streaming.CVFilter(hostile) || stream.Active {
			t.Fatal("filter metadata changed or activated a stream")
		}
	case "clear conversation":
		if len(history.GetMessages()) != 0 {
			t.Fatal("conversation operation stopped using real saved history")
		}
	case "recording upload", "snapshot upload":
		var reply map[string]any
		if json.Unmarshal(response.Body.Bytes(), &reply) != nil || reply["success"] != true {
			t.Fatal("audit cleanup changed existing saved-media response")
		}
		savedPath, _ := reply["path"].(string)
		if !strings.HasPrefix(savedPath, fixture.SaveDirectory+string(os.PathSeparator)) {
			t.Fatal("synthetic media was saved outside its generated directory")
		}
		stored, err := os.ReadFile(savedPath)
		if err != nil || !bytes.Equal(stored, requestData) || stream.Active || stream.IsRecording || strings.Contains(logs, savedPath) {
			t.Fatal("media bytes/path changed or synthetic upload activated capture")
		}
	}
}
