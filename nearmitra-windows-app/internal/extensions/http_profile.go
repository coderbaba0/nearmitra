package extensions

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"nearmitra-windows-app/internal/resource"
)

const HTTPProfileLimit = 4096
const HTTPReadingLimit = 4096

var ErrHTTPProfileInvalid = errors.New("invalid HTTP profile: check schema, required fields, private endpoint, unit and value_path")
var ErrHTTPProfileDisabled = errors.New("HTTP profile is disabled; no connection was opened")
var ErrHTTPProfileRead = errors.New("configured HTTP report unavailable or invalid")

// HTTPProfile is local operator configuration, never a remote read argument.
// Units/provenance are declarations; no conversion or measurement-time claim.
type HTTPProfile struct {
	SchemaVersion int      `json:"schema_version"`
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Unit          string   `json:"unit"`
	Endpoint      string   `json:"endpoint"`
	ValuePath     []string `json:"value_path"`
	Simulated     bool     `json:"simulated"`
	Enabled       bool     `json:"enabled"`
}

var httpProfileUnit = regexp.MustCompile(`^[A-Za-z0-9%][A-Za-z0-9%_./^-]{0,31}$`)
var httpProfileKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)

func normalizeHTTPProfile(p HTTPProfile) (HTTPProfile, error) {
	if p.SchemaVersion != 1 || !resource.ValidExtensionIdentifier(p.ID) || len(p.ID) > 32 || strings.TrimSpace(p.Name) == "" || len(p.Name) > 128 || !utf8.ValidString(p.Name) || strings.IndexFunc(p.Name, unicode.IsControl) >= 0 || !httpProfileUnit.MatchString(p.Unit) || len(p.ValuePath) < 1 || len(p.ValuePath) > 8 || len(p.Endpoint) > 1024 {
		return HTTPProfile{}, ErrHTTPProfileInvalid
	}
	for _, key := range p.ValuePath {
		if !httpProfileKey.MatchString(key) {
			return HTTPProfile{}, ErrHTTPProfileInvalid
		}
	}
	u, err := url.Parse(p.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Opaque != "" || u.User != nil || u.Fragment != "" || u.RawFragment != "" || u.RawQuery != "" || u.ForceQuery || len(u.Path) > 512 || strings.ContainsAny(u.Path, "\x00\r\n\\") {
		return HTTPProfile{}, ErrHTTPProfileInvalid
	}
	ip, err := netip.ParseAddr(u.Hostname())
	if err != nil || !ip.Is4() || (!ip.IsPrivate() && !ip.IsLoopback()) {
		return HTTPProfile{}, ErrHTTPProfileInvalid
	}
	portText := u.Port()
	port := 80
	if u.Scheme == "https" {
		port = 443
	}
	if portText != "" {
		port, err = strconv.Atoi(portText)
		if err != nil || port < 1 || port > 65535 || strconv.Itoa(port) != portText {
			return HTTPProfile{}, ErrHTTPProfileInvalid
		}
	} else if strings.HasSuffix(u.Host, ":") {
		return HTTPProfile{}, ErrHTTPProfileInvalid
	}
	u.Host = net.JoinHostPort(ip.String(), strconv.Itoa(port))
	if u.Path == "" {
		u.Path = "/"
	}
	p.Endpoint = u.String()
	p.ValuePath = append([]string(nil), p.ValuePath...)
	return p, nil
}

func ParseHTTPProfile(data []byte) (HTTPProfile, error) {
	if len(data) > HTTPProfileLimit {
		return HTTPProfile{}, ErrHTTPProfileInvalid
	}
	parsed, err := decodeHTTPJSON(data)
	object, ok := parsed.(map[string]any)
	if err != nil || !ok || len(object) != 8 {
		return HTTPProfile{}, ErrHTTPProfileInvalid
	}
	allowed := map[string]bool{"schema_version": true, "id": true, "name": true, "unit": true, "endpoint": true, "value_path": true, "simulated": true, "enabled": true}
	for key := range object {
		if !allowed[key] {
			return HTTPProfile{}, ErrHTTPProfileInvalid
		}
	}
	var wire struct {
		SchemaVersion int      `json:"schema_version"`
		ID            string   `json:"id"`
		Name          string   `json:"name"`
		Unit          string   `json:"unit"`
		Endpoint      string   `json:"endpoint"`
		ValuePath     []string `json:"value_path"`
		Simulated     *bool    `json:"simulated"`
		Enabled       *bool    `json:"enabled"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&wire) != nil || wire.Simulated == nil || wire.Enabled == nil {
		return HTTPProfile{}, ErrHTTPProfileInvalid
	}
	return normalizeHTTPProfile(HTTPProfile{SchemaVersion: wire.SchemaVersion, ID: wire.ID, Name: wire.Name, Unit: wire.Unit, Endpoint: wire.Endpoint, ValuePath: wire.ValuePath, Simulated: *wire.Simulated, Enabled: *wire.Enabled})
}

// Strict bounded JSON rejects decoded duplicate keys, including escaped aliases.
// Arrays are allowed as bounded metadata, never as executable mapping expressions.
func decodeHTTPJSON(data []byte) (any, error) {
	if len(data) > HTTPReadingLimit || !utf8.Valid(data) {
		return nil, ErrHTTPProfileRead
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	members, nodes := 0, 0
	var value func(int) (any, error)
	value = func(depth int) (any, error) {
		nodes++
		if depth > 16 || nodes > 512 {
			return nil, ErrHTTPProfileRead
		}
		token, err := decoder.Token()
		if err != nil {
			return nil, ErrHTTPProfileRead
		}
		delim, compound := token.(json.Delim)
		if !compound {
			return token, nil
		}
		switch delim {
		case '{':
			object := make(map[string]any)
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, ErrHTTPProfileRead
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, ErrHTTPProfileRead
				}
				if _, exists := object[key]; exists {
					return nil, ErrHTTPProfileRead
				}
				members++
				if members > 128 {
					return nil, ErrHTTPProfileRead
				}
				child, err := value(depth + 1)
				if err != nil {
					return nil, err
				}
				object[key] = child
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim('}') {
				return nil, ErrHTTPProfileRead
			}
			return object, nil
		case '[':
			array := make([]any, 0)
			for decoder.More() {
				child, err := value(depth + 1)
				if err != nil {
					return nil, err
				}
				array = append(array, child)
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim(']') {
				return nil, ErrHTTPProfileRead
			}
			return array, nil
		}
		return nil, ErrHTTPProfileRead
	}
	result, err := value(0)
	if err != nil {
		return nil, err
	}
	if _, err = decoder.Token(); err != io.EOF {
		return nil, ErrHTTPProfileRead
	}
	return result, nil
}

type httpProfileProvider struct{ profile HTTPProfile }

// Creation freezes configuration and performs no HTTP request. The operation's
// full canonical scope digest prevents an old grant from following a new target.
func NewHTTPProfileAdapter(profile HTTPProfile) (AdapterDefinition, error) {
	p, err := normalizeHTTPProfile(profile)
	if err != nil {
		return AdapterDefinition{}, err
	}
	if !p.Enabled {
		return AdapterDefinition{}, ErrHTTPProfileDisabled
	}
	canonical, err := json.Marshal(p)
	if err != nil || len(canonical) > HTTPProfileLimit {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	digest := sha256.Sum256(canonical)
	scope := hex.EncodeToString(digest[:])
	manifest := Manifest{SchemaVersion: 1, ID: "nearmitra.http-profile." + p.ID, Name: p.Name, Version: "1.0.0", Category: "device_adapter", SupportedHosts: []string{"windows"}, Capabilities: []Capability{{OperationID: "configured.http." + p.ID + "." + scope + ".read", Name: "Read configured HTTP value", Access: "read", ValueType: "number", Unit: p.Unit, Simulated: p.Simulated}}, RequestedPermissions: []string{SensorReadPermission}}
	registration := adapterRegistration{manifest: manifest, instancePrefix: "adapter.", sourceSuffix: "." + p.ID + "." + scope, sourceKind: "configured_http_report"}
	if _, err := newAdapterCatalog([]adapterRegistration{registration}); err != nil {
		return AdapterDefinition{}, ErrHTTPProfileInvalid
	}
	return AdapterDefinition{Manifest: resource.CloneExtensionManifest(manifest), Provider: &httpProfileProvider{profile: p}, registration: &registration}, nil
}
func (p *httpProfileProvider) Read(parent context.Context) (AdapterValue, error) {
	if err := parent.Err(); err != nil {
		return AdapterValue{}, err
	}
	ctx, cancel := context.WithTimeout(parent, externalTimeout)
	defer cancel()
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 8192, DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext, TLSHandshakeTimeout: 2 * time.Second, ResponseHeaderTimeout: externalTimeout, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: externalTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect_refused") }}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.profile.Endpoint, nil)
	if err != nil {
		return AdapterValue{}, ErrHTTPProfileRead
	}
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	failure := func() (AdapterValue, error) {
		if ctx.Err() != nil {
			return AdapterValue{}, ctx.Err()
		}
		return AdapterValue{}, ErrHTTPProfileRead
	}
	if err != nil {
		return failure()
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return failure()
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, HTTPReadingLimit+1))
	if err != nil || len(data) > HTTPReadingLimit {
		return failure()
	}
	parsed, err := decodeHTTPJSON(data)
	if err != nil {
		return failure()
	}
	var selected any = parsed
	for _, key := range p.profile.ValuePath {
		object, ok := selected.(map[string]any)
		if !ok {
			return failure()
		}
		var found bool
		selected, found = object[key]
		if !found {
			return failure()
		}
	}
	number, ok := selected.(json.Number)
	if !ok {
		return failure()
	}
	reading, err := number.Float64()
	if err != nil || math.IsNaN(reading) || math.IsInf(reading, 0) {
		return failure()
	}
	if ctx.Err() != nil {
		return failure()
	}
	return AdapterValue{Number: &reading}, nil
}
