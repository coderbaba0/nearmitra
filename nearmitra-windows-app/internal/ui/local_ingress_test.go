package ui

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

const ingressTestPort = 43880

func ingressRequest(method, path string, body io.Reader) *http.Request {
	r := httptest.NewRequest(method, path, body)
	r.Host = "127.0.0.1:43880"
	r.RemoteAddr = "127.0.0.1:52341"
	return r
}

func TestLocalIngressRejectsUntrustedBoundaryBeforeDispatch(t *testing.T) {
	tests := []struct {
		name   string
		change func(*http.Request)
	}{
		{"foreign_host", func(r *http.Request) { r.Host = "attacker.example:43880" }},
		{"missing_host", func(r *http.Request) { r.Host = "" }},
		{"host_without_port", func(r *http.Request) { r.Host = "127.0.0.1" }},
		{"wrong_port", func(r *http.Request) { r.Host = "127.0.0.1:43881" }},
		{"loopback_alias", func(r *http.Request) { r.Host = "127.0.0.2:43880" }},
		{"suffixed_host", func(r *http.Request) { r.Host = "localhost.attacker.example:43880" }},
		{"remote_ipv4", func(r *http.Request) { r.RemoteAddr = "192.0.2.40:52341" }},
		{"remote_ipv6", func(r *http.Request) { r.RemoteAddr = "[2001:db8::40]:52341" }},
		{"missing_remote", func(r *http.Request) { r.RemoteAddr = "" }},
		{"unparsed_remote", func(r *http.Request) { r.RemoteAddr = "localhost:52341" }},
		{"foreign_origin", func(r *http.Request) { r.Header.Set("Origin", "https://attacker.example") }},
		{"origin_wrong_port", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43881") }},
		{"origin_other_alias", func(r *http.Request) { r.Header.Set("Origin", "http://localhost:43880") }},
		{"origin_https", func(r *http.Request) { r.Header.Set("Origin", "https://127.0.0.1:43880") }},
		{"origin_null", func(r *http.Request) { r.Header.Set("Origin", "null") }},
		{"origin_path", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43880/path") }},
		{"origin_trailing_slash", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43880/") }},
		{"origin_query", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43880?q=1") }},
		{"origin_empty_query", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43880?") }},
		{"origin_fragment", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43880#f") }},
		{"origin_empty_fragment", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43880#") }},
		{"absolute_form_target", func(r *http.Request) { r.URL.Scheme, r.URL.Host = "http", r.Host }},
		{"origin_userinfo", func(r *http.Request) { r.Header.Set("Origin", "http://user@127.0.0.1:43880") }},
		{"origin_list", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:43880 http://attacker.example") }},
		{"multiple_origin_headers", func(r *http.Request) {
			r.Header.Add("Origin", "http://127.0.0.1:43880")
			r.Header.Add("Origin", "http://127.0.0.1:43880")
		}},
		{"origin_opaque", func(r *http.Request) { r.Header.Set("Origin", "http:127.0.0.1:43880") }},
		{"cross_site_fetch", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
		{"same_site_other_origin", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") }},
		{"invalid_fetch_site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "arbitrary") }},
		{"forwarded", func(r *http.Request) { r.Header.Set("Forwarded", "host=127.0.0.1:43880") }},
		{"forwarded_host", func(r *http.Request) { r.Header.Set("X-Forwarded-Host", "127.0.0.1:43880") }},
		{"forwarded_proto", func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "http") }},
		{"forwarded_for", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "127.0.0.1") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			body := &ingressObservedBody{Reader: strings.NewReader(`{"action":"approve"}`)}
			r := ingressRequest(http.MethodPost, "/api/cctv/incoming-media", nil)
			r.Body = body
			r.ContentLength = -1
			tt.change(r)
			w := httptest.NewRecorder()
			localIngress(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, r)
			if w.Code != http.StatusForbidden || calls != 0 || body.reads != 0 {
				t.Fatalf("untrusted boundary reached request body or handler: code=%d calls=%d reads=%d", w.Code, calls, body.reads)
			}
		})
	}
}

func TestLocalIngressPermitsCompatibleLocalRequestsWithoutClaimingAuthentication(t *testing.T) {
	for _, host := range []string{"127.0.0.1:43880", "localhost:43880"} {
		for _, site := range []string{"", "same-origin", "none"} {
			for _, withOrigin := range []bool{false, true} {
				name := host + "/" + site + "/origin=" + strconv.FormatBool(withOrigin)
				t.Run(name, func(t *testing.T) {
					r := ingressRequest(http.MethodPost, "/api/cctv/incoming-media", strings.NewReader(`{}`))
					r.Host = host
					r.Header.Set("Sec-Fetch-Site", site)
					if withOrigin {
						r.Header.Set("Origin", "http://"+host)
					}
					calls := 0
					w := httptest.NewRecorder()
					localIngress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls++
						// This layer deliberately permits origin-less native clients.
						// Permission and same-user authority are separate requirements.
						w.WriteHeader(http.StatusNoContent)
					}), ingressTestPort).ServeHTTP(w, r)
					if w.Code != http.StatusNoContent || calls != 1 {
						t.Fatalf("compatible local request blocked: code=%d calls=%d", w.Code, calls)
					}
				})
			}
		}
	}
	for _, addr := range []string{"127.0.0.1:1234", "[::1]:1234"} {
		r := ingressRequest(http.MethodGet, "/api/state", nil)
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		localIngress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }), ingressTestPort).ServeHTTP(w, r)
		if w.Code != http.StatusNoContent {
			t.Fatalf("loopback remote address %q blocked: %d", addr, w.Code)
		}
	}
}

func TestLocalIngressMethodAndUnknownRouteRejection(t *testing.T) {
	tests := []struct{ method, path, allow string }{
		{http.MethodGet, "/api/chat/send", "POST"},
		{http.MethodHead, "/api/state", "GET"},
		{http.MethodPut, "/api/streaming/security", "GET, POST"},
		{http.MethodPatch, "/api/iot/schedule", "GET, POST, DELETE"},
		{http.MethodOptions, "/api/cctv/incoming-media", "POST"},
		{http.MethodPost, "/app.js", "GET, HEAD"},
		{http.MethodDelete, "/", "GET, HEAD"},
	}
	for _, tt := range tests {
		t.Run(tt.method+tt.path, func(t *testing.T) {
			calls := 0
			w := httptest.NewRecorder()
			localIngress(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, ingressRequest(tt.method, tt.path, nil))
			if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != tt.allow || calls != 0 {
				t.Fatalf("method reached handler: code=%d allow=%q calls=%d", w.Code, w.Header().Get("Allow"), calls)
			}
		})
	}
	for _, path := range []string{"/api", "/api/no-such-route", "/api/extensions/external/not-an-operation", "/api/extensions/external/", "/api/state/extra", "/api/../api/state", "/api//state", "/api/%73tate"} {
		calls := 0
		w := httptest.NewRecorder()
		localIngress(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, ingressRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusNotFound || calls != 0 || localRouteMethods(path) != "" {
			t.Fatalf("unknown route dispatched: path=%s code=%d calls=%d", path, w.Code, calls)
		}
	}
}

func TestLocalIngressPreservesLegacyGetActionsAndMixedMethods(t *testing.T) {
	routes := map[string]string{
		"/api/lan/scan":                "GET",
		"/api/discovery/rescan":        "GET",
		"/api/send-file":               "GET",
		"/api/send-folder":             "GET",
		"/api/chat/folder-archive":     "GET",
		"/api/chat/forward-file":       "GET",
		"/api/open-save-dir":           "GET",
		"/api/open-file":               "GET",
		"/api/open-recordings":         "GET",
		"/api/recents/show-in-folder":  "GET",
		"/api/cctv/poll-signals":       "GET",
		"/api/streaming/security":      "GET, POST",
		"/api/iot/config":              "GET, POST",
		"/api/iot/scale":               "GET, POST",
		"/api/iot/hardware-scan":       "GET, POST",
		"/api/iot/schedule":            "GET, POST, DELETE",
		"/api/settings/autostart":      "GET, POST",
		"/api/settings/notifications":  "GET, POST",
		"/api/audio/activity-workflow": "GET, POST",
	}
	for path, expected := range routes {
		t.Run(path, func(t *testing.T) {
			if got := localRouteMethods(path); got != expected {
				t.Fatalf("legacy method contract changed: got %q want %q", got, expected)
			}
			for _, method := range strings.Split(expected, ", ") {
				calls := 0
				w := httptest.NewRecorder()
				localIngress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(204) }), ingressTestPort).ServeHTTP(w, ingressRequest(method, path, nil))
				if w.Code != http.StatusNoContent || calls != 1 {
					t.Fatalf("legacy route blocked: method=%s code=%d calls=%d", method, w.Code, calls)
				}
			}
		})
	}
}

func TestLocalIngressPolicyCoversRegisteredProductionRoutes(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "server.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var routes *ast.FuncDecl
	for _, declaration := range f.Decls {
		if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Name.Name == "routes" && fn.Recv != nil {
			routes = fn
		}
	}
	if routes == nil {
		t.Fatal("production HTTP route registration not found")
	}
	count := 0
	ast.Inspect(routes.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		method, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || method.Sel.Name != "HandleFunc" {
			return true
		}
		literal, ok := call.Args[0].(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			t.Error("route policy review required for dynamic registration")
			return true
		}
		path, err := strconv.Unquote(literal.Value)
		if err != nil {
			t.Error(err)
			return true
		}
		if path == "/" || path == "/api/extensions/external/" {
			return true
		}
		count++
		if localRouteMethods(path) == "" {
			t.Errorf("registered route has no ingress policy: %s", path)
		}
		return true
	})
	if count < 100 {
		t.Fatalf("only %d production routes inspected; route registration may have moved", count)
	}
	for _, action := range []string{"pair", "test", "read", "remove"} {
		if got := localRouteMethods("/api/extensions/external/" + action); got != "POST" {
			t.Errorf("external extension action %s missing POST-only policy: %q", action, got)
		}
	}
}

func TestLocalIngressBoundsControlBodyBeforeAnyHandlerSideEffect(t *testing.T) {
	if localControlBodyLimit != 1<<20 {
		t.Fatalf("unexpected reviewed control body limit: %d", localControlBodyLimit)
	}
	validPrefixTooLarge := append([]byte(`{"approved":true}`), bytes.Repeat([]byte(" "), int(localControlBodyLimit))...)
	tests := []struct {
		name   string
		body   io.Reader
		length int64
		status int
	}{
		{"known_length", bytes.NewReader(validPrefixTooLarge), int64(len(validPrefixTooLarge)), http.StatusRequestEntityTooLarge},
		{"chunked_valid_prefix", bytes.NewReader(validPrefixTooLarge), -1, http.StatusRequestEntityTooLarge},
		{"declared_oversize_short_body", strings.NewReader(`{}`), localControlBodyLimit + 1, http.StatusRequestEntityTooLarge},
		{"read_error", ingressErrorReader{}, -1, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			r := ingressRequest(http.MethodPost, "/api/cctv/incoming-media", tt.body)
			r.ContentLength = tt.length
			w := httptest.NewRecorder()
			localIngress(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, r)
			if w.Code != tt.status || calls != 0 {
				t.Fatalf("invalid bounded input reached handler: code=%d want=%d calls=%d", w.Code, tt.status, calls)
			}
		})
	}
	// A body at the boundary remains byte-for-byte available to the existing
	// decoder; the middleware must not consume and discard it.
	exact := append([]byte(`{}`), bytes.Repeat([]byte(" "), int(localControlBodyLimit)-2)...)
	r := ingressRequest(http.MethodPost, "/api/chat/send", bytes.NewReader(exact))
	w := httptest.NewRecorder()
	localIngress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, err := io.ReadAll(r.Body)
		if err != nil || !bytes.Equal(got, exact) {
			t.Errorf("valid body lost or altered: bytes=%d err=%v", len(got), err)
		}
		w.WriteHeader(http.StatusNoContent)
	}), ingressTestPort).ServeHTTP(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatal("body at exact cap blocked", w.Code)
	}
}

func TestLocalIngressLeavesBulkBodiesAndStreamingWritersToExistingHandlers(t *testing.T) {
	for _, path := range []string{"/api/send-file-upload", "/api/chat/receive-file", "/api/chat/cache-attachment", "/api/cctv/upload-recording", "/api/cctv/upload-snapshot"} {
		t.Run(path, func(t *testing.T) {
			body := &ingressObservedBody{Reader: strings.NewReader("bulk bytes")}
			r := ingressRequest(http.MethodPost, path, nil)
			r.Body = body
			r.ContentLength = localControlBodyLimit + 123
			w := httptest.NewRecorder()
			calls := 0
			localIngress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if body.reads != 0 || r.Body != body {
					t.Errorf("bulk input eagerly read or replaced: reads=%d", body.reads)
				}
				w.WriteHeader(http.StatusNoContent)
			}), ingressTestPort).ServeHTTP(w, r)
			if w.Code != http.StatusNoContent || calls != 1 {
				t.Fatalf("bulk compatibility exception lost: code=%d calls=%d", w.Code, calls)
			}
		})
	}
	for _, path := range []string{"/api/audio/loopback", "/api/resources/check"} {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()
			localIngress(http.HandlerFunc(func(out http.ResponseWriter, _ *http.Request) {
				if out != w {
					t.Fatal("ingress replaced the streaming ResponseWriter")
				}
				out.Header().Set("Content-Type", "application/octet-stream")
				_, _ = out.Write([]byte("first packet"))
				out.(http.Flusher).Flush()
				if !w.Flushed || w.Body.String() != "first packet" {
					t.Fatal("first packet was buffered until handler completion")
				}
				_, _ = out.Write([]byte("last packet"))
			}), ingressTestPort).ServeHTTP(w, ingressRequest(http.MethodPost, path, nil))
			if w.Code != http.StatusOK || w.Body.String() != "first packetlast packet" {
				t.Fatal("stream response changed", w.Code, w.Body.String())
			}
		})
	}
}

func TestLocalHTTPServerUsesIngressAndStreamingCompatibleDeadlines(t *testing.T) {
	hs := &HTTPServer{port: ingressTestPort}
	server := hs.localHTTPServer()
	if server.ReadHeaderTimeout != 5*time.Second || server.IdleTimeout != 60*time.Second || server.MaxHeaderBytes != http.DefaultMaxHeaderBytes {
		t.Fatalf("control ingress bounds missing: header=%s idle=%s maximum=%d", server.ReadHeaderTimeout, server.IdleTimeout, server.MaxHeaderBytes)
	}
	if server.ReadTimeout != 0 || server.WriteTimeout != 0 {
		t.Fatalf("global timeout would terminate existing uploads or streams: read=%s write=%s", server.ReadTimeout, server.WriteTimeout)
	}
	if server.Handler == nil {
		t.Fatal("production HTTP server has no handler")
	}
	r := ingressRequest(http.MethodPost, "/api/cctv/incoming-media", strings.NewReader(`{}`))
	r.Host = "attacker.example:43880"
	w := httptest.NewRecorder()
	server.Handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("actual server handler bypassed ingress: %d", w.Code)
	}
	// Real embedded asset serving stays compatible without initializing any
	// configuration, network peer, capture provider or other hardware state.
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		w := httptest.NewRecorder()
		server.Handler.ServeHTTP(w, ingressRequest(method, "/app.js", nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "javascript") {
			t.Fatalf("embedded asset %s blocked: code=%d type=%q", method, w.Code, w.Header().Get("Content-Type"))
		}
	}
}

func TestLocalIngressRejectsOversizeChunkedControlWithoutWaitingForFinalChunk(t *testing.T) {
	// A real ephemeral loopback HTTP fixture is necessary here: net/http's
	// request-body Close can drain a live chunked stream even after a size
	// violation. There is deliberately no terminating chunk or physical provider.
	server := httptest.NewUnstartedServer(nil)
	_, rawPort, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		t.Fatal(err)
	}
	calls := make(chan struct{}, 1)
	server.Config.Handler = localIngress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls <- struct{}{}
		w.WriteHeader(http.StatusNoContent)
	}), port)
	server.Start()
	defer server.Close()
	conn, err := net.DialTimeout("tcp", server.Listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(conn, "POST /api/cctv/incoming-media HTTP/1.1\r\nHost: 127.0.0.1:%d\r\nTransfer-Encoding: chunked\r\n\r\n%x\r\n", port, localControlBodyLimit+1); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(bytes.Repeat([]byte(" "), int(localControlBodyLimit)+1)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(conn, "\r\n"); err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(bufio.NewReader(conn), &http.Request{Method: http.MethodPost})
	if err != nil {
		t.Fatalf("oversize chunked body blocked instead of rejecting without the final chunk: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusRequestEntityTooLarge || !response.Close {
		t.Fatalf("unsafe oversize response: status=%d close=%v", response.StatusCode, response.Close)
	}
	select {
	case <-calls:
		t.Fatal("oversize chunked request reached the control handler")
	default:
	}
}

type ingressObservedBody struct {
	io.Reader
	reads int
}

func (b *ingressObservedBody) Read(p []byte) (int, error) { b.reads++; return b.Reader.Read(p) }
func (*ingressObservedBody) Close() error                 { return nil }

type ingressErrorReader struct{}

func (ingressErrorReader) Read([]byte) (int, error) { return 0, errors.New("fixture read failure") }
