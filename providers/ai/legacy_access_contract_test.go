package ai

import (
	"fmt"
	"reflect"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

const (
	legacyAccessDisabled   = "AI is disabled on this desktop."
	legacyAccessNotShared  = "Nearby AI sharing is disabled on this desktop."
	legacyAccessNotGranted = "Nearby AI access has not been granted by this desktop."
)

// Characterized before extraction. These identifiers are application claims,
// never authentication. Preserve exact matching here; normalizing or migrating
// legacy permission keys requires a separate compatibility/security decision.
func TestLegacyAccessContractFlagsAndReasonPrecedence(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		for _, share := range []bool{false, true} {
			for _, granted := range []bool{false, true} {
				t.Run(fmt.Sprintf("enabled=%t/share=%t/granted=%t", enabled, share, granted), func(t *testing.T) {
					cfg := models.AIConfig{Enabled: enabled, ShareAI: share}
					if granted {
						cfg.AllowedPeers = []string{"claimed-peer"}
					}
					// PeerAllowed only evaluates the existing lists. It does not
					// imply that a disabled/shared-off engine can serve a request.
					if got := PeerAllowed(cfg, "claimed-peer"); got != granted {
						t.Fatalf("list policy depended on runtime/share flags: %v", got)
					}
					want, reason := false, legacyAccessNotGranted
					switch {
					case !enabled:
						reason = legacyAccessDisabled
					case !share:
						reason = legacyAccessNotShared
					case granted:
						want, reason = true, ""
					}
					got, actualReason := SharedAccess(cfg, "claimed-peer")
					if got != want || actualReason != reason {
						t.Fatalf("decision/reason changed: (%v,%q), want (%v,%q)", got, actualReason, want, reason)
					}
				})
			}
		}
	}
}

func assertLegacyAccessContract(t *testing.T, allowed, revoked, identities []string, want bool) {
	t.Helper()
	cfg := models.AIConfig{Enabled: true, ShareAI: true, AllowedPeers: allowed, RevokedPeers: revoked}
	if got := PeerAllowed(cfg, identities...); got != want {
		t.Fatalf("PeerAllowed=%v want %v", got, want)
	}
	got, reason := SharedAccess(cfg, identities...)
	wantReason := legacyAccessNotGranted
	if want {
		wantReason = ""
	}
	if got != want || reason != wantReason {
		t.Fatalf("SharedAccess=(%v,%q), want (%v,%q)", got, reason, want, wantReason)
	}
}

func TestLegacyAccessContractExactIdentityAndAddressClassification(t *testing.T) {
	for _, tc := range []struct {
		name, grant string
		identities  []string
		want        bool
	}{
		{name: "nil identities", grant: "peer"},
		{name: "empty identities", grant: "peer", identities: []string{}},
		{name: "empty identity", grant: "", identities: []string{""}},
		{name: "unknown sentinel", grant: "unknown_device_id", identities: []string{"unknown_device_id"}},
		{name: "ordinary claim", grant: "peer", identities: []string{"peer"}, want: true},
		{name: "IPv4 cannot grant", grant: "192.0.2.3", identities: []string{"192.0.2.3"}},
		{name: "IPv4 loopback cannot grant", grant: "127.0.0.1", identities: []string{"127.0.0.1"}},
		{name: "IPv6 cannot grant", grant: "2001:db8::1", identities: []string{"2001:db8::1"}},
		{name: "IPv6 loopback cannot grant", grant: "::1", identities: []string{"::1"}},
		{name: "IPv4 mapped IPv6 cannot grant", grant: "::ffff:192.0.2.3", identities: []string{"::ffff:192.0.2.3"}},
		{name: "expanded mapped IPv6 cannot grant", grant: "0:0:0:0:0:ffff:c000:203", identities: []string{"0:0:0:0:0:ffff:c000:203"}},
		{name: "manual address cannot grant", grant: "manual_192.0.2.3", identities: []string{"manual_192.0.2.3"}},
		{name: "manual IPv6 cannot grant", grant: "manual_::1", identities: []string{"manual_::1"}},
		{name: "manual claim prefix cannot grant", grant: "manual_phone", identities: []string{"manual_phone"}},
		{name: "manual empty suffix cannot grant", grant: "manual_", identities: []string{"manual_"}},
		{name: "case mismatch is not normalized", grant: "Peer-A", identities: []string{"peer-a"}},
		{name: "same case remains exact", grant: "Peer-A", identities: []string{"Peer-A"}, want: true},
		{name: "identity whitespace is not trimmed", grant: "peer", identities: []string{" peer "}},
		{name: "grant whitespace is not trimmed", grant: " peer ", identities: []string{"peer"}},
		{name: "matching whitespace claim retains old semantics", grant: " peer ", identities: []string{" peer "}, want: true},
		{name: "matching blank claim retains old semantics", grant: " ", identities: []string{" "}, want: true},
		{name: "unknown sentinel is case sensitive", grant: "UNKNOWN_DEVICE_ID", identities: []string{"UNKNOWN_DEVICE_ID"}, want: true},
		{name: "manual prefix is case sensitive", grant: "Manual_phone", identities: []string{"Manual_phone"}, want: true},
		{name: "manual without underscore is a legacy claim", grant: "manual", identities: []string{"manual"}, want: true},
		{name: "matching hostname is only a claim", grant: "localhost", identities: []string{"localhost"}, want: true},
		{name: "matching bracketed text retains old parser behavior", grant: "[::1]", identities: []string{"[::1]"}, want: true},
		{name: "matching zoned text retains old parser behavior", grant: "fe80::1%zone", identities: []string{"fe80::1%zone"}, want: true},
		{name: "matching padded address retains old parser behavior", grant: " 192.0.2.3 ", identities: []string{" 192.0.2.3 "}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) { assertLegacyAccessContract(t, []string{tc.grant}, nil, tc.identities, tc.want) })
	}
}

func TestLegacyAccessContractEveryAliasAndRevocationPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		allowed, revoked, identities []string
		want                         bool
	}{
		{name: "nil lists", identities: []string{"peer"}},
		{name: "empty lists", allowed: []string{}, revoked: []string{}, identities: []string{"peer"}},
		{name: "first alias granted", allowed: []string{"lan-id"}, identities: []string{"lan-id", "wan-id", "192.0.2.3"}, want: true},
		{name: "second alias granted", allowed: []string{"wan-id"}, identities: []string{"lan-id", "wan-id", "192.0.2.3"}, want: true},
		{name: "IP alias alone never grants", allowed: []string{"192.0.2.3"}, identities: []string{"lan-id", "192.0.2.3"}},
		{name: "manual alias alone never grants", allowed: []string{"manual_phone"}, identities: []string{"lan-id", "manual_phone"}},
		{name: "same alias deny overrides allow", allowed: []string{"lan-id"}, revoked: []string{"lan-id"}, identities: []string{"lan-id"}},
		{name: "other presented alias deny overrides allow", allowed: []string{"lan-id"}, revoked: []string{"wan-id"}, identities: []string{"lan-id", "wan-id"}},
		{name: "grant order cannot bypass deny", allowed: []string{"wan-id", "lan-id"}, revoked: []string{"wan-id"}, identities: []string{"lan-id", "wan-id"}},
		{name: "IPv4 denial remains conservative", allowed: []string{"lan-id"}, revoked: []string{"192.0.2.3"}, identities: []string{"lan-id", "192.0.2.3"}},
		{name: "IPv6 denial remains conservative", allowed: []string{"lan-id"}, revoked: []string{"2001:db8::1"}, identities: []string{"lan-id", "2001:db8::1"}},
		{name: "mapped IPv4 denial remains conservative", allowed: []string{"lan-id"}, revoked: []string{"::ffff:192.0.2.3"}, identities: []string{"lan-id", "::ffff:192.0.2.3"}},
		{name: "manual denial remains conservative", allowed: []string{"lan-id"}, revoked: []string{"manual_phone"}, identities: []string{"lan-id", "manual_phone"}},
		{name: "unpresented alias denial does not match", allowed: []string{"lan-id"}, revoked: []string{"wan-id"}, identities: []string{"lan-id"}, want: true},
		{name: "case of denial is not normalized", allowed: []string{"lan-id"}, revoked: []string{"LAN-ID"}, identities: []string{"lan-id"}, want: true},
		{name: "whitespace of denial is not normalized", allowed: []string{"lan-id"}, revoked: []string{" lan-id "}, identities: []string{"lan-id"}, want: true},
		{name: "ignored sentinel cannot deny another grant", allowed: []string{"lan-id"}, revoked: []string{"unknown_device_id", ""}, identities: []string{"lan-id", "unknown_device_id", ""}, want: true},
		{name: "duplicate grants and identities do not change match", allowed: []string{"lan-id", "lan-id"}, revoked: []string{"other"}, identities: []string{"", "lan-id", "lan-id"}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) { assertLegacyAccessContract(t, tc.allowed, tc.revoked, tc.identities, tc.want) })
	}
}

func TestLegacyAccessContractDoesNotMutateConfigurationOrIdentities(t *testing.T) {
	for _, denied := range []bool{false, true} {
		t.Run(fmt.Sprint(denied), func(t *testing.T) {
			cfg := models.AIConfig{Enabled: true, ShareAI: true, Provider: "fixture", AllowedPeers: []string{"second", "first", "first", "192.0.2.3"}, RevokedPeers: []string{"other", "manual_other"}, SystemPrompt: "constant fixture"}
			if denied {
				cfg.RevokedPeers = append(cfg.RevokedPeers, "second")
			}
			identities := []string{"first", "second", "192.0.2.3", "manual_fixture"}
			before := cfg
			before.AllowedPeers = append([]string(nil), cfg.AllowedPeers...)
			before.RevokedPeers = append([]string(nil), cfg.RevokedPeers...)
			beforeIdentities := append([]string(nil), identities...)
			for i := 0; i < 3; i++ {
				if PeerAllowed(cfg, identities...) == denied {
					t.Fatal("fixture did not exercise its intended allow/deny branch")
				}
				SharedAccess(cfg, identities...)
			}
			if !reflect.DeepEqual(cfg, before) || !reflect.DeepEqual(identities, beforeIdentities) {
				t.Fatal("policy sorted, normalized or modified supplied configuration/identity slices")
			}
		})
	}
}
