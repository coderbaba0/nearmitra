// Package network handles local network UDP multicast discovery, compute advertisement, and radar diagnostics.
package network

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

// DiscoveryService manages peer discovery over UDP 43888 multicast, subnet broadcast, and active LAN scanning.
type DiscoveryService struct {
	peerObservationEpoch uint64
	mu                   sync.RWMutex
	peers                map[string]*models.Peer
	lanDevices           map[string]*models.LANDevice
	onPeerUpdate         func([]*models.Peer)
	onLANUpdate          func([]*models.LANDevice)
	run                  *discoveryRun
	runtimePorts         *discoveryPorts
}

var (
	discoveryInstance *DiscoveryService
	discoveryOnce     sync.Once
)

// GetDiscovery returns the singleton DiscoveryService.
func GetDiscovery() *DiscoveryService {
	discoveryOnce.Do(func() {
		discoveryInstance = &DiscoveryService{
			peers:      make(map[string]*models.Peer),
			lanDevices: make(map[string]*models.LANDevice),
		}
	})
	return discoveryInstance
}

// SetOnPeerUpdate registers callback for peer list changes.
func (ds *DiscoveryService) SetOnPeerUpdate(callback func([]*models.Peer)) {
	ds.mu.Lock()
	ds.onPeerUpdate = callback
	ds.mu.Unlock()
}

// SetOnLANUpdate registers callback for LAN device updates.
func (ds *DiscoveryService) SetOnLANUpdate(callback func([]*models.LANDevice)) {
	ds.mu.Lock()
	ds.onLANUpdate = callback
	ds.mu.Unlock()
}

// GetPeers returns a snapshot copy of current active peers sorted deterministically.
func (ds *DiscoveryService) GetPeers() []*models.Peer {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.getPeersUnsafe()
}

// GetLANDevices returns a snapshot copy of discovered LAN hardware devices sorted stably.
func (ds *DiscoveryService) GetLANDevices() []*models.LANDevice {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	result := make([]*models.LANDevice, 0, len(ds.lanDevices))
	for _, d := range ds.lanDevices {
		cp := *d
		cp.OpenPorts = append([]int(nil), d.OpenPorts...)
		result = append(result, &cp)
	}

	// Deterministic stable sorting:
	// 1. NearMitra P2P Ready devices first
	// 2. Wi-Fi Router / Gateway next (.1)
	// 3. Numeric IPv4 ascending order
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].IsNearMitra != result[j].IsNearMitra {
			return result[i].IsNearMitra
		}
		isRouterI := result[i].DeviceType == "router" || strings.HasSuffix(result[i].IP, ".1")
		isRouterJ := result[j].DeviceType == "router" || strings.HasSuffix(result[j].IP, ".1")
		if isRouterI != isRouterJ {
			return isRouterI
		}
		return parseIPv4Num(result[i].IP) < parseIPv4Num(result[j].IP)
	})
	return result
}

// Broadcasts UDP beacon on multicast address and direct broadcast.
func (ds *DiscoveryService) broadcastLoop(r *discoveryRun) {
	ds.sendBeacon(r)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			ds.sendBeacon(r)
		}
	}
}

func discoveryBeaconHeader(cfg config.AppConfig) models.WireHeader {
	// Send wire header matching BOTH Flutter (id, name, avatar_emoji) and Windows (sender, sender_id, type)
	return models.WireHeader{
		ID:                  cfg.DeviceID,
		InternetDeviceID:    cfg.DeviceID,
		SupportsDeliveryAck: true,
		Name:                cfg.DeviceName,
		Type:                "discover",
		Sender:              cfg.DeviceName,
		SenderID:            cfg.DeviceID,
		AvatarEmoji:         cfg.AvatarEmoji,
		Emoji:               cfg.AvatarEmoji,
		Avatar:              cfg.AvatarEmoji,
		AIHost:              cfg.AIConfig.Enabled && cfg.AIConfig.ShareAI,
		Provider:            cfg.AIConfig.Provider,
		Model:               cfg.AIConfig.GeminiModel,
		// Only the host architecture is known here. Configuration alone does not
		// establish hardware capacity, current load or model/runtime readiness.
		ComputeInfo: models.HardwareComputeInfo{Device: "Windows " + runtime.GOARCH},
	}
}

func (ds *DiscoveryService) sendBeacon(r *discoveryRun) {
	if r.ctx.Err() != nil {
		return
	}
	cfg := config.Get().GetConfig()
	header := discoveryBeaconHeader(cfg)

	payload, err := json.Marshal(header)
	if err != nil {
		return
	}

	// 1. Multicast Beacon (239.255.43.88:43888)
	if mAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("%s:%d", models.MulticastIP, models.DiscoverPort)); err == nil {
		r.sendUDP(mAddr.String(), payload)
	}

	// 2. Global Broadcast Beacon (255.255.255.255:43888)
	if bAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("255.255.255.255:%d", models.DiscoverPort)); err == nil {
		r.sendUDP(bAddr.String(), payload)
	}

	// 3. Multi-Adapter Subnet Directed Broadcasts (Wi-Fi, Ethernet, Hotspot)
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if (iface.Flags&net.FlagUp) == 0 || (iface.Flags&net.FlagLoopback) != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
					ip := ipnet.IP.To4()
					mask := ipnet.Mask
					if len(mask) == 4 {
						bcast := net.IPv4(
							ip[0]|^mask[0],
							ip[1]|^mask[1],
							ip[2]|^mask[2],
							ip[3]|^mask[3],
						)
						if subAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("%s:%d", bcast.String(), models.DiscoverPort)); err == nil {
							r.sendUDP(subAddr.String(), payload)
						}
					}
				}
			}
		}
	}
}

// ManualPair preserves the selected route/hello protocol, on the current owner.
func (ds *DiscoveryService) ManualPair(targetIP string) error {
	return ds.ManualPairContext(context.Background(), targetIP)
}
func (ds *DiscoveryService) ManualPairContext(caller context.Context, targetIP string) error {
	targetIP = strings.TrimSpace(targetIP)
	if targetIP == "" {
		return fmt.Errorf("empty IP address")
	}
	if caller == nil || caller.Err() != nil {
		return ErrDiscoveryStopped
	}
	r, release, err := ds.admitRun(nil, false)
	if err != nil {
		return err
	}
	defer release()
	ctx, cancel := context.WithCancel(r.ctx)
	callerDone := make(chan struct{})
	stop := context.AfterFunc(caller, func() { cancel(); close(callerDone) })
	defer func() {
		if stop() {
			cancel()
			close(callerDone)
		}
		<-callerDone
	}()
	cfg := config.Get().GetConfig()
	header := models.WireHeader{
		Type:        "discover",
		Sender:      cfg.DeviceName,
		SenderID:    cfg.DeviceID,
		AvatarEmoji: cfg.AvatarEmoji,
		Emoji:       cfg.AvatarEmoji,
		Avatar:      cfg.AvatarEmoji,
	}
	payload, _ := json.Marshal(header)

	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.sendUDPContext(ctx, net.JoinHostPort(targetIP, fmt.Sprint(models.DiscoverPort)), payload)
	conn, owned, err := r.dial(ctx, "tcp", fmt.Sprintf("%s:%d", targetIP, models.TransferPort), 2*time.Second)
	if err != nil {
		return err
	}
	defer owned.Close()
	reply, err := exchangePeerHelloContext(ctx, conn)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	ds.registerPeerHelloForRun(r, reply, targetIP)
	return nil
}

// RegisterPeer registers or updates a peer directly from incoming TCP connections.
func (ds *DiscoveryService) RegisterPeer(id, name, ip string, port int, isAiHost bool, avatarEmoji ...string) {
	r, release, err := ds.admitMetadata()
	if err != nil {
		return
	}
	defer release()
	ds.registerPeerForRun(r, id, name, ip, port, isAiHost, avatarEmoji...)
}
func (ds *DiscoveryService) registerPeerForRun(r *discoveryRun, id, name, ip string, port int, isAiHost bool, avatarEmoji ...string) {
	if id == "" {
		id = ip
	}
	if ip == "" {
		return
	}
	cfg := config.Get().GetConfig()
	if id == cfg.DeviceID || isLocalIP(ip) {
		return
	}
	if port <= 0 {
		port = models.TransferPort
	}
	if name == "" {
		name = "Device (" + ip + ")"
	}
	var emoji string
	if len(avatarEmoji) > 0 {
		emoji = avatarEmoji[0]
	}

	ds.mu.Lock()
	if !ds.validRunLocked(r) {
		ds.mu.Unlock()
		return
	}
	ds.releaseOtherIdentityAtIP(id, ip)
	// Only the same declared device identity may retain metadata.
	p, exists := ds.peers[id]
	if !exists {
		p = &models.Peer{
			ID:   id,
			Name: name,
			IP:   ip,
			Port: port,
		}
	}
	ds.peers[id] = p

	if name != "" && !strings.HasPrefix(name, "Device (") {
		p.Name = name
	}
	ds.markPeerSelectionObserved(p, ip, port, p.InternetDeviceID)
	p.IP = ip
	p.Port = port
	p.LastSeen = time.Now()
	p.IsOnline = true
	if p.NearbyState != "reachable" || time.Since(p.ReachabilityCheckedAt) > peerProbeAfter {
		p.NearbyState = "discovered"
	}
	if emoji != "" {
		p.AvatarEmoji = emoji
	}
	if isAiHost {
		p.IsAiHost = true
	}

	// Also sync with LAN devices list
	if lanDev, exists := ds.lanDevices[ip]; exists {
		if name != "" && !strings.HasPrefix(name, "Device (") {
			lanDev.Hostname = name
		}
		lanDev.IsNearMitra = true
		if emoji != "" {
			lanDev.AvatarEmoji = emoji
		}
		lanDev.LastSeen = time.Now()
	} else {
		ds.lanDevices[ip] = &models.LANDevice{
			IP:          ip,
			Hostname:    name,
			DeviceType:  "phone",
			PingMs:      3,
			IsNearMitra: true,
			AvatarEmoji: emoji,
			LastSeen:    time.Now(),
		}
	}

	cb := ds.onPeerUpdate
	peersSnap := ds.getPeersUnsafe()
	ds.mu.Unlock()

	if cb != nil {
		cb(peersSnap)
	}
}

// Preserve the current optional multicast/broadcast bind semantics and port.
func listenDiscoveryUDP(multicast bool) (*net.UDPConn, error) {
	address := fmt.Sprintf(":%d", models.DiscoverPort)
	if multicast {
		address = fmt.Sprintf("0.0.0.0:%d", models.DiscoverPort)
	}
	addr, err := net.ResolveUDPAddr("udp4", address)
	if err != nil {
		return nil, err
	}
	if multicast {
		return net.ListenMulticastUDP("udp4", nil, addr)
	}
	return net.ListenUDP("udp4", addr)
}

// listenMulticast joins the multicast group and receives incoming peer beacons.
func (ds *DiscoveryService) listenMulticast(r *discoveryRun) {
	conn, err := r.ports.listen(true)
	if conn == nil {
		return
	}
	owned := r.own(r.ctx, conn)
	defer owned.Close()
	if err != nil {
		return
	}

	buf := make([]byte, 8192)
	for {
		select {
		case <-r.ctx.Done():
			return
		default:
			_ = conn.SetReadDeadline(time.Now().Add(1 * time.Second))
			n, src, err := conn.ReadFromUDP(buf)
			if err != nil {
				continue
			}
			ds.handleBeaconForRun(r, buf[:n], src.IP.String())
		}
	}
}

// listenBroadcast handles broadcast fallback packets.
func (ds *DiscoveryService) listenBroadcast(r *discoveryRun) {
	conn, err := r.ports.listen(false)
	if conn == nil {
		return
	}
	owned := r.own(r.ctx, conn)
	defer owned.Close()
	if err != nil {
		return
	}

	buf := make([]byte, 8192)
	for {
		select {
		case <-r.ctx.Done():
			return
		default:
			_ = conn.SetReadDeadline(time.Now().Add(1 * time.Second))
			n, src, err := conn.ReadFromUDP(buf)
			if err != nil {
				continue
			}
			ds.handleBeaconForRun(r, buf[:n], src.IP.String())
		}
	}
}

func (ds *DiscoveryService) handleBeacon(data []byte, remoteIP string) {
	ds.handleBeaconForRun(nil, data, remoteIP)
}
func (ds *DiscoveryService) handleBeaconForRun(r *discoveryRun, data []byte, remoteIP string) {
	var header models.WireHeader
	if err := json.Unmarshal(data, &header); err != nil {
		return
	}
	if header.Type == ExtensionAnnouncementType {
		return
	} // separate candidate protocol, never a phone/PC peer

	cfg := config.Get().GetConfig()
	senderID := header.SenderID
	if senderID == "" {
		senderID = header.ID
	}
	senderName := header.Sender
	if senderName == "" {
		senderName = header.Name
	}
	if senderName == "" {
		senderName = "Nearby device (" + remoteIP + ")"
	}

	if senderID == "" || senderID == cfg.DeviceID || isLocalIP(remoteIP) {
		return // Ignore self or invalid
	}

	avatarEmoji := header.AvatarEmoji
	if avatarEmoji == "" {
		avatarEmoji = header.Emoji
	}
	if avatarEmoji == "" {
		avatarEmoji = header.Avatar
	}

	ds.mu.Lock()
	if !ds.validRunLocked(r) {
		ds.mu.Unlock()
		return
	}
	ds.releaseOtherIdentityAtIP(senderID, remoteIP)
	p, exists := ds.peers[senderID]
	if !exists {
		p = &models.Peer{
			ID:   senderID,
			Name: senderName,
			IP:   remoteIP,
			Port: models.TransferPort,
		}
	}
	ds.peers[senderID] = p

	reportedAlias := p.InternetDeviceID
	if header.InternetDeviceID != "" {
		reportedAlias = header.InternetDeviceID
	}
	p.SupportsDeliveryAck = header.SupportsDeliveryAck
	p.Name = senderName
	ds.markPeerSelectionObserved(p, remoteIP, models.TransferPort, reportedAlias)
	p.InternetDeviceID = reportedAlias
	p.IP = remoteIP
	p.Port = models.TransferPort
	p.LastSeen = time.Now()
	p.IsOnline = true
	if p.NearbyState != "reachable" || time.Since(p.ReachabilityCheckedAt) > peerProbeAfter {
		p.NearbyState = "discovered"
	}
	if avatarEmoji != "" {
		p.AvatarEmoji = avatarEmoji
	}
	p.IsAiHost = header.AIHost
	p.AIProvider = header.Provider
	p.AIModel = header.Model
	p.ComputeInfo = header.ComputeInfo

	// Also immediately sync with LAN device list for real name display
	if lanDev, exists := ds.lanDevices[remoteIP]; exists {
		lanDev.Hostname = senderName
		lanDev.IsNearMitra = true
		if avatarEmoji != "" {
			lanDev.AvatarEmoji = avatarEmoji
		}
		lanDev.LastSeen = time.Now()
	} else {
		ds.lanDevices[remoteIP] = &models.LANDevice{
			IP:          remoteIP,
			Hostname:    senderName,
			DeviceType:  "phone",
			PingMs:      3,
			IsNearMitra: true,
			AvatarEmoji: avatarEmoji,
			LastSeen:    time.Now(),
		}
	}

	notifyCb := ds.onPeerUpdate
	peersSnapshot := ds.getPeersUnsafe()
	ds.mu.Unlock()

	if notifyCb != nil {
		notifyCb(peersSnapshot)
	}
}

func (ds *DiscoveryService) cleanupLoop(r *discoveryRun) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			ds.refreshPeerPresenceForRun(r, time.Now(), func(p models.Peer) (models.WireHeader, error) { return r.probe(r.ctx, p) })
		}
	}
}

func (ds *DiscoveryService) getPeersUnsafe() []*models.Peer {
	seenIPs := make(map[string]bool)
	seenIDs := make(map[string]bool)
	result := make([]*models.Peer, 0, len(ds.peers))

	for _, p := range ds.peers {
		if p == nil || p.IP == "" {
			continue
		}
		if seenIPs[p.IP] || (p.ID != "" && seenIDs[p.ID]) {
			continue
		}
		seenIPs[p.IP] = true
		if p.ID != "" {
			seenIDs[p.ID] = true
		}
		cp := *p
		result = append(result, &cp)
	}

	// Deterministic stable sorting:
	// 1. Online peers first
	// 2. Name / IP ascending
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].IsOnline != result[j].IsOnline {
			return result[i].IsOnline
		}
		nameI := strings.ToLower(result[i].Name)
		nameJ := strings.ToLower(result[j].Name)
		if nameI != nameJ {
			return nameI < nameJ
		}
		return parseIPv4Num(result[i].IP) < parseIPv4Num(result[j].IP)
	})

	return result
}

// lanScannerLoop triggers periodic background sweeps of local network devices (every 5 minutes or on demand).
func (ds *DiscoveryService) lanScannerLoop(r *discoveryRun) {
	timer := time.NewTimer(r.ports.initialScanDelay)
	defer timer.Stop()
	select {
	case <-r.ctx.Done():
		return
	case <-timer.C:
	}
	_ = ds.requestLANScan(r)
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			_ = ds.requestLANScan(r)
		}
	}
}

// GetLocalIPv4 returns current machine's active physical LAN IPv4 (prioritizing 192.168.x.x).
func GetLocalIPv4() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	var bestIP string
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ip := ipnet.IP.To4(); ip != nil {
				s := ip.String()
				// Prioritize physical 192.168.x.x over Hyper-V/WSL 172.x.x.x
				if strings.HasPrefix(s, "192.168.") {
					return s
				}
				if strings.HasPrefix(s, "10.") && bestIP == "" {
					bestIP = s
				}
				if bestIP == "" && !strings.HasPrefix(s, "169.254.") {
					bestIP = s
				}
			}
		}
	}
	if bestIP != "" {
		return bestIP
	}
	return "127.0.0.1"
}

// GetAllPhysicalSubnetPrefixes returns list of /24 subnet prefixes (e.g. "192.168.1.") for active physical interfaces.
func GetAllPhysicalSubnetPrefixes() []string {
	var prefixes []string
	seen := make(map[string]bool)

	ifaces, err := net.Interfaces()
	if err != nil {
		return []string{"192.168.1."}
	}

	for _, iface := range ifaces {
		if (iface.Flags&net.FlagUp) == 0 || (iface.Flags&net.FlagLoopback) != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				ip := ipnet.IP.To4()
				if ip.IsLoopback() || ip.IsLinkLocalUnicast() {
					continue
				}
				prefix := fmt.Sprintf("%d.%d.%d.", ip[0], ip[1], ip[2])
				if !seen[prefix] {
					seen[prefix] = true
					prefixes = append(prefixes, prefix)
				}
			}
		}
	}

	if len(prefixes) == 0 {
		local := GetLocalIPv4()
		parts := strings.Split(local, ".")
		if len(parts) == 4 {
			prefixes = append(prefixes, fmt.Sprintf("%s.%s.%s.", parts[0], parts[1], parts[2]))
		}
	}
	return prefixes
}

func (ds *DiscoveryService) addOrUpdateLANDevice(ip, name, mac, devType string, pingMs int, ports []int, isNearMitra bool, avatarEmoji string) {
	ds.addLANDeviceForRun(nil, ip, name, mac, devType, pingMs, ports, isNearMitra, avatarEmoji)
}
func (ds *DiscoveryService) addLANDeviceForRun(r *discoveryRun, ip, name, mac, devType string, pingMs int, ports []int, isNearMitra bool, avatarEmoji string) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if !ds.validRunLocked(r) {
		return
	}
	ports = append([]int(nil), ports...)

	// Check if this IP matches an existing known P2P peer
	for _, p := range ds.peers {
		if p.IP == ip && p.Name != "" {
			name = p.Name
			isNearMitra = true
			if avatarEmoji == "" {
				avatarEmoji = p.AvatarEmoji
			}
			break
		}
	}

	existing, ok := ds.lanDevices[ip]
	if !ok {
		ds.lanDevices[ip] = &models.LANDevice{
			IP:          ip,
			Hostname:    name,
			MAC:         mac,
			DeviceType:  devType,
			PingMs:      pingMs,
			OpenPorts:   ports,
			IsNearMitra: isNearMitra,
			AvatarEmoji: avatarEmoji,
			LastSeen:    time.Now(),
		}
	} else {
		existing.LastSeen = time.Now()
		if mac != "" {
			existing.MAC = mac
		}
		if name != "" && !strings.HasPrefix(name, "Connected Device") {
			existing.Hostname = name
		}
		if isNearMitra {
			existing.IsNearMitra = true
		}
		if avatarEmoji != "" {
			existing.AvatarEmoji = avatarEmoji
		}
		if len(ports) > 0 {
			existing.OpenPorts = ports
		}
	}
}

func parseIPv4Num(ipStr string) uint32 {
	parsed := net.ParseIP(ipStr)
	if parsed == nil {
		return 0
	}
	ipv4 := parsed.To4()
	if ipv4 == nil {
		return 0
	}
	return uint32(ipv4[0])<<24 | uint32(ipv4[1])<<16 | uint32(ipv4[2])<<8 | uint32(ipv4[3])
}

// markPeerObserved runs with ds.mu held. The lease changes on observed reconnect,
// route change or identity replacement, so legacy IP peers cannot inherit readings.
func (ds *DiscoveryService) markPeerObserved(p *models.Peer, ip string) {
	ds.markPeerSelectionObserved(p, ip, p.Port, p.InternetDeviceID)
}

// A changed reported alias or advertised port also ends the prior selection,
// including an observed A-to-B-to-A change. This is an observation generation,
// not proof of identity or a permission grant. Call before assigning fields so
// one observation changing several fields advances the generation only once.
func (ds *DiscoveryService) markPeerSelectionObserved(p *models.Peer, ip string, port int, internetID string) {
	if p.DiscoverySession == 0 || !p.IsOnline || p.IP != ip || p.Port != port || p.InternetDeviceID != internetID {
		p.NearbyState = "discovered"
		p.ReachabilityCheckedAt = time.Time{}
		ds.peerObservationEpoch++
		p.DiscoverySession = ds.peerObservationEpoch
	}
}

// An address is a route, never an identity. Do not relabel or copy a previous
// occupant's AI permissions, WAN link, delivery support or resource continuity.
// Persisted chat stays keyed to its original identity.
func (ds *DiscoveryService) releaseOtherIdentityAtIP(id, ip string) {
	for key, peer := range ds.peers {
		if key != id && peer.IP == ip {
			delete(ds.peers, key)
		}
	}
}

func isLocalIP(ipStr string) bool {
	if ipStr == "127.0.0.1" || ipStr == "::1" || ipStr == "localhost" {
		return true
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ipnet.IP.String() == ipStr {
					return true
				}
			}
		}
	}
	return false
}

// SetPeerIdentity links a mobile device's stable WAN ID to its LAN advertisement.
func (ds *DiscoveryService) SetPeerIdentity(id, internetID string, deliveryAck bool) {
	r, release, err := ds.admitMetadata()
	if err != nil {
		return
	}
	defer release()
	ds.setPeerIdentityForRun(r, id, internetID, deliveryAck)
}
func (ds *DiscoveryService) setPeerIdentityForRun(r *discoveryRun, id, internetID string, deliveryAck bool) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if !ds.validRunLocked(r) {
		return
	}
	if peer := ds.peers[id]; peer != nil {
		if internetID != "" {
			if peer.InternetDeviceID != internetID {
				ds.markPeerSelectionObserved(peer, peer.IP, peer.Port, internetID)
			}
			peer.InternetDeviceID = internetID
		}
		peer.SupportsDeliveryAck = deliveryAck
	}
}
