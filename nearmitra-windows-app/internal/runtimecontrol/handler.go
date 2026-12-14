// Package runtimecontrol executes the existing local runtime command contract
// against injected authoritative owners. It creates no authority or providers.
package runtimecontrol

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/resource"
	"nearmitra-windows-app/internal/runtimeapi"
)

// External is the existing selected-operation interface. Its implementation
// retains identity, grant, approval, cancellation and observation ownership.
type External interface {
	Selection() (extensions.ExternalSelection, error)
	ReadSelected(context.Context, extensions.ExternalSelection) (extensions.ExternalState, error)
	RemoveSelected(context.Context, extensions.ExternalSelection) (extensions.ExternalState, error)
}

// Ports binds this request to the host's existing owners. Callback construction
// performs no work. External and Shutdown remain lazy and are evaluated at their
// original command execution points; cached queries do not consume attempt IDs.
type Ports struct {
	Mode       string
	Authorized func(*http.Request) bool
	Detach     func(*http.Request) bool
	Consume    func(string) string
	External   func() External
	Snapshot   func() resource.ResourceWorkspace
	Shutdown   func() func()
}

// Handle preserves the local command envelope and dispatch ordering. The host
// still supplies its existing loopback ingress and authenticated request context.
func Handle(w http.ResponseWriter, r *http.Request, ports Ports) {
	mode := ports.Mode
	validMode := mode == "desktop" || mode == "headless"
	if !validMode {
		mode = "" // Never reflect an invalid or unbounded composition value.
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
	unavailable := func() {
		reply.Status, reply.Reason = "unavailable", "Local runtime command composition is unavailable; no fresh success is claimed."
		write(http.StatusServiceUnavailable)
	}
	if !validMode {
		unavailable()
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != runtimeapi.CommandPath || r.URL.RawPath != "" || r.URL.RawQuery != "" || r.URL.ForceQuery {
		write(400)
		return
	}
	if ports.Authorized == nil || !ports.Authorized(r) {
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
		if ports.Detach == nil {
			unavailable()
			return
		}
		if !ports.Detach(r) {
			reply.Status, reply.Reason = "unauthorized", "The caller's command session could not be detached."
			write(401)
			return
		}
		reply.Status, reply.Reason = "detached", "Only this caller's local command session was detached."
		write(200)
		return
	}
	// Validate required bindings without invoking a provider or consuming a
	// mutation ID. Other commands do not require unrelated callbacks.
	if ports.External == nil || (request.Operation != "shutdown" && ports.Snapshot == nil) ||
		(runtimeapi.Mutating(request.Operation) && ports.Consume == nil) ||
		(request.Operation == "shutdown" && ports.Shutdown == nil) {
		unavailable()
		return
	}
	if runtimeapi.Mutating(request.Operation) {
		if status := ports.Consume(request.RequestID); status != "" {
			reply.Status, reply.Reason = status, "This command was already attempted or the bounded command window is full; no automatic retry was sent."
			write(409)
			return
		}
	}
	manager := ports.External()
	if manager == nil {
		// Keep the original post-fence acquisition point. An invalid binding
		// cannot dispatch; its already-consumed attempt must not be retried.
		unavailable()
		return
	}
	code := 200
	var commandErr error
	switch request.Operation {
	case "status", "read_cached":
		view := ports.Snapshot()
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
		view := ports.Snapshot()
		reply.Workspace = &view
	case "revoke_selected":
		_, err := manager.RemoveSelected(r.Context(), *request.Selection)
		commandErr = err
		view := ports.Snapshot()
		reply.Workspace = &view // Local disable may have succeeded even if persistence failed.
		if err == nil {
			// Another explicit pairing can already own the latest shared state;
			// never relabel its check as the selected removal's outcome.
			reply.Status, reply.Reason = "revoked_local", "The selected local access was removed. This acknowledgment does not establish remote revocation or completed cleanup."
		}
	case "shutdown":
		shutdown := ports.Shutdown()
		if shutdown == nil {
			reply.Status, reply.Reason = "unavailable", "This host has no root shutdown request interface."
			code = 503
			break
		}
		reply.Status, reply.Reason = "shutdown_requested", "Root cancellation requested; this acknowledgment does not establish completed provider cleanup."
		write(200)
		_ = http.NewResponseController(w).Flush()
		shutdown()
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
