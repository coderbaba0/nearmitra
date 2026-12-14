package network

import (
	"encoding/json"
	"nearmitra-windows-app/protocols/models"
	"testing"
	"time"
)

func TestAddressReuseDoesNotCopyIdentityMetadata(t *testing.T) {
	for _, beacon := range []bool{false, true} {
		ds := presenceDiscovery(t, time.Second)
		old := ds.peers["pc"]
		old.IsAiAllowed = true
		old.IsAiHost = true
		old.ComputeInfo.GPU = "previous GPU"
		if beacon {
			packet, _ := json.Marshal(models.WireHeader{Type: "discover", SenderID: "replacement", Sender: "New"})
			ds.handleBeacon(packet, old.IP)
		} else {
			ds.RegisterPeer("replacement", "New", old.IP, models.TransferPort, false)
		}
		p := ds.GetPeers()[0]
		if len(ds.GetPeers()) != 1 || p.ID != "replacement" || p.InternetDeviceID != "" || p.IsAiAllowed || p.IsAiHost || p.ComputeInfo.GPU != "" || p.SupportsDeliveryAck {
			t.Fatalf("inherited previous occupant: %+v", p)
		}
	}
}

func TestDelayedProbeCannotRestorePreviousRoute(t *testing.T) {
	ds := presenceDiscovery(t, time.Minute)
	ds.refreshPeerPresence(time.Now(), func(p models.Peer) (models.WireHeader, error) {
		ds.RegisterPeer(p.ID, p.Name, "203.0.113.8", p.Port, false)
		return models.WireHeader{Type: "hello", SenderID: p.ID}, nil
	})
	if p := ds.GetPeers()[0]; p.IP != "203.0.113.8" || p.NearbyState == "reachable" {
		t.Fatalf("stale probe restored route: %+v", p)
	}
}

func TestDiscoveryAndHelloAreDifferentEvidence(t *testing.T) {
	ds := presenceDiscovery(t, time.Second)
	ds.RegisterPeer("pc", "Office", "203.0.113.7", models.TransferPort, false)
	if ds.GetPeers()[0].NearbyState != "discovered" {
		t.Fatal("TCP packet claimed a completed hello")
	}
	ds.registerPeerHello(models.WireHeader{Type: "hello", SenderID: "pc"}, "203.0.113.7")
	if ds.GetPeers()[0].NearbyState != "reachable" || ds.GetPeers()[0].ReachabilityCheckedAt.IsZero() {
		t.Fatal("hello evidence absent")
	}
}

func TestTransferConfirmationRejectsOtherOccupantAndLateRoute(t *testing.T) {
	for _, mode := range []string{"match", "wrong-id", "changed-route"} {
		ds := presenceDiscovery(t, time.Second)
		err := ds.confirmTransferPeer("pc-cloud", "203.0.113.7", func(p models.Peer) (models.WireHeader, error) {
			id := p.ID
			if mode == "wrong-id" {
				id = "replacement"
			}
			if mode == "changed-route" {
				ds.RegisterPeer(p.ID, p.Name, "203.0.113.8", p.Port, false)
			}
			return models.WireHeader{Type: "hello", SenderID: id}, nil
		})
		if (err == nil) != (mode == "match") {
			t.Fatalf("%s: %v", mode, err)
		}
		if mode == "match" && ds.GetPeers()[0].NearbyState != "reachable" {
			t.Fatal("successful identity confirmation was not observed")
		}
	}
}
