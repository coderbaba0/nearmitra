package main

import (
	"context"

	"nearmitra-windows-app/protocols/nearbycontrol"
	"nearmitra-windows-app/transports/nearbytransport"
)

// Only the explicit serial maintenance command reaches this path. It sends
// the existing TLS metadata protocol, never arbitrary commands or sensor reads.
// A COM name is a route; the selected SPKI remains the peer identity.
func describeNearbySerial(ctx context.Context, endpoint nearbytransport.SerialEndpoint, local *nearbycontrol.Identity, serverPin string) (nearbycontrol.Description, error) {
	raw, err := nearbytransport.DialSerial(ctx, endpoint)
	if err != nil {
		return nearbycontrol.Description{}, err
	}
	return nearbycontrol.DescribeConn(ctx, raw, local, serverPin)
}
