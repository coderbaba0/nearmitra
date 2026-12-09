package nearbytransport

import (
	"context"
	"errors"
	"net"
	"time"
)

const (
	maxNativeStreams = 8
	maxTransferBytes = 32 * 1024
	openTimeout      = 5 * time.Second
	closeTimeout     = time.Second
)

// One process-wide admission limit covers both native providers, including
// timed-out opens and cancellation/close that the driver has not completed.
var nativeStreamSlots = make(chan struct{}, maxNativeStreams)

var (
	ErrBusy = errors.New("selected transport operation already pending or admission limit reached")
	// ErrCleanupPending means logical Close has not established native cleanup.
	// The shared admission slot remains held until actual completion and Close.
	ErrCleanupPending = errors.New("selected transport native cleanup is still pending")
)

// streamDevice is the shared native boundary for selected serial and RFCOMM
// byte streams. Addresses are route metadata; authentication belongs above it.
type streamDevice interface {
	// A buffer belongs to the operation, not its caller. Implementations retain
	// it until native completion, even when cancellation has been signalled.
	read([]byte, <-chan struct{}) (int, error)
	write([]byte, <-chan struct{}) (int, error)
	close() error
}

type streamDialer struct{ slots chan struct{} }

type openedStream struct {
	device streamDevice
	err    error
}

// dial bounds caller waiting, not an uncooperative kernel driver. An opening
// worker retains its admission slot until open and any late close really return.
// A provider must return its opened device alongside a setup error so this
// shared owner can finish cleanup. Context only governs opening, as in net.Dial.
func (d *streamDialer) dial(ctx context.Context, open func(context.Context) (streamDevice, error), local, remote net.Addr) (net.Conn, error) {
	if ctx == nil {
		return nil, errors.New("selected transport requires a context")
	}
	ctx, cancel := context.WithTimeout(ctx, openTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case d.slots <- struct{}{}:
	default:
		return nil, ErrBusy
	}
	release := func() { <-d.slots }
	result := make(chan openedStream)
	go func() {
		device, err := open(ctx)
		if err != nil {
			if device == nil || device.close() == nil {
				release()
			}
			select {
			case result <- openedStream{err: err}:
			case <-ctx.Done():
			}
			return
		}
		if device == nil {
			release()
			select {
			case result <- openedStream{err: errors.New("selected transport provider returned no device")}:
			case <-ctx.Done():
			}
			return
		}
		select {
		case result <- openedStream{device: device}:
		case <-ctx.Done():
			if device.close() == nil {
				release()
			}
		}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case opened := <-result:
		if opened.err != nil {
			return nil, opened.err
		}
		conn := newStreamConn(local, remote, opened.device, release)
		if err := ctx.Err(); err != nil {
			// Closing can be delayed by a driver; do not delay the dial result.
			go conn.Close()
			return nil, err
		}
		return conn, nil
	}
}
