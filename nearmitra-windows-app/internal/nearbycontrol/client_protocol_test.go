package nearbycontrol

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// A single bounded TLS fixture can send malformed messages to the actual client.
// It intentionally does not use Start's local-identity gate when testing an
// expired/future server certificate. No fabricated ConnectionState is supplied.
func controlFakeEndpoint(t *testing.T, serverID, clientID *Identity, exchange func(*tls.Conn)) (string, <-chan struct{}) {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	t.Cleanup(func() {
		listener.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("bounded TLS client fixture failed to join")
		}
	})
	go func() {
		defer close(done)
		raw, err := listener.Accept()
		if err != nil {
			return
		}
		defer raw.Close()
		_ = raw.SetDeadline(time.Now().Add(2 * time.Second))
		conn := tls.Server(raw, &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
			Certificates: []tls.Certificate{serverID.certificate}, NextProtos: []string{controlProfile}, ClientAuth: tls.RequireAnyClientCert,
			VerifyConnection: func(state tls.ConnectionState) error { return verifyPeer(state, clientID.Fingerprint(), time.Now()) }})
		if conn.HandshakeContext(context.Background()) == nil {
			exchange(conn)
		}
	}()
	return listener.Addr().String(), done
}

func TestControlActualClientRejectsServerReplacementDatesAndMetadata(t *testing.T) {
	for _, mode := range []string{"wrong server key", "expired server", "future server", "unknown challenge field", "case challenge alias", "duplicate challenge id", "unsupported challenge version", "wrong challenge operation", "malformed challenge id", "wrong response id", "wrong response operation", "duplicate description field", "unknown description field"} {
		t.Run(mode, func(t *testing.T) {
			serverID := controlTestIdentity(t, -time.Hour, time.Hour)
			clientID := controlTestIdentity(t, -time.Hour, time.Hour)
			if mode == "expired server" {
				serverID = controlTestIdentity(t, -2*time.Hour, -time.Hour)
			} else if mode == "future server" {
				serverID = controlTestIdentity(t, time.Hour, 2*time.Hour)
			}
			pin := serverID.Fingerprint()
			if mode == "wrong server key" {
				pin = controlTestIdentity(t, -time.Hour, time.Hour).Fingerprint()
			}
			var requests atomic.Int32
			address, done := controlFakeEndpoint(t, serverID, clientID, func(conn *tls.Conn) {
				id, err := newRequestID()
				if err != nil {
					t.Error(err)
					return
				}
				challenge := challengeFrame{Version: protocolVersion, Type: "challenge", Profile: controlProfile, RequestID: id, Operation: DescribeOperation}
				if mode == "unsupported challenge version" {
					challenge.Version++
				} else if mode == "wrong challenge operation" {
					challenge.Operation = "windows.camera.capture"
				} else if mode == "malformed challenge id" {
					challenge.RequestID = "not-an-id"
				}
				data, _ := json.Marshal(challenge)
				switch mode {
				case "unknown challenge field":
					data = append(data[:len(data)-1], []byte(`,"claimed_peer":"trusted"}`)...)
				case "case challenge alias":
					data = bytes.Replace(data, []byte(`"version"`), []byte(`"VERSION"`), 1)
				case "duplicate challenge id":
					data = append(data[:len(data)-1], []byte(`,"request_id":"`+id+`"}`)...)
				}
				_, _ = conn.Write(append(data, '\n'))
				reader := bufio.NewReaderSize(conn, maxFrameBytes+1)
				var request requestFrame
				if readFrame(reader, &request) != nil {
					return
				}
				requests.Add(1)
				response := responseFrame{Version: protocolVersion, Type: "response", RequestID: id, Description: description()}
				if mode == "wrong response id" {
					response.RequestID = strings.Repeat("a", 64)
				} else if mode == "wrong response operation" {
					response.Description.Operation = "windows.camera.capture"
				}
				data, _ = json.Marshal(response)
				if mode == "duplicate description field" {
					data = bytes.Replace(data, []byte(`"owner":"windows"`), []byte(`"owner":"windows","owner":"windows"`), 1)
				} else if mode == "unknown description field" {
					data = bytes.Replace(data, []byte(`"owner":"windows"`), []byte(`"owner":"windows","credential":"forbidden"`), 1)
				}
				_, _ = conn.Write(append(data, '\n'))
			})
			got, err := Describe(context.Background(), address, clientID, pin)
			if err == nil || got != (Description{}) {
				t.Fatal("invalid server/channel metadata produced a description", err)
			}
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				t.Fatal("fixture did not observe client rejection")
			}
			wantRequests := int32(0)
			if strings.Contains(mode, "response") || strings.Contains(mode, "description") {
				wantRequests = 1
			}
			if requests.Load() != wantRequests {
				t.Fatal("operation was sent before valid server proof/challenge, or retried", requests.Load())
			}
		})
	}
}

func TestControlFrameBoundsStrictFieldsAndShortWrites(t *testing.T) {
	request := requestFrame{Version: protocolVersion, Type: "request", RequestID: strings.Repeat("a", 64), Operation: DescribeOperation}
	data, _ := json.Marshal(request)
	atBound := append(append([]byte(nil), data...), bytes.Repeat([]byte{' '}, maxFrameBytes-len(data)-1)...)
	atBound = append(atBound, '\n')
	for _, tc := range []struct {
		name string
		data []byte
		ok   bool
	}{
		{"valid", append(append([]byte(nil), data...), '\n'), true},
		{"exactly 4096 bytes including LF", atBound, true},
		{"4097 bytes", append(append([]byte(nil), atBound[:len(atBound)-1]...), ' ', '\n'), false},
		{"missing LF", data, false}, {"empty", []byte{'\n'}, false},
		{"null", []byte("null\n"), false}, {"array", []byte("[]\n"), false},
		{"trailing object", []byte("{} {}\n"), false},
		{"case alias", []byte("{\"Version\":1}\n"), false},
		{"duplicate", []byte("{\"version\":1,\"version\":1}\n"), false},
		{"wrong value type", []byte("{\"version\":\"1\"}\n"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got requestFrame
			err := readFrame(bufio.NewReaderSize(bytes.NewReader(tc.data), maxFrameBytes+1), &got)
			if (err == nil) != tc.ok {
				t.Fatal("frame limit/shape acceptance differed", err)
			}
		})
	}
	if err := writeFrame(controlShortWriter{}, request); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal("short write reported success", err)
	}
	var output bytes.Buffer
	if err := writeFrame(&output, map[string]string{"large": strings.Repeat("x", maxFrameBytes)}); !errors.Is(err, ErrProtocol) || output.Len() != 0 {
		t.Fatal("oversized output wrote a partial frame", err)
	}
}

type controlShortWriter struct{}

func (controlShortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

func TestControlActualClientTimeoutAndPreCancelledContext(t *testing.T) {
	local := controlTestIdentity(t, -time.Hour, time.Hour)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		_, _ = io.Copy(io.Discard, conn)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if value, err := Describe(ctx, listener.Addr().String(), local, local.Fingerprint()); !errors.Is(err, context.DeadlineExceeded) || value != (Description{}) {
		t.Fatal("timeout returned successful metadata or wrong reason", err)
	}
	<-done
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	if value, err := Describe(ctx, listener.Addr().String(), local, local.Fingerprint()); !errors.Is(err, context.Canceled) || value != (Description{}) {
		t.Fatal("pre-cancelled request returned metadata", err)
	}
}
