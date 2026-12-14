package adapterhost

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"time"
)

const hostedShutdownTimeout = 2 * time.Second

var (
	errHostedServe           = errors.New("Adapter listener failed; runtime shutdown was requested")
	errHostedAnnouncement    = errors.New("Adapter discovery failed; runtime shutdown was requested")
	errHostedCleanup         = errors.New("Adapter shutdown reported a local cleanup failure; review the adapter before restarting")
	errHostedShutdownPending = errors.New("Adapter shutdown did not finish within the deadline; provider or local cleanup may still be pending")
)

type hostedRuntimeAdapter interface {
	TLSConfig() *tls.Config
	ConnectionObserved()
	Close(context.Context) error
}

// serveHostedAdapter is the actual standalone runtime. The provided listener is
// already explicitly bound; this owner adds bounded admission before TLS. There
// is one HTTP shutdown worker and one optional announcement worker per runtime,
// with no retry/restart loop. Shutdown never erases or recreates a saved grant.
func serveHostedAdapter(parent context.Context, listener net.Listener, adapter hostedRuntimeAdapter, handler http.Handler, announce func(context.Context) error) error {
	return serveHostedAdapterWithin(parent, listener, adapter, handler, announce, hostedShutdownTimeout)
}

func serveHostedAdapterWithin(parent context.Context, listener net.Listener, adapter hostedRuntimeAdapter, handler http.Handler, announce func(context.Context) error, shutdownTimeout time.Duration) error {
	bounded, err := newBoundedListener(listener, maxHostedConnections)
	if err != nil {
		return err
	}
	if parent == nil || adapter == nil || handler == nil || shutdownTimeout <= 0 {
		_ = bounded.Close()
		return errors.New("invalid adapter runtime")
	}
	if parent.Err() != nil {
		_ = bounded.Close()
		_ = adapter.Close(parent) // Request stop even though this caller cannot wait.
		return parent.Err()
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 4 * time.Second,
		WriteTimeout: 4 * time.Second, IdleTimeout: 4 * time.Second, MaxHeaderBytes: 8192,
		BaseContext: func(net.Listener) context.Context { return ctx },
		ConnState: func(_ net.Conn, state http.ConnState) {
			if state == http.StateNew {
				adapter.ConnectionObserved()
			}
		},
	}
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(tls.NewListener(bounded, adapter.TLSConfig())) }()
	var announcementDone chan error
	if announce != nil {
		announcementDone = make(chan error, 1)
		go func() { announcementDone <- announce(ctx) }()
	}
	var cause error
	served, announced := false, announce == nil
	select {
	case <-ctx.Done():
	case err = <-serveDone:
		served = true
		if !errors.Is(err, http.ErrServerClosed) && err != nil {
			cause = errHostedServe
		}
	case err = <-announcementDone:
		announced = true
		// An enabled announcement has no normal completion while the host runs.
		if ctx.Err() == nil {
			cause = errHostedAnnouncement
		}
	}
	cancel()
	_ = bounded.Close() // Stop accepting before waiting on any provider cleanup.
	shutdown, stopShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer stopShutdown()
	httpDone := make(chan error, 1)
	go func() { httpDone <- server.Shutdown(shutdown) }()
	// Close requests stop before it waits. Its one retained owner and context
	// bound prevent blocked local durable I/O from spawning shutdown retries.
	providerErr := adapter.Close(shutdown)
	pending := errors.Is(providerErr, context.Canceled) || errors.Is(providerErr, context.DeadlineExceeded)
	cleanupFailure := providerErr != nil && !pending
	select {
	case err = <-httpDone:
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			pending = true
		} else if err != nil {
			cleanupFailure = true
		}
	case <-shutdown.Done():
		pending = true
	}
	if pending || cleanupFailure {
		// net/http Close can wait on the accept loop's ConnState callback and a
		// TLS close can itself perform I/O. Keep one retained force-close worker;
		// this caller waits only within the original shared shutdown budget.
		// Deadline expiry does not establish that these connections are closed.
		forcedDone := make(chan error, 1)
		go func() { forcedDone <- server.Close() }()
		select {
		case err = <-forcedDone:
			cleanupFailure = cleanupFailure || err != nil
		case <-shutdown.Done():
			pending = true
		}
	}
	if !served {
		select {
		case <-serveDone:
		case <-shutdown.Done():
			pending = true
		}
	}
	if !announced {
		select {
		case err = <-announcementDone:
			if err != nil && cause == nil && parent.Err() == nil {
				cause = errHostedAnnouncement
			}
		case <-shutdown.Done():
			pending = true
		}
	}
	if pending {
		return errHostedShutdownPending
	}
	if cleanupFailure {
		return errHostedCleanup
	}
	return cause
}
