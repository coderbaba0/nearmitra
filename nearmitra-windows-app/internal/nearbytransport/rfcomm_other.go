//go:build !windows

package nearbytransport

import (
	"context"
	"net"
)

// DialRFCOMM is deliberately unavailable on other hosts in this Windows slice.
func DialRFCOMM(ctx context.Context, endpoint RFCOMMEndpoint) (net.Conn, error) {
	if err := ValidateRFCOMMEndpoint(endpoint); err != nil {
		return nil, err
	}
	return nil, ErrRFCOMMUnavailable
}
