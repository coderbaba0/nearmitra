package ui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestExactEmbeddedManifestContainsOnlyRuntimeAssets(t *testing.T) {
	count := 0
	err := fs.WalkDir(webFS, "web", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		count++
		if _, ok := embeddedAssetTypes[strings.TrimPrefix(path, "web")]; !ok {
			t.Errorf("bundled unregistered file: %s", path)
		}
		if strings.Contains(path, ".test.") {
			t.Errorf("test fixture bundled: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != len(embeddedAssetTypes) {
		t.Fatalf("manifest/embed mismatch: %d vs %d", count, len(embeddedAssetTypes))
	}
	for path, mime := range embeddedAssetTypes {
		w := httptest.NewRecorder()
		serveEmbeddedUI(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != mime || w.Body.Len() == 0 {
			t.Errorf("asset unavailable/wrong MIME: %s", path)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("missing MIME guard: %s", path)
		}
	}
}

func TestNestedAssetsRejectUnregisteredAndEncodedAliases(t *testing.T) {
	for _, path := range []string{"/adapters/transfer-observations.test.cjs", "/adapters/chat-wan-protocol.test.cjs", "/adapters/chat-folder-archive.test.cjs", "/adapters/wan-controller.test.cjs", "/adapters/wan-channel.test.cjs", "/pages/connect/chat/wan-dialog.test.cjs", "/adapters/chat-tools.test.cjs", "/pages/connect/chat/tools-dialog.test.cjs", "/pages/connect/chat/../chat/tools-dialog.js", "/adapters/notifications-page.test.cjs", "/pages/global/notifications/view.test.cjs", "/pages/global/notifications/../notifications/view.js", "/adapters/security-wan.test.cjs", "/adapters/security-controller.test.cjs", "/pages/system/security/view.test.cjs", "/pages/system/security/../security/view.js", "/adapters/health-controller.test.cjs", "/pages/system/health/view.test.cjs", "/pages/system/health/../health/view.js", "/adapters/rules-controller.test.cjs", "/pages/orchestrate/rules/view.test.cjs", "/pages/orchestrate/rules/../rules/view.js", "/adapters/tasks-controller.test.cjs", "/adapters/tasks-replay.test.cjs", "/pages/orchestrate/tasks/view.test.cjs", "/pages/orchestrate/tasks/replay-dialog.test.cjs", "/pages/orchestrate/tasks/../tasks/view.js", "/adapters/sessions-controller.test.cjs", "/pages/orchestrate/sessions/view.test.cjs", "/pages/orchestrate/sessions/../sessions/view.js", "/components/markdown.test.cjs", "/components/../components/markdown.js", "/adapters/ai-conversation.test.cjs", "/adapters/agent-controller.test.cjs", "/pages/orchestrate/agent/view.test.cjs", "/pages/orchestrate/agent/../agent/view.js", "/adapters/workspace-controller.test.cjs", "/workspaces/presentation-workspaces.test.cjs", "/pages/orchestrate/workspace/view.test.cjs", "/pages/orchestrate/workspace/../workspace/view.js", "/adapters/logs-controller.test.cjs", "/pages/system/logs/view.test.cjs", "/pages/system/logs/../logs/view.js", "/themes/accent.test.cjs", "/components/profile-avatars.test.cjs", "/themes/../themes/accent.js", "/adapters/settings-controller.test.cjs", "/pages/system/settings/view.test.cjs", "/pages/system/settings/../settings/view.js", "/adapters/mcp-controller.test.cjs", "/pages/build/mcp/view.test.cjs", "/pages/build/mcp/../mcp/view.js", "/adapters/protocols-controller.test.cjs", "/pages/build/protocols/view.test.cjs", "/pages/build/protocols/gateway-dialog.test.cjs", "/pages/build/protocols/../protocols/view.js", "/adapters/extension-center.test.cjs", "/pages/build/extensions/view.test.cjs", "/pages/build/extensions/../extensions/view.js", "/adapters/resource-registry.test.cjs", "/pages/build/resources/view.test.cjs", "/pages/build/resources/../resources/view.js", "/components/activity-visual.test.cjs", "/components/notification-center.test.cjs", "/adapters/notification-controller.test.cjs", "/adapters/audio-media.test.cjs", "/adapters/audio-wireless.test.cjs", "/pages/connect/audio/view.test.cjs", "/adapters/audio-controller.test.cjs", "/pages/connect/camera/view.test.cjs", "/adapters/camera-controller.test.cjs", "/adapters/camera-artifacts.test.cjs", "/adapters/camera-vision.test.cjs", "/adapters/camera-media.test.cjs", "/adapters/camera-controller-direct.test.cjs", "/pages/connect/camera/../home/app.js", "/shell/", "/shell/navigation.test.cjs", "/pages/connect/chat/view.test.cjs", "/adapters/chat-controller.test.cjs", "/pages/connect/groups/view.test.cjs", "/pages/connect/devices/view.test.cjs", "/layouts/presentation-layout.test.cjs", "/adapters/devices-projection.test.cjs", "/framework/lifecycle/scope.test.cjs", "/shell/../p8.html", "//p8.html", "/p8%2ehtml", "/%70%38.html", "/shell%2fnavigation.js", "/shell\\navigation.js", "/assets.go", "/../server.go"} {
		w := httptest.NewRecorder()
		serveEmbeddedUI(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 404 {
			t.Errorf("exposed alias %q: %d", path, w.Code)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		w := httptest.NewRecorder()
		serveEmbeddedUI(w, httptest.NewRequest(method, "/p8.html", nil))
		if w.Code != 405 || w.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("unexpected mutation method: %s %d", method, w.Code)
		}
	}
	w := httptest.NewRecorder()
	serveEmbeddedUI(w, httptest.NewRequest(http.MethodHead, "/themes/tokens.css", nil))
	if w.Code != 200 || w.Body.Len() != 0 {
		t.Fatal("HEAD emitted content or lost asset")
	}
}

func TestPreviewLoadsAuthorityBeforeTrustedDependencies(t *testing.T) {
	data, err := webFS.ReadFile("web/p8.html")
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(`<script src="([^"]+)"`).FindAllStringSubmatch(string(data), -1)
	expected := []string{"local-session.js", "framework/lifecycle/scope.js", "framework/schema/contracts.js", "framework/registry/widgets.js", "assets/icons/data.js", "assets/icons/registry.js", "components/primitives.js", "components/markdown.js", "components/activity-visual.js", "components/notification-center.js", "components/brand-mark.js", "components/header-controls.js", "components/viewport-guard.js", "components/support.js", "components/forms.js", "components/dialog.js", "components/feedback.js", "incoming-media.js", "components/incoming-consent.js", "framework/actions/dispatcher.js", "framework/renderer/page.js", "shell/navigation.js", "shell/assistant.js", "components/sidebar-wave.js", "shell/desktop.js", "pages/connect/home/chrome.js", "components/action-menu.js", "pages/connect/home/panels.js", "widgets/home-summary.js", "widgets/home-panels.js", "layouts/home-layout.js", "workspaces/home-workspace.js", "layouts/home-editor.js", "adapters/home-runtime.js", "adapters/device-presentation.js", "adapters/transfer-observations.js", "adapters/home-controller.js", "adapters/notification-controller.js", "adapters/legacy-navigation.js", "chat-routing.js", "chat-transfers.js", "history-pages.js", "adapters/chat-drop.js", "adapters/chat-wan-protocol.js", "adapters/chat-folder-archive.js", "adapters/wan-controller.js", "adapters/wan-channel.js", "pages/connect/chat/wan-dialog.js", "adapters/chat-controller.js", "adapters/chat-tools.js", "pages/connect/chat/tools-dialog.js", "layouts/presentation-layout.js", "pages/connect/devices/presentation.js", "pages/connect/devices/view.js", "pages/connect/groups/presentation.js", "pages/connect/groups/view.js", "pages/connect/chat/presentation.js", "components/chat-composer.js", "components/message-tools.js", "pages/connect/chat/view.js", "box-counter.js", "adapters/camera-artifacts.js", "adapters/camera-vision.js", "adapters/camera-media.js", "adapters/camera-controller.js", "pages/connect/camera/presentation.js", "pages/connect/camera/view.js", "signal-feed.js", "audio-capture.js", "nearby-call.js", "native-audio.js", "wireless-audio.js", "adapters/audio-wireless.js", "adapters/audio-media.js", "adapters/audio-controller.js", "pages/connect/audio/presentation.js", "pages/connect/audio/view.js", "adapters/resource-registry.js", "pages/build/resources/presentation.js", "pages/build/resources/view.js", "adapters/extension-center.js", "pages/build/extensions/presentation.js", "pages/build/extensions/view.js", "adapters/protocols-controller.js", "pages/build/protocols/presentation.js", "pages/build/protocols/view.js", "pages/build/protocols/gateway-dialog.js", "adapters/mcp-controller.js", "pages/build/mcp/presentation.js", "pages/build/mcp/view.js", "themes/accent.js", "components/profile-avatars.js", "adapters/settings-controller.js", "pages/system/settings/presentation.js", "pages/system/settings/view.js", "adapters/logs-controller.js", "pages/system/logs/presentation.js", "pages/system/logs/view.js", "workspaces/presentation-workspaces.js", "adapters/workspace-controller.js", "pages/orchestrate/workspace/presentation.js", "pages/orchestrate/workspace/view.js", "adapters/ai-conversation.js", "adapters/agent-controller.js", "pages/orchestrate/agent/presentation.js", "pages/orchestrate/agent/view.js", "adapters/sessions-controller.js", "pages/orchestrate/sessions/presentation.js", "pages/orchestrate/sessions/view.js", "batch-replay.js", "pilot-replay-inputs.js", "batch-replay-fixtures.js", "replay-experiment.js", "replay-comparison.js", "adapters/tasks-replay.js", "adapters/tasks-controller.js", "pages/orchestrate/tasks/presentation.js", "pages/orchestrate/tasks/replay-dialog.js", "pages/orchestrate/tasks/view.js", "adapters/rules-controller.js", "pages/orchestrate/rules/presentation.js", "pages/orchestrate/rules/view.js", "adapters/health-controller.js", "pages/system/health/presentation.js", "pages/system/health/view.js", "adapters/security-wan.js", "adapters/security-controller.js", "pages/system/security/presentation.js", "pages/system/security/view.js", "adapters/notifications-page.js", "pages/global/notifications/presentation.js", "pages/global/notifications/view.js", "pages/connect/home/presentation.js", "pages/connect/home/app.js", "pages/connect/home/entry.js"}
	if len(matches) != len(expected) {
		t.Fatalf("script count: %d", len(matches))
	}
	for i, item := range matches {
		if item[1] != expected[i] {
			t.Fatalf("unsafe dependency order at %d: %s", i, item[1])
		}
	}
	if strings.Contains(string(data), "fonts.googleapis.com") {
		t.Fatal("preview depends on an external font")
	}
}

func TestComponentLibraryDependenciesAndSvgBoundary(t *testing.T) {
	data, err := webFS.ReadFile("web/components.html")
	if err != nil {
		t.Fatal(err)
	}
	links := regexp.MustCompile(`(?:src|href)="([^"]+)"`).FindAllStringSubmatch(string(data), -1)
	for _, link := range links {
		path := "/" + link[1]
		if _, ok := embeddedAssetTypes[path]; !ok {
			t.Errorf("component page uses an unregistered asset: %s", path)
		}
	}
	for path, mime := range embeddedAssetTypes {
		if mime != "image/svg+xml" {
			continue
		}
		w := httptest.NewRecorder()
		serveEmbeddedUI(w, httptest.NewRequest(http.MethodGet, path, nil))
		if !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'none'") {
			t.Errorf("SVG missing passive document policy: %s", path)
		}
		body := strings.ToLower(w.Body.String())
		for _, forbidden := range []string{"<script", "<foreignobject", "<?", "<!", " onload=", " href="} {
			if strings.Contains(body, forbidden) {
				t.Errorf("unexpected SVG feature in %s", path)
			}
		}
	}
	for _, path := range []string{"/assets/icons/README.md", "/assets/icons/registry.test.cjs", "/assets/icons/fluent/.gitattributes", "/widgets/saved-metric.js", "/adapters/home-runtime.test.cjs", "/layouts/home-layout.test.cjs", "/workspaces/home-workspace.test.cjs", "/tests/fixtures/home-reference.cjs", "/__fixture__/home-entry.js"} {
		w := httptest.NewRecorder()
		serveEmbeddedUI(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("private/unaccepted runtime path exposed: %s", path)
		}
		if _, err := webFS.ReadFile("web" + path); err == nil {
			t.Errorf("private/unaccepted source bundled: %s", path)
		}
	}
}
