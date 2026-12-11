package ui

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/runtimeapi"
)

// The command owner holds only a bounded one-minute duplicate fence. Resource
// state, target binding, grants and actual reads remain in their existing owners.
type runtimeCommandService struct {
	mu   sync.Mutex
	used map[string]time.Time
	now  func() time.Time
}

func (al *AppLauncher) ConfigureRuntimeCommands(stop func()) { al.httpServer.runtimeShutdown = stop }

func (hs *HTTPServer) commandService() *runtimeCommandService {
	hs.runtimeCommandOnce.Do(func() { hs.runtimeCommands = &runtimeCommandService{used: make(map[string]time.Time), now: time.Now} })
	return hs.runtimeCommands
}

func (c *runtimeCommandService) consume(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for id, until := range c.used {
		if !now.Before(until) {
			delete(c.used, id)
		}
	}
	if _, exists := c.used[id]; exists {
		return "duplicate_request"
	}
	if len(c.used) >= 64 {
		return "busy"
	}
	c.used[id] = now.Add(time.Minute)
	return ""
}

func (hs *HTTPServer) handleRuntimeCommand(w http.ResponseWriter, r *http.Request) {
	mode := "desktop"
	if hs.resourceMode {
		mode = "headless"
	}
	reply := runtimeapi.Response{Version: 1, Mode: mode, Status: "invalid_request", Reason: runtimeapi.ErrRequest.Error()}
	write := func(code int) {
		data, err := json.Marshal(reply)
		if err != nil || len(data) > runtimeapi.ResponseLimit {
			code = http.StatusServiceUnavailable
			data, _ = json.Marshal(runtimeapi.Response{Version: 1, RequestID: reply.RequestID, Mode: mode, Status: "unavailable", Reason: "The bounded local command response could not be produced; no fresh success is claimed."})
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_, _ = w.Write(data)
	}
	if r.Method != http.MethodPost || r.URL.Path != runtimeapi.CommandPath || r.URL.RawPath != "" || r.URL.RawQuery != "" || r.URL.ForceQuery {
		write(400)
		return
	}
	if !hs.localAuthority().authorized(r) {
		reply.Status, reply.Reason = "unauthorized", "An authenticated local runtime session is required."
		write(401)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, runtimeapi.RequestLimit))
	if err != nil {
		write(400)
		return
	}
	request, err := runtimeapi.DecodeRequest(data)
	if err != nil {
		write(400)
		return
	}
	reply.RequestID = request.RequestID
	if r.Context().Err() != nil {
		return
	}
	if request.Operation == "detach" {
		if !hs.localAuthority().detach(r) {
			reply.Status, reply.Reason = "unauthorized", "The caller's command session could not be detached."
			write(401)
			return
		}
		reply.Status, reply.Reason = "detached", "Only this caller's local command session was detached."
		write(200)
		return
	}
	if runtimeapi.Mutating(request.Operation) {
		if status := hs.commandService().consume(request.RequestID); status != "" {
			reply.Status, reply.Reason = status, "This command was already attempted or the bounded command window is full; no automatic retry was sent."
			write(409)
			return
		}
	}
	manager := hs.extensionCenter().External()
	code := 200
	var commandErr error
	switch request.Operation {
	case "status", "read_cached":
		view := hs.resourceWorkspace().Snapshot()
		reply.Workspace = &view
		if selection, err := manager.Selection(); err == nil {
			reply.Selection = &selection
		}
		reply.Status, reply.Reason = "ok", "Saved observations only; source readiness and permissions remain separate."
	case "read_selected":
		state, err := manager.ReadSelected(r.Context(), *request.Selection)
		commandErr = err
		if err == nil && state.LastCheck.Status == "success" && !state.Stale && state.LastObservation != nil {
			reply.Status, reply.Reason = "observed", "Authenticated adapter observation accepted; source provenance and original observation time are retained."
			reply.Observation = state.LastObservation
		} else if err == nil {
			reply.Status, reply.Reason = "unavailable", "No new valid observation was accepted; any saved history remains stale."
		}
		view := hs.resourceWorkspace().Snapshot()
		reply.Workspace = &view
	case "revoke_selected":
		_, err := manager.RemoveSelected(r.Context(), *request.Selection)
		commandErr = err
		view := hs.resourceWorkspace().Snapshot()
		reply.Workspace = &view // Local disable may have succeeded even if persistence failed.
		if err == nil {
			// Remove returns the latest shared snapshot after remote I/O. Another
			// explicit pairing can already own it; never relabel its check as the
			// outcome of this caller's selected removal.
			reply.Status, reply.Reason = "revoked_local", "The selected local access was removed. This acknowledgment does not establish remote revocation or completed cleanup."
		}
	case "shutdown":
		if hs.runtimeShutdown == nil {
			reply.Status, reply.Reason = "unavailable", "This host has no root shutdown request interface."
			code = 503
			break
		}
		reply.Status, reply.Reason = "shutdown_requested", "Root cancellation requested; this acknowledgment does not establish completed provider cleanup."
		write(200)
		_ = http.NewResponseController(w).Flush()
		hs.runtimeShutdown()
		return
	}
	if commandErr != nil {
		code = 409
		switch {
		case errors.Is(commandErr, extensions.ErrSelectionChanged):
			reply.Status, reply.Reason = "selection_changed", "The selected identity or pairing generation changed; select it again before another explicit action."
		case errors.Is(commandErr, extensions.ErrReadApprovalRequired):
			reply.Status, reply.Reason = "approval_required", "This operation requires the existing explicit approval flow; no fresh read was sent."
		case errors.Is(commandErr, extensions.ErrDisabled):
			reply.Status, reply.Reason = "denied", "Access is disabled or not granted; no fresh read was sent."
		case errors.Is(commandErr, extensions.ErrBusy):
			reply.Status, reply.Reason = "busy", "An existing operation still owns this resource."
		case errors.Is(commandErr, context.Canceled), errors.Is(commandErr, context.DeadlineExceeded):
			reply.Status, reply.Reason = "unknown", "The command was cancelled or timed out; its completion was not established."
		default:
			reply.Status, reply.Reason = "failed", "The requested operation did not succeed; no fresh result is claimed."
		}
	}
	write(code)
}
