// Package nearbytransport supplies explicitly selected byte transports. A port is
// a route, never a peer identity or a permission to use a resource. Callers must
// authenticate the resulting stream before accepting application messages.
package nearbytransport

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

var ErrInvalidEndpoint = errors.New("invalid selected serial endpoint")

// SerialEndpoint selects a Windows communications port explicitly. The initial
// authenticated metadata profile supports fixed 8N1 without flow control. It
// does not assert DTR/RTS. Merely opening a USB/serial device can nevertheless
// have hardware-specific effects; selection must be an explicit user action.
type SerialEndpoint struct {
	Port string
	Baud uint32
}

// ValidateSerialEndpoint does not enumerate or open a port. Arbitrary Windows
// paths, device namespaces, aliases, and implicit baud defaults are not accepted.
func ValidateSerialEndpoint(endpoint SerialEndpoint) error {
	if !strings.HasPrefix(endpoint.Port, "COM") {
		return fmt.Errorf("%w: choose COM1 through COM256", ErrInvalidEndpoint)
	}
	n, err := strconv.Atoi(strings.TrimPrefix(endpoint.Port, "COM"))
	if err != nil || n < 1 || n > 256 || endpoint.Port != "COM"+strconv.Itoa(n) {
		return fmt.Errorf("%w: choose COM1 through COM256", ErrInvalidEndpoint)
	}
	switch endpoint.Baud {
	case 1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200, 128000, 256000:
		return nil
	default:
		return fmt.Errorf("%w: unsupported baud (use an explicit standard rate from 1200 through 256000)", ErrInvalidEndpoint)
	}
}

type serialDialer struct {
	open  func(SerialEndpoint) (streamDevice, error)
	slots chan struct{}
}

func (d *serialDialer) dial(ctx context.Context, endpoint SerialEndpoint) (net.Conn, error) {
	if err := ValidateSerialEndpoint(endpoint); err != nil {
		return nil, err
	}
	stream := streamDialer{slots: d.slots}
	return stream.dial(ctx, func(context.Context) (streamDevice, error) { return d.open(endpoint) },
		streamAddr{network: "serial", value: "windows:" + endpoint.Port},
		streamAddr{network: "serial", value: "selected:" + endpoint.Port})
}
