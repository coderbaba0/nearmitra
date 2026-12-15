package network

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

// These fixtures characterize the current plain-hello route boundary, not an
// authentication policy. A reviewed tightening must replace the documented
// limitation cases rather than preserve their acceptance as a security promise.
// Every probe below is an in-memory callback: no listener, socket or LAN scan.
func identityRouteBaselineDiscovery() *DiscoveryService {
	return &DiscoveryService{
		peerObservationEpoch: 7,
		peers: map[string]*models.Peer{
			"fixture-peer": {
				ID: "fixture-peer", InternetDeviceID: "fixture-alias", Name: "Fixture",
				IP: "192.0.2.20", Port: models.TransferPort, DiscoverySession: 7,
				IsOnline: true, NearbyState: "discovered", LastSeen: time.Now().Add(-time.Second),
			},
		},
		lanDevices: make(map[string]*models.LANDevice),
	}
}

func TestIdentityRouteBaselineUnavailableRoutesDoNotProbe(t *testing.T) {
	for _, test := range []struct {
		name, id, route string
		change          func(*DiscoveryService)
	}{
		{"missing_declared_identity", "other-peer", "192.0.2.20", nil},
		{"missing_identity", "", "192.0.2.20", nil},
		{"different_route", "fixture-peer", "192.0.2.21", nil},
		{"missing_route", "fixture-peer", "", nil},
		{"offline_route", "fixture-peer", "192.0.2.20", func(ds *DiscoveryService) { ds.peers["fixture-peer"].IsOnline = false }},
		{"no_cached_peer", "fixture-peer", "192.0.2.20", func(ds *DiscoveryService) { delete(ds.peers, "fixture-peer") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			ds := identityRouteBaselineDiscovery()
			if test.change != nil {
				test.change(ds)
			}
			calls := 0
			err := ds.confirmTransferPeer(test.id, test.route, func(models.Peer) (models.WireHeader, error) {
				calls++
				return models.WireHeader{Type: "hello", SenderID: "fixture-peer"}, nil
			})
			if err == nil || calls != 0 {
				t.Fatal("unavailable selection entered a probe or acquired a route", calls, err)
			}
		})
	}
}

func TestIdentityRouteBaselineSelectsDeclaredIDOrReportedAlias(t *testing.T) {
	for _, selectedID := range []string{"fixture-peer", "fixture-alias"} {
		t.Run(selectedID, func(t *testing.T) {
			for _, test := range []struct {
				name, senderID, fallbackID string
			}{
				{"primary_sender", "fixture-peer", ""},
				{"legacy_id_fallback", "", "fixture-peer"},
				{"sender_precedes_conflicting_id", "fixture-peer", "different-claim"},
			} {
				t.Run(test.name, func(t *testing.T) {
					ds := identityRouteBaselineDiscovery()
					calls := 0
					err := ds.confirmTransferPeer(selectedID, "192.0.2.20", func(selected models.Peer) (models.WireHeader, error) {
						calls++
						if selected.ID != "fixture-peer" || selected.InternetDeviceID != "fixture-alias" || selected.IP != "192.0.2.20" || selected.DiscoverySession != 7 {
							t.Fatal("selected alias changed the actual cached route or continuity scope")
						}
						return models.WireHeader{Type: "hello", SenderID: test.senderID, ID: test.fallbackID, InternetDeviceID: "fixture-alias"}, nil
					})
					current := ds.peers["fixture-peer"]
					if err != nil || calls != 1 || current.NearbyState != "reachable" || current.ReachabilityCheckedAt.IsZero() || !current.LastSeen.Equal(current.ReachabilityCheckedAt) || current.DiscoverySession != 7 {
						t.Fatal("current hello route confirmation changed", calls, err)
					}
				})
			}
		})
	}
}

func TestIdentityRouteBaselineAliasComparisonAndMissingAliasLimits(t *testing.T) {
	for _, test := range []struct {
		name, selectedAlias, replyAlias string
		accepted                        bool
	}{
		{"matching_alias", "fixture-alias", "fixture-alias", true},
		{"conflicting_nonempty_alias", "fixture-alias", "another-alias", false},
		// Compatibility limitations: absence is not proof of matching identity.
		{"missing_reply_alias_is_currently_accepted", "fixture-alias", "", true},
		{"missing_selected_alias_is_currently_accepted", "", "another-alias", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			ds := identityRouteBaselineDiscovery()
			ds.peers["fixture-peer"].InternetDeviceID = test.selectedAlias
			calls := 0
			err := ds.confirmTransferPeer("fixture-peer", "192.0.2.20", func(models.Peer) (models.WireHeader, error) {
				calls++
				return models.WireHeader{Type: "hello", SenderID: "fixture-peer", InternetDeviceID: test.replyAlias}, nil
			})
			current := ds.peers["fixture-peer"]
			if (err == nil) != test.accepted || calls != 1 || current.InternetDeviceID != test.selectedAlias || current.IsAiAllowed || current.DiscoverySession != 7 {
				t.Fatal("reported alias compatibility changed or probe copied authority/identity metadata", calls, err)
			}
			if !test.accepted && (current.NearbyState != "discovered" || !current.ReachabilityCheckedAt.IsZero()) {
				t.Fatal("conflicting alias was recorded as a confirmed route")
			}
		})
	}
}

func TestIdentityRouteBaselineMatchingClaimDoesNotAuthenticateOrCopyAuthority(t *testing.T) {
	ds := identityRouteBaselineDiscovery()
	current := ds.peers["fixture-peer"]
	before := *current
	calls := 0
	err := ds.confirmTransferPeer("fixture-peer", before.IP, func(models.Peer) (models.WireHeader, error) {
		calls++
		// Anyone supplying these strings satisfies this legacy comparison. There
		// is no certificate, secret, signature or challenge in this callback.
		return models.WireHeader{
			Type: "hello", SenderID: before.ID, InternetDeviceID: before.InternetDeviceID,
			Sender: "Different reported name", AIHost: true, SupportsDeliveryAck: true,
			Provider: "reported-provider", Model: "reported-model",
			ComputeInfo: models.HardwareComputeInfo{GPU: "reported-GPU"},
		}, nil
	})
	if err != nil || calls != 1 || current.NearbyState != "reachable" {
		t.Fatal("legacy matching-claim acceptance changed; review the baseline before tightening", err)
	}
	if current != ds.peers["fixture-peer"] || len(ds.peers) != 1 || current.ID != before.ID || current.InternetDeviceID != before.InternetDeviceID || current.IP != before.IP || current.DiscoverySession != before.DiscoverySession || current.Name != before.Name || current.IsAiAllowed || current.IsAiHost || current.SupportsDeliveryAck || current.AIProvider != "" || current.AIModel != "" || current.ComputeInfo.GPU != "" {
		t.Fatal("route confirmation created identity, permission or advertised compute metadata")
	}
}

func TestIdentityRouteBaselineRejectsReconnectAndReturnedRouteEpoch(t *testing.T) {
	for _, mode := range []string{"different_route", "route_changed_and_returned", "same_route_reconnected"} {
		t.Run(mode, func(t *testing.T) {
			ds := identityRouteBaselineDiscovery()
			calls := 0
			err := ds.confirmTransferPeer("fixture-alias", "192.0.2.20", func(selected models.Peer) (models.WireHeader, error) {
				calls++
				ds.mu.Lock()
				current := ds.peers[selected.ID]
				if mode == "same_route_reconnected" {
					current.IsOnline = false
					ds.markPeerObserved(current, current.IP)
					current.IsOnline = true
				} else {
					ds.markPeerObserved(current, "192.0.2.21")
					current.IP = "192.0.2.21"
					if mode == "route_changed_and_returned" {
						ds.markPeerObserved(current, selected.IP)
						current.IP = selected.IP
					}
				}
				ds.mu.Unlock()
				return models.WireHeader{Type: "hello", SenderID: selected.ID, InternetDeviceID: selected.InternetDeviceID}, nil
			})
			current := ds.peers["fixture-peer"]
			if err == nil || calls != 1 || current.DiscoverySession == 7 || current.NearbyState == "reachable" || !current.ReachabilityCheckedAt.IsZero() || current.IsAiAllowed {
				t.Fatal("late hello restored a route from a prior observed continuity scope", calls, err)
			}
			if mode != "different_route" && current.IP != "192.0.2.20" {
				t.Fatal("fixture failed to return to the original address before confirmation")
			}
		})
	}
}

func TestTransferConfirmationRejectsSelectionChangesDuringProbe(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*DiscoveryService, models.Peer)
	}{
		{"reported alias changes", func(ds *DiscoveryService, selected models.Peer) {
			ds.SetPeerIdentity(selected.ID, "changed-during-probe", true)
		}},
		{"reported alias disappears", func(ds *DiscoveryService, selected models.Peer) {
			ds.mu.Lock()
			ds.peers[selected.ID].InternetDeviceID = ""
			ds.mu.Unlock()
		}},
		{"advertised port changes", func(ds *DiscoveryService, selected models.Peer) {
			ds.mu.Lock()
			ds.peers[selected.ID].Port = models.TransferPort + 1
			ds.mu.Unlock()
		}},
		{"claimed ID changes", func(ds *DiscoveryService, selected models.Peer) {
			ds.mu.Lock()
			ds.peers[selected.ID].ID = "replacement-claim"
			ds.mu.Unlock()
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ds := identityRouteBaselineDiscovery()
			calls := 0
			err := ds.confirmTransferPeer("fixture-alias", "192.0.2.20", func(selected models.Peer) (models.WireHeader, error) {
				calls++
				test.change(ds, selected)
				return models.WireHeader{Type: "hello", SenderID: selected.ID, InternetDeviceID: selected.InternetDeviceID}, nil
			})
			current := ds.peers["fixture-peer"]
			if err == nil || calls != 1 || current.NearbyState != "discovered" || !current.ReachabilityCheckedAt.IsZero() || current.IsAiAllowed {
				t.Fatal("late hello confirmed a selection whose claims or route changed", calls, err)
			}
		})
	}
}

func TestTransferConfirmationRejectsAnAliasLearnedWhileProbing(t *testing.T) {
	ds := identityRouteBaselineDiscovery()
	ds.peers["fixture-peer"].InternetDeviceID = ""
	err := ds.confirmTransferPeer("fixture-peer", "192.0.2.20", func(selected models.Peer) (models.WireHeader, error) {
		ds.SetPeerIdentity(selected.ID, "newly-reported-alias", true)
		return models.WireHeader{Type: "hello", SenderID: selected.ID}, nil
	})
	if err == nil || ds.peers["fixture-peer"].NearbyState != "discovered" {
		t.Fatal("an old selection accepted newly learned identity metadata")
	}
	// A fresh explicit confirmation may use the now-current reported alias. It
	// remains a continuity check over claims, not cryptographic authentication.
	if err := ds.confirmTransferPeer("newly-reported-alias", "192.0.2.20", func(selected models.Peer) (models.WireHeader, error) {
		return models.WireHeader{Type: "hello", SenderID: selected.ID, InternetDeviceID: selected.InternetDeviceID}, nil
	}); err != nil {
		t.Fatal("fresh selection could not recover after metadata changed", err)
	}
}

func TestTransferConfirmationProbesActualPayloadPortWithoutRewritingDiscovery(t *testing.T) {
	for _, advertised := range []int{0, models.TransferPort, models.TransferPort + 1} {
		t.Run(fmt.Sprint(advertised), func(t *testing.T) {
			ds := identityRouteBaselineDiscovery()
			ds.peers["fixture-peer"].Port = advertised
			calls := 0
			err := ds.confirmTransferPeer("fixture-alias", "192.0.2.20", func(target models.Peer) (models.WireHeader, error) {
				calls++
				if target.Port != models.TransferPort || target.IP != "192.0.2.20" || target.ID != "fixture-peer" || target.InternetDeviceID != "fixture-alias" || target.DiscoverySession != 7 {
					t.Error("preflight did not target the exact fixed-port payload route")
				}
				return models.WireHeader{Type: "hello", SenderID: target.ID, InternetDeviceID: target.InternetDeviceID}, nil
			})
			if err != nil || calls != 1 || ds.peers["fixture-peer"].Port != advertised {
				t.Fatal("payload route check failed or rewrote general discovery metadata", calls, err)
			}
		})
	}
}

func TestTransferConfirmationRejectsObservedAliasAndPortABA(t *testing.T) {
	for _, observation := range []string{"identity setter", "registration port", "beacon alias"} {
		t.Run(observation, func(t *testing.T) {
			ds := identityRouteBaselineDiscovery()
			before := *ds.peers["fixture-peer"]
			err := ds.confirmTransferPeer(before.ID, before.IP, func(selected models.Peer) (models.WireHeader, error) {
				switch observation {
				case "identity setter":
					ds.SetPeerIdentity(selected.ID, "intermediate-alias", false)
					ds.SetPeerIdentity(selected.ID, before.InternetDeviceID, false)
				case "registration port":
					ds.RegisterPeer(selected.ID, "Fixture", selected.IP, models.TransferPort+1, false)
					ds.RegisterPeer(selected.ID, "Fixture", selected.IP, before.Port, false)
				case "beacon alias":
					for _, alias := range []string{"intermediate-alias", before.InternetDeviceID} {
						packet, err := json.Marshal(models.WireHeader{Type: "discover", SenderID: selected.ID, InternetDeviceID: alias})
						if err != nil {
							t.Fatal(err)
						}
						ds.handleBeacon(packet, selected.IP)
					}
				}
				return models.WireHeader{Type: "hello", SenderID: selected.ID, InternetDeviceID: selected.InternetDeviceID}, nil
			})
			current := ds.peers[before.ID]
			if err == nil || current.DiscoverySession <= before.DiscoverySession || current.InternetDeviceID != before.InternetDeviceID || current.Port != before.Port || current.NearbyState != "discovered" || !current.ReachabilityCheckedAt.IsZero() {
				t.Fatal("returning to the same reported route revived an old selection", err)
			}
		})
	}
}

func TestPeerSelectionEpochChangesOnceOnlyForObservedSelectionChanges(t *testing.T) {
	ds := identityRouteBaselineDiscovery()
	current := ds.peers["fixture-peer"]
	current.NearbyState = "reachable"
	current.ReachabilityCheckedAt = time.Now()
	before := current.DiscoverySession
	ds.SetPeerIdentity(current.ID, current.InternetDeviceID, true)
	ds.SetPeerIdentity(current.ID, "", false)
	ds.RegisterPeer(current.ID, "Updated name only", current.IP, current.Port, false, "updated-avatar")
	packet, err := json.Marshal(models.WireHeader{Type: "discover", SenderID: current.ID, Sender: "Another name", AvatarEmoji: "different-avatar"})
	if err != nil {
		t.Fatal(err)
	}
	ds.handleBeacon(packet, current.IP)
	if current.DiscoverySession != before || current.InternetDeviceID != "fixture-alias" || current.NearbyState != "reachable" || current.ReachabilityCheckedAt.IsZero() {
		t.Fatal("unchanged or omitted selection metadata invalidated continuity")
	}
	// A single beacon changing multiple selected fields is one observed change.
	current.Port = models.TransferPort + 1
	packet, err = json.Marshal(models.WireHeader{Type: "discover", SenderID: current.ID, InternetDeviceID: "new-alias"})
	if err != nil {
		t.Fatal(err)
	}
	ds.handleBeacon(packet, current.IP)
	if current.DiscoverySession != before+1 || current.NearbyState != "discovered" || !current.ReachabilityCheckedAt.IsZero() {
		t.Fatal("one selection observation did not invalidate the old epoch exactly once")
	}
}
