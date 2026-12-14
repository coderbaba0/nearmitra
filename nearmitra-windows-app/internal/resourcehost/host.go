// Package resourcehost composes the per-user Windows resource-only runtime.
// It has no UI, discovery, model, transfer, scheduler or native-media dependency.
package resourcehost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"nearmitra-windows-app/internal/audioipc"
	"nearmitra-windows-app/internal/extensionhost"
	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/localapi"
	"nearmitra-windows-app/internal/localauthority"
	"nearmitra-windows-app/internal/localingress"
	"nearmitra-windows-app/internal/localserver"
	"nearmitra-windows-app/internal/resource"
	"nearmitra-windows-app/internal/runtimecontrol"
	"nearmitra-windows-app/internal/runtimehost"
)

const localPort = 43880

// These compiled bindings retain the existing listener implementations and ACLs.
// Tests inject only synthetic listeners; no public listener/profile API is added.
type bindings struct {
	listen    func() (net.Listener, error)
	bootstrap func(context.Context, func() audioipc.UIBootstrap) (io.Closer, error)
	audio     func(context.Context, func() audioipc.Snapshot) (io.Closer, error)
	workspace func(context.Context, func() any) (io.Closer, error)
	replay    func(context.Context, func() audioipc.ReplaySnapshot) (io.Closer, error)
}

type Host struct {
	port          int
	manager       *extensions.Manager
	workspace     *resource.Workspace
	replay        audioipc.ReplayState
	authorityOnce sync.Once
	authority     *localauthority.Authority
	commandsOnce  sync.Once
	commands      *runtimecontrol.Fence
	httpMu        sync.Mutex
	httpRun       *localserver.Run
	shutdownMu    sync.RWMutex
	shutdown      func()
	bindings      bindings
}

// New validates the local catalog before opening the existing preference/access
// stores. It creates no listener, active session, provider request or desktop.
func New(catalog *extensions.LocalAdapterCatalog) (*Host, error) {
	manager, err := extensionhost.New(catalog)
	if err != nil {
		return nil, err
	}
	return newHost(manager, localPort), nil
}

func newHost(manager *extensions.Manager, port int) *Host {
	h := &Host{port: port, manager: manager}
	h.workspace = resource.NewWorkspace(WorkspacePorts(manager))
	h.bindings = bindings{
		listen: func() (net.Listener, error) { return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)) },
		bootstrap: func(ctx context.Context, snapshot func() audioipc.UIBootstrap) (io.Closer, error) {
			return audioipc.ListenUIBootstrapContext(ctx, snapshot)
		},
		audio: func(ctx context.Context, snapshot func() audioipc.Snapshot) (io.Closer, error) {
			return audioipc.ListenContext(ctx, snapshot)
		},
		workspace: func(ctx context.Context, snapshot func() any) (io.Closer, error) {
			return audioipc.ListenResourceWorkspaceContext(ctx, snapshot)
		},
		replay: func(ctx context.Context, snapshot func() audioipc.ReplaySnapshot) (io.Closer, error) {
			return audioipc.ListenReplayResultContext(ctx, snapshot)
		},
	}
	return h
}

// WorkspacePorts also serves the legacy resource-only facade. The callbacks
// truthfully describe unhosted providers and never query a device or model.
func WorkspacePorts(manager *extensions.Manager) resource.WorkspacePorts {
	return resource.WorkspacePorts{
		Peers: func() resource.PeerSnapshot { return nil },
		Phone: func(context.Context, string) resource.PhoneBatteryCompletion { return nil },
		Local: func(context.Context) resource.LocalOllamaObservation {
			return resource.LocalOllamaObservation{OperationID: resource.LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Status: "unknown", Reason: "Model metadata is not checked by this resource-only runtime."}
		},
		Audio: UnhostedAudio,
		Scale: func() resource.ScaleResource {
			return resource.ScaleResource{OperationID: resource.ScaleReadWeightID, Owner: "gateway", Consumer: "windows", Provider: "http_gateway", Readiness: "unknown", FreshForSeconds: 60,
				LatestAttempt: resource.ScaleAttempt{Status: "unavailable", Reason: "Scale provider is not hosted here; gateway configuration has not been inspected."}}
		},
		Extensions: manager,
	}
}

func UnhostedAudio() audioipc.Snapshot {
	return audioipc.Snapshot{Version: 1, Reason: "WASAPI capture is not hosted by the resource-only runtime."}
}

func (h *Host) localAuthority() *localauthority.Authority {
	h.authorityOnce.Do(func() { h.authority = localauthority.New(h.port) })
	return h.authority
}

func (h *Host) SetShutdownRequest(fn func()) {
	h.shutdownMu.Lock()
	defer h.shutdownMu.Unlock()
	h.shutdown = fn
}

func (h *Host) command(w http.ResponseWriter, r *http.Request) {
	runtimecontrol.Handle(w, r, runtimecontrol.Ports{
		Mode: "headless", Authorized: func(r *http.Request) bool { return h.localAuthority().Authorized(r) },
		Detach: func(r *http.Request) bool { return h.localAuthority().Detach(r) },
		Consume: func(id string) string {
			h.commandsOnce.Do(func() { h.commands = runtimecontrol.NewFence(nil) })
			return h.commands.Consume(id)
		},
		External: func() runtimecontrol.External { return h.manager.External() },
		Snapshot: h.workspace.Snapshot,
		Shutdown: func() func() { h.shutdownMu.RLock(); defer h.shutdownMu.RUnlock(); return h.shutdown },
	})
}

func (h *Host) routes() *http.ServeMux {
	mux := http.NewServeMux()
	manager := func() *extensions.Manager { return h.manager }
	external := func() *extensions.ExternalManager { return h.manager.External() }
	mux.HandleFunc("/api/local/session", func(w http.ResponseWriter, r *http.Request) { localapi.HandleSession(w, r, h.localAuthority) })
	mux.HandleFunc("/api/runtime/v1/command", h.command)
	mux.HandleFunc("/api/resources/workspace", func(w http.ResponseWriter, r *http.Request) {
		localapi.Workspace(w, r, func() *resource.Workspace { return h.workspace })
	})
	mux.HandleFunc("/api/extensions", func(w http.ResponseWriter, r *http.Request) { localapi.HandleExtensions(w, r, manager) })
	mux.HandleFunc("/api/extensions/external", func(w http.ResponseWriter, r *http.Request) { localapi.External(w, r, external) })
	mux.HandleFunc("/api/extensions/external/pair", func(w http.ResponseWriter, r *http.Request) { localapi.External(w, r, external) })
	mux.HandleFunc("/api/extensions/enabled", func(w http.ResponseWriter, r *http.Request) { localapi.HandleExtensionEnabled(w, r, manager) })
	mux.HandleFunc("/api/extensions/mode", func(w http.ResponseWriter, r *http.Request) { localapi.HandleExtensionMode(w, r, manager) })
	mux.HandleFunc("/api/extensions/test", func(w http.ResponseWriter, r *http.Request) { localapi.HandleExtensionTest(w, r, manager) })
	// The global ingress method table still precedes this SAME503fallback. Legacy
	// unbound external read/test/remove and all media/desktop paths stay absent.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		localingress.Reject(w, "NearMitra resource-only runtime: use the local runtime CLI or MCP. Desktop/media operations are unavailable in this mode.", http.StatusServiceUnavailable)
	})
	return mux
}

func (h *Host) localHTTPServer() *http.Server {
	return &http.Server{
		// No permitted headless handler consumes the desktop media-principal key.
		// Auth/grants remain the existing Authority and selected ExternalManager.
		Handler:           localingress.Wrap(h.routes(), h.port, h.localAuthority().Authorized, nil),
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: http.DefaultMaxHeaderBytes,
	}
}

func (h *Host) startHTTP(ctx context.Context) (*localserver.Run, error) {
	if ctx == nil {
		return nil, errors.New("local HTTP startup requires a context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	run, err := localserver.New(ctx, localserver.Config{Server: h.localHTTPServer(), Listen: h.bindings.listen, Port: h.port, Retry: 300 * time.Millisecond, Reject: localingress.Reject})
	if err != nil {
		return nil, err
	}
	h.httpMu.Lock()
	if h.httpRun != nil {
		h.httpMu.Unlock()
		run.RequestStop()
		return nil, localserver.ErrStarted
	}
	h.httpRun = run
	h.httpMu.Unlock()
	if err := run.Start(); err != nil {
		return run, err
	}
	return run, nil
}

type closer func() error

func (fn closer) Close() error { return fn() }

func (h *Host) startServices(ctx context.Context) (*runtimehost.Host, error) {
	optional := func(name string, fn func(context.Context) (io.Closer, error)) runtimehost.Stage {
		return runtimehost.Stage{Start: fn, Optional: true, OnUnavailable: func() { log.Printf("[Launcher] Optional %s IPC unavailable.", name) }}
	}
	return runtimehost.Start(ctx, []runtimehost.Stage{
		{Start: func(ctx context.Context) (io.Closer, error) {
			run, err := h.startHTTP(ctx)
			if run == nil {
				return nil, err
			}
			return closer(func() error { return run.Shutdown(context.Background()) }), err
		}},
		{Start: func(ctx context.Context) (io.Closer, error) {
			return h.bindings.bootstrap(ctx, func() audioipc.UIBootstrap {
				if ctx.Err() != nil {
					return audioipc.UIBootstrap{Version: 1, Reason: "Local runtime is stopping."}
				}
				return localapi.Bootstrap(h.localAuthority())
			})
		}},
		optional("audio", func(ctx context.Context) (io.Closer, error) {
			return h.bindings.audio(ctx, func() audioipc.Snapshot {
				if ctx.Err() != nil {
					return audioipc.Snapshot{Version: 1, Reason: "Local runtime is stopping."}
				}
				return UnhostedAudio()
			})
		}),
		optional("workspace", func(ctx context.Context) (io.Closer, error) {
			return h.bindings.workspace(ctx, func() any {
				if ctx.Err() != nil {
					return resource.ResourceWorkspace{Version: 1, Reason: "Local runtime is stopping."}
				}
				return h.workspace.Snapshot()
			})
		}),
		optional("replay", func(ctx context.Context) (io.Closer, error) {
			return h.bindings.replay(ctx, func() audioipc.ReplaySnapshot {
				if ctx.Err() != nil {
					return audioipc.ReplaySnapshot{Version: 1, Status: "desktop_unavailable", Reason: "Local runtime is stopping."}
				}
				return h.replay.Snapshot()
			})
		}),
	})
}

func (h *Host) Run(ctx context.Context) (runErr error) {
	if ctx == nil {
		return errors.New("resource runtime requires a context")
	}
	host, err := h.startServices(ctx)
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
	h.httpMu.Lock()
	run := h.httpRun
	h.httpMu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-run.ServeDone():
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return localserver.ErrStopped
	}
}
