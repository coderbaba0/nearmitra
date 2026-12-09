package nearbycontrol

import (
	"bufio"
	"context"
	"crypto/tls"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/internal/identity"
)

// Config is an explicit, process-lifetime approval for one client key and one
// harmless operation. Neither discovery nor any existing grant is consulted.
type Config struct {
	Address         string
	ApprovedPeerPin string
	Scope           string
	Lifetime        time.Duration
}

// Server owns its listener, admitted connections and irreversible RAM grant.
// It has no resource provider or configurable operation callback.
type Server struct {
	listener net.Listener
	local    *Identity
	config   Config
	route    routePolicy
	until    time.Time
	ctx      context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	closed   bool
	conns    map[net.Conn]struct{}
	// Kept private for admission/negative-path tests; no diagnostic route.
	operations uint64
	wg         sync.WaitGroup
	stopOnce   sync.Once
	done       chan struct{}
}

// Start is never called by ordinary/default-off composition. Port zero is
// accepted only on loopback for local fixtures; operator startup uses a fixed
// explicit port. Failure never falls back to a legacy port or weaker channel.
func Start(ctx context.Context, cfg Config, local *Identity) (*Server, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if validateAddress(cfg.Address, true) != nil || !identity.ValidSPKIPin(cfg.ApprovedPeerPin) || cfg.Scope != DescribeOperation || cfg.Lifetime <= 0 || cfg.Lifetime > maxLifetime {
		return nil, ErrConfiguration
	}
	if validateIdentity(local, time.Now()) != nil {
		return nil, ErrIdentity
	}
	route, err := routeForBind(cfg.Address)
	if err != nil {
		return nil, err
	}
	until := time.Now().Add(cfg.Lifetime)
	ownerCtx, cancel := context.WithDeadline(ctx, until)
	listener, err := (&net.ListenConfig{}).Listen(ownerCtx, "tcp4", cfg.Address)
	if err != nil {
		cancel()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrUnavailable
	}
	if err := ownerCtx.Err(); err != nil {
		listener.Close()
		cancel()
		return nil, err
	}
	s := &Server{listener: listener, local: local, config: cfg, route: route, until: until, ctx: ownerCtx, cancel: cancel, conns: make(map[net.Conn]struct{}), done: make(chan struct{})}
	s.wg.Add(2)
	go func() { defer s.wg.Done(); s.accept() }()
	go func() { defer s.wg.Done(); <-ownerCtx.Done(); s.stop() }()
	go func() { s.wg.Wait(); close(s.done) }()
	return s, nil
}

func (s *Server) Addr() net.Addr { return s.listener.Addr() }

func (s *Server) accept() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			s.stop()
			return
		}
		if !s.route.accepts(conn.RemoteAddr()) {
			conn.Close()
			continue
		}
		s.mu.Lock()
		if !s.validLocked() || len(s.conns) >= maxConnections {
			s.mu.Unlock()
			conn.Close()
			continue
		}
		s.conns[conn] = struct{}{}
		s.wg.Add(1)
		s.mu.Unlock()
		go s.serve(conn)
	}
}

func (s *Server) validLocked() bool {
	return !s.closed && s.ctx.Err() == nil && time.Now().Before(s.until) && s.config.Scope == DescribeOperation
}

func (s *Server) serve(raw net.Conn) {
	defer s.wg.Done()
	defer func() {
		// Closing the owned raw connection cannot block on a TLS close_notify.
		raw.Close()
		s.mu.Lock()
		delete(s.conns, raw)
		s.mu.Unlock()
	}()
	deadline := time.Now().Add(connectionTimeout)
	if s.until.Before(deadline) {
		deadline = s.until
	}
	if raw.SetDeadline(deadline) != nil || validateIdentity(s.local, time.Now()) != nil {
		return
	}
	conn := tls.Server(raw, &tls.Config{
		MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, Certificates: []tls.Certificate{s.local.certificate},
		ClientAuth: tls.RequireAnyClientCert, NextProtos: []string{controlProfile}, SessionTicketsDisabled: true,
		VerifyConnection: func(state tls.ConnectionState) error { return verifyPeer(state, s.config.ApprovedPeerPin, time.Now()) },
	})
	if conn.HandshakeContext(s.ctx) != nil || !conn.ConnectionState().HandshakeComplete || verifyPeer(conn.ConnectionState(), s.config.ApprovedPeerPin, time.Now()) != nil {
		return
	}
	s.mu.Lock()
	allowed := s.validLocked()
	s.mu.Unlock()
	if !allowed {
		return
	}
	id, err := newRequestID()
	if err != nil || writeFrame(conn, challengeFrame{Version: protocolVersion, Type: "challenge", Profile: controlProfile, RequestID: id, Operation: DescribeOperation}) != nil {
		return
	}
	reader := bufio.NewReaderSize(conn, maxFrameBytes+1)
	var request requestFrame
	if readFrame(reader, &request) != nil || reader.Buffered() != 0 || request.Version != protocolVersion || request.Type != "request" || request.RequestID != id || request.Operation != DescribeOperation {
		return
	}
	// The key/config inputs are immutable for this owner. Keep parsing/signature
	// validation outside the admission mutex; only the final RAM grant check and
	// dispatch counter require the shared lock.
	if validateIdentity(s.local, time.Now()) != nil || verifyPeer(conn.ConnectionState(), s.config.ApprovedPeerPin, time.Now()) != nil {
		return
	}
	s.mu.Lock()
	if !s.validLocked() {
		s.mu.Unlock()
		return
	}
	s.operations++
	s.mu.Unlock()
	_ = writeFrame(conn, responseFrame{Version: protocolVersion, Type: "response", RequestID: id, Description: description()})
	// Exactly one request consumes this connection's challenge, then raw closes.
}

func (s *Server) stop() {
	s.stopOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		connections := make([]net.Conn, 0, len(s.conns))
		for conn := range s.conns {
			connections = append(connections, conn)
		}
		s.mu.Unlock()
		s.cancel()
		s.listener.Close()
		for _, conn := range connections {
			conn.Close()
		}
	})
}

// Close revokes the RAM approval and cancels/closes every owned connection.
// Its bounded join reports failure rather than claiming unfinished work stopped.
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	s.stop()
	select {
	case <-s.done:
		return nil
	case <-time.After(time.Second):
		return ErrShutdown
	}
}
