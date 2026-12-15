package identity

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// This is standard-library feasibility evidence only. There is no production
// Nearby channel, approved protocol/ALPN, pairing flow, grant or resource policy
// here. P256 is a fixture choice, not an Android/installed-device support claim.
// All connections and keys are memory-only; nothing listens on a TCP/LAN port.
const feasibilityALPN = "nearmitra-test-only-feasibility/0"

var feasibilityTime = time.Date(2031, time.January, 2, 3, 4, 5, 0, time.UTC)

func TestNearbyTLSFeasibilityApprovedKeysAndHandshakeFailures(t *testing.T) {
	serverCert := feasibilityCertificate(t, "same fixture server", -time.Hour, time.Hour)
	clientCert := feasibilityCertificate(t, "same fixture client", -time.Hour, time.Hour)
	for _, tc := range []struct {
		name        string
		change      func(*testing.T, *tls.Config, *tls.Config)
		wantSuccess bool
		localReason string
		rejectSide  string
	}{
		{name: "both approved keys", wantSuccess: true},
		{name: "missing client certificate", change: func(_ *testing.T, _ *tls.Config, c *tls.Config) { c.Certificates = nil }},
		{name: "replacement server same name and route", change: func(t *testing.T, s *tls.Config, _ *tls.Config) {
			s.Certificates = []tls.Certificate{feasibilityCertificate(t, "same fixture server", -time.Hour, time.Hour)}
		}, localReason: "fixture unapproved key", rejectSide: "client"},
		{name: "replacement client same name and route", change: func(t *testing.T, _ *tls.Config, c *tls.Config) {
			c.Certificates = []tls.Certificate{feasibilityCertificate(t, "same fixture client", -time.Hour, time.Hour)}
		}, localReason: "fixture unapproved key", rejectSide: "server"},
		{name: "expired server", change: func(t *testing.T, s *tls.Config, c *tls.Config) {
			s.Certificates = []tls.Certificate{feasibilityCertificate(t, "same fixture server", -2*time.Hour, -time.Hour)}
			c.VerifyConnection = feasibilityVerify(feasibilityPin(s.Certificates[0]))
		}, localReason: "fixture certificate lifetime", rejectSide: "client"},
		{name: "expired client", change: func(t *testing.T, s *tls.Config, c *tls.Config) {
			c.Certificates = []tls.Certificate{feasibilityCertificate(t, "same fixture client", -2*time.Hour, -time.Hour)}
			s.VerifyConnection = feasibilityVerify(feasibilityPin(c.Certificates[0]))
		}, localReason: "fixture certificate lifetime", rejectSide: "server"},
		{name: "future server", change: func(t *testing.T, s *tls.Config, c *tls.Config) {
			s.Certificates = []tls.Certificate{feasibilityCertificate(t, "same fixture server", time.Hour, 2*time.Hour)}
			c.VerifyConnection = feasibilityVerify(feasibilityPin(s.Certificates[0]))
		}, localReason: "fixture certificate lifetime", rejectSide: "client"},
		{name: "future client", change: func(t *testing.T, s *tls.Config, c *tls.Config) {
			c.Certificates = []tls.Certificate{feasibilityCertificate(t, "same fixture client", time.Hour, 2*time.Hour)}
			s.VerifyConnection = feasibilityVerify(feasibilityPin(c.Certificates[0]))
		}, localReason: "fixture certificate lifetime", rejectSide: "server"},
		{name: "invalid server certificate DER", change: func(_ *testing.T, s *tls.Config, _ *tls.Config) {
			s.Certificates[0].Certificate = [][]byte{{0x30, 0x00}}
		}},
		{name: "server lacks certificate private key", change: func(_ *testing.T, s *tls.Config, _ *tls.Config) {
			// The presented approved certificate is unchanged. A different signing
			// key must fail the standard TLS proof-of-possession handshake.
			s.Certificates[0].PrivateKey = clientCert.PrivateKey
		}},
		{name: "unsupported draft ALPN", change: func(_ *testing.T, _ *tls.Config, c *tls.Config) {
			c.NextProtos = []string{"different-test-only-profile/0"}
		}},
		{name: "absent draft ALPN", change: func(_ *testing.T, _ *tls.Config, c *tls.Config) {
			c.NextProtos = nil
		}, localReason: "fixture profile not negotiated", rejectSide: "client"},
		{name: "TLS12 cannot downgrade TLS13 fixture", change: func(_ *testing.T, _ *tls.Config, c *tls.Config) {
			c.MinVersion, c.MaxVersion = tls.VersionTLS12, tls.VersionTLS12
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serverConfig := &tls.Config{
				MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
				Certificates: []tls.Certificate{serverCert}, ClientAuth: tls.RequireAnyClientCert,
				NextProtos: []string{feasibilityALPN}, Time: func() time.Time { return feasibilityTime },
				SessionTicketsDisabled: true, VerifyConnection: feasibilityVerify(feasibilityPin(clientCert)),
			}
			clientConfig := &tls.Config{
				MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
				Certificates: []tls.Certificate{clientCert}, NextProtos: []string{feasibilityALPN},
				Time: func() time.Time { return feasibilityTime },
				// Fixture trust is an explicit expected SPKI plus validity, rather
				// than a system CA/name. TLS still verifies CertificateVerify.
				InsecureSkipVerify: true, VerifyConnection: feasibilityVerify(feasibilityPin(serverCert)),
			}
			if tc.change != nil {
				tc.change(t, serverConfig, clientConfig)
			}
			result := feasibilityExchange(t, serverConfig, clientConfig)
			if tc.wantSuccess {
				if result.serverErr != nil || result.clientErr != nil || result.markers != 1 || !result.serverVerifyCalled || !result.clientVerifyCalled || result.serverVerifyErr != nil || result.clientVerifyErr != nil {
					t.Fatalf("approved fixture handshake/data failed: server=%v client=%v markers=%d", result.serverErr, result.clientErr, result.markers)
				}
				return
			}
			if result.serverErr == nil || result.clientErr == nil || result.markers != 0 {
				t.Fatalf("failed handshake/profile reached fixture marker: server=%v client=%v markers=%d", result.serverErr, result.clientErr, result.markers)
			}
			if tc.localReason != "" {
				called, rejection := result.clientVerifyCalled, result.clientVerifyErr
				if tc.rejectSide == "server" {
					called, rejection = result.serverVerifyCalled, result.serverVerifyErr
				}
				if !called || !strings.Contains(fmt.Sprint(rejection), tc.localReason) {
					t.Fatalf("expected %s verifier rejection %q, called=%v rejection=%v; transport server=%v client=%v", tc.rejectSide, tc.localReason, called, rejection, result.serverErr, result.clientErr)
				}
				// net.Pipe is unbuffered: a TLS alert may block against the peer's
				// remaining handshake flight until the unchanged deadline. Observe
				// the actual verifier result separately; timeout alone is no proof.
				t.Logf("%s verifier rejected: %v; transport server=%v client=%v", tc.rejectSide, rejection, result.serverErr, result.clientErr)
			}
		})
	}
}

func feasibilityVerify(expectedPin string) func(tls.ConnectionState) error {
	return func(state tls.ConnectionState) error {
		if state.Version != tls.VersionTLS13 || state.NegotiatedProtocol != feasibilityALPN {
			return errors.New("fixture profile not negotiated")
		}
		if len(state.PeerCertificates) == 0 {
			return errors.New("fixture peer certificate absent")
		}
		cert := state.PeerCertificates[0]
		if FingerprintSPKI(cert.RawSubjectPublicKeyInfo) != expectedPin {
			return errors.New("fixture unapproved key")
		}
		if feasibilityTime.Before(cert.NotBefore) || feasibilityTime.After(cert.NotAfter) {
			return errors.New("fixture certificate lifetime")
		}
		return nil
	}
}

type feasibilityResult struct {
	serverErr, clientErr                   error
	serverVerifyErr, clientVerifyErr       error
	serverVerifyCalled, clientVerifyCalled bool
	markers                                int
}

func feasibilityObserveVerify(config *tls.Config, called *bool, rejection *error) *tls.Config {
	copy := config.Clone()
	original := copy.VerifyConnection
	copy.VerifyConnection = func(state tls.ConnectionState) error {
		*called = true
		if original != nil {
			*rejection = original(state)
		}
		return *rejection
	}
	return copy
}

func feasibilityExchange(t *testing.T, serverConfig, clientConfig *tls.Config) feasibilityResult {
	t.Helper()
	serverRaw, clientRaw := net.Pipe()
	t.Cleanup(func() { serverRaw.Close(); clientRaw.Close() })
	deadline := time.Now().Add(2 * time.Second)
	if err := serverRaw.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if err := clientRaw.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	serverResult := make(chan feasibilityResult, 1)
	clientResult := make(chan feasibilityResult, 1)
	go func() {
		defer serverRaw.Close() // Avoid a blocking TLS close_notify on net.Pipe.
		var result feasibilityResult
		observed := feasibilityObserveVerify(serverConfig, &result.serverVerifyCalled, &result.serverVerifyErr)
		conn := tls.Server(serverRaw, observed)
		result.serverErr = conn.HandshakeContext(ctx)
		if result.serverErr == nil {
			// TLS1.3 client Handshake can return before the server has accepted
			// its certificate. Read this post-handshake marker on the client
			// first, so rejection alerts are consumed instead of both net.Pipe
			// peers blocking in a write. It is not a protocol readiness claim.
			_, result.serverErr = conn.Write([]byte{0x50})
		}
		if result.serverErr == nil {
			// This byte is only a test I/O marker after the real TLS handshake.
			// It is not a resource request, grant, dispatch API or public framing.
			var marker [1]byte
			_, result.serverErr = io.ReadFull(conn, marker[:])
			if result.serverErr == nil && marker[0] != 0x51 {
				result.serverErr = errors.New("invalid fixture marker")
			}
			if result.serverErr == nil {
				result.markers++
				_, result.serverErr = conn.Write([]byte{0x52})
			}
		}
		serverResult <- result
	}()
	go func() {
		defer clientRaw.Close()
		var result feasibilityResult
		observed := feasibilityObserveVerify(clientConfig, &result.clientVerifyCalled, &result.clientVerifyErr)
		conn := tls.Client(clientRaw, observed)
		err := conn.HandshakeContext(ctx)
		if err == nil {
			var marker [1]byte
			_, err = io.ReadFull(conn, marker[:])
			if err == nil && marker[0] != 0x50 {
				err = errors.New("invalid fixture post-handshake marker")
			}
		}
		if err == nil {
			_, err = conn.Write([]byte{0x51})
		}
		if err == nil {
			var marker [1]byte
			_, err = io.ReadFull(conn, marker[:])
			if err == nil && marker[0] != 0x52 {
				err = errors.New("invalid fixture response marker")
			}
		}
		result.clientErr = err
		clientResult <- result
	}()
	result := <-serverResult
	client := <-clientResult
	result.clientErr = client.clientErr
	result.clientVerifyCalled = client.clientVerifyCalled
	result.clientVerifyErr = client.clientVerifyErr
	return result
}

func feasibilityCertificate(t *testing.T, name string, before, after time.Duration) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name},
		NotBefore: feasibilityTime.Add(before), NotAfter: feasibilityTime.Add(after),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
}

func feasibilityPin(cert tls.Certificate) string {
	return FingerprintSPKI(cert.Leaf.RawSubjectPublicKeyInfo)
}

func TestNearbyTLSFeasibilityHandshakeCancellation(t *testing.T) {
	serverCert := feasibilityCertificate(t, "temporary server", -time.Hour, time.Hour)
	for _, mode := range []string{"pre-cancelled", "cancel while waiting", "deadline while waiting"} {
		t.Run(mode, func(t *testing.T) {
			serverRaw, silentPeer := net.Pipe()
			defer serverRaw.Close()
			defer silentPeer.Close()
			if err := serverRaw.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			observed := &feasibilityReadObserved{Conn: serverRaw, reading: make(chan struct{})}
			ctx, cancel := context.WithCancel(context.Background())
			if mode == "deadline while waiting" {
				cancel()
				ctx, cancel = context.WithTimeout(context.Background(), 100*time.Millisecond)
			}
			defer cancel()
			if mode == "pre-cancelled" {
				cancel()
			}
			conn := tls.Server(observed, &tls.Config{
				MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
				Certificates: []tls.Certificate{serverCert}, ClientAuth: tls.RequireAnyClientCert,
				NextProtos: []string{feasibilityALPN},
			})
			done := make(chan error, 1)
			joined := false
			defer func() {
				cancel()
				serverRaw.Close()
				silentPeer.Close()
				if !joined {
					select {
					case <-done:
					case <-time.After(time.Second):
						t.Error("fixture handshake did not join after both pipe ends closed")
					}
				}
			}()
			markers := 0
			go func() {
				err := conn.HandshakeContext(ctx)
				if err == nil {
					markers++ // Unreachable without any peer handshake bytes.
				}
				done <- err
			}()
			if mode == "cancel while waiting" {
				select {
				case <-observed.reading:
					cancel()
				case <-time.After(time.Second):
					t.Fatal("fixture handshake never attempted its read")
				}
			}
			select {
			case err := <-done:
				joined = true
				want := context.Canceled
				if mode == "deadline while waiting" {
					want = context.DeadlineExceeded
				}
				if !errors.Is(err, want) || markers != 0 {
					t.Fatalf("handshake did not stop as expected: err=%v want=%v markers=%d", err, want, markers)
				}
				// HandshakeContext cancellation can still attempt transport I/O;
				// the verified property is bounded return and no marker handling.
			case <-time.After(time.Second):
				t.Fatal("cancelled fixture handshake did not return within bound")
			}
		})
	}
}

type feasibilityReadObserved struct {
	net.Conn
	reading chan struct{}
	once    sync.Once
}

func (c *feasibilityReadObserved) Read(p []byte) (int, error) {
	c.once.Do(func() { close(c.reading) })
	return c.Conn.Read(p)
}
