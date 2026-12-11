//go:build windows

package ui

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/internal/extensions"
)

func TestLocalProfileConstructorsRejectInvalidCatalogBeforeOwners(t *testing.T) {
	previousServer, previousLauncher := globalHTTPServer, globalLauncher
	t.Cleanup(func() { globalHTTPServer, globalLauncher = previousServer, previousLauncher })
	invalid := &extensions.LocalAdapterCatalog{}
	if got, err := NewHTTPServerWithCatalog(nil, nil, nil, nil, nil, nil, nil, nil, nil, invalid); err == nil || got != nil || globalHTTPServer != previousServer {
		t.Fatal("invalid local catalog constructed or replaced a server owner")
	}
	if got, err := NewAppLauncherWithCatalog(nil, nil, nil, nil, nil, nil, nil, nil, nil, invalid); err == nil || got != nil || globalLauncher != previousLauncher || globalHTTPServer != previousServer {
		t.Fatal("invalid local catalog constructed or replaced a launcher owner")
	}
	server, err := NewHTTPServerWithCatalog(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil || server == nil || server.extensionManager != nil {
		t.Fatal("compatible default constructor unexpectedly initialized extension storage")
	}
}

func TestLocalProfileExistingHTTPApprovalAndSavedWorkspacePath(t *testing.T) {
	externalAccessUIProfile(t) // Isolated APPDATA, never maintainer settings.
	previous := globalHTTPServer
	t.Cleanup(func() { globalHTTPServer = previous })
	var upstreamReads atomic.Int32
	var invalid atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamReads.Add(1)
		if r.Method != http.MethodGet {
			t.Error("configured read changed method")
		}
		if invalid.Load() {
			io.WriteString(w, `{"sensor":{"value":null}}`)
			return
		}
		io.WriteString(w, `{"sensor":{"value":0}}`)
	}))
	defer upstream.Close()
	profile := extensions.HTTPProfile{SchemaVersion: 1, ID: "humidity-ui", Name: "<Humidity fixture>", Unit: "percent", Endpoint: upstream.URL + "/reading", ValuePath: []string{"sensor", "value"}, Simulated: true, Enabled: true}
	catalog, err := extensions.NewLocalHTTPProfileCatalog([]extensions.HTTPProfile{profile})
	if err != nil {
		t.Fatal("local fixture catalog failed")
	}
	definition, err := extensions.NewHTTPProfileAdapter(profile)
	if err != nil {
		t.Fatal("local fixture definition failed")
	}
	provider, err := extensions.NewAdapterServer(filepath.Join(t.TempDir(), "identity.dpapi"), definition, nil)
	if err != nil {
		t.Fatal("synthetic adapter initialization failed")
	}
	tlsHost := httptest.NewUnstartedServer(provider)
	tlsHost.TLS = provider.TLSConfig()
	tlsHost.StartTLS()
	defer tlsHost.Close()
	host, portText, err := net.SplitHostPort(tlsHost.Listener.Addr().String())
	if err != nil {
		t.Fatal("fixture endpoint failed")
	}
	port, _ := strconv.Atoi(portText)
	hs, err := NewHTTPServerWithCatalog(nil, nil, nil, nil, nil, nil, nil, nil, nil, catalog)
	if err != nil {
		t.Fatal("local catalog composition failed")
	}
	manager := hs.extensionCenter()
	w, source := workspaceFixture()
	source.extensions = manager
	hs.resourceWorkspaceOnce.Do(func() { hs.workspace = w })
	request := func(method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		data, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(data))
		if method == http.MethodPost {
			r.Header.Set("X-NearMitra-Workspace", "user-action")
		}
		out := httptest.NewRecorder()
		hs.handleExternalExtension(out, r)
		return out
	}
	legacy := request(http.MethodGet, "/api/extensions/external", nil)
	var legacyFields map[string]json.RawMessage
	if json.Unmarshal(legacy.Body.Bytes(), &legacyFields) != nil || len(legacyFields) != 3 || legacyFields["approved_manifests"] != nil {
		t.Fatal("default GET changed the exact v1 response envelope")
	}
	status := request(http.MethodGet, "/api/extensions/external?catalog=1", nil)
	var response struct {
		Approved []extensions.Manifest `json:"approved_manifests"`
	}
	if status.Code != http.StatusOK || json.Unmarshal(status.Body.Bytes(), &response) != nil || len(response.Approved) != 3 {
		t.Fatal("safe local choices not exposed through existing handler")
	}
	metadata, _ := json.Marshal(response.Approved)
	if strings.Contains(string(metadata), upstream.URL) || strings.Contains(string(metadata), "endpoint") || strings.Contains(string(metadata), "value_path") {
		t.Fatal("approved display metadata exposed local configuration")
	}
	operation := definition.Manifest.Capabilities[0].OperationID
	pair := map[string]any{"host": host, "port": port, "fingerprint": provider.Fingerprint(), "pairing_code": provider.PairingCode(), "operation_id": operation, "approved": false}
	if request(http.MethodPost, "/api/extensions/external/pair", pair).Code != http.StatusBadRequest {
		t.Fatal("missing explicit approval was accepted")
	}
	pair["approved"] = true
	pair["manifest"] = definition.Manifest
	if request(http.MethodPost, "/api/extensions/external/pair", pair).Code != http.StatusBadRequest {
		t.Fatal("pair request accepted remote registration metadata")
	}
	delete(pair, "manifest")
	pair["operation_id"] = "configured.http.unapproved.read"
	if request(http.MethodPost, "/api/extensions/external/pair", pair).Code != http.StatusBadRequest || provider.Counts().PairAttempts != 0 || upstreamReads.Load() != 0 {
		t.Fatal("unapproved operation reached adapter transport")
	}
	pair["operation_id"] = operation
	paired := request(http.MethodPost, "/api/extensions/external/pair?catalog=1", pair)
	if paired.Code != http.StatusOK || !manager.External().Snapshot().Enabled {
		t.Fatal("explicit local-profile pairing failed")
	}
	var mutationFields map[string]json.RawMessage
	if json.Unmarshal(paired.Body.Bytes(), &mutationFields) != nil || len(mutationFields) != 3 || mutationFields["approved_manifests"] != nil {
		t.Fatal("query parameter changed the exact mutation response envelope")
	}
	if request(http.MethodPost, "/api/extensions/external/test", nil).Code != http.StatusOK || upstreamReads.Load() != 0 {
		t.Fatal("metadata check read upstream")
	}
	if request(http.MethodPost, "/api/extensions/external/read", nil).Code != http.StatusOK {
		t.Fatal("explicit numeric read failed")
	}
	view := hs.resourceWorkspace().Snapshot()
	if len(view.ExtensionCapabilities) != 1 || view.ExtensionCapabilities[0].LastObservation == nil || view.ExtensionCapabilities[0].LastObservation.Value != 0 || view.ExtensionCapabilities[0].LastObservation.SourceKind != "configured_http_report" || view.ExtensionCapabilities[0].Stale {
		t.Fatal("typed zero and provenance did not reach saved Workspace")
	}
	for i := 0; i < 5; i++ {
		request(http.MethodGet, "/api/extensions/external", nil)
		hs.resourceWorkspace().Snapshot()
	}
	if upstreamReads.Load() != 1 || provider.Counts().Reads != 1 {
		t.Fatal("cached status or Workspace lookup made an extra read")
	}
	invalid.Store(true)
	request(http.MethodPost, "/api/extensions/external/read", nil)
	view = hs.resourceWorkspace().Snapshot()
	if view.ExtensionCapabilities[0].LastObservation.Value != 0 || !view.ExtensionCapabilities[0].Stale || manager.External().Snapshot().LastCheck.Status != "read_error" {
		t.Fatal("failed read replaced or refreshed saved zero")
	}
	if request(http.MethodPost, "/api/extensions/external/remove", nil).Code != http.StatusOK || len(hs.resourceWorkspace().Snapshot().ExtensionCapabilities) != 0 || provider.Counts().Revokes != 1 {
		t.Fatal("remove did not revoke and remove saved capability")
	}
	request(http.MethodPost, "/api/extensions/external/read", nil)
	if upstreamReads.Load() != 2 || provider.Counts().Reads != 2 {
		t.Fatal("read after removal reached adapter")
	}
}
