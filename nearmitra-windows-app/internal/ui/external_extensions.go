package ui

import (
	"net/http"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/localapi"
)

func (hs *HTTPServer) handleExternalExtension(w http.ResponseWriter, r *http.Request) {
	localapi.External(w, r, func() *extensions.ExternalManager { return hs.extensionCenter().External() })
}
