package ui

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/transfer"
)

func TestTransferMultipartQuotaBoundariesAndTrailingData(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		chunked, trailing, fail bool
	}{
		{"known_exact", false, false, false}, {"chunked_exact", true, false, false},
		{"known_oversize", false, true, true}, {"chunked_trailing", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, contentType := receiveContextMultipart(t, bytes.Repeat([]byte("x"), 80))
			limit := int64(len(data))
			if tc.trailing {
				data = append(data, bytes.Repeat([]byte("y"), 100)...)
			}
			r := httptest.NewRequest("POST", "/api/chat/cache-attachment", bytes.NewReader(data))
			r.Header.Set("Content-Type", contentType)
			if tc.chunked {
				r.ContentLength = -1
			}
			w := httptest.NewRecorder()
			err := parseTransferMultipartLimit(w, r, 16, limit)
			if errors.Is(err, transfer.ErrTransferLimit) != tc.fail || (!tc.fail && err != nil) {
				t.Fatalf("unexpected parse: %v", err)
			}
			if r.MultipartForm != nil {
				defer r.MultipartForm.RemoveAll()
			}
			if tc.fail {
				if !writeTransferQuotaError(w, err) || w.Code != 413 {
					t.Fatal("quota not actionable")
				}
			} else {
				file, h, err := r.FormFile("file")
				if err != nil || h.Size != 80 {
					t.Fatal("valid boundary lost")
				}
				defer file.Close()
				body, _ := io.ReadAll(file)
				if len(body) != 80 {
					t.Fatal("payload changed")
				}
			}
		})
	}
}

func TestTransferQuotaHTTPRoutesRejectBeforeReadOrPublication(t *testing.T) {
	if isolateReceiveContextTest(t, "quota-http") {
		return
	}
	if transferMultipartBodyLimit != transfer.MaxTransferBytes+(1<<20) {
		t.Fatal("payload framing allowance changed")
	}
	discovery := receiveContextDiscovery(t)
	for _, name := range []string{"upload", "cache", "receive"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			hs := &HTTPServer{chatMgr: chat.NewHistory(path), discovery: discovery}
			body := &receiveCancelBody{input: bytes.NewReader([]byte("unread"))}
			r := httptest.NewRequest("POST", "/?ip=192.0.2.17&peer_id=receive-context-fixture", nil)
			r.Body = body
			r.ContentLength = transferMultipartBodyLimit + 1
			w := httptest.NewRecorder()
			for _, handler := range receiveContextHandlers(hs) {
				if handler.name == name {
					handler.run(w, r)
				}
			}
			if w.Code != 413 || body.reads != 0 || !strings.Contains(w.Body.String(), "10 GB") {
				t.Fatalf("code=%d reads=%d body=%s", w.Code, body.reads, w.Body.String())
			}
			assertReceiveContextUnchanged(t, hs, path)
		})
	}
}

func TestTransferQuotaActualHTTPFailureThenSuccess(t *testing.T) {
	if isolateReceiveContextTest(t, "quota-http-recovery") {
		return
	}
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	root := t.TempDir()
	cm := config.Get()
	if err := cm.SetSaveDirectory(filepath.Join(root, "received")); err != nil {
		t.Fatal(err)
	}
	hs := &HTTPServer{chatMgr: chat.NewHistory(filepath.Join(root, "history.json")), cfgMgr: cm}
	server := httptest.NewServer(http.HandlerFunc(hs.handleChatReceiveFile))
	defer server.Close()
	// Actual net/http rejects the declared oversize without requiring payload
	// allocation or an external peer. Empty body is deliberately not consumed.
	conn, err := net.DialTimeout("tcp", strings.TrimPrefix(server.URL, "http://"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	_, err = fmt.Fprintf(conn, "POST / HTTP/1.1\r\nHost: localhost\r\nContent-Length: %d\r\n\r\n", transferMultipartBodyLimit+1)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 413 || len(hs.chatMgr.GetMessages()) != 0 {
		t.Fatal("oversize network request published data")
	}
	for _, value := range [][]byte{nil, []byte("synthetic valid payload")} {
		body, contentType := receiveContextMultipart(t, value)
		resp, err := server.Client().Post(server.URL, contentType, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		var msg models.ChatMessage
		err = json.NewDecoder(resp.Body).Decode(&msg)
		resp.Body.Close()
		if resp.StatusCode != 200 || err != nil || msg.Status != "Delivered" || msg.FileSize != int64(len(value)) || msg.FilePath == "" {
			t.Fatalf("valid recovery failed: %d %v", resp.StatusCode, err)
		}
		got, err := os.ReadFile(msg.FilePath)
		if err != nil || !bytes.Equal(got, value) {
			t.Fatal("saved payload differs")
		}
	}
}

func TestTransferQuotaForwardSavedFileCompatibility(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "payload.txt")
	if err := os.WriteFile(path, []byte("0123456789"), 0600); err != nil {
		t.Fatal(err)
	}
	hs := &HTTPServer{chatMgr: chat.NewHistory(filepath.Join(root, "history.json"))}
	if err := hs.chatMgr.AddMessage(models.ChatMessage{ID: "saved", Kind: "file", FilePath: path, FileSize: 10}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		header string
		code   int
		body   string
	}{{"", 200, "0123456789"}, {"bytes=2-4", 206, "234"}} {
		r := httptest.NewRequest("GET", "/api/chat/forward-file?id=saved", nil)
		if tc.header != "" {
			r.Header.Set("Range", tc.header)
		}
		w := httptest.NewRecorder()
		hs.handleChatForwardFile(w, r)
		if w.Code != tc.code || w.Body.String() != tc.body {
			t.Fatalf("saved download changed: %d %q", w.Code, w.Body.String())
		}
	}
	for _, unavailable := range []string{root, filepath.Join(root, "missing")} {
		w := httptest.NewRecorder()
		serveTransferFile(w, httptest.NewRequest("GET", "/", nil), unavailable)
		if w.Code != 404 {
			t.Fatal("unavailable file served")
		}
	}
}
