package network

import (
	"context"
	"sync/atomic"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

func TestCapturedPeerObserverRejectsStoppedAndLaterGenerations(t *testing.T) {
	var missingService *DiscoveryService
	missingService.CapturePeerObserver()(models.WireHeader{}, "192.0.2.1")
	ds := discoveryLifecycleFixture(t)
	h := models.WireHeader{Type: "chat", SenderID: "fixture", Sender: "Fixture", InternetDeviceID: "reported-alias", SupportsDeliveryAck: true}
	var callbacks atomic.Int32
	ds.SetOnPeerUpdate(func([]*models.Peer) { callbacks.Add(1) })
	missing := ds.CapturePeerObserver()
	startDiscovery(t, ds)
	missing(h, "192.0.2.1")
	if len(ds.GetPeers()) != 0 {
		t.Fatal("unstarted capture adopted live discovery")
	}
	old := ds.CapturePeerObserver()
	old(h, "192.0.2.1")
	p := ds.GetPeers()[0]
	if p.InternetDeviceID != "reported-alias" || !p.SupportsDeliveryAck || p.NearbyState != "discovered" || callbacks.Load() != 1 {
		t.Fatal("incoming TCP metadata promoted authentication/hello or lost fields")
	}
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	old(h, "192.0.2.2")
	if ds.GetPeers()[0].IP != "192.0.2.1" {
		t.Fatal("stopped observer changed route")
	}
	startDiscovery(t, ds)
	old(h, "192.0.2.2")
	if ds.GetPeers()[0].IsOnline || callbacks.Load() != 1 {
		t.Fatal("old transport observer revived next generation")
	}
	ds.CapturePeerObserver()(h, "192.0.2.2")
	if ds.GetPeers()[0].IP != "192.0.2.2" || !ds.GetPeers()[0].IsOnline || callbacks.Load() != 2 {
		t.Fatal("new transport observer not admitted")
	}
}
