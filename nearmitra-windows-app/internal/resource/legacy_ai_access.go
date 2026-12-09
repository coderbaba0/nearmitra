package resource

import (
	"net"
	"strings"
)

// LegacyNearbyPeerAllowed preserves the existing saved-list policy over
// presented, unverified Nearby claims. A true result is not authentication of
// a principal, a new grant or proof that aliases belong to the same device.
func LegacyNearbyPeerAllowed(allowed, revoked []string, presented ...string) bool {
	matches := func(entries []string, allowAddress bool) bool {
		for _, entry := range entries {
			for _, id := range presented {
				if id != "" && id != "unknown_device_id" && (allowAddress || net.ParseIP(id) == nil && !strings.HasPrefix(id, "manual_")) && entry == id {
					return true
				}
			}
		}
		return false
	}
	// Existing denials may match addresses/placeholders, while allow entries may
	// match only the legacy non-address claim form. Values are never normalized.
	return !matches(revoked, true) && matches(allowed, false)
}

// LegacyNearbyAISharedAccess adds the existing engine/sharing flags and public
// reason text to the same legacy claim policy. It owns no grant store, provider,
// transport, expiry or authenticated identity decision.
func LegacyNearbyAISharedAccess(enabled, share bool, allowed, revoked []string, presented ...string) (bool, string) {
	if !enabled {
		return false, "AI is disabled on this desktop."
	}
	if !share {
		return false, "Nearby AI sharing is disabled on this desktop."
	}
	if !LegacyNearbyPeerAllowed(allowed, revoked, presented...) {
		return false, "Nearby AI access has not been granted by this desktop."
	}
	return true, ""
}
