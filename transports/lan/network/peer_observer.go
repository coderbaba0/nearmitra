package network

import "nearmitra-windows-app/protocols/models"

// CapturePeerObserver binds incoming TCP metadata to the discovery generation
// present at transport startup. Socket/header claims do not authenticate a peer
// or establish a completed outbound hello. Missing managed discovery is closed.
func (ds *DiscoveryService) CapturePeerObserver() func(models.WireHeader, string) {
	if ds == nil {
		return func(models.WireHeader, string) {}
	}
	ds.mu.RLock()
	expected := ds.run
	ds.mu.RUnlock()
	return func(header models.WireHeader, ip string) {
		if expected == nil || ip == "" {
			return
		}
		r, release, err := ds.admitRun(expected, false)
		if err != nil {
			return
		}
		defer release()
		id := helloID(header)
		if id == "" {
			id = ip
		}
		ds.registerPeerForRun(r, id, helloName(header), ip, models.TransferPort, header.AIHost, helloAvatar(header))
		ds.setPeerIdentityForRun(r, id, header.InternetDeviceID, header.SupportsDeliveryAck)
	}
}
