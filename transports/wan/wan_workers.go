package wan

import (
	"context"
	"log"
	"time"

	"nearmitra-windows-app/platform/windows/config"
)

// Each admitted operation keeps one client, identity and request budget through
// all of its phases. A nil run is only the explicitly unmanaged legacy facade.
func (ws *WanService) workerRequestForRun(r *wanRun, timeout time.Duration) (*FirebaseClient, string, context.Context, context.CancelFunc, bool) {
	if !ws.workerRunCurrent(r) {
		return nil, "", nil, nil, false
	}
	parent := context.Background()
	var client *FirebaseClient
	var deviceID string
	if r != nil {
		parent, client, deviceID = r.ctx, r.client, r.deviceID
	} else {
		ws.mu.RLock()
		client = ws.client
		ws.mu.RUnlock()
		deviceID = config.Get().GetConfig().DeviceID
	}
	if client == nil || !ws.workerRunCurrent(r) {
		return nil, "", nil, nil, false
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	if ctx.Err() != nil {
		cancel()
		return nil, "", nil, nil, false
	}
	return client, deviceID, ctx, cancel, true
}

func (ws *WanService) workerRequestCurrent(r *wanRun, ctx context.Context) bool {
	return ctx != nil && ctx.Err() == nil && ws.workerRunCurrent(r)
}

func (ws *WanService) syncPresenceImmediate() {
	r, done, ok := ws.admitWorker()
	if !ok {
		return
	}
	defer done()
	ws.syncPresenceImmediateForRun(r)
}

func (ws *WanService) syncPresenceImmediateForRun(r *wanRun) {
	client, deviceID, ctx, cancel, ok := ws.workerRequestForRun(r, 6*time.Second)
	if !ok {
		return
	}
	defer cancel()
	ws.presenceMu.Lock()
	defer ws.presenceMu.Unlock()
	if !ws.workerRequestCurrent(r, ctx) {
		return
	}
	ws.mu.Lock()
	if !ws.workerRequestCurrent(r, ctx) || !ws.running || !ws.config.InternetModeEnabled {
		ws.mu.Unlock()
		return
	}
	if r == nil {
		// Legacy raw fixtures have no owner context; Stop retains its existing
		// cancellation hook while presenceMu prevents overlapping assignments.
		ws.presenceCancel = cancel
	}
	ws.mu.Unlock()
	if r == nil {
		defer func() {
			ws.mu.Lock()
			ws.presenceCancel = nil
			ws.mu.Unlock()
		}()
	}

	cfg := config.Get().GetConfig()
	payload := map[string]interface{}{
		"deviceId": deviceID, "deviceName": cfg.DeviceName,
		"avatarEmoji": cfg.AvatarEmoji, "platform": "windows", "online": true,
		"lastSeen":        map[string]string{".sv": "timestamp"},
		"presenceLeaseMs": desktopPresenceLease.Milliseconds(),
	}
	if !ws.workerRequestCurrent(r, ctx) {
		return
	}
	err := client.Put(ctx, "presence/"+deviceID, payload)
	if !ws.workerRequestCurrent(r, ctx) {
		return
	}
	ws.mu.Lock()
	if !ws.workerRequestCurrent(r, ctx) {
		ws.mu.Unlock()
		return
	}
	active := ws.running && ws.config.InternetModeEnabled
	ws.isFirebaseConnected = active && err == nil
	ws.isPresenceOnline = active && err == nil
	if active && err == nil {
		ws.lastPresenceAt = time.Now()
	}
	mode := ws.config.DiscoveryMode
	ws.mu.Unlock()
	if !active || !ws.workerRequestCurrent(r, ctx) {
		return
	}
	if mode == ModePublicRadar && err == nil {
		err = client.Put(ctx, "public_presence/"+deviceID, payload)
		if !ws.workerRequestCurrent(r, ctx) {
			return
		}
		if err != nil {
			log.Println("[WanService] Public presence refresh failed.")
		}
	} else {
		_ = client.Delete(ctx, "public_presence/"+deviceID)
	}
}

// The runtime coordinator calls this only after its admitted work has drained.
// Its cleanup budget starts before presenceMu, and the old identity/client are
// retained even though r.ctx is already canceled.
func (ws *WanService) cleanupPresenceForRun(ctx context.Context, r *wanRun) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.client == nil {
		return
	}
	ws.presenceMu.Lock()
	defer ws.presenceMu.Unlock()
	if ctx.Err() != nil {
		return
	}
	_ = r.client.Patch(ctx, "presence/"+r.deviceID, map[string]interface{}{
		"online": false, "lastSeen": map[string]string{".sv": "timestamp"},
	})
	if ctx.Err() != nil {
		return
	}
	_ = r.client.Delete(ctx, "public_presence/"+r.deviceID)
}

func (ws *WanService) cleanupPresence() {
	client, deviceID, ctx, cancel, ok := ws.workerRequestForRun(nil, 5*time.Second)
	if !ok {
		return
	}
	defer cancel()
	ws.presenceMu.Lock()
	defer ws.presenceMu.Unlock()
	if !ws.rawCleanupCurrent(ctx) {
		return
	}
	_ = client.Patch(ctx, "presence/"+deviceID, map[string]interface{}{
		"online": false, "lastSeen": map[string]string{".sv": "timestamp"},
	})
	if !ws.rawCleanupCurrent(ctx) {
		return
	}
	_ = client.Delete(ctx, "public_presence/"+deviceID)
}

func (ws *WanService) rawCleanupCurrent(ctx context.Context) bool {
	if !ws.workerRequestCurrent(nil, ctx) {
		return false
	}
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return !ws.running && ws.workerRequestCurrent(nil, ctx)
}

func (ws *WanService) pollIncomingRequests() {
	r, done, ok := ws.admitWorker()
	if !ok {
		return
	}
	defer done()
	ws.pollIncomingRequestsForRun(r)
}

func (ws *WanService) pollIncomingRequestsForRun(r *wanRun) {
	client, deviceID, ctx, cancel, ok := ws.workerRequestForRun(r, 5*time.Second)
	if !ok {
		return
	}
	defer cancel()
	var requests map[string]map[string]interface{}
	if err := client.Get(ctx, "pairRequests/"+deviceID, &requests); err != nil || !ws.workerRequestCurrent(r, ctx) {
		return
	}
	staged := make(map[string]*WanPairRequest)
	for requestID, data := range requests {
		status, _ := data["status"].(string)
		if status != "pending" {
			continue
		}
		fromID, _ := data["fromDeviceId"].(string)
		fromName, _ := data["fromDeviceName"].(string)
		fromPlatform, _ := data["fromPlatform"].(string)
		fromAvatar, _ := data["fromAvatarEmoji"].(string)
		code, _ := data["code"].(string)
		isDirect, _ := data["isDirectRadar"].(bool)
		staged[requestID] = &WanPairRequest{
			RequestID: requestID, FromDeviceID: fromID, FromDeviceName: fromName,
			FromPlatform: fromPlatform, FromAvatarEmoji: fromAvatar,
			ToDeviceID: deviceID, Code: code, Status: "pending", IsDirectRadar: isDirect,
			CreatedAt: time.Now(),
		}
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if !ws.workerRequestCurrent(r, ctx) {
		return
	}
	for requestID, request := range staged {
		// The timestamp is first-observed metadata, not a new invitation on
		// every poll. Keep an unchanged request's exact UI review stable.
		if previous := ws.pendingRequests[requestID]; previous != nil {
			old, next := *previous, *request
			old.CreatedAt, next.CreatedAt = time.Time{}, time.Time{}
			if old == next {
				request.CreatedAt = previous.CreatedAt
			}
		}
	}
	// A successful null/empty response retires removed remote requests too.
	// Failed or cancelled reads above retain the last accepted observation.
	ws.pendingRequests = staged
}

func (ws *WanService) sweepPublicPresence() {
	r, done, ok := ws.admitWorker()
	if !ok {
		return
	}
	defer done()
	ws.sweepPublicPresenceForRun(r)
}

func (ws *WanService) sweepPublicPresenceForRun(r *wanRun) {
	client, deviceID, ctx, cancel, ok := ws.workerRequestForRun(r, 6*time.Second)
	if !ok {
		return
	}
	defer cancel()
	ws.mu.RLock()
	mode := ws.config.DiscoveryMode
	ws.mu.RUnlock()
	if mode != ModePublicRadar || !ws.workerRequestCurrent(r, ctx) {
		return
	}
	var presenceMap map[string]map[string]interface{}
	if err := client.Get(ctx, "public_presence", &presenceMap); err != nil || !ws.workerRequestCurrent(r, ctx) {
		return
	}
	now := time.Now()
	staged := make(map[string]*WanDevice)
	for peerID, data := range presenceMap {
		if peerID == deviceID {
			continue
		}
		name, _ := data["deviceName"].(string)
		if name == "" {
			name = "Remote Peer (" + peerID + ")"
		}
		platform, _ := data["platform"].(string)
		avatar, _ := data["avatarEmoji"].(string)
		online, _ := data["online"].(bool)
		lastSeenNumber := presenceNumber(data["lastSeen"])
		var lastSeen time.Time
		if lastSeenNumber > 0 {
			lastSeen = time.UnixMilli(lastSeenNumber)
		}
		lease := presenceNumber(data["presenceLeaseMs"])
		if !presenceAlive(online, platform, lastSeen, lease, now) {
			continue
		}
		staged[peerID] = &WanDevice{ID: peerID, Name: name, Platform: platform, AvatarEmoji: avatar, IsOnline: true, LastSeen: lastSeen, PresenceLeaseMs: lease}
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if !ws.workerRequestCurrent(r, ctx) || ws.config.DiscoveryMode != ModePublicRadar {
		return
	}
	for peerID, peer := range staged {
		peer.IsTrusted = ws.trustedDevices[peerID] != nil
	}
	ws.publicDevices = staged
}

func (ws *WanService) syncTrustedDevices() {
	r, done, ok := ws.admitWorker()
	if !ok {
		return
	}
	defer done()
	ws.syncTrustedDevicesForRun(r)
}

func (ws *WanService) syncTrustedDevicesForRun(r *wanRun) {
	client, deviceID, ctx, cancel, ok := ws.workerRequestForRun(r, 5*time.Second)
	if !ok {
		return
	}
	defer cancel()
	ws.mu.RLock()
	revision := ws.trustRevision
	live := ws.workerRequestCurrent(r, ctx)
	ws.mu.RUnlock()
	if !live {
		return
	}
	var trustedMap map[string]map[string]interface{}
	_ = client.Get(ctx, "trustedDevices/"+deviceID, &trustedMap)
	if !ws.workerRequestCurrent(r, ctx) {
		return
	}
	var presenceMap map[string]map[string]interface{}
	if err := client.Get(ctx, "presence", &presenceMap); err != nil || !ws.workerRequestCurrent(r, ctx) {
		// A failed read is not an offline announcement. Preserve the previous
		// snapshot; cached Windows heartbeat leases still expire in GetState.
		return
	}
	var publicPresenceMap map[string]map[string]interface{}
	_ = client.Get(ctx, "public_presence", &publicPresenceMap)
	if !ws.workerRequestCurrent(r, ctx) {
		return
	}
	now := time.Now()
	allPeers := make(map[string]map[string]interface{})
	for peerID, data := range trustedMap {
		allPeers[peerID] = data
	}
	ws.mu.RLock()
	if !ws.workerRequestCurrent(r, ctx) || ws.trustRevision != revision {
		ws.mu.RUnlock()
		return
	}
	for peerID, peer := range ws.trustedDevices {
		if _, exists := allPeers[peerID]; !exists && peer != nil {
			allPeers[peerID] = map[string]interface{}{"deviceName": peer.Name, "platform": peer.Platform, "avatarEmoji": peer.AvatarEmoji}
		}
	}
	ws.mu.RUnlock()

	staged := make(map[string]WanDevice, len(allPeers))
	for peerID, data := range allPeers {
		if peerID == deviceID {
			continue
		}
		if !ws.workerRequestCurrent(r, ctx) {
			return
		}
		name, _ := data["deviceName"].(string)
		if name == "" {
			name, _ = data["name"].(string)
		}
		if name == "" {
			name = "Trusted Peer (" + peerID + ")"
		}
		platform, _ := data["platform"].(string)
		avatar, _ := data["avatarEmoji"].(string)
		presence := presenceMap[peerID]
		if presence == nil {
			presence = publicPresenceMap[peerID]
		}
		if presence == nil {
			var singlePresence map[string]interface{}
			if err := client.Get(ctx, "presence/"+peerID, &singlePresence); err == nil {
				presence = singlePresence
			}
			if !ws.workerRequestCurrent(r, ctx) {
				return
			}
		}
		online := false
		var lastSeen time.Time
		var lease int64
		if presence != nil {
			online, _ = presence["online"].(bool)
			lastSeenNumber, _ := presence["lastSeen"].(float64)
			if lastSeenNumber > 0 {
				lastSeen = time.UnixMilli(int64(lastSeenNumber))
			}
			lease = presenceNumber(presence["presenceLeaseMs"])
			if value, _ := presence["deviceName"].(string); value != "" {
				name = value
			}
			if value, _ := presence["platform"].(string); value != "" {
				platform = value
			}
			if value, _ := presence["avatarEmoji"].(string); value != "" {
				avatar = value
			}
		}
		staged[peerID] = WanDevice{ID: peerID, Name: name, Platform: platform, AvatarEmoji: avatar, IsOnline: presenceAlive(online, platform, lastSeen, lease, now), IsTrusted: true, LastSeen: lastSeen, PresenceLeaseMs: lease}
	}

	ws.mu.Lock()
	defer ws.mu.Unlock()
	if !ws.workerRequestCurrent(r, ctx) || ws.trustRevision != revision {
		return
	}
	changed := false
	for peerID, peer := range staged {
		existing, exists := ws.trustedDevices[peerID]
		if !exists {
			copy := peer
			ws.trustedDevices[peerID] = &copy
			changed = true
		} else {
			if existing.IsOnline != peer.IsOnline {
				existing.IsOnline = peer.IsOnline
				changed = true
			}
			if peer.AvatarEmoji != "" && existing.AvatarEmoji != peer.AvatarEmoji {
				existing.AvatarEmoji = peer.AvatarEmoji
				changed = true
			}
			if peer.Name != "" && existing.Name != peer.Name {
				existing.Name = peer.Name
				changed = true
			}
			if peer.Platform != "" && existing.Platform != peer.Platform {
				existing.Platform = peer.Platform
				changed = true
			}
			existing.LastSeen = peer.LastSeen
			existing.PresenceLeaseMs = peer.PresenceLeaseMs
		}
		delete(ws.publicDevices, peerID)
	}
	if changed && ws.workerRequestCurrent(r, ctx) {
		ws.saveTrustedDevicesLocked()
	}
}
