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

func TestHeadlessResourceHostConstructsOnlyResourceOwners(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	previous := globalHTTPServer
	t.Cleanup(func() { globalHTTPServer = previous })
	if host, err := NewResourceHost(&extensions.LocalAdapterCatalog{}); err == nil || host != nil || globalHTTPServer != previous {
		t.Fatal("invalid catalog replaced the process server or created a resource owner")
	}
	host, err := NewResourceHost(nil)
	if err != nil || host == nil {
		t.Fatal("cannot construct isolated resource host", err)
	}
	hs := host.launcher.httpServer
	if !hs.resourceMode || hs.extensionManager == nil || hs.workspace == nil || hs.serveRun != nil || hs.localAccess != nil ||
		hs.cfgMgr != nil || hs.discovery != nil || hs.server != nil || hs.chatMgr != nil || hs.aiService != nil || hs.cctv != nil || hs.signaling != nil || hs.iotMgr != nil || hs.iotAuto != nil ||
		hs.audioWorkflow != nil || hs.resourceScaleState != nil || hs.extensionDiscovery != nil || hs.agents != nil || hs.mediaAuthorization != nil {
		t.Fatal("resource-only construction initialized a desktop, provider or listener owner")
	}
	for i := 0; i < 3; i++ {
		view := hs.resourceWorkspace().Snapshot()
		if !view.Available || view.Pending || view.SelectedPeer != nil || view.Battery.LatestAttempt.Status != "not_requested" ||
			view.Scale.Readiness != "unknown" || view.Scale.LatestAttempt.Status != "unavailable" || view.Audio.Available || view.Audio.Active || view.Audio.Session != nil || view.Ollama.Status != "unknown" || len(view.ExtensionCapabilities) != 0 {
			t.Fatal("headless saved state claimed a probe, capture, check or grant")
		}
	}
	if hs.audioWorkflow != nil || hs.resourceScaleState != nil || hs.serveRun != nil {
		t.Fatal("saved headless queries created an active provider")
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

func TestHeadlessResourceRunRejectsNilAndCancelledRootsBeforeListeners(t *testing.T) {
	hs, _, _, _ := runtimeCommandFixture(t)
	host := &ResourceHost{launcher: &AppLauncher{httpServer: hs}}
	if err := host.Run(nil); err == nil || hs.localHTTPRun() != nil {
		t.Fatal("nil headless root acquired an HTTP owner")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := host.Run(ctx); !errors.Is(err, context.Canceled) || hs.localHTTPRun() != nil {
		t.Fatal("cancelled headless root acquired listeners", err)
	}
}

func TestHeadlessResourceRunCannotAdoptOrStopExistingHTTPRun(t *testing.T) {
	hs, run, _ := localHTTPFixture(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	hs.resourceMode = true
	host := &ResourceHost{launcher: &AppLauncher{httpServer: hs}}
	if err := host.Run(context.Background()); !errors.Is(err, errLocalServiceStart) {
		t.Fatal("duplicate headless root did not report existing HTTP ownership", err)
	}
	if hs.localHTTPRun() != run || run.ctx.Err() != nil {
		t.Fatal("duplicate headless startup replaced or cancelled the existing owner")
	}
	select {
	case <-run.stopped:
		t.Fatal("failed headless startup shut down another run")
	default:
	}
}

var _ resource.SnapshotQuery = (*extensions.Manager)(nil)
