package nearbycontrol

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

// Reuse the literal address from a joined owner. A matching route/name must
// confer neither the previous key's approval nor an old connection challenge.
// This is a loopback protocol fixture, not physical LAN or Android evidence.
func TestControlLiteralEndpointReuseDoesNotTransferTrustOrChallenges(t *testing.T) {
	original, identityA, clientID := controlTestServer(t, time.Minute)
	address := original.Addr().String()
	_, oldReader, oldChallenge, err := controlOpen(t, original, identityA, clientID, nil)
	if err != nil {
		t.Fatal("original owner did not issue a pending challenge", err)
	}
	if err := original.Close(); err != nil {
		t.Fatal("original owner did not join before address reuse", err)
	}
	if operations, connections, closed := controlStats(original); operations != 0 || connections != 0 || !closed {
		t.Fatal("original pending request survived owner cleanup", operations, connections, closed)
	}
	if _, err := oldReader.ReadByte(); !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("original pending stream was not closed", err)
	}
	identityB := controlTestIdentity(t, -time.Hour, time.Hour)
	if identityB.Fingerprint() == identityA.Fingerprint() {
		t.Fatal("replacement fixture unexpectedly reused the original key")
	}

	startAtSavedAddress := func(t *testing.T, local *Identity) *Server {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		t.Cleanup(cancel)
		owner, err := Start(ctx, Config{Address: address, ApprovedPeerPin: clientID.Fingerprint(), Scope: DescribeOperation, Lifetime: time.Minute}, local)
		if err != nil {
			t.Fatal("joined endpoint could not be reused", err)
		}
		t.Cleanup(func() {
			if err := owner.Close(); err != nil {
				t.Error("reused endpoint failed to join", err)
			}
		})
		if owner.Addr().String() != address {
			t.Fatal("fixture changed the previously selected endpoint")
		}
		return owner
	}

	t.Run("replacement at identical address rejects previous server pin", func(t *testing.T) {
		replacement := startAtSavedAddress(t, identityB)
		result, err := Describe(context.Background(), address, clientID, identityA.Fingerprint())
		if !errors.Is(err, ErrUnauthorized) || result != (Description{}) {
			t.Fatal("previous address approval accepted a replacement key", err)
		}
		if err := replacement.Close(); err != nil {
			t.Fatal("replacement rejection did not join", err)
		}
		if operations, connections, closed := controlStats(replacement); operations != 0 || connections != 0 || !closed {
			t.Fatal("replacement reached metadata dispatch", operations, connections, closed)
		}
	})

	t.Run("explicit replacement pin permits only fresh metadata", func(t *testing.T) {
		replacement := startAtSavedAddress(t, identityB)
		// A retained reference to the old owner must not close the new listener.
		if err := original.Close(); err != nil {
			t.Fatal("repeated original cleanup failed", err)
		}
		result, err := Describe(context.Background(), address, clientID, identityB.Fingerprint())
		if err != nil || result != description() {
			t.Fatal("explicit replacement approval failed", err)
		}
		if err := replacement.Close(); err != nil {
			t.Fatal("replacement metadata owner did not join", err)
		}
		if operations, connections, closed := controlStats(replacement); operations != 1 || connections != 0 || !closed {
			t.Fatal("explicit replacement request did not dispatch once", operations, connections, closed)
		}
	})

	t.Run("same key restart rejects previous challenge and accepts fresh request", func(t *testing.T) {
		restarted := startAtSavedAddress(t, identityA)
		conn, reader, freshChallenge, err := controlOpen(t, restarted, identityA, clientID, nil)
		if err != nil || freshChallenge.RequestID == oldChallenge.RequestID {
			t.Fatal("same-key restart did not issue a fresh challenge", err)
		}
		if err := writeFrame(conn, requestFrame{Version: protocolVersion, Type: "request", RequestID: oldChallenge.RequestID, Operation: DescribeOperation}); err != nil {
			t.Fatal("fixture could not submit the old challenge to the new connection", err)
		}
		if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal("previous owner challenge was not rejected by closing its connection", err)
		}
		if operations, _, _ := controlStats(restarted); operations != 0 {
			t.Fatal("old challenge dispatched against a restarted identity", operations)
		}
		result, err := Describe(context.Background(), address, clientID, identityA.Fingerprint())
		if err != nil || result != description() {
			t.Fatal("fresh actual client request failed after stale challenge rejection", err)
		}
		if err := restarted.Close(); err != nil {
			t.Fatal("same-key restart did not join", err)
		}
		if operations, connections, closed := controlStats(restarted); operations != 1 || connections != 0 || !closed {
			t.Fatal("restart retained stale work or duplicated metadata", operations, connections, closed)
		}
	})
}
