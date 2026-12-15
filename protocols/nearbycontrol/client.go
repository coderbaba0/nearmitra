package nearbycontrol

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"net"
	"time"

	"nearmitra-windows-app/core/identity"
)

// Describe checks only this experimental channel's constant protocol metadata.
// It has no redirect/proxy/discovery/legacy/WAN path or resource-provider call.
func Describe(ctx context.Context, address string, local *Identity, serverPin string) (Description, error) {
	if ctx.Err() != nil {
		return Description{}, ctx.Err()
	}
	if validateAddress(address, false) != nil || !identity.ValidSPKIPin(serverPin) {
		return Description{}, ErrConfiguration
	}
	if validateIdentity(local, time.Now()) != nil {
		return Description{}, ErrIdentity
	}
	ctx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()
	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp4", address)
	if err != nil {
		return Description{}, clientError(ctx, err)
	}
	defer raw.Close()
	return describeStream(ctx, raw, local, serverPin)
}

// DescribeConn consumes an explicitly selected, reliable full-duplex byte
// stream and closes it on every return. A port/address is not authentication:
// this uses the same strict v1 TLS profile, mutual key proof, fresh challenge
// and constant metadata operation as Describe. No fallback or resource access
// is added. The transport must support deadlines and bounded, concurrent Close.
func DescribeConn(ctx context.Context, raw net.Conn, local *Identity, serverPin string) (result Description, err error) {
	if raw == nil {
		return Description{}, ErrConfiguration
	}
	defer func() {
		if closeErr := raw.Close(); closeErr != nil && err == nil {
			// Some native transports can cancel IO before cleanup has finished.
			// Do not silently turn that condition into a completed operation.
			result, err = Description{}, ErrUnavailable
		}
	}()
	if ctx.Err() != nil {
		return Description{}, ctx.Err()
	}
	if !identity.ValidSPKIPin(serverPin) {
		return Description{}, ErrConfiguration
	}
	if validateIdentity(local, time.Now()) != nil {
		return Description{}, ErrIdentity
	}
	ctx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()
	return describeStream(ctx, raw, local, serverPin)
}

func describeStream(ctx context.Context, raw net.Conn, local *Identity, serverPin string) (Description, error) {
	stopCancel := context.AfterFunc(ctx, func() { raw.Close() })
	defer stopCancel()
	deadline, _ := ctx.Deadline()
	if raw.SetDeadline(deadline) != nil {
		if ctx.Err() != nil {
			return Description{}, ctx.Err()
		}
		return Description{}, ErrUnavailable
	}
	conn := tls.Client(raw, &tls.Config{
		MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, Certificates: []tls.Certificate{local.certificate},
		NextProtos: []string{controlProfile}, SessionTicketsDisabled: true,
		// The explicit approved SPKI is the trust root, not DNS or a public CA.
		InsecureSkipVerify: true,
		VerifyConnection:   func(state tls.ConnectionState) error { return verifyPeer(state, serverPin, time.Now()) },
	})
	if err := conn.HandshakeContext(ctx); err != nil {
		return Description{}, clientError(ctx, err)
	}
	if !conn.ConnectionState().HandshakeComplete || verifyPeer(conn.ConnectionState(), serverPin, time.Now()) != nil {
		return Description{}, ErrUnauthorized
	}
	reader := bufio.NewReaderSize(conn, maxFrameBytes+1)
	var challenge challengeFrame
	// Read the post-handshake challenge before sending an operation. TLS1.3
	// client Handshake alone need not mean the server accepted its client proof.
	if err := readFrame(reader, &challenge); err != nil {
		return Description{}, clientError(ctx, err)
	}
	if challenge.Version != protocolVersion || challenge.Type != "challenge" || challenge.Profile != controlProfile || challenge.Operation != DescribeOperation || !validRequestID(challenge.RequestID) || reader.Buffered() != 0 {
		return Description{}, ErrProtocol
	}
	if err := writeFrame(conn, requestFrame{Version: protocolVersion, Type: "request", RequestID: challenge.RequestID, Operation: DescribeOperation}); err != nil {
		return Description{}, clientError(ctx, err)
	}
	var response responseFrame
	if err := readFrame(reader, &response); err != nil {
		return Description{}, clientError(ctx, err)
	}
	if ctx.Err() != nil {
		return Description{}, ctx.Err()
	}
	if response.Version != protocolVersion || response.Type != "response" || response.RequestID != challenge.RequestID || response.Description != description() || reader.Buffered() != 0 {
		return Description{}, ErrProtocol
	}
	return response.Description, nil
}

func clientError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, ErrUnauthorized) {
		return ErrUnauthorized
	}
	if errors.Is(err, ErrProtocol) {
		return ErrProtocol
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return context.DeadlineExceeded
	}
	return ErrUnavailable
}
