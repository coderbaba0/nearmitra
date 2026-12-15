package ui

import (
	"fmt"
	"strings"

	"nearmitra-windows-app/protocols/models"
)

// Select by declared identity first. A cached address must never reroute a
// conversation to a different device after DHCP reuse. IP-only legacy callers
// may address the currently discovered occupant, but cannot claim its history.
func nearbyRecipient(peers []*models.Peer, id, ip string) (*models.Peer, error) {
	id = strings.TrimPrefix(id, "wan://")
	for _, p := range peers {
		matches := id != "" && (p.ID == id || p.InternetDeviceID != "" && p.InternetDeviceID == id)
		if id == "" {
			matches = p.IP == ip
		}
		if matches {
			if p.IsOnline && p.IP != "" {
				return p, nil
			}
			return nil, fmt.Errorf("Nearby device disconnected; reconnect before sending")
		}
	}
	return nil, fmt.Errorf("Selected Nearby identity is unavailable; select the device again")
}
