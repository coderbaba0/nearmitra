//go:build windows

package ui

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/runtime/localauthority"
	"nearmitra-windows-app/runtime/localingress"
	"nearmitra-windows-app/runtime/localserver"
)

const previewTestPort = 43881

func previewRequest(method, path, token, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:" + strconv.Itoa(previewTestPort)
	r.RemoteAddr = "127.0.0.1:58123"
	if token != "" {
		r.Header.Set(localauthority.SessionHeader, token)
	}
	return r
}

func previewSession(t *testing.T, authority *localauthority.Authority, handler http.Handler) string {
	t.Helper()
	ticket, ok := authority.IssueTicket()
	if !ok {
		t.Fatal("trusted preview launcher could not issue its ticket")
	}
	body, err := json.Marshal(map[string]string{"ticket": ticket.Value})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, previewRequest(http.MethodPost, "/api/local/session", "", string(body)))
	var session struct {
		Version int    `json:"version"`
		Token   string `json:"token"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &session) != nil || session.Version != 1 || session.Token == "" || session.Token == ticket.Value {
		t.Fatal("preview did not use the actual one-use local session exchange", w.Code)
	}
	if strings.Contains(w.Body.String(), ticket.Value) || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("preview exchange disclosed its consumed ticket or enabled caching")
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, previewRequest(http.MethodPost, "/api/local/session", "", string(body)))
	if w.Code != http.StatusUnauthorized {
		t.Fatal("preview accepted a replayed bootstrap ticket", w.Code)
	}
	return session.Token
}

func TestHomePreviewUsesExistingOneUseAuthorityAndP8Entry(t *testing.T) {
	authority := localauthority.New(previewTestPort)
	link, err := homePreviewURL(authority)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(link)
	if err != nil || parsed.Scheme != "http" || parsed.Host != "127.0.0.1:43881" || parsed.Path != "/p8.html" || parsed.RawQuery != "" || parsed.User != nil {
		t.Fatal("preview launch URL changed the bounded local origin or entry")
	}
	ticket := strings.TrimPrefix(parsed.Fragment, "nm_bootstrap=")
	if ticket == parsed.Fragment {
		t.Fatal("preview launcher omitted the one-use bootstrap fragment")
	}
	if _, err := authority.ExchangeForPurpose(ticket, parsed.Scheme+"://"+parsed.Host, ""); err != nil {
		t.Fatal("preview URL does not carry the actual authority's ticket", err)
	}
	if _, err := authority.ExchangeForPurpose(ticket, parsed.Scheme+"://"+parsed.Host, ""); err == nil {
		t.Fatal("preview launch ticket was reusable")
	}
	if _, err := homePreviewURL(localauthority.New(0)); err == nil {
		t.Fatal("invalid preview authority produced a URL")
	}
}

func TestHomePreviewStaticWhitelistAndDefaultRedirects(t *testing.T) {
	handler := homePreviewHandler(previewTestPort, localauthority.New(previewTestPort))
	for _, path := range []string{"/p8.html", "/local-session.js", "/pages/connect/home/entry.js", "/layouts/home-layout.css", "/widgets/home-panels.js"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, previewRequest(http.MethodGet, path, "", ""))
		if w.Code != http.StatusOK || w.Body.Len() == 0 || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal("preview did not reuse the exact registered runtime asset", path, w.Code)
		}
		if path == "/p8.html" && (!strings.Contains(w.Body.String(), "pages/connect/home/entry.js") || strings.Contains(w.Body.String(), "/__fixture__/")) {
			t.Fatal("preview served a visual fixture instead of the production P8 entry")
		}
		w = httptest.NewRecorder()
		handler.ServeHTTP(w, previewRequest(http.MethodHead, path, "", ""))
		if w.Code != http.StatusOK || w.Body.Len() != 0 {
			t.Fatal("preview HEAD response lost asset or emitted its body", path, w.Code)
		}
	}
	for _, path := range []string{"/", "/index.html"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, previewRequest(http.MethodGet, path, "", ""))
		if w.Code < 300 || w.Code > 399 || w.Header().Get("Location") != "/p8.html" {
			t.Fatal("preview default could enter the legacy application", path, w.Code)
		}
	}
	for _, path := range []string{"/home_preview.go", "/assets.go", "/framework/schema/contracts.test.cjs", "/tests/fixtures/home-reference.cjs", "/__fixture__/entry.js", "/layouts/", "/%70%38.html", "/%69ndex.html", "/pages%2fconnect/home/entry.js"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, previewRequest(http.MethodGet, path, "", ""))
		if w.Code != http.StatusNotFound {
			t.Fatal("preview exposed a source/fixture/directory/encoded alias", path, w.Code)
		}
	}
}

func TestHomePreviewOnlySavedEndpointsUnavailableWithoutProviders(t *testing.T) {
	profile := t.TempDir()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE"} {
		t.Setenv(key, profile)
	}
	previousServer, previousLauncher := globalHTTPServer, globalLauncher
	authority := localauthority.New(previewTestPort)
	handler := homePreviewHandler(previewTestPort, authority)
	token := previewSession(t, authority, handler)
	for _, path := range []string{"/api/resources/workspace", "/api/extensions"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, previewRequest(http.MethodGet, path, "", ""))
		if w.Code != http.StatusUnauthorized {
			t.Fatal("saved preview endpoint did not require its actual session", path, w.Code)
		}
		w = httptest.NewRecorder()
		handler.ServeHTTP(w, previewRequest(http.MethodGet, path, token, ""))
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
			t.Fatal("unhosted preview resource became live data", path, w.Code)
		}
		var envelope map[string]any
		if json.Unmarshal(w.Body.Bytes(), &envelope) != nil || len(envelope) != 1 || envelope["error"] != "Home preview does not host a resource runtime." {
			t.Fatal("preview fabricated a resource/status envelope", path)
		}
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/state"},
		{http.MethodGet, "/api/discovery/rescan"},
		{http.MethodPost, "/api/resources/check"},
		{http.MethodPost, "/api/extensions/test"},
		{http.MethodPost, "/api/ai/query"},
		{http.MethodPost, "/api/chat/send"},
		{http.MethodPost, "/api/runtime/v1/command"},
		{http.MethodGet, "/api/audio/devices"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, previewRequest(route.method, route.path, token, `{}`))
		if w.Code != http.StatusNotFound {
			t.Fatal("preview dispatched an operational or legacy route", route.path, w.Code)
		}
	}
	if globalHTTPServer != previousServer || globalLauncher != previousLauncher {
		t.Fatal("preview constructed or replaced a production UI owner")
	}
	entries, err := os.ReadDir(profile)
	if err != nil || len(entries) != 0 {
		t.Fatal("preview touched configuration, credential, history or resource stores", err)
	}
}

func TestHomePreviewPreservesIngressHostOriginMethodAndBodyGuards(t *testing.T) {
	authority := localauthority.New(previewTestPort)
	handler := homePreviewHandler(previewTestPort, authority)
	token := previewSession(t, authority, handler)
	tests := []struct {
		name, method, path, body string
		change                   func(*http.Request)
		want                     int
	}{
		{"off_host", http.MethodGet, "/p8.html", "", func(r *http.Request) { r.Host = "attacker.example:43881" }, http.StatusForbidden},
		{"off_origin", http.MethodGet, "/api/extensions", "", func(r *http.Request) { r.Header.Set("Origin", "https://attacker.example") }, http.StatusForbidden},
		{"off_peer", http.MethodGet, "/p8.html", "", func(r *http.Request) { r.RemoteAddr = "192.0.2.1:1234" }, http.StatusForbidden},
		{"proxy", http.MethodGet, "/p8.html", "", func(r *http.Request) { r.Header.Set("Forwarded", "host=attacker.example") }, http.StatusForbidden},
		{"cross_site", http.MethodGet, "/p8.html", "", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"asset_post", http.MethodPost, "/p8.html", "", nil, http.StatusMethodNotAllowed},
		{"saved_post", http.MethodPost, "/api/extensions", `{}`, nil, http.StatusMethodNotAllowed},
		{"bootstrap_get", http.MethodGet, "/api/local/session", "", nil, http.StatusMethodNotAllowed},
		{"bootstrap_body_cap", http.MethodPost, "/api/local/session", strings.Repeat(" ", 1025), nil, http.StatusRequestEntityTooLarge},
		{"unknown_api", http.MethodGet, "/api/not-a-preview-api", "", nil, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := previewRequest(tt.method, tt.path, token, tt.body)
			if tt.change != nil {
				tt.change(r)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Fatal("preview weakened existing local ingress", w.Code, "want", tt.want)
			}
		})
	}
}

func TestHomePreviewLocalServerServesThenActuallyRetires(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := &http.Server{Handler: homePreviewHandler(port, localauthority.New(port)), ReadHeaderTimeout: time.Second}
	run, err := localserver.New(ctx, localserver.Config{Server: server, Listen: func() (net.Listener, error) { return listener, nil }, Port: port, Reject: localingress.Reject})
	if err != nil {
		t.Fatal(err)
	}
	if err := run.Start(); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: time.Second}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + listener.Addr().String() + "/p8.html")
	if err != nil {
		t.Fatal(err)
	}
	data, readErr := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	if response.StatusCode != http.StatusOK || readErr != nil || closeErr != nil || !strings.Contains(string(data), "pages/connect/home/entry.js") {
		t.Fatal("actual Go preview listener did not serve P8", response.StatusCode, readErr, closeErr)
	}
	cancel()
	stop, stopCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer stopCancel()
	if err := run.Shutdown(stop); err != nil {
		t.Fatal("preview listener cleanup did not complete", err)
	}
	select {
	case <-run.Done():
	default:
		t.Fatal("preview reported success before owned cleanup retired")
	}
	select {
	case <-run.ServeDone():
	default:
		t.Fatal("preview returned before actual HTTP server exit")
	}
	if _, err := client.Get("http://" + listener.Addr().String() + "/p8.html"); err == nil {
		t.Fatal("preview still accepted HTTP after completed shutdown")
	}
}

func TestHomePreviewCancelledStartDoesNotLaunchDesktop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	server, launcher := globalHTTPServer, globalLauncher
	if err := RunHomePreview(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled preview root did not remain inert", err)
	}
	if globalHTTPServer != server || globalLauncher != launcher {
		t.Fatal("cancelled preview replaced a production desktop owner")
	}
}
