// Package localingress preserves the existing loopback HTTP transport guards.
// Session authorization and operation authority remain with the supplied owners.
package localingress

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const ControlBodyLimit int64 = 1 << 20

// Reject closes untrusted input without waiting for the normal keep-alive drain.
func Reject(w http.ResponseWriter, message string, code int) {
	// A rejected body is not trustworthy. Do not let net/http's normal
	// keep-alive drain wait for more attacker-controlled bytes after rejection.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now())
	w.Header().Set("Connection", "close")
	http.Error(w, message, code)
}

// Wrap guards the protected API with the host's existing authorization and
// request binding. Missing authorization fails closed; bootstrap/static paths
// retain their existing exemptions. The optional binder creates no authority here.
func Wrap(next http.Handler, port int, authorized func(*http.Request) bool, bindAuthorizedRequest func(*http.Request) *http.Request) http.Handler {
	return wrap(next, port, authorized, bindAuthorizedRequest, false)
}

// TransportOnly is the explicit compatibility helper for transport-only tests.
// It does not establish local-user authentication or grant operation authority.
func TransportOnly(next http.Handler, port int) http.Handler {
	return wrap(next, port, nil, nil, true)
}

func wrap(next http.Handler, port int, authorized func(*http.Request) bool, bindAuthorizedRequest func(*http.Request) *http.Request, transportOnly bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		// This listener is never behind a proxy. Forwarding claims must not
		// change its route, origin, caller or authority interpretation.
		for _, name := range []string{"Forwarded", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Forwarded-For"} {
			if len(r.Header.Values(name)) != 0 {
				Reject(w, "Local proxy headers are unsupported", http.StatusForbidden)
				return
			}
		}
		peer, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(peer)
		expectedPort := strconv.Itoa(port)
		if err != nil || ip == nil || !ip.IsLoopback() ||
			(r.Host != "127.0.0.1:"+expectedPort && !strings.EqualFold(r.Host, "localhost:"+expectedPort)) ||
			r.URL.IsAbs() || r.URL.User != nil {
			Reject(w, "Use the local NearMitra address", http.StatusForbidden)
			return
		}
		origins := r.Header.Values("Origin")
		if len(origins) > 0 {
			u, parseErr := url.Parse(origins[0])
			if len(origins) != 1 || parseErr != nil || u.Scheme != "http" ||
				!strings.EqualFold(u.Host, r.Host) || u.Opaque != "" || u.User != nil ||
				u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery ||
				!strings.EqualFold(origins[0], "http://"+r.Host) {
				Reject(w, "Use the same-origin NearMitra interface", http.StatusForbidden)
				return
			}
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			Reject(w, "Cross-site local requests are unsupported", http.StatusForbidden)
			return
		}
		methods := "GET, HEAD"
		api := strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api"
		if api {
			methods = Methods(r.URL.Path)
			if methods == "" || r.URL.RawPath != "" {
				Reject(w, "Unknown local API route", http.StatusNotFound)
				return
			}
		}
		allowed := false
		for _, method := range strings.Split(methods, ", ") {
			allowed = allowed || r.Method == method
		}
		if !allowed {
			w.Header().Set("Allow", methods)
			Reject(w, "Unsupported local request method", http.StatusMethodNotAllowed)
			return
		}
		if api && r.URL.Path != "/api/local/session" && !transportOnly {
			if authorized == nil || !authorized(r) {
				Reject(w, "Local session required; reopen from the trusted NearMitra launcher", http.StatusUnauthorized)
				return
			}
			if bindAuthorizedRequest != nil {
				r = bindAuthorizedRequest(r)
			}
		}
		if !bulkBody(r.URL.Path) && r.Body != nil {
			limit := ControlBodyLimit
			if r.URL.Path == "/api/local/session" {
				limit = 1024
			}
			if r.URL.Path == "/api/runtime/v1/command" {
				limit = 4096
			}
			if r.ContentLength > limit {
				Reject(w, "Local control request exceeds its size limit", http.StatusRequestEntityTooLarge)
				return
			}
			// Read control input before dispatch, including chunked requests and
			// trailing bytes after a valid JSON prefix. MaxBytesReader alone
			// cannot prevent a handler from acting on a short valid prefix.
			controller := http.NewResponseController(w)
			_ = controller.SetReadDeadline(time.Now().Add(10 * time.Second))
			// Inform net/http when the limit is hit so its existing graceful-close
			// path can deliver the rejection before closing unread chunked input.
			body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
			var limitErr *http.MaxBytesError
			oversize := errors.As(readErr, &limitErr)
			if readErr != nil {
				_ = controller.SetReadDeadline(time.Now())
			}
			_ = r.Body.Close()
			if oversize {
				Reject(w, "Local control request exceeds its size limit", http.StatusRequestEntityTooLarge)
				return
			}
			if readErr != nil {
				code := http.StatusBadRequest
				if e, ok := readErr.(net.Error); ok && e.Timeout() {
					code = http.StatusRequestTimeout
				}
				Reject(w, "Local control request could not be read", code)
				return
			}
			_ = controller.SetReadDeadline(time.Time{})
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		next.ServeHTTP(w, r)
	})
}
