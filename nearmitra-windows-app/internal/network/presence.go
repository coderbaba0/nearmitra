package network

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/internal/config"
	"nearmitra-windows-app/internal/models"
)

const peerProbeAfter = 8 * time.Second
const peerOfflineAfter = 25 * time.Second

func helloID(h models.WireHeader) string {
	if h.SenderID != "" {
		return h.SenderID
	}
	return h.ID
}
func helloName(h models.WireHeader) string {
	if h.Sender != "" {
		return h.Sender
	}
	return h.Name
}
func helloAvatar(h models.WireHeader) string {
	if h.AvatarEmoji != "" {
		return h.AvatarEmoji
	}
	if h.Emoji != "" {
		return h.Emoji
	}
	return h.Avatar
}

// A listening port alone is not proof that the NearMitra app is alive.
func exchangePeerHello(conn net.Conn) (models.WireHeader, error) {
	_ = conn.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	cfg := config.Get().GetConfig()
	request := models.WireHeader{Type: "hello", ID: cfg.DeviceID, SenderID: cfg.DeviceID,
		Name: cfg.DeviceName, Sender: cfg.DeviceName, InternetDeviceID: cfg.DeviceID,
		AvatarEmoji: cfg.AvatarEmoji, Avatar: cfg.AvatarEmoji, Emoji: cfg.AvatarEmoji, SupportsDeliveryAck: true}
	var response models.WireHeader
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return response, err
	}
	if err := json.NewDecoder(io.LimitReader(conn, 8192)).Decode(&response); err != nil {
		return response, err
	}
	if response.Type != "hello" || helloID(response) == "" {
		return response, fmt.Errorf("invalid NearMitra hello")
	}
	return response, nil
}

func probeNearbyPeer(peer models.Peer) (models.WireHeader, error) {
	port := peer.Port
	if port <= 0 {
		port = models.TransferPort
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(peer.IP, fmt.Sprint(port)), 800*time.Millisecond)
	if err != nil {
		return models.WireHeader{}, err
	}
	defer conn.Close()
	h, err := exchangePeerHello(conn)
	if err == nil && helloID(h) != peer.ID && peer.ID != "manual_"+peer.IP && peer.ID != peer.IP {
		err = fmt.Errorf("different device at previous peer address")
	}
	return h, err
}

// ConfirmTransferPeer checks the selected app identity before sending chat or
// file bytes. This uses the existing hello protocol, not a new authentication
// scheme. A bare listening port or stale discovery entry is insufficient.
func (ds *DiscoveryService) ConfirmTransferPeer(id, ip string) error {
	return ds.confirmTransferPeer(id, ip, probeNearbyPeer)
}

func (ds *DiscoveryService) confirmTransferPeer(id, ip string, probe func(models.Peer) (models.WireHeader, error)) error {
	var selected *models.Peer
	for _, p := range ds.GetPeers() {
		if p.IP == ip && p.IsOnline && (p.ID == id || p.InternetDeviceID != "" && p.InternetDeviceID == id) {
			selected = p
			break
		}
	}
	if selected == nil {
		return fmt.Errorf("selected Nearby identity has no current route")
	}
	h, err := probe(*selected)
	if err != nil {
		return err
	}
	if helloID(h) != selected.ID || selected.InternetDeviceID != "" && h.InternetDeviceID != "" && h.InternetDeviceID != selected.InternetDeviceID {
		return fmt.Errorf("different device at selected Nearby address; select the device again")
	}
	ds.mu.Lock()
	current := ds.peers[selected.ID]
	unchanged := current != nil && current.IP == ip && current.DiscoverySession == selected.DiscoverySession && current.IsOnline
	if unchanged {
		current.NearbyState = "reachable"
		current.ReachabilityCheckedAt = time.Now()
		current.LastSeen = current.ReachabilityCheckedAt
	}
	ds.mu.Unlock()
	if !unchanged {
		return fmt.Errorf("Nearby route changed during confirmation; retry")
	}
	return nil
}

func (ds *DiscoveryService) registerPeerHello(h models.WireHeader, ip string) {
	id := helloID(h)
	ds.RegisterPeer(id, helloName(h), ip, models.TransferPort, h.AIHost, helloAvatar(h))
	ds.SetPeerIdentity(id, h.InternetDeviceID, h.SupportsDeliveryAck)
	ds.mu.Lock()
	if p := ds.peers[id]; p != nil && p.IP == ip {
		p.NearbyState = "reachable"
		p.ReachabilityCheckedAt = time.Now()
	}
	ds.mu.Unlock()
}

// Go workers keep running when the browser is closed or minimized to the tray.
// Confirm quiet peers through their app protocol before expiring local presence.
func (ds *DiscoveryService) refreshPeerPresence(now time.Time, probe func(models.Peer) (models.WireHeader, error)) {
	jobs := make(chan *models.Peer)
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for peer := range jobs {
				if h, err := probe(*peer); err == nil {
					// A delayed result must not restore a route replaced while probing.
					ds.mu.Lock()
					p := ds.peers[peer.ID]
					if p != nil && p.IP == peer.IP && p.DiscoverySession == peer.DiscoverySession && helloID(h) == peer.ID {
						ds.markPeerObserved(p, peer.IP)
						p.LastSeen = time.Now()
						p.IsOnline = true
						p.NearbyState = "reachable"
						p.ReachabilityCheckedAt = p.LastSeen
						if h.InternetDeviceID != "" {
							p.InternetDeviceID = h.InternetDeviceID
						}
						p.SupportsDeliveryAck = h.SupportsDeliveryAck
					}
					ds.mu.Unlock()
				}
			}
		}()
	}
	for _, peer := range ds.GetPeers() {
		if now.Sub(peer.LastSeen) >= peerProbeAfter {
			jobs <- peer
		}
	}
	close(jobs)
	workers.Wait()
	ds.mu.Lock()
	changed := false
	for _, peer := range ds.peers {
		// Recheck current LastSeen: a beacon may arrive while a TCP probe fails.
		if peer.IsOnline && now.Sub(peer.LastSeen) >= peerOfflineAfter {
			peer.IsOnline = false
			peer.NearbyState = "disconnected"
			changed = true
		}
	}
	cb, snapshot := ds.onPeerUpdate, ds.getPeersUnsafe()
	ds.mu.Unlock()
	if changed && cb != nil {
		cb(snapshot)
	}
}
