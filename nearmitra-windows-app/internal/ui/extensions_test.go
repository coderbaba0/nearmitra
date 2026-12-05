package ui

import (
	"encoding/json"
	"nearmitra-windows-app/internal/extensions"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtensionRoutesAndSharedWorkspaceProjection(t *testing.T) {
	hs := &HTTPServer{}
	manager := extensions.New(filepath.Join(t.TempDir(), "extensions.json"))
	hs.extensionCenterOnce.Do(func() { hs.extensionManager = manager })
	w, _ := workspaceFixture()
	w.extensions = manager.Capabilities
	hs.resourceWorkspaceOnce.Do(func() { hs.workspace = w })
	action := func(path, body, header string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("X-NearMitra-Workspace", header)
		out := httptest.NewRecorder()
		hs.routes().ServeHTTP(out, r)
		return out
	}
	body := `{"id":"nearmitra.sample-device-simulator","enabled":true}`
	if action("/api/extensions/enabled", body, "").Code != 403 {
		t.Fatal("unguarded action")
	}
	if action("/api/extensions/enabled", body, "user-action").Code != 200 {
		t.Fatal("enable failed")
	}
	for i := 0; i < 3; i++ {
		view := w.snapshot()
		if len(view.ExtensionCapabilities) != 1 || view.ExtensionCapabilities[0].Readiness != "unknown" || view.ExtensionCapabilities[0].LastObservation != nil {
			t.Fatal("discovery performed read")
		}
	}
	out := action("/api/extensions/test", `{"id":"nearmitra.sample-device-simulator"}`, "user-action")
	if out.Code != 200 {
		t.Fatal(out.Code)
	}
	view := w.snapshot()
	data, _ := json.Marshal(view)
	if !strings.Contains(string(data), `"simulated":true`) || view.ExtensionCapabilities[0].LastObservation.SourceID == "" {
		t.Fatal("shared capability provenance missing")
	}
	action("/api/extensions/enabled", `{"id":"nearmitra.sample-device-simulator","enabled":false}`, "user-action")
	if len(w.snapshot().ExtensionCapabilities) != 0 || action("/api/extensions/test", `{"id":"nearmitra.sample-device-simulator"}`, "user-action").Code != 403 {
		t.Fatal("disabled capability still readable")
	}
	if action("/api/extensions/enabled", `{"id":"arbitrary.module","enabled":true}`, "user-action").Code != 404 {
		t.Fatal("unknown extension installed")
	}
	asset := httptest.NewRecorder()
	serveEmbeddedUI(asset, httptest.NewRequest("GET", "/extension-center.js", nil))
	if asset.Code != 200 {
		t.Fatal("missing production asset")
	}
}
