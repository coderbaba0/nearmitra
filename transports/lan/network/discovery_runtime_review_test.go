package network

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func TestDiscoveryRuntimeReviewMetadataAdmissionAcrossManagedShutdown(t *testing.T) {
	ports := discoveryPorts{workers: []func(*discoveryRun){}}
	ds := &DiscoveryService{
		peers: map[string]*models.Peer{"fixture-peer": {
			ID: "fixture-peer", InternetDeviceID: "fixture-alias", IP: "192.0.2.20",
			Port: models.TransferPort, IsOnline: true, DiscoverySession: 1,
		}},
		lanDevices: make(map[string]*models.LANDevice), runtimePorts: &ports,
	}
	// Legacy model-only metadata registration remains usable without starting
	// listeners or provider owners.
	ds.SetPeerIdentity("fixture-peer", "legacy-alias", true)
	if got := ds.GetPeers()[0]; got.InternetDeviceID != "legacy-alias" || !got.SupportsDeliveryAck {
		t.Fatal("unstarted metadata compatibility changed")
	}
	if err := ds.StartContext(context.Background()); err != nil {
		t.Fatal("synthetic discovery run failed", err)
	}
	if err := ds.Shutdown(context.Background()); err != nil {
		t.Fatal("synthetic discovery shutdown failed", err)
	}
	before := *ds.GetPeers()[0]
	// This is the same public metadata entry point used by retained TCP ingress.
	// A late completion must not rewrite the managed owner's saved state.
	ds.SetPeerIdentity("fixture-peer", "late-closed-run-alias", false)
	if got := ds.GetPeers()[0]; got.InternetDeviceID != before.InternetDeviceID || got.SupportsDeliveryAck != before.SupportsDeliveryAck || got.DiscoverySession != before.DiscoverySession {
		t.Fatal("late TCP metadata mutated discovery after completed shutdown")
	}
	if err := ds.StartContext(context.Background()); err != nil {
		t.Fatal("completed discovery run could not restart", err)
	}
	defer ds.Stop()
	ds.SetPeerIdentity("fixture-peer", "current-live-run-alias", false)
	if got := ds.GetPeers()[0]; got.InternetDeviceID != "current-live-run-alias" || got.SupportsDeliveryAck {
		t.Fatal("current live metadata admission was rejected")
	}
}

func TestDiscoveryRuntimeReviewOwnsPartialListenerResult(t *testing.T) {
	for _, multicast := range []bool{false, true} {
		name := "broadcast"
		if multicast {
			name = "multicast"
		}
		t.Run(name, func(t *testing.T) {
			bound := make(chan *net.UDPConn, 1)
			ds := &DiscoveryService{peers: make(map[string]*models.Peer), lanDevices: make(map[string]*models.LANDevice)}
			ports := defaultDiscoveryPorts()
			ports.listen = func(isMulticast bool) (*net.UDPConn, error) {
				if isMulticast != multicast {
					t.Error("wrong listener path selected")
				}
				conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
				if err != nil {
					return nil, err
				}
				bound <- conn
				return conn, errors.New("synthetic partial listener failure")
			}
			ports.workers = []func(*discoveryRun){ds.listenBroadcast}
			if multicast {
				ports.workers = []func(*discoveryRun){ds.listenMulticast}
			}
			ds.runtimePorts = &ports
			if err := ds.StartContext(context.Background()); err != nil {
				t.Fatal("synthetic listener run failed", err)
			}
			defer ds.Stop()
			var conn *net.UDPConn
			select {
			case conn = <-bound:
				defer conn.Close()
			case <-time.After(time.Second):
				t.Fatal("loopback-only listener fixture did not bind")
			}
			stop, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if err := ds.Shutdown(stop); err != nil {
				t.Fatal("partial listener cleanup did not complete", err)
			}
			// SetReadDeadline tests closure without sending a packet or running a
			// LAN scan. A returned resource remains owned even with a bind error.
			if err := conn.SetReadDeadline(time.Now()); !errors.Is(err, net.ErrClosed) {
				t.Fatal("partial bind error abandoned its returned socket", err)
			}
		})
	}
}
