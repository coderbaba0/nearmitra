package network

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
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
	return exchangePeerHelloContext(context.Background(), conn)
}
func exchangePeerHelloContext(ctx context.Context, conn net.Conn) (models.WireHeader, error) {
	if ctx.Err() != nil {
		return models.WireHeader{}, ctx.Err()
	}
	deadline := time.Now().Add(1500 * time.Millisecond)
	if until, ok := ctx.Deadline(); ok && until.Before(deadline) {
		deadline = until
	}
	_ = conn.SetDeadline(deadline)
	cfg := config.Get().GetConfig()
	if err := ctx.Err(); err != nil {
		return models.WireHeader{}, err
	}
	request := models.WireHeader{Type: "hello", ID: cfg.DeviceID, SenderID: cfg.DeviceID,
		Name: cfg.DeviceName, Sender: cfg.DeviceName, InternetDeviceID: cfg.DeviceID,
		AvatarEmoji: cfg.AvatarEmoji, Avatar: cfg.AvatarEmoji, Emoji: cfg.AvatarEmoji, SupportsDeliveryAck: true}
	var response models.WireHeader
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return response, err
	}
	if err := ctx.Err(); err != nil {
		return response, err
	}
	if err := json.NewDecoder(io.LimitReader(conn, 8192)).Decode(&response); err != nil {
		return response, err
	}
	if err := ctx.Err(); err != nil {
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

// ConfirmTransferPeer checks the selected app's claims at the actual fixed
// chat/file destination before sending bytes. This uses the existing hello
// protocol, not cryptographic authentication. General presence probes may still
// use advertised ports; they do not establish the payload route used here.
func (ds *DiscoveryService) ConfirmTransferPeer(id, ip string) error {
	return ds.ConfirmTransferPeerContext(context.Background(), id, ip)
}

// ConfirmTransferPeerContext retains the current discovery owner through the
// complete caller-cancellable hello exchange, including native socket cleanup.
func (ds *DiscoveryService) ConfirmTransferPeerContext(parent context.Context, id, ip string) error {
	if parent == nil {
		return ErrDiscoveryStopped
	}
	if err := parent.Err(); err != nil {
		return err
	}
	r, release, err := ds.admitRun(nil, false)
	if err != nil {
		return err
	}
	defer release()
	// Context construction and cancellation callbacks run outside ds.mu. The
	// existing admission remains held until the short root bridge has stopped
	// or actually returned; AfterFunc stop(false) alone does not establish that.
	var ctx context.Context
	var cancel context.CancelFunc
	rootDeadline, rootLimited := r.ctx.Deadline()
	callerDeadline, callerLimited := parent.Deadline()
	if rootLimited && (!callerLimited || rootDeadline.Before(callerDeadline)) {
		ctx, cancel = context.WithDeadline(parent, rootDeadline)
	} else {
		ctx, cancel = context.WithCancel(parent)
	}
	defer cancel()
	bridgeDone := make(chan struct{})
	stopBridge := context.AfterFunc(r.ctx, func() { defer close(bridgeDone); cancel() })
	defer func() {
		cancel()
		if !stopBridge() {
			<-bridgeDone
		}
	}()
	check := func() error {
		if err := parent.Err(); err != nil {
			return err
		}
		if err := r.ctx.Err(); err != nil {
			return err
		}
		return ctx.Err()
	}
	if err := check(); err != nil {
		return err
	}
	err = ds.confirmTransferPeerForRunContext(ctx, r, id, ip, func(p models.Peer) (models.WireHeader, error) {
		return r.probe(ctx, p)
	})
	if cancelled := check(); cancelled != nil {
		return cancelled
	}
	return err
}

func (ds *DiscoveryService) confirmTransferPeer(id, ip string, probe func(models.Peer) (models.WireHeader, error)) error {
	return ds.confirmTransferPeerForRun(nil, id, ip, probe)
}
func (ds *DiscoveryService) confirmTransferPeerForRun(r *discoveryRun, id, ip string, probe func(models.Peer) (models.WireHeader, error)) error {
	return ds.confirmTransferPeerForRunContext(context.Background(), r, id, ip, probe)
}

func (ds *DiscoveryService) confirmTransferPeerForRunContext(ctx context.Context, r *discoveryRun, id, ip string, probe func(models.Peer) (models.WireHeader, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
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
	if err := ctx.Err(); err != nil {
		return err
	}
	probeTarget := *selected
	probeTarget.Port = models.TransferPort
	h, err := probe(probeTarget)
	if cancelled := ctx.Err(); cancelled != nil {
		return cancelled
	}
	if err != nil {
		return err
	}
	if helloID(h) != selected.ID || selected.InternetDeviceID != "" && h.InternetDeviceID != "" && h.InternetDeviceID != selected.InternetDeviceID {
		return fmt.Errorf("different device at selected Nearby address; select the device again")
	}
	ds.mu.Lock()
	if err := ctx.Err(); err != nil {
		ds.mu.Unlock()
		return err
	}
	current := ds.peers[selected.ID]
	unchanged := ds.validRunLocked(r) && samePeerSelection(current, selected) && current.IsOnline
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

// samePeerSelection runs with ds.mu held. Compare the complete selected claim
// and route snapshot so a delayed result cannot overwrite newer metadata. This
// is continuity over unverified claims, never authenticated device identity.
// Online state is checked by the operation; presence probes may recover an
// offline peer when the rest of its selection still matches.
func samePeerSelection(current, selected *models.Peer) bool {
	return current != nil && selected != nil && current.ID == selected.ID &&
		current.InternetDeviceID == selected.InternetDeviceID && current.IP == selected.IP &&
		current.Port == selected.Port && current.DiscoverySession == selected.DiscoverySession
}

func (ds *DiscoveryService) registerPeerHello(h models.WireHeader, ip string) {
	r, release, err := ds.admitMetadata()
	if err != nil {
		return
	}
	defer release()
	ds.registerPeerHelloForRun(r, h, ip)
}
func (ds *DiscoveryService) registerPeerHelloForRun(r *discoveryRun, h models.WireHeader, ip string) {
	id := helloID(h)
	ds.registerPeerForRun(r, id, helloName(h), ip, models.TransferPort, h.AIHost, helloAvatar(h))
	ds.setPeerIdentityForRun(r, id, h.InternetDeviceID, h.SupportsDeliveryAck)
	ds.mu.Lock()
	if p := ds.peers[id]; ds.validRunLocked(r) && p != nil && p.IP == ip {
		p.NearbyState = "reachable"
		p.ReachabilityCheckedAt = time.Now()
	}
	ds.mu.Unlock()
}

// Go workers keep running when the browser is closed or minimized to the tray.
// Confirm quiet peers through their app protocol before expiring local presence.
func (ds *DiscoveryService) refreshPeerPresence(now time.Time, probe func(models.Peer) (models.WireHeader, error)) {
	ds.refreshPeerPresenceForRun(nil, now, probe)
}
func (ds *DiscoveryService) refreshPeerPresenceForRun(r *discoveryRun, now time.Time, probe func(models.Peer) (models.WireHeader, error)) {
	ctx := context.Background()
	if r != nil {
		ctx = r.ctx
	}
	jobs := make(chan *models.Peer)
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for peer := range jobs {
				if ctx.Err() != nil {
					return
				}
				if h, err := probe(*peer); err == nil {
					// A delayed result must not restore a route replaced while probing.
					ds.mu.Lock()
					p := ds.peers[peer.ID]
					if ds.validRunLocked(r) && samePeerSelection(p, peer) && helloID(h) == peer.ID {
						reportedAlias := p.InternetDeviceID
						if h.InternetDeviceID != "" {
							reportedAlias = h.InternetDeviceID
						}
						ds.markPeerSelectionObserved(p, peer.IP, p.Port, reportedAlias)
						p.LastSeen = time.Now()
						p.IsOnline = true
						p.NearbyState = "reachable"
						p.ReachabilityCheckedAt = p.LastSeen
						p.InternetDeviceID = reportedAlias
						p.SupportsDeliveryAck = h.SupportsDeliveryAck
					}
					ds.mu.Unlock()
				}
			}
		}()
	}
queuePeers:
	for _, peer := range ds.GetPeers() {
		if now.Sub(peer.LastSeen) >= peerProbeAfter {
			select {
			case <-ctx.Done():
				break queuePeers
			case jobs <- peer:
			}
		}
	}
	close(jobs)
	workers.Wait()
	ds.mu.Lock()
	if !ds.validRunLocked(r) {
		ds.mu.Unlock()
		return
	}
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
