package ui

import (
	"context"
	"encoding/json"
	"nearmitra-windows-app/internal/extensions"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestAgentApprovedJobReadProductionRoutes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "status.json")
	write := func(status string) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"schema_version": 1, "job_id": "job-ui", "status": status, "source_timestamp": time.Now().UTC()})
		if err := os.WriteFile(file, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("running")
	definition, _ := extensions.NewJobFileAdapter(file)
	provider, err := extensions.NewAdapterServer(filepath.Join(t.TempDir(), "adapter"), definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(provider)
	server.TLS = provider.TLSConfig()
	server.StartTLS()
	defer server.Close()
	host, p, _ := net.SplitHostPort(server.Listener.Addr().String())
	port, _ := strconv.Atoi(p)
	manager := extensions.New(filepath.Join(t.TempDir(), "extensions.json"))
	m := manager.External()
	s, err := m.PairForOperation(context.Background(), host, port, provider.Fingerprint(), provider.PairingCode(), extensions.LabJobReadID)
	if err != nil || !s.Enabled {
		t.Fatal(s, err)
	}
	m.Read(context.Background())
	write("completed")
	hs := &HTTPServer{}
	hs.extensionCenterOnce.Do(func() { hs.extensionManager = manager })
	routes := hs.routes()
	post := func(action string, body any, header bool) *httptest.ResponseRecorder {
		t.Helper()
		data, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "/api/agents/job-read/"+action, strings.NewReader(string(data)))
		if header {
			r.Header.Set("X-NearMitra-Workspace", "user-action")
		}
		out := httptest.NewRecorder()
		routes.ServeHTTP(out, r)
		return out
	}
	prepare := func() string {
		t.Helper()
		out := post("prepare", map[string]any{"identity": s.VerifiedIdentity}, true)
		if out.Code != 200 {
			t.Fatal(out.Body.String())
		}
		var response struct {
			Approval extensions.JobReadApproval `json:"approval"`
		}
		json.Unmarshal(out.Body.Bytes(), &response)
		return response.Approval.ID
	}
	before := provider.Counts()
	if post("prepare", map[string]any{}, false).Code != 403 {
		t.Fatal("missing action guard")
	}
	id := prepare()
	if post("execute", map[string]any{"approval_id": id, "approved": false}, true).Code != 403 {
		t.Fatal("no approval allowed")
	}
	if post("execute", map[string]any{"approval_id": id, "approved": true}, true).Code != 409 {
		t.Fatal("reused cancelled approval")
	}
	id = prepare()
	post("cancel", map[string]any{"approval_id": id}, true)
	if provider.Counts() != before {
		t.Fatal("review/cancel issued request")
	}
	id = prepare()
	out := post("execute", map[string]any{"approval_id": id, "approved": true}, true)
	if out.Code != 200 || !strings.Contains(out.Body.String(), `"fresh":true`) || !strings.Contains(out.Body.String(), "Reported job status: job-ui is completed") {
		t.Fatal(out.Code, out.Body.String())
	}
	if provider.Counts().Reads != before.Reads+1 || m.Capabilities()[0].LastObservation.Job.Status != "completed" {
		t.Fatal("shared observation not updated once")
	}
	if post("execute", map[string]any{"approval_id": id, "approved": true}, true).Code != 409 {
		t.Fatal("duplicate sent")
	}
	os.Remove(file)
	id = prepare()
	out = post("execute", map[string]any{"approval_id": id, "approved": true}, true)
	if !strings.Contains(out.Body.String(), `"fresh":false`) || !m.Snapshot().Stale || m.Snapshot().LastObservation.Job.Status != "completed" {
		t.Fatal("failed read fabricated freshness", out.Body.String())
	}
}
