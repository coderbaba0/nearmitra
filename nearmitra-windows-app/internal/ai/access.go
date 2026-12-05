package ai

import (
	"nearmitra-windows-app/internal/models"
	"net"
	"strings"
)

// PeerAllowed checks device IDs first-class; revocation overrides any older alias grant.
func PeerAllowed(cfg models.AIConfig, identities ...string) bool {
	matches := func(entries []string, allowAddress bool) bool {
		for _, entry := range entries {
			for _, id := range identities {
				// A DHCP address (or manual address placeholder) cannot carry a
				// device permission across occupants. Require an app identity grant.
				if id != "" && id != "unknown_device_id" && (allowAddress || net.ParseIP(id) == nil && !strings.HasPrefix(id, "manual_")) && entry == id {
					return true
				}
			}
		}
		return false
	}
	// Keep legacy denials conservative; an address can deny, never grant.
	return !matches(cfg.RevokedPeers, true) && matches(cfg.AllowedPeers, false)
}

func SharedAccess(cfg models.AIConfig, identities ...string) (bool, string) {
	if !cfg.Enabled {
		return false, "AI is disabled on this desktop."
	}
	if !cfg.ShareAI {
		return false, "Nearby AI sharing is disabled on this desktop."
	}
	if !PeerAllowed(cfg, identities...) {
		return false, "Nearby AI access has not been granted by this desktop."
	}
	return true, ""
}
