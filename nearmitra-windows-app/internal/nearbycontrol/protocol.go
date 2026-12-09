package nearbycontrol

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"nearmitra-windows-app/internal/identity"
)

// This experimental internal profile is separate from legacy Nearby traffic
// and adapter v1. It is not an Android compatibility or public SDK contract.
const DescribeOperation = "windows.control.describe"
const controlProfile = "nearmitra-nearby-control/1"
const protocolVersion = 1
const maxFrameBytes = 4096
const connectionTimeout = 5 * time.Second
const maxLifetime = 10 * time.Minute
const maxConnections = 8

var (
	ErrConfiguration = errors.New("invalid nearby control configuration")
	ErrIdentity      = errors.New("nearby control identity unavailable")
	ErrUnauthorized  = errors.New("nearby control peer or scope not approved")
	ErrProtocol      = errors.New("unsupported or invalid nearby control message")
	ErrUnavailable   = errors.New("nearby control channel unavailable")
	ErrShutdown      = errors.New("nearby control shutdown not yet complete")
)

// Description contains constant protocol metadata only. No device/provider
// enumeration, saved resource data, transport address or key is returned.
type Description struct {
	Version   int    `json:"version"`
	Profile   string `json:"profile"`
	Operation string `json:"operation"`
	Owner     string `json:"owner"`
	Access    string `json:"access"`
}

func description() Description {
	return Description{Version: protocolVersion, Profile: controlProfile, Operation: DescribeOperation, Owner: "windows", Access: "read_only_metadata"}
}

type challengeFrame struct {
	Version   int    `json:"version"`
	Type      string `json:"type"`
	Profile   string `json:"profile"`
	RequestID string `json:"request_id"`
	Operation string `json:"operation"`
}

type requestFrame struct {
	Version   int    `json:"version"`
	Type      string `json:"type"`
	RequestID string `json:"request_id"`
	Operation string `json:"operation"`
}

type responseFrame struct {
	Version     int         `json:"version"`
	Type        string      `json:"type"`
	RequestID   string      `json:"request_id"`
	Description Description `json:"description"`
}

func newRequestID() (string, error) {
	var value [32]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", ErrUnavailable
	}
	return hex.EncodeToString(value[:]), nil
}

func validRequestID(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32 && value == strings.ToLower(value)
}

func validateAddress(address string, listen bool) error {
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return ErrConfiguration
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.Is4() || (!ip.IsLoopback() && !ip.IsPrivate()) {
		return ErrConfiguration
	}
	port, err := strconv.Atoi(portText)
	if err != nil || (port == 0 && (!listen || !ip.IsLoopback())) || (port != 0 && (port < 1024 || port > 65535)) {
		return ErrConfiguration
	}
	return nil
}

func verifyPeer(state tls.ConnectionState, approvedPin string, now time.Time) error {
	if state.Version != tls.VersionTLS13 || state.NegotiatedProtocol != controlProfile || len(state.PeerCertificates) != 1 {
		return ErrUnauthorized
	}
	cert := state.PeerCertificates[0]
	if validatePeerCertificate(cert, now) != nil || identity.FingerprintSPKI(cert.RawSubjectPublicKeyInfo) != approvedPin {
		return ErrUnauthorized
	}
	return nil
}

func readFrame(reader *bufio.Reader, value any) error {
	data, err := reader.ReadSlice('\n')
	if err != nil || len(data) > maxFrameBytes {
		return ErrProtocol
	}
	data = data[:len(data)-1]
	var fields []string
	switch value.(type) {
	case *challengeFrame:
		fields = []string{"version", "type", "profile", "request_id", "operation"}
	case *requestFrame:
		fields = []string{"version", "type", "request_id", "operation"}
	case *responseFrame:
		fields = []string{"version", "type", "request_id", "description"}
	default:
		return ErrProtocol
	}
	// encoding/json otherwise accepts duplicate keys and case-insensitive field
	// aliases. This closed experimental envelope has exact, unambiguous names.
	if !exactObjectFields(data, fields, true) {
		return ErrProtocol
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(value) != nil {
		return ErrProtocol
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return ErrProtocol
	}
	return nil
}

func exactObjectFields(data []byte, allowed []string, inspectDescription bool) bool {
	decoder := json.NewDecoder(bytes.NewReader(data))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return false
	}
	seen := make(map[string]bool, len(allowed))
	for decoder.More() {
		token, err := decoder.Token()
		name, ok := token.(string)
		if err != nil || !ok || seen[name] {
			return false
		}
		known := false
		for _, field := range allowed {
			known = known || field == name
		}
		if !known {
			return false
		}
		seen[name] = true
		var raw json.RawMessage
		if decoder.Decode(&raw) != nil {
			return false
		}
		if inspectDescription && name == "description" && !exactObjectFields(raw, []string{"version", "profile", "operation", "owner", "access"}, false) {
			return false
		}
	}
	end, err := decoder.Token()
	var trailing any
	return err == nil && end == json.Delim('}') && decoder.Decode(&trailing) == io.EOF
}

func writeFrame(writer io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil || len(data)+1 > maxFrameBytes {
		return ErrProtocol
	}
	data = append(data, '\n')
	n, err := writer.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}
