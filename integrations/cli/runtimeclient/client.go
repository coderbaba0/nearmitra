package runtimeclient

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/protocols/runtimeapi"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/runtimeoptions"
)

var ErrUnavailable = errors.New("local runtime unavailable or its bounded authenticated response could not be established; no automatic start or resource retry was attempted")

type Client struct {
	bootstrap func(context.Context) audioipc.UIBootstrap
	origin    string
	client    *http.Client
}

// Ports are constructor-only adaptation of the existing bootstrap/HTTP client.
// They do not issue credentials, create a host, or grant resource authority.
type Ports struct {
	Bootstrap func(context.Context) audioipc.UIBootstrap
	Origin    string
	HTTP      *http.Client
}

// DefaultPorts allocates a lazy local-only HTTP client and performs no I/O.
func DefaultPorts() Ports {
	return Ports{Bootstrap: audioipc.ReadUIBootstrap, Origin: "http://127.0.0.1:43880", HTTP: &http.Client{
		Timeout:       6 * time.Second,
		Transport:     &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: time.Second}).DialContext, ResponseHeaderTimeout: 5 * time.Second, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func New() *Client { return NewWithPorts(DefaultPorts()) }

func NewWithPorts(ports Ports) *Client {
	return &Client{bootstrap: ports.Bootstrap, origin: ports.Origin, client: ports.HTTP}
}

func NewRequestID() (string, error) {
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", ErrUnavailable
	}
	return hex.EncodeToString(nonce[:]), nil
}

func (c *Client) post(ctx context.Context, path, token string, input any, output any) (int, error) {
	data, err := json.Marshal(input)
	if err != nil {
		return 0, ErrUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.origin+path, bytes.NewReader(data))
	if err != nil {
		return 0, ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.origin)
	req.Header.Set("X-NearMitra-Workspace", "user-action")
	if token != "" {
		req.Header.Set(runtimeapi.SessionHeader, token)
	}
	response, err := c.client.Do(req)
	if err != nil {
		return 0, ErrUnavailable
	}
	defer response.Body.Close()
	data, err = io.ReadAll(io.LimitReader(response.Body, runtimeapi.ResponseLimit+1))
	if err != nil || len(data) > runtimeapi.ResponseLimit {
		return 0, ErrUnavailable
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(output) != nil {
		return 0, ErrUnavailable
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return 0, ErrUnavailable
	}
	return response.StatusCode, nil
}

func (c *Client) Execute(ctx context.Context, request runtimeapi.Request) (runtimeapi.Response, error) {
	var reply runtimeapi.Response
	data, err := json.Marshal(request)
	if err != nil {
		return reply, runtimeoptions.ErrOptions
	}
	if _, err = runtimeapi.DecodeRequest(data); err != nil || request.Operation == "detach" {
		return reply, runtimeoptions.ErrOptions
	}
	if ctx == nil || c.bootstrap == nil || c.client == nil || c.origin == "" {
		return reply, ErrUnavailable
	}
	bootstrap := c.bootstrap(ctx) // Existing current-user pipe verifies server SID.
	now := time.Now()
	if bootstrap.Version != 1 || !bootstrap.Available || bootstrap.Origin != c.origin || !runtimeapi.ValidRequestID(bootstrap.Ticket) || !bootstrap.ExpiresAt.After(now) || bootstrap.ExpiresAt.After(now.Add(time.Minute)) {
		return reply, ErrUnavailable
	}
	var session struct {
		Version   int       `json:"version"`
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	code, err := c.post(ctx, "/api/local/session", "", map[string]string{"ticket": bootstrap.Ticket, "purpose": "command"}, &session)
	if err != nil || code != 200 || session.Version != 1 || !runtimeapi.ValidRequestID(session.Token) || !session.ExpiresAt.After(time.Now()) || session.ExpiresAt.After(time.Now().Add(31*time.Second)) {
		return reply, ErrUnavailable
	}
	// One invocation owns one short command session. Even a failed command gets
	// a best-effort, independently bounded detach; no resource command is retried.
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		id, err := NewRequestID()
		if err != nil {
			return
		}
		var detached runtimeapi.Response
		_, _ = c.post(cleanup, runtimeapi.CommandPath, session.Token, runtimeapi.Request{Version: 1, RequestID: id, Operation: "detach"}, &detached)
	}()
	code, err = c.post(ctx, runtimeapi.CommandPath, session.Token, request, &reply)
	if err != nil || reply.Version != 1 || reply.RequestID != request.RequestID || (reply.Mode != "headless" && reply.Mode != "desktop") || reply.Status == "" || code < 200 || code >= 500 || code >= 300 && code < 400 || code != 200 && CommandSucceeded(reply.Status) {
		return runtimeapi.Response{}, ErrUnavailable
	}
	return reply, nil
}

func Run(ctx context.Context, operation string, selection *extensions.ExternalSelection, out, diagnostics io.Writer) int {
	id, err := NewRequestID()
	if err != nil {
		fmt.Fprintln(diagnostics, ErrUnavailable)
		return 1
	}
	bounded, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	reply, err := New().Execute(bounded, runtimeapi.Request{Version: 1, RequestID: id, Operation: operation, Selection: selection})
	if err != nil {
		fmt.Fprintln(diagnostics, ErrUnavailable)
		return 1
	}
	// JSON contains only the versioned public projection, never bootstrap/session
	// material, raw configured endpoints, provider bodies or credentials.
	if json.NewEncoder(out).Encode(reply) != nil {
		fmt.Fprintln(diagnostics, "Could not write command result.")
		return 1
	}
	if CommandSucceeded(reply.Status) {
		return 0
	}
	return 1
}

func CommandSucceeded(status string) bool {
	return status == "ok" || status == "observed" || status == "revoked_local" || status == "shutdown_requested"
}
