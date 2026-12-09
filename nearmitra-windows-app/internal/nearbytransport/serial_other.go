//go:build !windows

package nearbytransport

import (
	"context"
	"errors"
	"net"
)

// DialSerial is deliberately unavailable on other hosts in this Windows slice.
func DialSerial(ctx context.Context, endpoint SerialEndpoint) (net.Conn, error) {
	if err := ValidateSerialEndpoint(endpoint); err != nil {
		return nil, err
	}
	return nil, errors.New("selected serial transport is supported only on Windows")
}
