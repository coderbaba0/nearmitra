package ui

import (
	"net/http"

	"nearmitra-windows-app/internal/extensionhost"
	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/localapi"
)

func (hs *HTTPServer) extensionCenter() *extensions.Manager {
	hs.extensionCenterOnce.Do(func() {
		manager, err := extensionhost.New(hs.extensionCatalog)
		if err != nil {
			// Constructor validation and immutable metadata make this a programmer
			// error. Do not silently select the default catalog or another grant.
			panic("invalid local extension catalog")
		}
		hs.extensionManager = manager
	})
	return hs.extensionManager
}

func extensionJSON(w http.ResponseWriter, state extensions.State, err error) {
	localapi.ExtensionJSON(w, state, err)
}

func (hs *HTTPServer) handleExtensions(w http.ResponseWriter, r *http.Request) {
	localapi.HandleExtensions(w, r, hs.extensionCenter)
}
func (hs *HTTPServer) handleExtensionEnabled(w http.ResponseWriter, r *http.Request) {
	localapi.HandleExtensionEnabled(w, r, hs.extensionCenter)
}
func (hs *HTTPServer) handleExtensionMode(w http.ResponseWriter, r *http.Request) {
	localapi.HandleExtensionMode(w, r, hs.extensionCenter)
}
func (hs *HTTPServer) handleExtensionTest(w http.ResponseWriter, r *http.Request) {
	localapi.HandleExtensionTest(w, r, hs.extensionCenter)
}
