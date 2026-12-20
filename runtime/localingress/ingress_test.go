package localingress

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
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
			TransportOnly(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, r)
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
					TransportOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		TransportOnly(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }), ingressTestPort).ServeHTTP(w, r)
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
			TransportOnly(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, ingressRequest(tt.method, tt.path, nil))
			if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != tt.allow || calls != 0 {
				t.Fatalf("method reached handler: code=%d allow=%q calls=%d", w.Code, w.Header().Get("Allow"), calls)
			}
		})
	}
	for _, path := range []string{"/api", "/api/no-such-route", "/api/extensions/external/not-an-operation", "/api/extensions/external/", "/api/state/extra", "/api/../api/state", "/api//state", "/api/%73tate"} {
		calls := 0
		w := httptest.NewRecorder()
		TransportOnly(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, ingressRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusNotFound || calls != 0 || Methods(path) != "" {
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
			if got := Methods(path); got != expected {
				t.Fatalf("legacy method contract changed: got %q want %q", got, expected)
			}
			for _, method := range strings.Split(expected, ", ") {
				calls := 0
				w := httptest.NewRecorder()
				TransportOnly(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(204) }), ingressTestPort).ServeHTTP(w, ingressRequest(method, path, nil))
				if w.Code != http.StatusNoContent || calls != 1 {
					t.Fatalf("legacy route blocked: method=%s code=%d calls=%d", method, w.Code, calls)
				}
			}
		})
	}
}

func TestLocalIngressBoundsControlBodyBeforeAnyHandlerSideEffect(t *testing.T) {
	if ControlBodyLimit != 1<<20 {
		t.Fatalf("unexpected reviewed control body limit: %d", ControlBodyLimit)
	}
	validPrefixTooLarge := append([]byte(`{"approved":true}`), bytes.Repeat([]byte(" "), int(ControlBodyLimit))...)
	tests := []struct {
		name   string
		body   io.Reader
		length int64
		status int
	}{
		{"known_length", bytes.NewReader(validPrefixTooLarge), int64(len(validPrefixTooLarge)), http.StatusRequestEntityTooLarge},
		{"chunked_valid_prefix", bytes.NewReader(validPrefixTooLarge), -1, http.StatusRequestEntityTooLarge},
		{"declared_oversize_short_body", strings.NewReader(`{}`), ControlBodyLimit + 1, http.StatusRequestEntityTooLarge},
		{"read_error", ingressErrorReader{}, -1, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			r := ingressRequest(http.MethodPost, "/api/cctv/incoming-media", tt.body)
			r.ContentLength = tt.length
			w := httptest.NewRecorder()
			TransportOnly(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort).ServeHTTP(w, r)
			if w.Code != tt.status || calls != 0 {
				t.Fatalf("invalid bounded input reached handler: code=%d want=%d calls=%d", w.Code, tt.status, calls)
			}
		})
	}
	// A body at the boundary remains byte-for-byte available to the existing
	// decoder; the middleware must not consume and discard it.
	exact := append([]byte(`{}`), bytes.Repeat([]byte(" "), int(ControlBodyLimit)-2)...)
	r := ingressRequest(http.MethodPost, "/api/chat/send", bytes.NewReader(exact))
	w := httptest.NewRecorder()
	TransportOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	for _, path := range []string{"/api/send-file-upload", "/api/send-folder-upload", "/api/chat/receive-file", "/api/chat/cache-attachment", "/api/cctv/upload-recording", "/api/cctv/upload-snapshot"} {
		t.Run(path, func(t *testing.T) {
			body := &ingressObservedBody{Reader: strings.NewReader("bulk bytes")}
			r := ingressRequest(http.MethodPost, path, nil)
			r.Body = body
			r.ContentLength = ControlBodyLimit + 123
			w := httptest.NewRecorder()
			calls := 0
			TransportOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			TransportOnly(http.HandlerFunc(func(out http.ResponseWriter, _ *http.Request) {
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

type ingressObservedBody struct {
	io.Reader
	reads int
}

func (b *ingressObservedBody) Read(p []byte) (int, error) { b.reads++; return b.Reader.Read(p) }
func (*ingressObservedBody) Close() error                 { return nil }

type ingressErrorReader struct{}

func (ingressErrorReader) Read([]byte) (int, error) { return 0, errors.New("fixture read failure") }

func TestPolicyMatchesCapturedProductionRoutes(t *testing.T) {
	data, err := os.ReadFile("testdata/routes.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var captured map[string]string
	if json.Unmarshal(data, &captured) != nil || len(captured) != 116 {
		t.Fatal("route policy differs from the independently captured pre-extraction contract")
	}
	// Explicit reviewed desktop additions; do not regenerate the original fixture.
	captured["/api/send-folder-upload"] = http.MethodPost
	captured["/api/chat/transfer/cancel"] = http.MethodPost
	if !reflect.DeepEqual(apiMethods, captured) {
		t.Fatal("route policy differs from retained contract and reviewed Chat additions")
	}
	for path, methods := range captured {
		if Methods(path) != methods {
			t.Fatal("method projection changed", path)
		}
	}
}

type ingressOrderBody struct {
	io.Reader
	events *[]string
	reads  int
}

func (b *ingressOrderBody) Read(p []byte) (int, error) {
	if b.reads == 0 {
		*b.events = append(*b.events, "read")
	}
	b.reads++
	return b.Reader.Read(p)
}
func (b *ingressOrderBody) Close() error {
	*b.events = append(*b.events, "close")
	return nil
}

type ingressFixtureContextKey struct{}

func TestWrapPreservesAuthorizationBindingAndBodyOrder(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		body   string
		length int64
		code   int
		events []string
	}{
		{"valid", "{}", 2, http.StatusNoContent, []string{"authorize", "bind", "read", "close", "dispatch"}},
		{"declared overflow", "{}", 4097, http.StatusRequestEntityTooLarge, []string{"authorize", "bind"}},
		{"chunked overflow", strings.Repeat("x", 4097), -1, http.StatusRequestEntityTooLarge, []string{"authorize", "bind", "read", "close"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var events []string
			body := &ingressOrderBody{Reader: strings.NewReader(scenario.body), events: &events}
			r := ingressRequest(http.MethodPost, "/api/runtime/v1/command", nil)
			r.Body, r.ContentLength = body, scenario.length
			w := httptest.NewRecorder()
			Wrap(http.HandlerFunc(func(out http.ResponseWriter, request *http.Request) {
				events = append(events, "dispatch")
				if out != w || request.Context().Value(ingressFixtureContextKey{}) != "bound" {
					t.Fatal("binding or streaming writer identity was lost")
				}
				value, err := io.ReadAll(request.Body)
				if err != nil || string(value) != scenario.body {
					t.Fatal("accepted body changed")
				}
				out.WriteHeader(http.StatusNoContent)
			}), ingressTestPort, func(*http.Request) bool {
				events = append(events, "authorize")
				return true
			}, func(request *http.Request) *http.Request {
				events = append(events, "bind")
				return request.WithContext(context.WithValue(request.Context(), ingressFixtureContextKey{}, "bound"))
			}).ServeHTTP(w, r)
			if w.Code != scenario.code || !reflect.DeepEqual(events, scenario.events) {
				t.Fatal("ingress ordering changed", w.Code, events)
			}
		})
	}
}

func TestWrapRejectsBeforeBindingBodyAndDispatch(t *testing.T) {
	for _, scenario := range []struct {
		name string
		code int
	}{
		{"missing authority", http.StatusUnauthorized},
		{"denied", http.StatusUnauthorized},
		{"foreign host", http.StatusForbidden},
		{"wrong method", http.StatusMethodNotAllowed},
		{"unknown path", http.StatusNotFound},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var events []string
			body := &ingressOrderBody{Reader: strings.NewReader("{}"), events: &events}
			r := ingressRequest(http.MethodPost, "/api/chat/send", nil)
			r.Body, r.ContentLength = body, 2
			if scenario.name == "foreign host" {
				r.Host = "attacker.example:43880"
			}
			if scenario.name == "wrong method" {
				r.Method = http.MethodGet
			}
			if scenario.name == "unknown path" {
				r.URL.Path = "/api/not-a-resource"
			}
			authorizations, bindings, calls := 0, 0, 0
			var authorize func(*http.Request) bool
			if scenario.name != "missing authority" {
				authorize = func(*http.Request) bool { authorizations++; return false }
			}
			w := httptest.NewRecorder()
			Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort, authorize, func(request *http.Request) *http.Request {
				bindings++
				return request
			}).ServeHTTP(w, r)
			wantAuthorizations := 0
			if scenario.name == "denied" {
				wantAuthorizations = 1
			}
			if w.Code != scenario.code || authorizations != wantAuthorizations || bindings != 0 || calls != 0 || body.reads != 0 {
				t.Fatal("rejected input reached a later stage", w.Code, authorizations, bindings, calls, body.reads)
			}
		})
	}
}

func TestBootstrapAndAssetsBypassAuthorityAndBinding(t *testing.T) {
	for _, scenario := range []struct{ method, path string }{
		{http.MethodPost, "/api/local/session"}, {http.MethodGet, "/app.js"}, {http.MethodHead, "/"},
	} {
		t.Run(scenario.method+scenario.path, func(t *testing.T) {
			authorizations, bindings, calls := 0, 0, 0
			w := httptest.NewRecorder()
			Wrap(http.HandlerFunc(func(out http.ResponseWriter, _ *http.Request) {
				calls++
				out.WriteHeader(http.StatusNoContent)
			}), ingressTestPort, func(*http.Request) bool { authorizations++; return false }, func(request *http.Request) *http.Request {
				bindings++
				return request
			}).ServeHTTP(w, ingressRequest(scenario.method, scenario.path, strings.NewReader("{}")))
			if w.Code != http.StatusNoContent || authorizations != 0 || bindings != 0 || calls != 1 {
				t.Fatal("bootstrap/static compatibility bypass changed")
			}
		})
	}
}

func TestSpecialBodyLimitsRemainExact(t *testing.T) {
	for _, scenario := range []struct {
		path  string
		limit int
	}{{"/api/local/session", 1024}, {"/api/runtime/v1/command", 4096}} {
		for _, excess := range []int{0, 1} {
			t.Run(scenario.path+"/excess-"+strconv.Itoa(excess), func(t *testing.T) {
				input := strings.Repeat("x", scenario.limit+excess)
				r := ingressRequest(http.MethodPost, scenario.path, strings.NewReader(input))
				r.ContentLength = -1
				calls := 0
				w := httptest.NewRecorder()
				Wrap(http.HandlerFunc(func(out http.ResponseWriter, request *http.Request) {
					calls++
					body, err := io.ReadAll(request.Body)
					if err != nil || string(body) != input {
						t.Fatal("body at special boundary changed")
					}
					out.WriteHeader(http.StatusNoContent)
				}), ingressTestPort, func(*http.Request) bool { return true }, nil).ServeHTTP(w, r)
				if excess == 0 && (w.Code != http.StatusNoContent || calls != 1) || excess == 1 && (w.Code != http.StatusRequestEntityTooLarge || calls != 0) {
					t.Fatal("special body limit changed", w.Code, calls)
				}
			})
		}
	}
}

type ingressTimeoutError struct{}

func (ingressTimeoutError) Error() string   { return "fixture timeout" }
func (ingressTimeoutError) Timeout() bool   { return true }
func (ingressTimeoutError) Temporary() bool { return true }

type ingressTimeoutReader struct{}

func (ingressTimeoutReader) Read([]byte) (int, error) { return 0, ingressTimeoutError{} }

type ingressDeadlineWriter struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (w *ingressDeadlineWriter) SetReadDeadline(deadline time.Time) error {
	w.deadlines = append(w.deadlines, deadline)
	return nil
}

func TestReadFailureDeadlinesAndStaticErrors(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		reader io.Reader
		code   int
	}{{"read error", ingressErrorReader{}, http.StatusBadRequest}, {"timeout", ingressTimeoutReader{}, http.StatusRequestTimeout}} {
		t.Run(scenario.name, func(t *testing.T) {
			w := &ingressDeadlineWriter{ResponseRecorder: httptest.NewRecorder()}
			calls := 0
			before := time.Now()
			Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort, func(*http.Request) bool { return true }, nil).
				ServeHTTP(w, ingressRequest(http.MethodPost, "/api/chat/send", scenario.reader))
			if w.Code != scenario.code || calls != 0 || w.Header().Get("Connection") != "close" || strings.Contains(w.Body.String(), "fixture") || len(w.deadlines) != 3 {
				t.Fatal("failed body changed error/close/deadline behavior")
			}
			if w.deadlines[0].Before(before.Add(9*time.Second)) || w.deadlines[0].After(time.Now().Add(11*time.Second)) || w.deadlines[1].IsZero() || w.deadlines[2].IsZero() {
				t.Fatal("read budget or immediate rejected-body deadline changed")
			}
		})
	}
	t.Run("accepted deadline cleared", func(t *testing.T) {
		w := &ingressDeadlineWriter{ResponseRecorder: httptest.NewRecorder()}
		calls := 0
		Wrap(http.HandlerFunc(func(out http.ResponseWriter, _ *http.Request) {
			calls++
			out.WriteHeader(http.StatusNoContent)
		}), ingressTestPort, func(*http.Request) bool { return true }, nil).
			ServeHTTP(w, ingressRequest(http.MethodPost, "/api/chat/send", strings.NewReader("{}")))
		if w.Code != http.StatusNoContent || calls != 1 || len(w.deadlines) != 2 || w.deadlines[0].IsZero() || !w.deadlines[1].IsZero() {
			t.Fatal("accepted control body retained a read deadline")
		}
	})
}
