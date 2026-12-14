package ui

import (
	"bufio"
	"bytes"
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
	server.Config.Handler = localIngressWithAuthority(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls <- struct{}{}
		w.WriteHeader(http.StatusNoContent)
	}), port, func(*http.Request) bool { return true }) // Mock authorization; exercise the actual UI binding.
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
