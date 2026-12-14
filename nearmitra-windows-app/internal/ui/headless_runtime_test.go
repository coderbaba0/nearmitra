//go:build windows

package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/resource"
)

func TestHeadlessResourceHostFacadeDoesNotConstructOrReplaceUI(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	previous := globalHTTPServer
	t.Cleanup(func() { globalHTTPServer = previous })
	if host, err := NewResourceHost(&extensions.LocalAdapterCatalog{}); err == nil || host != nil || globalHTTPServer != previous {
		t.Fatal("invalid catalog replaced a desktop owner")
	}
	host, err := NewResourceHost(nil)
	if err != nil || host == nil || globalHTTPServer != previous {
		t.Fatal("resource-only constructor used or replaced the desktop owner", err)
	}
	if err := host.Run(nil); err == nil {
		t.Fatal("facade admitted a missing root")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := host.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("facade admitted a cancelled root", err)
	}
}

func TestHeadlessResourcePortsKeepMediaModelScaleUnavailable(t *testing.T) {
	hs, _, _, _ := runtimeCommandFixture(t)
	token := hs.audioState.Start("synthetic-desktop-endpoint", time.Now())
	defer hs.audioState.End(token)
	ports := hs.resourceOnlyPorts()
	if ports.Peers() != nil || ports.Phone(context.Background(), "synthetic-phone") != nil || ports.Audio().Available || ports.Audio().Session != nil ||
		ports.Local(context.Background()).Status != "unknown" || ports.Scale().LatestAttempt.Status != "unavailable" || ports.Extensions != hs.extensionCenter() {
		t.Fatal("headless ports exposed desktop capture or activated an unhosted provider")
	}
	if !hs.audioState.Snapshot().Active {
		t.Fatal("headless unavailable projection altered an existing audio observation owner")
	}
}

func TestHeadlessRoutesDenyLegacyUnboundAndDesktopOperations(t *testing.T) {
	hs, f, preferences, access := runtimeCommandFixture(t)
	browser := runtimeCommandSession(t, f, "")
	command := runtimeCommandSession(t, f, localCommandSessionPurpose)
	handler := hs.localHTTPServer().Handler
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/extensions/external/read"},
		{http.MethodPost, "/api/extensions/external/remove"},
		{http.MethodPost, "/api/extensions/external/test"},
		{http.MethodGet, "/api/audio/devices"},
		{http.MethodPost, "/api/audio/loopback"},
		{http.MethodPost, "/api/resources/check"},
		{http.MethodPost, "/api/resources/scale/read"},
		{http.MethodPost, "/api/discovery/rescan"},
		{http.MethodPost, "/api/chat/send"},
		{http.MethodPost, "/api/call/invite"},
		{http.MethodPost, "/api/iot/toggle"},
		{http.MethodPost, "/api/ai/query"},
		{http.MethodPost, "/api/wan/toggle"},
	} {
		r := ingressRequest(route.method, route.path, strings.NewReader(`{}`))
		r.Header.Set(localSessionHeader, browser.Token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusServiceUnavailable && w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("headless route %s unexpectedly reached desktop/unbound operation: %d", route.path, w.Code)
		}
	}
	for _, path := range []string{"/api/extensions", "/api/extensions/external", "/api/resources/workspace"} {
		w := httptest.NewRecorder()
		r := ingressRequest(http.MethodGet, path, nil)
		r.Header.Set(localSessionHeader, command.Token)
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Fatal("short command session acquired a legacy browser route", path, w.Code)
		}
	}
	if preferences.writes+access.writes != 0 || hs.audioWorkflow != nil || hs.resourceScaleState != nil || hs.extensionDiscovery != nil || hs.mediaAuthorization != nil {
		t.Fatal("headless rejected routes mutated settings or created providers")
	}
}

// Pure constructor/root/busy lifecycle assertions live beside the real host in
// internal/resourcehost; legacy HTTPServer fixtures above retain route parity.

var _ resource.SnapshotQuery = (*extensions.Manager)(nil)
