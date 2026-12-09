package ui

import (
	"encoding/json"
	"fmt"
	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/resource"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Owner lock/order/reselection tests moved to resource. The UI producer still
// projects only visited raw models, synchronously, starting at zero each time.
func TestWorkspacePeerProjectionIsLazyRepeatableAndByValue(t *testing.T) {
	raw := []*models.Peer{{ID: "phone-a", InternetDeviceID: "claim-a", Name: "Phone A", IP: "192.0.2.4", IsOnline: true}, nil}
	batch := workspacePeerSnapshot(raw)
	for i := 0; i < 2; i++ {
		calls := 0
		batch.Visit(func(p resource.WorkspacePeer) bool {
			calls++
			if p.DiscoveryID != "phone-a" || p.IdentityID != "claim-a" || p.IdentityScope != "app_identity_unverified" {
				t.Fatal("projection or replay changed")
			}
			p.Name = "caller changed"
			return false
		})
		if calls != 1 || raw[0].Name != "Phone A" {
			t.Fatal("projection ran past stop or shared a mutable value")
		}
	}
	var empty resource.PeerSnapshot
	empty.Visit(func(resource.WorkspacePeer) bool { t.Fatal("nil snapshot visited a peer"); return false })
}
func workspacePeerPortResponse(t *testing.T, hs *HTTPServer) []capabilities.WorkspacePeer {
	t.Helper()
	response := httptest.NewRecorder()
	hs.handleResourceWorkspace(response, httptest.NewRequest(http.MethodGet, "/api/resources/workspace", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("Workspace response: %d %s", response.Code, response.Body.String())
	}
	var body struct {
		Peers     []capabilities.WorkspacePeer   `json:"peers"`
		Workspace capabilities.ResourceWorkspace `json:"workspace"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Workspace.SelectedPeer != nil {
		t.Fatal("peer list implicitly selected a peer")
	}
	if body.Peers == nil {
		t.Fatal("existing peers array became null or absent")
	}
	return body.Peers
}

func TestWorkspacePeerPortHTTPListIsBoundedAndEmptyArrayPreserved(t *testing.T) {
	for _, count := range []int{0, 100} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			w, source := workspaceFixture()
			var batch []*models.Peer
			for i := 0; i < count; i++ {
				batch = append(batch, &models.Peer{ID: fmt.Sprintf("peer-%03d", i), InternetDeviceID: fmt.Sprintf("claim-%03d", i), Name: fmt.Sprintf("Peer %03d", i), IP: fmt.Sprintf("198.51.100.%d", i+1), DiscoverySession: uint64(i + 1), IsOnline: true})
			}
			if count == 100 {
				batch = append(batch, nil)
			}
			captures := 0
			source.peerSource = func() []*models.Peer {

				captures++
				return batch
			}
			hs := &HTTPServer{}
			hs.resourceWorkspaceOnce.Do(func() { hs.workspace = w })
			peers := workspacePeerPortResponse(t, hs)
			if len(peers) != count || captures != 2 {
				t.Fatalf("existing bounded list/snapshot acquisition changed: peers=%d captures=%d", len(peers), captures)
			}
			if count == 100 && (peers[0].DiscoveryID != "peer-000" || peers[99].DiscoveryID != "peer-099" || peers[99].IdentityScope != "app_identity_unverified") {
				t.Fatal("peer-list order, projection or scope changed")
			}
		})
	}
}

func TestWorkspacePeerPortNilDiscoveryRemainsEmpty(t *testing.T) {
	// A nil discovery service means an empty captured source, not a nil required
	// callback. Production composition must preserve that distinction.
	hs := &HTTPServer{}
	if peers := workspacePeerPortResponse(t, hs); len(peers) != 0 {
		t.Fatal("nil discovery produced a peer")
	}
	if view := hs.resourceWorkspace().Snapshot(); view.SelectedPeer != nil {
		t.Fatal("nil discovery selected a peer")
	}
}
