package ui

import (
	"net/http"
	"time"

	"nearmitra-windows-app/internal/localingress"
)

const localControlBodyLimit = localingress.ControlBodyLimit

func localRouteMethods(path string) string { return localingress.Methods(path) }

func rejectLocalIngress(w http.ResponseWriter, message string, code int) {
	localingress.Reject(w, message, code)
}

// Production always supplies the existing authority. Missing authority fails
// closed; transport-only compatibility helpers are not part of UI composition.
func localIngressWithAuthority(next http.Handler, port int, authorized func(*http.Request) bool) http.Handler {
	return localingress.Wrap(next, port, authorized, withLocalOperationAuthority)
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
