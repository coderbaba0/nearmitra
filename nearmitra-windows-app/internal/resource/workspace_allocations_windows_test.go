package resource_test

import (
	"testing"

	"nearmitra-windows-app/internal/resource"
)

// The peer list is already cached. Retaining one matched peer must not allocate
// a separate object for every visited entry. This is a regression budget for
// the real selection/snapshot path, not an installed-device capacity promise.
func TestP7WorkspaceCachedPeerAllocationBound(t *testing.T) {
	for _, count := range []int{10, 100, 1000} {
		w, calls, last := p7Workspace(count, nil)
		if err := w.SelectPeer(last); err != nil {
			t.Fatal(err)
		}
		var view resource.ResourceWorkspace
		allocs := testing.AllocsPerRun(20, func() {
			if err := w.SelectPeer(last); err != nil {
				t.Fatal(err)
			}
			view = w.Snapshot()
		})
		if allocs > 64 {
			t.Errorf("cached peer count%d selection+snapshot allocated%.0f objects; budget64", count, allocs)
		}
		if calls.Load() != 0 || view.SelectedPeer == nil || view.SelectedPeer.DiscoveryID != last {
			t.Fatal("allocation workload changed selected peer or activated provider")
		}
		t.Logf("cached peers=%d allocations/select+snapshot=%.0f provider_calls=0", count, allocs)
	}
}
