package extensions

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"nearmitra-windows-app/internal/identity"
)

const ExternalSimulatorID = "nearmitra.external-temperature-simulator"
const ExternalTemperatureID = "simulator.external.temperature.read"
const externalPrefix = "/extension/v1/"
const externalTimeout = 3 * time.Second

func ExternalManifest() Manifest {
	m := simulatorManifest()
	m.ID = ExternalSimulatorID
	m.Name = "External Temperature Simulator"
	m.Capabilities[0].OperationID = ExternalTemperatureID
	return m
}
func fingerprint(cert *x509.Certificate) string {
	return identity.FingerprintSPKI(cert.RawSubjectPublicKeyInfo)
}
func instanceID(pin string) string { return "simulator." + pin }
func validPin(pin string) bool {
	return identity.ValidSPKIPin(pin)
}
func validSecret(secret string) bool {
	b, err := hex.DecodeString(secret)
	return err == nil && len(b) == 32 && secret == strings.ToLower(secret)
}
func validateEndpoint(host string, port int) error {
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.Is4() || (!ip.IsLoopback() && !ip.IsPrivate()) || port < 1024 || port > 65535 {
		return errors.New("Use a literal private-LAN or loopback IPv4 address and port 1024–65535")
	}
	return nil
}
func ValidateExternalEndpoint(host string, port int) error { return validateEndpoint(host, port) }

type externalReply struct {
	Version     int          `json:"version"`
	InstanceID  string       `json:"instance_id"`
	Manifest    *Manifest    `json:"manifest,omitempty"`
	OperationID string       `json:"operation_id,omitempty"`
	GrantToken  string       `json:"grant_token,omitempty"`
	Observation *Observation `json:"observation,omitempty"`
	Error       string       `json:"error,omitempty"`
}
type pairRequest struct {
	Version     int    `json:"version"`
	OperationID string `json:"operation_id"`
	PairingCode string `json:"pairing_code"`
}

func validateExternalManifest(m *Manifest) error {
	if m == nil || ValidateManifest(*m) != nil || len(m.Capabilities) != 1 {
		return errors.New("Unsupported external adapter manifest")
	}
	expected, err := adapterManifest(m.Capabilities[0].OperationID)
	if err != nil {
		return err
	}
	c, want := m.Capabilities[0], expected.Capabilities[0]
	if m.ID != expected.ID || m.Category != expected.Category || c.ValueType != want.ValueType || c.Unit != want.Unit || c.Simulated != want.Simulated || m.RequestedPermissions[0] != expected.RequestedPermissions[0] {
		return errors.New("Manifest does not match the approved adapter capability")
	}
	return nil
}

// No proxy, DNS, redirects, connection pool, TOFU or default certificate bypass.
// The explicit SPKI pin is the trust root; TLS proves possession of its key.
func externalCall(ctx context.Context, call adapterRequest) (adapterCallResult, error) {
	c, action, body := call.config, call.action, call.body
	var reply externalReply
	if err := validateEndpoint(c.Host, c.Port); err != nil {
		return adapterCallResult{}, err
	}
	if !validPin(c.Pin) {
		return adapterCallResult{}, errors.New("A full SHA-256 identity fingerprint is required")
	}
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true, DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext, TLSHandshakeTimeout: 2 * time.Second,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, VerifyConnection: func(state tls.ConnectionState) error {
			if len(state.PeerCertificates) == 0 {
				return errors.New("identity_mismatch")
			}
			cert := state.PeerCertificates[0]
			if fingerprint(cert) != c.Pin || time.Now().Before(cert.NotBefore) || time.Now().After(cert.NotAfter) {
				return errors.New("identity_mismatch")
			}
			return nil
		}}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: externalTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect_refused") }}
	method := http.MethodGet
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return adapterCallResult{}, err
		}
		reader = bytes.NewReader(data)
		method = http.MethodPost
	}
	request, err := http.NewRequestWithContext(ctx, method, "https://"+net.JoinHostPort(c.Host, strconv.Itoa(c.Port))+externalPrefix+action, reader)
	if err != nil {
		return adapterCallResult{}, errors.New("Invalid extension request")
	}
	if action != "pair" {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		if strings.Contains(err.Error(), "identity_mismatch") {
			return adapterCallResult{}, errors.New("identity_mismatch")
		}
		if strings.Contains(err.Error(), "redirect_refused") {
			return adapterCallResult{}, errors.New("redirect_refused")
		}
		if ctx.Err() != nil {
			return adapterCallResult{}, ctx.Err()
		}
		var n net.Error
		if errors.As(err, &n) && n.Timeout() {
			return adapterCallResult{}, context.DeadlineExceeded
		}
		return adapterCallResult{}, errors.New("offline") // no endpoint/credential/raw transport error in diagnostics
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 16385))
	if err != nil || len(data) > 16384 || json.Unmarshal(data, &reply) != nil || reply.Version != 1 {
		return adapterCallResult{}, errors.New("invalid_metadata")
	}
	if response.StatusCode == http.StatusUnauthorized {
		return adapterCallResult{}, errors.New("access_rejected")
	}
	if response.StatusCode != 200 {
		if reply.Error == "simulated_offline" {
			return adapterCallResult{}, errors.New("offline")
		}
		if reply.Error == "simulated_read_error" || reply.Error == "provider_read_error" {
			return adapterCallResult{}, errors.New("read_error")
		}
		return adapterCallResult{}, fmt.Errorf("Extension request rejected (HTTP %d)", response.StatusCode)
	}
	if reply.InstanceID != adapterInstanceID(c.Pin, selectedOperation(c)) {
		return adapterCallResult{}, errors.New("identity_mismatch")
	}
	if action == "read" && selectedOperation(c) == ExternalTemperatureID {
		// A missing/null number is not a valid zero reading.
		var wire struct {
			Observation *struct {
				Value *float64 `json:"value"`
			} `json:"observation"`
		}
		if json.Unmarshal(data, &wire) != nil || wire.Observation == nil || wire.Observation.Value == nil {
			return adapterCallResult{}, errors.New("invalid_observation")
		}
	}
	// Pin syntax alone is not proof of key possession. Only the successful
	// response from this call's own pinned TLS transport can supply this binding.
	state := response.TLS
	if state == nil || !state.HandshakeComplete || state.Version != tls.VersionTLS13 || len(state.PeerCertificates) == 0 || state.PeerCertificates[0] == nil {
		return adapterCallResult{}, errInvalidTransportResult
	}
	observedPin := fingerprint(state.PeerCertificates[0])
	if observedPin != c.Pin {
		return adapterCallResult{}, errInvalidTransportResult
	}
	return adapterCallResult{reply: reply, binding: &verifiedAdapterBinding{
		attempt: call.attempt, host: c.Host, port: c.Port, pin: observedPin,
		operation: selectedOperation(c), action: action, instance: adapterInstanceID(c.Pin, selectedOperation(c)),
	}}, nil
}
