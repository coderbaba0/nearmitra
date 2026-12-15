package ui

import (
	"net/http"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/resourcehost"
)

// ResourceHost preserves the existing internal constructor for callers. Actual
// resource-only composition no longer constructs an HTTPServer or AppLauncher.
type ResourceHost = resourcehost.Host

func NewResourceHost(catalog *extensions.LocalAdapterCatalog) (*ResourceHost, error) {
	return resourcehost.New(catalog)
}

func (hs *HTTPServer) audioObservation() audioipc.Snapshot {
	if hs.resourceMode {
		return resourcehost.UnhostedAudio()
	}
	return hs.audioState.Snapshot()
}

func (hs *HTTPServer) resourceOnlyPorts() resource.WorkspacePorts {
	return resourcehost.WorkspacePorts(hs.extensionCenter())
}

func (hs *HTTPServer) resourceOnlyRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/local/session", hs.handleLocalSession)
	mux.HandleFunc("/api/runtime/v1/command", hs.handleRuntimeCommand)
	mux.HandleFunc("/api/resources/workspace", hs.handleResourceWorkspace)
	mux.HandleFunc("/api/extensions", hs.handleExtensions)
	mux.HandleFunc("/api/extensions/external", hs.handleExternalExtension)
	// Pairing still requires the existing explicit fingerprint/one-time secret.
	// Do not expose the legacy unbound test/read/remove dispatch in this mode.
	mux.HandleFunc("/api/extensions/external/pair", hs.handleExternalExtension)
	mux.HandleFunc("/api/extensions/enabled", hs.handleExtensionEnabled)
	mux.HandleFunc("/api/extensions/mode", hs.handleExtensionMode)
	mux.HandleFunc("/api/extensions/test", hs.handleExtensionTest)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		rejectLocalIngress(w, "NearMitra resource-only runtime: use the local runtime CLI or MCP. Desktop/media operations are unavailable in this mode.", http.StatusServiceUnavailable)
	})
	return mux
}
