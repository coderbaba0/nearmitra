package nearbycontrol

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/identity"
)

// All identities, approvals and endpoints are synthetic temporary fixtures.
// Only loopback sockets and memory keys are used; no app/provider is started.
func controlTestIdentity(t *testing.T, before, after time.Duration) *Identity {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "same untrusted fixture name"}, NotBefore: now.Add(before), NotAfter: now.Add(after), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &Identity{certificate: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pin: identity.FingerprintSPKI(leaf.RawSubjectPublicKeyInfo)}
}

func controlTestServer(t *testing.T, lifetime time.Duration) (*Server, *Identity, *Identity) {
	t.Helper()
	serverID := controlTestIdentity(t, -time.Hour, time.Hour)
	clientID := controlTestIdentity(t, -time.Hour, time.Hour)
	s, err := Start(context.Background(), Config{Address: "127.0.0.1:0", ApprovedPeerPin: clientID.Fingerprint(), Scope: DescribeOperation, Lifetime: lifetime}, serverID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s, serverID, clientID
}

func controlStats(s *Server) (operations uint64, connections int, closed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.operations, len(s.conns), s.closed
}

func controlWait(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatal("bounded control fixture did not complete")
		}
		time.Sleep(time.Millisecond)
	}
}

func controlClientConfig(local *Identity, pin string) *tls.Config {
	config := &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{controlProfile}, InsecureSkipVerify: true,
		VerifyConnection: func(state tls.ConnectionState) error { return verifyPeer(state, pin, time.Now()) }}
	if local != nil {
		config.Certificates = []tls.Certificate{local.certificate}
	}
	return config
}

func controlOpen(t *testing.T, s *Server, serverID, clientID *Identity, change func(*tls.Config)) (*tls.Conn, *bufio.Reader, challengeFrame, error) {
	t.Helper()
	raw, err := net.DialTimeout("tcp4", s.Addr().String(), time.Second)
	if err != nil {
		return nil, nil, challengeFrame{}, err
	}
	t.Cleanup(func() { raw.Close() })
	_ = raw.SetDeadline(time.Now().Add(2 * time.Second))
	config := controlClientConfig(clientID, serverID.Fingerprint())
	if change != nil {
		change(config)
	}
	conn := tls.Client(raw, config)
	if err := conn.HandshakeContext(context.Background()); err != nil {
		return conn, nil, challengeFrame{}, err
	}
	reader := bufio.NewReaderSize(conn, maxFrameBytes+1)
	var challenge challengeFrame
	err = readFrame(reader, &challenge)
	return conn, reader, challenge, err
}

func TestControlActualDescribeUsesMutualKeysAndConstantMetadata(t *testing.T) {
	s, serverID, clientID := controlTestServer(t, time.Minute)
	got, err := Describe(context.Background(), s.Addr().String(), clientID, serverID.Fingerprint())
	if err != nil || got != description() {
		t.Fatal("actual control client/server metadata path failed", err)
	}
	operations, _, _ := controlStats(s)
	if operations != 1 {
		t.Fatal("one explicit describe did not dispatch exactly once", operations)
	}
	data, err := json.Marshal(got)
	if err != nil || strings.Contains(string(data), serverID.Fingerprint()) || strings.Contains(string(data), clientID.Fingerprint()) || strings.Contains(string(data), s.Addr().String()) {
		t.Fatal("metadata exposed transport/key details", err)
	}
	var fields map[string]any
	_ = json.Unmarshal(data, &fields)
	if len(fields) != 5 || fields["owner"] != "windows" || fields["access"] != "read_only_metadata" {
		t.Fatal("metadata grew beyond the fixed operation contract")
	}
}

func TestControlRejectsMissingReplacementExpiredAndUnsupportedPeers(t *testing.T) {
	for _, mode := range []string{"no client proof", "replacement client same name", "expired client", "future client", "server-only EKU", "wrong key profile", "wrong server pin", "unsupported profile", "missing profile", "TLS12 downgrade"} {
		t.Run(mode, func(t *testing.T) {
			s, serverID, clientID := controlTestServer(t, time.Minute)
			if mode == "replacement client same name" {
				clientID = controlTestIdentity(t, -time.Hour, time.Hour)
			}
			if mode == "expired client" || mode == "future client" {
				if mode == "expired client" {
					clientID = controlTestIdentity(t, -2*time.Hour, -time.Hour)
				} else {
					clientID = controlTestIdentity(t, time.Hour, 2*time.Hour)
				}
				s.config.ApprovedPeerPin = clientID.Fingerprint() // Exact key approval still cannot override certificate dates.
			}
			if mode == "server-only EKU" || mode == "wrong key profile" {
				leaf := *clientID.certificate.Leaf
				key := clientID.certificate.PrivateKey.(*ecdsa.PrivateKey)
				if mode == "server-only EKU" {
					leaf.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
				} else {
					var err error
					key, err = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
					if err != nil {
						t.Fatal(err)
					}
				}
				leaf.PublicKey = &key.PublicKey
				der, err := x509.CreateCertificate(rand.Reader, &leaf, &leaf, &key.PublicKey, key)
				if err != nil {
					t.Fatal(err)
				}
				parsed, err := x509.ParseCertificate(der)
				if err != nil {
					t.Fatal(err)
				}
				clientID = &Identity{certificate: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: parsed}, pin: identity.FingerprintSPKI(parsed.RawSubjectPublicKeyInfo)}
				s.config.ApprovedPeerPin = clientID.Fingerprint()
			}
			_, _, _, err := controlOpen(t, s, serverID, clientID, func(config *tls.Config) {
				switch mode {
				case "no client proof":
					config.Certificates = nil
				case "wrong server pin":
					config.VerifyConnection = func(state tls.ConnectionState) error { return verifyPeer(state, strings.Repeat("f", 64), time.Now()) }
				case "unsupported profile":
					config.NextProtos = []string{"different-experimental-profile/1"}
				case "missing profile":
					config.NextProtos = nil
				case "TLS12 downgrade":
					config.MinVersion, config.MaxVersion = tls.VersionTLS12, tls.VersionTLS12
				}
			})
			operations, _, _ := controlStats(s)
			if err == nil || operations != 0 {
				t.Fatal("failed peer/profile reached metadata dispatch", err, operations)
			}
		})
	}
}

func TestControlRejectsWrongScopeVersionFramingAndConnectionReplay(t *testing.T) {
	for _, mode := range []string{"wrong version", "wrong scope", "wrong type", "wrong id", "missing id", "unknown field", "duplicate version", "duplicate operation", "duplicate id", "case alias", "trailing JSON", "oversized", "unterminated"} {
		t.Run(mode, func(t *testing.T) {
			s, serverID, clientID := controlTestServer(t, time.Minute)
			conn, reader, challenge, err := controlOpen(t, s, serverID, clientID, nil)
			if err != nil {
				t.Fatal(err)
			}
			request := requestFrame{Version: protocolVersion, Type: "request", RequestID: challenge.RequestID, Operation: DescribeOperation}
			switch mode {
			case "wrong version":
				request.Version++
			case "wrong scope":
				request.Operation = "windows.camera.capture"
			case "wrong type":
				request.Type = "challenge"
			case "wrong id":
				request.RequestID = strings.Repeat("a", 64)
			case "missing id":
				request.RequestID = ""
			}
			data, _ := json.Marshal(request)
			switch mode {
			case "unknown field":
				data = append(data[:len(data)-1], []byte(`,"claimed_peer_id":"approved"}`)...)
			case "duplicate version":
				data = append(data[:len(data)-1], []byte(`,"version":1}`)...)
			case "duplicate operation":
				data = append(data[:len(data)-1], []byte(`,"operation":"windows.control.describe"}`)...)
			case "duplicate id":
				data = append(data[:len(data)-1], []byte(`,"request_id":"`+challenge.RequestID+`"}`)...)
			case "case alias":
				data = bytes.Replace(data, []byte(`"version"`), []byte(`"VERSION"`), 1)
			case "trailing JSON":
				data = append(data, []byte(` {"version":1}`)...)
			case "oversized":
				data = bytes.Repeat([]byte{'x'}, maxFrameBytes+1)
			}
			if mode == "unterminated" {
				// Missing LF is rejected when the bounded connection ends.
				_, _ = conn.Write(data)
				_ = conn.CloseWrite()
			} else {
				_, _ = conn.Write(append(data, '\n'))
			}
			var reply responseFrame
			if readFrame(reader, &reply) == nil {
				t.Fatal("invalid request returned successful metadata")
			}
			operations, _, _ := controlStats(s)
			if operations != 0 {
				t.Fatal("invalid request reached operation dispatch", operations)
			}
		})
	}
	t.Run("old challenge cannot authorize another connection", func(t *testing.T) {
		s, serverID, clientID := controlTestServer(t, time.Minute)
		old, _, first, err := controlOpen(t, s, serverID, clientID, nil)
		if err != nil {
			t.Fatal(err)
		}
		old.CloseWrite()
		conn, reader, second, err := controlOpen(t, s, serverID, clientID, nil)
		if err != nil || first.RequestID == second.RequestID {
			t.Fatal("new connection did not receive a distinct challenge", err)
		}
		_ = writeFrame(conn, requestFrame{Version: protocolVersion, Type: "request", RequestID: first.RequestID, Operation: DescribeOperation})
		var reply responseFrame
		if readFrame(reader, &reply) == nil {
			t.Fatal("cross-connection replay succeeded")
		}
		if operations, _, _ := controlStats(s); operations != 0 {
			t.Fatal("old challenge dispatched metadata")
		}
	})
	t.Run("one consumed challenge supports one operation only", func(t *testing.T) {
		s, serverID, clientID := controlTestServer(t, time.Minute)
		conn, reader, challenge, err := controlOpen(t, s, serverID, clientID, nil)
		if err != nil {
			t.Fatal(err)
		}
		request := requestFrame{Version: protocolVersion, Type: "request", RequestID: challenge.RequestID, Operation: DescribeOperation}
		if writeFrame(conn, request) != nil {
			t.Fatal("fixture request write failed")
		}
		var reply responseFrame
		if readFrame(reader, &reply) != nil || reply.RequestID != challenge.RequestID {
			t.Fatal("first metadata response failed")
		}
		_ = writeFrame(conn, request)
		if readFrame(reader, &reply) == nil {
			t.Fatal("consumed challenge returned another response")
		}
		if operations, _, _ := controlStats(s); operations != 1 {
			t.Fatal("one challenge dispatched more than one operation", operations)
		}
	})
}

func TestControlAdmissionCloseCancellationAndFreshOwner(t *testing.T) {
	s, serverID, clientID := controlTestServer(t, time.Minute)
	for i := 0; i < maxConnections; i++ {
		conn, err := net.DialTimeout("tcp4", s.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
	}
	controlWait(t, func() bool { _, count, _ := controlStats(s); return count == maxConnections })
	ninth, err := net.DialTimeout("tcp4", s.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer ninth.Close()
	_ = ninth.SetReadDeadline(time.Now().Add(time.Second))
	var value [1]byte
	if _, err := ninth.Read(value[:]); err == nil {
		t.Fatal("ninth stalled connection was admitted")
	}
	_, count, _ := controlStats(s)
	if count > maxConnections {
		t.Fatal("connection admission exceeded bound", count)
	}
	var closed sync.WaitGroup
	closed.Add(20)
	for i := 0; i < 20; i++ {
		go func() {
			defer closed.Done()
			if err := s.Close(); err != nil {
				t.Error(err)
			}
		}()
	}
	closed.Wait()
	if operations, count, stopped := controlStats(s); operations != 0 || count != 0 || !stopped {
		t.Fatal("bounded close did not revoke/cancel/join all owned sessions", operations, count, stopped)
	}
	fresh, err := Start(context.Background(), Config{Address: "127.0.0.1:0", ApprovedPeerPin: clientID.Fingerprint(), Scope: DescribeOperation, Lifetime: time.Minute}, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	_ = s.Close()
	if _, err := Describe(context.Background(), fresh.Addr().String(), clientID, serverID.Fingerprint()); err != nil {
		t.Fatal("old cleanup affected a fresh owner", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancelled, err := Start(ctx, Config{Address: "127.0.0.1:0", ApprovedPeerPin: clientID.Fingerprint(), Scope: DescribeOperation, Lifetime: time.Minute}, serverID)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case <-cancelled.done:
	case <-time.After(time.Second):
		t.Fatal("parent cancellation did not stop the owned listener")
	}
	if _, err := Describe(context.Background(), cancelled.Addr().String(), clientID, serverID.Fingerprint()); err == nil {
		t.Fatal("cancelled owner accepted metadata")
	}
}

func TestControlRAMGrantExpiryRejectsLateChallengeAndNewOwnerReplay(t *testing.T) {
	s, serverID, clientID := controlTestServer(t, 400*time.Millisecond)
	conn, _, old, err := controlOpen(t, s, serverID, clientID, nil)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.done:
	case <-time.After(2 * time.Second):
		t.Fatal("RAM grant did not expire")
	}
	_ = writeFrame(conn, requestFrame{Version: protocolVersion, Type: "request", RequestID: old.RequestID, Operation: DescribeOperation})
	if operations, count, closed := controlStats(s); operations != 0 || count != 0 || !closed {
		t.Fatal("expired grant retained a request/session", operations, count, closed)
	}
	fresh, err := Start(context.Background(), Config{Address: "127.0.0.1:0", ApprovedPeerPin: clientID.Fingerprint(), Scope: DescribeOperation, Lifetime: time.Minute}, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	newConn, reader, challenge, err := controlOpen(t, fresh, serverID, clientID, nil)
	if err != nil || challenge.RequestID == old.RequestID {
		t.Fatal("fresh owner reused an expired challenge", err)
	}
	_ = writeFrame(newConn, requestFrame{Version: protocolVersion, Type: "request", RequestID: old.RequestID, Operation: DescribeOperation})
	var reply responseFrame
	if readFrame(reader, &reply) == nil {
		t.Fatal("previous owner challenge authorized the new owner")
	}
	if operations, _, _ := controlStats(fresh); operations != 0 {
		t.Fatal("stale owner result became current metadata")
	}
}

func TestControlRejectsInvalidConfigurationBeforeListening(t *testing.T) {
	local := controlTestIdentity(t, -time.Hour, time.Hour)
	base := Config{Address: "127.0.0.1:0", ApprovedPeerPin: local.Fingerprint(), Scope: DescribeOperation, Lifetime: time.Minute}
	for _, change := range []func(*Config){
		func(c *Config) { c.Address = "0.0.0.0:43999" }, func(c *Config) { c.Address = "example.test:43999" },
		func(c *Config) { c.Address = "8.8.8.8:43999" }, func(c *Config) { c.Address = "[::1]:43999" },
		func(c *Config) { c.Address = "192.168.1.20:0" }, func(c *Config) { c.Address = "127.0.0.1:80" },
		func(c *Config) { c.Scope = "windows.camera.capture" }, func(c *Config) { c.ApprovedPeerPin = "claimed-name" },
		func(c *Config) { c.Lifetime = 0 }, func(c *Config) { c.Lifetime = maxLifetime + 1 },
	} {
		cfg := base
		change(&cfg)
		if server, err := Start(context.Background(), cfg, local); !errors.Is(err, ErrConfiguration) || server != nil {
			t.Fatal("invalid configuration opened a control owner", err)
		}
	}
	for _, local := range []*Identity{nil, controlTestIdentity(t, -2*time.Hour, -time.Hour), controlTestIdentity(t, time.Hour, 2*time.Hour)} {
		if server, err := Start(context.Background(), base, local); !errors.Is(err, ErrIdentity) || server != nil {
			t.Fatal("invalid local identity created an owner", err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if server, err := Start(ctx, base, local); !errors.Is(err, context.Canceled) || server != nil {
		t.Fatal("cancelled startup created an owner", err)
	}
}

func TestControlClientCancellationAndNoPlaintextFallback(t *testing.T) {
	for _, plaintext := range []bool{false, true} {
		t.Run(map[bool]string{false: "active cancellation", true: "plaintext endpoint is not retried"}[plaintext], func(t *testing.T) {
			listener, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			var attempts atomic.Int32
			accepted := make(chan struct{})
			done := make(chan struct{})
			go func() {
				defer close(done)
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				attempts.Add(1)
				close(accepted)
				_ = conn.SetDeadline(time.Now().Add(time.Second))
				if plaintext {
					_, _ = conn.Write([]byte("{\"version\":1}\n"))
				} else {
					_, _ = io.Copy(io.Discard, conn)
				}
			}()
			local := controlTestIdentity(t, -time.Hour, time.Hour)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			result := make(chan error, 1)
			go func() { _, err := Describe(ctx, listener.Addr().String(), local, local.Fingerprint()); result <- err }()
			<-accepted
			if !plaintext {
				cancel()
			}
			select {
			case err := <-result:
				if err == nil || (!plaintext && !errors.Is(err, context.Canceled)) {
					t.Fatal("cancelled/plaintext transport returned metadata", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("client cancellation was not bounded")
			}
			<-done
			if attempts.Load() != 1 {
				t.Fatal("client retried a failed transport")
			}
		})
	}
}
