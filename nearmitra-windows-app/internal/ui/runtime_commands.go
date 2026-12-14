package ui

import (
	"net/http"

	"nearmitra-windows-app/internal/resource"
	"nearmitra-windows-app/internal/runtimecontrol"
)

// The fence remains lazy and unique to this HTTPServer. Parsing/dispatch now
// live in the backend; resource state and local authority keep their owners.
type runtimeCommandService = runtimecontrol.Fence

func (al *AppLauncher) ConfigureRuntimeCommands(stop func()) { al.httpServer.runtimeShutdown = stop }

func (hs *HTTPServer) commandService() *runtimeCommandService {
	hs.runtimeCommandOnce.Do(func() { hs.runtimeCommands = runtimecontrol.NewFence(nil) })
	return hs.runtimeCommands
}

func (hs *HTTPServer) handleRuntimeCommand(w http.ResponseWriter, r *http.Request) {
	mode := "desktop"
	if hs.resourceMode {
		mode = "headless"
	}
	// Every callback is lazy: invalid, unauthorized, cancelled and duplicate
	// commands cannot construct a manager, snapshot or a replacement authority.
	runtimecontrol.Handle(w, r, runtimecontrol.Ports{
		Mode:       mode,
		Authorized: func(r *http.Request) bool { return hs.localAuthority().authorized(r) },
		Detach:     func(r *http.Request) bool { return hs.localAuthority().detach(r) },
		Consume:    func(id string) string { return hs.commandService().Consume(id) },
		External:   func() runtimecontrol.External { return hs.extensionCenter().External() },
		Snapshot:   func() resource.ResourceWorkspace { return hs.resourceWorkspace().Snapshot() },
		Shutdown:   func() func() { return hs.runtimeShutdown },
	})
}
