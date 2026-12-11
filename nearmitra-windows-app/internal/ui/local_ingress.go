package ui

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const localControlBodyLimit int64 = 1 << 20

// Explicit compatibility inventory. GET is NOT a statement of read-only
// semantics: legacy scan/picker/open/scale/poll routes have side effects.
// These constraints are defense in depth, not local-user authentication.
var localAPIMethods = func() map[string]string {
	m := make(map[string]string)
	groups := map[string]string{
		"GET": `
/api/audio/devices /api/resources/workspace /api/extensions
/api/extensions/external /api/extensions/nearby /api/agents/settings
/api/state /api/discovery/rescan /api/lan/scan /api/send-file /api/send-folder
/api/chat/folder-archive /api/chat/forward-file /api/open-recordings /api/cctv/poll-signals
/api/ai/get-config /api/ai/selected-sharing /api/ai/analytics
/api/iot/reprobe /api/iot/sensors/poll /api/iot/poll
/api/open-save-dir /api/open-file /api/recents/files /api/recents/show-in-folder
/api/wan/state /api/wan/session/get /api/wan/session/incoming`,
		"GET, POST": `
/api/audio/activity-workflow /api/streaming/security /api/iot/config
/api/iot/scale /api/iot/hardware-scan /api/settings/autostart
/api/settings/notifications`,
		"GET, POST, DELETE": `/api/iot/schedule`,
		"POST": `
/api/local/session /api/runtime/v1/command
/api/audio/loopback /api/resources/select /api/resources/check
/api/resources/replay-result /api/extensions/nearby/find
/api/extensions/external/pair /api/extensions/external/test
/api/extensions/external/read /api/extensions/external/remove
/api/extensions/enabled /api/extensions/mode /api/extensions/test
/api/agents/pick-mcp /api/agents/test-mcp /api/agents/context /api/agents/ask
/api/agents/job-read/prepare /api/agents/job-read/cancel /api/agents/job-read/execute
/api/resources/scale/read /api/manual-pair /api/profile/update /api/profile/reset
/api/send-file-upload /api/chat/send /api/chat/receive-file
/api/chat/cache-attachment /api/chat/react /api/chat/forward
/api/chat/typing /api/chat/clear /api/cctv/filter
/api/cctv/box-crossing /api/cctv/record /api/cctv/upload-recording
/api/cctv/upload-snapshot /api/cctv/snapshot /api/cctv/remote-ctrl
/api/cctv/signal /api/cctv/incoming-media /api/streaming/trust-device
/api/call/invite /api/call/answer /api/call/decline /api/call/end
/api/voice/end /api/voice/mute /api/voice/ptt /api/ai/set-model
/api/ai/set-config /api/ai/query /api/ai/nearby-query /api/ai/share-toggle
/api/ai/peer-permission /api/iot/audio-cast /api/iot/sensors/trigger
/api/iot/remote-mic /api/iot/remote-cam /api/iot/nfc-read
/api/iot/print-gatepass /api/iot/toggle /api/iot/print /api/iot/scan
/api/logs/clear /api/set-theme /api/wan/toggle /api/wan/mode
/api/wan/pair-code/generate /api/wan/pair-code/cancel /api/wan/pair-code/claim
/api/wan/request/send /api/wan/request/respond /api/wan/trusted/remove
/api/wan/session/create /api/wan/session/accept /api/wan/session/candidate
/api/wan/session/delete`,
	}
	for methods, paths := range groups {
		for _, path := range strings.Fields(paths) {
			if _, exists := m[path]; exists {
				panic("duplicate local API policy: " + path)
			}
			m[path] = methods
		}
	}
	// Existing unsupported raw-audio route is a GET; it still returns 501.
	m["/api/iot/live-audio-stream"] = http.MethodGet
	return m
}()

func localRouteMethods(path string) string { return localAPIMethods[path] }

func localBulkBody(path string) bool {
	switch path {
	case "/api/send-file-upload", "/api/chat/receive-file", "/api/chat/cache-attachment",
		"/api/cctv/upload-recording", "/api/cctv/upload-snapshot":
		return true
	}
	return false
}

func rejectLocalIngress(w http.ResponseWriter, message string, code int) {
	// A rejected body is not trustworthy. Do not let net/http's normal
	// keep-alive drain wait for more attacker-controlled bytes after rejection.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now())
	w.Header().Set("Connection", "close")
	http.Error(w, message, code)
}

func localIngress(next http.Handler, port int) http.Handler {
	return localIngressWithAuthority(next, port, nil)
}

func localIngressWithAuthority(next http.Handler, port int, authorized func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		// This listener is never behind a proxy. Forwarding claims must not
		// change its route, origin, caller or authority interpretation.
		for _, name := range []string{"Forwarded", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Forwarded-For"} {
			if len(r.Header.Values(name)) != 0 {
				rejectLocalIngress(w, "Local proxy headers are unsupported", http.StatusForbidden)
				return
			}
		}
		peer, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(peer)
		expectedPort := strconv.Itoa(port)
		if err != nil || ip == nil || !ip.IsLoopback() ||
			(r.Host != "127.0.0.1:"+expectedPort && !strings.EqualFold(r.Host, "localhost:"+expectedPort)) ||
			r.URL.IsAbs() || r.URL.User != nil {
			rejectLocalIngress(w, "Use the local NearMitra address", http.StatusForbidden)
			return
		}
		origins := r.Header.Values("Origin")
		if len(origins) > 0 {
			u, parseErr := url.Parse(origins[0])
			if len(origins) != 1 || parseErr != nil || u.Scheme != "http" ||
				!strings.EqualFold(u.Host, r.Host) || u.Opaque != "" || u.User != nil ||
				u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery ||
				!strings.EqualFold(origins[0], "http://"+r.Host) {
				rejectLocalIngress(w, "Use the same-origin NearMitra interface", http.StatusForbidden)
				return
			}
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			rejectLocalIngress(w, "Cross-site local requests are unsupported", http.StatusForbidden)
			return
		}
		methods := "GET, HEAD"
		api := strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api"
		if api {
			methods = localRouteMethods(r.URL.Path)
			if methods == "" || r.URL.RawPath != "" {
				rejectLocalIngress(w, "Unknown local API route", http.StatusNotFound)
				return
			}
		}
		allowed := false
		for _, method := range strings.Split(methods, ", ") {
			allowed = allowed || r.Method == method
		}
		if !allowed {
			w.Header().Set("Allow", methods)
			rejectLocalIngress(w, "Unsupported local request method", http.StatusMethodNotAllowed)
			return
		}
		if api && authorized != nil && r.URL.Path != "/api/local/session" && !authorized(r) {
			rejectLocalIngress(w, "Local session required; reopen from the trusted NearMitra launcher", http.StatusUnauthorized)
			return
		}
		if api && authorized != nil && r.URL.Path != "/api/local/session" {
			r = withLocalOperationAuthority(r)
		}
		if !localBulkBody(r.URL.Path) && r.Body != nil {
			limit := localControlBodyLimit
			if r.URL.Path == "/api/local/session" {
				limit = 1024
			}
			if r.URL.Path == localRuntimeCommandPath {
				limit = 4096
			}
			if r.ContentLength > limit {
				rejectLocalIngress(w, "Local control request exceeds its size limit", http.StatusRequestEntityTooLarge)
				return
			}
			// Read control input before dispatch, including chunked requests and
			// trailing bytes after a valid JSON prefix. MaxBytesReader alone
			// cannot prevent a handler from acting on a short valid prefix.
			controller := http.NewResponseController(w)
			_ = controller.SetReadDeadline(time.Now().Add(10 * time.Second))
			body, readErr := io.ReadAll(io.LimitReader(r.Body, limit+1))
			if int64(len(body)) > limit || readErr != nil {
				_ = controller.SetReadDeadline(time.Now())
			}
			_ = r.Body.Close()
			if int64(len(body)) > limit {
				rejectLocalIngress(w, "Local control request exceeds its size limit", http.StatusRequestEntityTooLarge)
				return
			}
			if readErr != nil {
				code := http.StatusBadRequest
				if e, ok := readErr.(net.Error); ok && e.Timeout() {
					code = http.StatusRequestTimeout
				}
				rejectLocalIngress(w, "Local control request could not be read", code)
				return
			}
			_ = controller.SetReadDeadline(time.Time{})
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		next.ServeHTTP(w, r)
	})
}

func (hs *HTTPServer) localHTTPServer() *http.Server {
	return &http.Server{
		Handler:           localIngressWithAuthority(hs.routes(), hs.port, hs.localAuthority().authorized),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    http.DefaultMaxHeaderBytes,
		// No global body/write timeout: existing uploads, phone approvals and
		// WASAPI responses can be long-lived. Bulk quotas remain R15 work.
	}
}
