//go:build windows

package adapterhost

import (
	"context"
	"encoding/json"
	"errors"
	"time"
	"unicode/utf8"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
)

var errCachedWorkspaceUnavailable = errors.New("Saved desktop resources are unavailable; enable and explicitly check the bundled simulator in NearMitra")

// ReadCachedWorkspaceCapabilities uses the established owner-verified,
// same-Windows-user snapshot pipe. It neither starts the desktop nor asks any
// provider for a new reading. Source eligibility remains the composite
// provider's typed policy; this adapter validates only the snapshot envelope.
func ReadCachedWorkspaceCapabilities(ctx context.Context) ([]resource.CapabilityView, error) {
	return readCachedWorkspaceCapabilities(ctx, audioipc.ReadResourceWorkspace)
}

func readCachedWorkspaceCapabilities(parent context.Context, read func(context.Context) ([]byte, string)) ([]resource.CapabilityView, error) {
	if parent == nil || read == nil {
		return nil, errCachedWorkspaceUnavailable
	}
	if parent.Err() != nil {
		return nil, parent.Err()
	}
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	data, reason := read(ctx)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if reason != "" || len(data) == 0 || len(data) > 16384 || !utf8.Valid(data) {
		return nil, errCachedWorkspaceUnavailable
	}
	var snapshot resource.ResourceWorkspace
	if json.Unmarshal(data, &snapshot) != nil || snapshot.Version != 1 || !snapshot.Available {
		return nil, errCachedWorkspaceUnavailable
	}
	return resource.CloneWorkspace(snapshot).ExtensionCapabilities, nil
}
