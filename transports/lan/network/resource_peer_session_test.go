package network

import (
	"nearmitra-windows-app/protocols/models"
	"testing"
)

func TestResourceDiscoverySessionChangesOnlyOnContinuityBreak(t *testing.T) {
	ds := &DiscoveryService{}
	peer := &models.Peer{IP: "192.0.2.1"}
	ds.markPeerObserved(peer, peer.IP)
	first := peer.DiscoverySession
	peer.IsOnline = true
	ds.markPeerObserved(peer, peer.IP)
	if peer.DiscoverySession != first {
		t.Fatal("heartbeat replaced discovery scope")
	}
	peer.IsOnline = false
	ds.markPeerObserved(peer, peer.IP)
	if peer.DiscoverySession == first {
		t.Fatal("reconnect inherited legacy scope")
	}
	first = peer.DiscoverySession
	peer.IsOnline = true
	ds.markPeerObserved(peer, "192.0.2.2")
	if peer.DiscoverySession == first {
		t.Fatal("changed route inherited legacy scope")
	}
}
