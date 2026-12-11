package ui

import (
	"context"
	"errors"
	"net/http"
	"time"

	"nearmitra-windows-app/internal/audioipc"
	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/resource"
)

// ResourceHost is the optional per-user resource composition. Its state owners,
// stores and snapshot protocols are the existing ones; it creates no desktop,
// discovery, transfer, model, WAN, relay scheduler or native media owner.
type ResourceHost struct{ launcher *AppLauncher }

func NewResourceHost(catalog *extensions.LocalAdapterCatalog) (*ResourceHost, error) {
	hs, err := NewHTTPServerWithCatalog(nil, nil, nil, nil, nil, nil, nil, nil, nil, catalog)
	if err != nil {
		return nil, err
	}
	hs.resourceMode = true
	hs.extensionCenter() // local desired state/grants only; never a provider read
	hs.resourceWorkspace()
	return &ResourceHost{launcher: &AppLauncher{httpServer: hs}}, nil
}

func (h *ResourceHost) SetShutdownRequest(fn func()) { h.launcher.httpServer.runtimeShutdown = fn }

func (h *ResourceHost) Run(ctx context.Context) (runErr error) {
	if ctx == nil {
		return errors.New("resource runtime requires a context")
	}
	host, err := h.launcher.startLocalServices(ctx)
	if host != nil {
		defer func() {
			stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if closeErr := host.Shutdown(stopCtx); closeErr != nil {
				runErr = errors.Join(runErr, closeErr)
			}
		}()
	}
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-h.launcher.httpServer.localHTTPRun().serveDone:
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errLocalHTTPStopped
	}
}

func (hs *HTTPServer) audioObservation() audioipc.Snapshot {
	if hs.resourceMode {
		return audioipc.Snapshot{Version: 1, Reason: "WASAPI capture is not hosted by the resource-only runtime."}
	}
	return hs.audioState.Snapshot()
}

func (hs *HTTPServer) resourceOnlyPorts() resource.WorkspacePorts {
	return resource.WorkspacePorts{
		Peers: func() resource.PeerSnapshot { return nil },
		Phone: func(context.Context, string) resource.PhoneBatteryCompletion { return nil },
		Local: func(context.Context) resource.LocalOllamaObservation {
			return resource.LocalOllamaObservation{OperationID: resource.LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Status: "unknown", Reason: "Model metadata is not checked by this resource-only runtime."}
		},
		Audio: hs.audioObservation,
		Scale: func() resource.ScaleResource {
			return resource.ScaleResource{OperationID: resource.ScaleReadWeightID, Owner: "gateway", Consumer: "windows", Provider: "http_gateway", Readiness: "unknown", FreshForSeconds: 60,
				LatestAttempt: resource.ScaleAttempt{Status: "unavailable", Reason: "Scale provider is not hosted here; gateway configuration has not been inspected."}}
		},
		Extensions: hs.extensionCenter(),
	}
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
