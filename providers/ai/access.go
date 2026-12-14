package ai

import (
	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/protocols/models"
)

// PeerAllowed preserves the legacy saved-list decision over presented claims.
// A matching app ID is not authenticated identity; revocation overrides aliases.
func PeerAllowed(cfg models.AIConfig, identities ...string) bool {
	return resource.LegacyNearbyPeerAllowed(cfg.AllowedPeers, cfg.RevokedPeers, identities...)
}

func SharedAccess(cfg models.AIConfig, identities ...string) (bool, string) {
	return resource.LegacyNearbyAISharedAccess(cfg.Enabled, cfg.ShareAI, cfg.AllowedPeers, cfg.RevokedPeers, identities...)
}
