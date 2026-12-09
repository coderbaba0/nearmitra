package resource

import (
	"testing"
)

// Owner-side snapshot timing/ordering tests moved from ui/workspace_peer_port_test.go.
// HTTP list cap and Windows discovery projection stay in UI tests.
func workspacePeerPortAssertUnlocked(t *testing.T, w *Workspace) {
	t.Helper()
	if !w.mu.TryLock() {
		t.Fatal("cached peer source was acquired while the Workspace mutex was held")
	}
	w.mu.Unlock()
}

func TestWorkspacePeerPortCapturesBeforeLockWithoutImplicitProjection(t *testing.T) {
	w, _ := workspaceFixture()
	captures := 0
	bindWorkspacePeerSource(w, func() []*WorkspacePeer {
		workspacePeerPortAssertUnlocked(t, w)
		captures++
		// No peer is selected. Projecting any element would panic, so the old
		// no-selection early return must survive the portable boundary.
		return []*WorkspacePeer{nil}
	})
	view := w.Snapshot()
	if captures != 1 || view.SelectedPeer != nil || w.selected != nil || w.invalidated {
		t.Fatal("snapshot skipped cache acquisition or implicitly visited/selected peers")
	}
}

func TestWorkspacePeerPortStopsAtOrderedFirstMatch(t *testing.T) {
	for _, middle := range []bool{false, true} {
		name := "first"
		if middle {
			name = "middle"
		}
		t.Run(name, func(t *testing.T) {
			w, _ := workspaceFixture()
			w.selected = workspaceSelectionClaim(nil)
			matching := workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.Name = "Selected from frozen cache" })
			batch := []*WorkspacePeer{matching, nil}
			if middle {
				batch = append([]*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.DiscoveryID, p.IdentityID = "other-peer", "other-claim" })}, batch...)
			}
			captures := 0
			bindWorkspacePeerSource(w, func() []*WorkspacePeer {
				workspacePeerPortAssertUnlocked(t, w)
				captures++
				return batch
			})
			view := w.Snapshot()
			if captures != 1 || view.SelectedPeer == nil || view.SelectedPeer.DiscoveryID != "phone-a" || view.SelectedPeer.IdentityID != "claimed-a" || view.SelectedPeer.Name != matching.Name || !view.SelectedPeer.Reachable || w.invalidated {
				t.Fatalf("ordered match or short-circuit changed: %+v captures=%d", view.SelectedPeer, captures)
			}
		})
	}
}

func TestWorkspacePeerPortSameSelectionReplaysOneCapturedBatch(t *testing.T) {
	w, _ := workspaceFixture()
	w.selected = workspaceSelectionClaim(nil)
	captures := 0
	bindWorkspacePeerSource(w, func() []*WorkspacePeer {
		workspacePeerPortAssertUnlocked(t, w)
		captures++
		if captures != 1 {
			t.Fatal("same-selection refresh reacquired a different cached batch")
		}
		return []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.Name = "Same selected phone" }), nil}
	})
	if err := w.SelectPeer("claimed-a"); err != nil {
		t.Fatal(err)
	}
	if captures != 1 || w.selected == nil || w.selected.Name != "Same selected phone" || !w.selected.Reachable || w.invalidated || w.epoch != 0 || w.workflow != nil {
		t.Fatalf("second scan consumed or replaced the captured snapshot: selected=%+v captures=%d epoch=%d", w.selected, captures, w.epoch)
	}
}

func TestWorkspacePeerPortRetainsCopiedCacheValues(t *testing.T) {
	w, _ := workspaceFixture()
	w.selected = workspaceSelectionClaim(nil)
	cache := workspaceSelectionClaimCandidate(nil)
	bindWorkspacePeerSource(w, func() []*WorkspacePeer {
		workspacePeerPortAssertUnlocked(t, w)
		copy := *cache
		batch := []*WorkspacePeer{&copy, nil}
		cache.Name, cache.RouteIP, cache.DiscoverySession = "Changed live cache", "192.0.2.99", 99
		return batch
	})
	view := w.Snapshot()
	if view.SelectedPeer == nil || view.SelectedPeer.Name != "Phone A" || view.SelectedPeer.RouteIP != "192.0.2.4" || view.SelectedPeer.DiscoverySession != 10 || w.invalidated {
		t.Fatalf("later live-cache mutation reached captured values: %+v", view.SelectedPeer)
	}
}
