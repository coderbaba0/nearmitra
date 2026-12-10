package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/resource"
)

const LocalOllamaInferenceID = resource.LocalOllamaInferenceID
const localOllamaProbeTimeout = 3 * time.Second

// One process-local metadata dispatch owner, not inference capacity or a grant.
// Separate desktop/MCP processes do not share this limit. Never queue probes.
var localOllamaProbeAdmission = resource.NewSharedAdmission(2)
var localOllamaProbeSequence atomic.Uint64

// Winsock errors are distinct from Go's synthetic POSIX errno values on Windows.
const (
	wsaConnectionRefused  syscall.Errno = 10061
	wsaHostUnreachable    syscall.Errno = 10065
	wsaNetworkUnreachable syscall.Errno = 10051
)

// LocalOllamaObservation reports metadata availability only. It neither loads a
// model nor proves inference success, execution device, or permission to share.
type LocalOllamaObservation = resource.LocalOllamaObservation

// DiscoverLocalOllama checks one immutable config snapshot, only when requested.
// A dedicated metadata client leaves generation's client and behavior unchanged.
func DiscoverLocalOllama(ctx context.Context, cfg models.AIConfig) (result LocalOllamaObservation) {
	result = LocalOllamaObservation{OperationID: LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Model: cfg.OllamaModel, Status: "unavailable"}
	defer func() { result.ObservedAt = time.Now() }()
	if cfg.Provider != "ollama" {
		result.Reason = "Ollama is not the configured My AI provider."
		return
	}
	if !cfg.Enabled || strings.TrimSpace(cfg.OllamaModel) == "" {
		result.Reason = "Enable My AI and select an Ollama model."
		return
	}
	endpoint := cfg.OllamaURL
	if endpoint == "" {
		endpoint = "http://127.0.0.1:11434"
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		result.Reason = "The Ollama endpoint configuration is invalid."
		return
	}
	result.Status = "unknown"
	if !localOllamaHost(u.Hostname()) {
		result.Reason = "The configured endpoint is outside Windows-local discovery; it was not contacted."
		return
	}
	result.LocalEndpoint = true
	ctx, cancel := context.WithTimeout(ctx, localOllamaProbeTimeout)
	defer cancel()
	scope, ok := localOllamaMetadataScope(u.String(), cfg.OllamaModel)
	if !ok {
		result.Reason = "Local metadata admission is unavailable."
		return
	}
	lease, err := localOllamaProbeAdmission.Acquire(ctx, scope, resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scope})
	if err != nil {
		result.Reason = "Local metadata admission is unavailable."
		if errors.Is(err, resource.ErrAdmissionBusy) {
			result.Reason = "Local Ollama metadata checks are busy; retry this on-demand check."
		} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			result.Reason = "The metadata check was cancelled or timed out."
		}
		return
	}
	// Body/transport cleanup below runs before release. Cancellation does not
	// free a still-executing request or assert the server has stopped its work.
	defer lease.Release()
	// Never use an environment proxy or resolve localhost through DNS. Recheck
	// the dial destination as well as the URL; redirects are never followed.
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil || !localOllamaHost(host) {
				return nil, errors.New("non-local metadata destination")
			}
			if strings.EqualFold(host, "localhost") {
				host = "127.0.0.1"
			}
			return (&net.Dialer{Timeout: localOllamaProbeTimeout}).DialContext(ctx, network, net.JoinHostPort(host, port))
		},
		TLSHandshakeTimeout: localOllamaProbeTimeout,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: localOllamaProbeTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	u.Path = strings.TrimRight(u.Path, "/") + "/api/tags"
	u.RawPath = ""
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		result.Reason = "Could not construct the local metadata request."
		return
	}
	response, err := client.Do(request)
	if err != nil {
		result.Reason = "Local runtime readiness could not be established."
		var networkError net.Error
		switch {
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded), errors.As(err, &networkError) && networkError.Timeout():
			result.Reason = "The metadata check was cancelled or timed out."
		case errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, syscall.EHOSTUNREACH), errors.Is(err, syscall.ENETUNREACH),
			errors.Is(err, wsaConnectionRefused), errors.Is(err, wsaHostUnreachable), errors.Is(err, wsaNetworkUnreachable):
			result.Status = "unavailable"
			result.Reason = "The local Ollama runtime is unreachable; this does not establish whether it is stopped or uninstalled."
		}
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		result.Reason = "The runtime did not return successful model metadata; redirects are not followed."
		return
	}
	const maximumMetadata = 1 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maximumMetadata+1))
	if err != nil {
		result.Reason = "The metadata response could not be completed."
		return
	}
	var metadata struct {
		Models *[]struct {
			Name  string `json:"name"`
			Model string `json:"model"`
		} `json:"models"`
	}
	if len(body) > maximumMetadata || json.Unmarshal(body, &metadata) != nil || metadata.Models == nil {
		result.Reason = "The runtime returned invalid model metadata."
		return
	}
	for _, model := range *metadata.Models {
		name := model.Name
		if name == "" {
			name = model.Model
		}
		if strings.TrimSpace(name) == "" {
			result.ModelFound = false
			result.Reason = "The runtime returned invalid model metadata."
			return
		}
		if ollamaModelName(name) == ollamaModelName(cfg.OllamaModel) {
			result.ModelFound = true
		}
	}
	result.RuntimeAnswered = true
	result.Status = "unavailable"
	result.Reason = "The selected model is not listed by the local runtime."
	if result.ModelFound {
		result.Status = "available"
		result.Reason = "The local runtime lists the selected model; inference has not been tested."
	}
	return
}

func localOllamaMetadataScope(endpoint, model string) (resource.AdmissionScope, bool) {
	var sequence uint64
	for {
		previous := localOllamaProbeSequence.Load()
		if previous == ^uint64(0) {
			return resource.AdmissionScope{}, false
		}
		if localOllamaProbeSequence.CompareAndSwap(previous, previous+1) {
			sequence = previous + 1
			break
		}
	}
	// A configuration target hash is an identity for this probe's selection,
	// not authenticated device identity. Do not retain a raw endpoint in scope.
	target := sha256.New()
	_, _ = io.WriteString(target, endpoint)
	_, _ = target.Write([]byte{0})
	_, _ = io.WriteString(target, model)
	return resource.AdmissionScope{
		// The trusted adapter's role after local configuration checks; this is
		// neither a caller credential nor a remote permission decision.
		Principal: resource.PrincipalRef{Namespace: "local-metadata-provider", Key: [32]byte{1}},
		RequestID: strconv.FormatUint(sequence, 10), OperationID: LocalOllamaInferenceID,
		Action: "describe", RequestedResourceID: hex.EncodeToString(target.Sum(nil)),
	}, true
}

func localOllamaHost(host string) bool {
	return strings.EqualFold(host, "localhost") || net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback()
}

// Ollama's untagged model spelling selects :latest; registry ports do not
// count as model tags. Explicit tags remain distinct and case is preserved.
func ollamaModelName(name string) string {
	if strings.LastIndex(name, ":") <= strings.LastIndex(name, "/") {
		return name + ":latest"
	}
	return name
}
