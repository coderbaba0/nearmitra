//go:build windows

package resourcehost

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"nearmitra-windows-app/runtime/localauthority"
	"nearmitra-windows-app/runtime/localingress"
)

// Use the independently retained desktop method inventory, rather than a list
// of representative dangerous routes. Every registered non-Core route must
// remain unreachable even to a valid local browser principal. This protects the
// supported headless composition when new desktop routes are introduced.
func TestHeadlessDeniesEntireDesktopRouteInventory(t *testing.T) {
	encoded, err := os.ReadFile(filepath.Join("..", "localingress", "testdata", "routes.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var inventory map[string]string
	if err := json.Unmarshal(encoded, &inventory); err != nil || len(inventory) != 116 {
		t.Fatal("independent desktop method inventory changed; review Core isolation", err, len(inventory))
	}
	// Reviewed P8 Chat additions extend the current surface; the original
	// 116-route fixture remains byte-preserved historical evidence.
	inventory["/api/send-folder-upload"] = http.MethodPost
	inventory["/api/chat/transfer/cancel"] = http.MethodPost
	core := map[string]string{
		"/api/local/session":            http.MethodPost,
		"/api/runtime/v1/command":       http.MethodPost,
		"/api/resources/workspace":      http.MethodGet,
		"/api/extensions":               http.MethodGet,
		"/api/extensions/external":      http.MethodGet,
		"/api/extensions/external/pair": http.MethodPost,
		"/api/extensions/enabled":       http.MethodPost,
		"/api/extensions/mode":          http.MethodPost,
		"/api/extensions/test":          http.MethodPost,
	}
	for path, method := range core {
		if inventory[path] != method {
			t.Fatal("supported Core method is absent or expanded in the retained inventory", path)
		}
	}
	h, preferences, access := fixture(t)
	browser := session(t, h, "")
	command := session(t, h, localauthority.CommandPurpose)
	handler := h.localHTTPServer().Handler
	var paths []string
	for path := range inventory {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	var excludedPaths, deniedMethods int
	for _, path := range paths {
		methods := inventory[path]
		if localingress.Methods(path) != methods {
			t.Fatal("current method policy differs from independent desktop inventory", path)
		}
		if _, supported := core[path]; supported {
			continue
		}
		excludedPaths++
		for _, method := range strings.Split(methods, ", ") {
			t.Run(method+path, func(t *testing.T) {
				for _, token := range []string{"", command, browser} {
					w := httptest.NewRecorder()
					handler.ServeHTTP(w, request(h, method, path, token, strings.NewReader(`{}`)))
					want := http.StatusUnauthorized
					if token == browser {
						want = http.StatusServiceUnavailable
					}
					if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
						t.Fatal("excluded desktop route escaped headless authority/fallback", w.Code, want)
					}
					if token == browser && !strings.Contains(w.Body.String(), "Desktop/media operations are unavailable in this mode.") {
						t.Fatal("excluded route reached a handler other than the static headless fallback")
					}
				}
			})
			deniedMethods++
		}
	}
	if excludedPaths != 109 || deniedMethods != 118 {
		t.Fatal("review complete excluded inventory when desktop routes change", excludedPaths, deniedMethods)
	}
	if preferences.reads.Load() != 1 || access.reads.Load() != 1 || preferences.writes.Load()+access.writes.Load() != 0 ||
		h.commands != nil || h.httpRun != nil {
		t.Fatal("excluded requests loaded/wrote settings or constructed a command/listener owner")
	}
	assertUnhosted(t, h.workspace.Snapshot())
	t.Logf("denied %d excluded paths / %d method cases under absent, command-only and browser authority", excludedPaths, deniedMethods)
}
