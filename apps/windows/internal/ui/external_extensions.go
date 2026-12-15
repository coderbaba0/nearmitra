package ui

import (
	"net/http"

	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/localapi"
)

func (hs *HTTPServer) handleExternalExtension(w http.ResponseWriter, r *http.Request) {
	localapi.External(w, r, func() *extensions.ExternalManager { return hs.extensionCenter().External() })
}
