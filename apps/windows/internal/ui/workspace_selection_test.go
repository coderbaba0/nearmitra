package ui

import (
	"nearmitra-windows-app/protocols/models"
	"testing"
)

// Selection/epoch ownership assertions moved with resource.Workspace. Model
// projection remains UI-owned and claimed IDs never establish authentication.
func TestWorkspacePeerProjectionKeepsLegacyClaimScope(t *testing.T) {
	for _, tc := range []struct{ id, claim, want, scope string }{
		{"phone-a", "claim-a", "claim-a", "app_identity_unverified"},
		{"phone-a", "", "phone-a", "app_identity_unverified"},
		{"phone-a", "unknown_device_id", "phone-a", "app_identity_unverified"},
		{"192.0.2.4", "", "", "discovery_session"},
		{"manual_phone", "", "", "discovery_session"},
		{"phone-a", "manual_claim", "", "discovery_session"},
		{"", "", "", "discovery_session"},
	} {
		p := workspacePeer(&models.Peer{ID: tc.id, InternetDeviceID: tc.claim, IP: "192.0.2.4", Name: "Phone", DiscoverySession: 9, IsOnline: true})
		if p.IdentityID != tc.want || p.IdentityScope != tc.scope || p.DiscoveryID != tc.id || p.RouteIP != "192.0.2.4" || p.DiscoverySession != 9 || !p.Reachable {
			t.Fatalf("claim/route projection changed: %+v", p)
		}
	}
}
