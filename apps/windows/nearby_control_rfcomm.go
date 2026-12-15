package main

import (
	"context"
	"errors"

	"nearmitra-windows-app/protocols/nearbycontrol"
	"nearmitra-windows-app/transports/nearbytransport"
)

// This explicit maintenance action checks the existing constant TLS metadata
// protocol only. OS pairing selects a route; approved TLS keys authorize it.
// No ordinary desktop/MCP path calls this function or starts radio discovery.
func describeNearbyRFCOMM(ctx context.Context, endpoint nearbytransport.RFCOMMEndpoint, local *nearbycontrol.Identity, serverPin string) (nearbycontrol.Description, error) {
	raw, err := nearbytransport.DialRFCOMM(ctx, endpoint)
	if err != nil {
		return nearbycontrol.Description{}, err
	}
	return nearbycontrol.DescribeConn(ctx, raw, local, serverPin)
}

func rfcommControlFailure(err error) string {
	switch {
	case errors.Is(err, nearbytransport.ErrRFCOMMNotPaired):
		return "Nearby RFCOMM check unavailable: the selected device has no cached Windows bond; no pairing or fallback was attempted"
	case errors.Is(err, nearbytransport.ErrRFCOMMAmbiguousRadio):
		return "Nearby RFCOMM check unavailable: multiple local radios match the selected device; no radio was chosen"
	case errors.Is(err, nearbytransport.ErrBusy):
		return "Nearby RFCOMM check unavailable: transport work or native cleanup is already pending"
	case errors.Is(err, context.DeadlineExceeded):
		return "Nearby RFCOMM check timed out; native cleanup may still be pending"
	case errors.Is(err, context.Canceled):
		return "Nearby RFCOMM check cancelled; native cleanup may still be pending"
	default:
		return "Nearby RFCOMM check failed: verify the selected service, both approved fingerprints and unexpired metadata scope"
	}
}
