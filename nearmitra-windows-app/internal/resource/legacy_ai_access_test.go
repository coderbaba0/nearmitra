package resource

import (
	"reflect"
	"testing"
)

func TestLegacyNearbyPeerAllowedPreservesExactClaimPolicy(t *testing.T) {
	for _, test := range []struct {
		name                        string
		allowed, revoked, presented []string
		want                        bool
	}{
		{name: "nil_lists_and_claims"},
		{name: "empty_lists_and_claims", allowed: []string{}, revoked: []string{}, presented: []string{}},
		{name: "missing_allow", presented: []string{"phone"}},
		{name: "missing_presented", allowed: []string{"phone"}},
		{name: "unmatched_claim", allowed: []string{"phone"}, presented: []string{"other"}},
		{name: "exact_claim", allowed: []string{"phone"}, presented: []string{"phone"}, want: true},
		{name: "later_allowed_alias", allowed: []string{"other", "cloud-phone"}, presented: []string{"lan-phone", "cloud-phone", "192.0.2.3"}, want: true},
		{name: "duplicate_entries", allowed: []string{"phone", "phone"}, presented: []string{"phone", "phone"}, want: true},
		{name: "empty_claim_never_matches", allowed: []string{""}, presented: []string{""}},
		{name: "unknown_claim_never_matches", allowed: []string{"unknown_device_id"}, presented: []string{"unknown_device_id"}},
		{name: "IPv4_cannot_allow", allowed: []string{"192.0.2.3"}, presented: []string{"192.0.2.3"}},
		{name: "IPv6_cannot_allow", allowed: []string{"2001:db8::3"}, presented: []string{"2001:db8::3"}},
		{name: "IPv4_mapped_IPv6_cannot_allow", allowed: []string{"::ffff:192.0.2.3"}, presented: []string{"::ffff:192.0.2.3"}},
		{name: "manual_placeholder_cannot_allow", allowed: []string{"manual_192.0.2.3"}, presented: []string{"manual_192.0.2.3"}},
		{name: "bare_manual_prefix_cannot_allow", allowed: []string{"manual_"}, presented: []string{"manual_"}},
		{name: "address_allow_does_not_authorize_other_occupant", allowed: []string{"192.0.2.3", "manual_192.0.2.3"}, presented: []string{"replacement", "192.0.2.3", "manual_192.0.2.3"}},
		{name: "same_claim_revoked", allowed: []string{"phone"}, revoked: []string{"phone"}, presented: []string{"phone"}},
		{name: "different_alias_revoked", allowed: []string{"cloud-phone"}, revoked: []string{"lan-phone"}, presented: []string{"lan-phone", "cloud-phone"}},
		{name: "address_can_deny_alias_allow", allowed: []string{"phone"}, revoked: []string{"192.0.2.3"}, presented: []string{"phone", "192.0.2.3"}},
		{name: "IPv6_can_deny_alias_allow", allowed: []string{"phone"}, revoked: []string{"2001:db8::3"}, presented: []string{"phone", "2001:db8::3"}},
		{name: "manual_placeholder_can_deny_alias_allow", allowed: []string{"phone"}, revoked: []string{"manual_192.0.2.3"}, presented: []string{"phone", "manual_192.0.2.3"}},
		{name: "unpresented_revocation_does_not_match", allowed: []string{"phone"}, revoked: []string{"another-phone"}, presented: []string{"phone"}, want: true},
		{name: "empty_revocation_does_not_match", allowed: []string{"phone"}, revoked: []string{""}, presented: []string{"phone", ""}, want: true},
		{name: "unknown_revocation_does_not_match", allowed: []string{"phone"}, revoked: []string{"unknown_device_id"}, presented: []string{"phone", "unknown_device_id"}, want: true},
		{name: "claim_case_not_normalized", allowed: []string{"Phone"}, presented: []string{"phone"}},
		{name: "revocation_case_not_normalized", allowed: []string{"Phone"}, revoked: []string{"phone"}, presented: []string{"Phone"}, want: true},
		{name: "claim_whitespace_not_trimmed", allowed: []string{"phone"}, presented: []string{" phone "}},
		// These accepted token forms document the current exact-match rule. They
		// do not certify that arbitrary strings are authenticated identities.
		{name: "matching_whitespace_token", allowed: []string{" phone "}, presented: []string{" phone "}, want: true},
		{name: "matching_uppercase_unknown_token", allowed: []string{"UNKNOWN_DEVICE_ID"}, presented: []string{"UNKNOWN_DEVICE_ID"}, want: true},
		{name: "manual_prefix_is_case_sensitive", allowed: []string{"Manual_phone"}, presented: []string{"Manual_phone"}, want: true},
		{name: "manual_prefix_not_trimmed", allowed: []string{" manual_phone"}, presented: []string{" manual_phone"}, want: true},
		{name: "manual_inside_token_is_not_prefix", allowed: []string{"phone_manual_"}, presented: []string{"phone_manual_"}, want: true},
		{name: "address_token_not_trimmed_or_parsed", allowed: []string{" 192.0.2.3 "}, presented: []string{" 192.0.2.3 "}, want: true},
		{name: "CIDR_token_not_an_IP_literal", allowed: []string{"192.0.2.3/24"}, presented: []string{"192.0.2.3/24"}, want: true},
		{name: "zone_token_not_an_IP_literal", allowed: []string{"fe80::3%fixture"}, presented: []string{"fe80::3%fixture"}, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := LegacyNearbyPeerAllowed(test.allowed, test.revoked, test.presented...); got != test.want {
				t.Fatalf("legacy presented-claim decision changed: got=%v want=%v", got, test.want)
			}
		})
	}
}

func TestLegacyNearbyPeerAllowedRevocationOverridesEveryPresentedAliasOrder(t *testing.T) {
	for _, presented := range [][]string{
		{"allowed-claim", "denied-claim"},
		{"denied-claim", "allowed-claim"},
		{"allowed-claim", "192.0.2.3", "denied-claim"},
	} {
		for _, allowed := range [][]string{{"allowed-claim"}, {"allowed-claim", "denied-claim"}, {"denied-claim", "allowed-claim"}} {
			if LegacyNearbyPeerAllowed(allowed, []string{"denied-claim"}, presented...) {
				t.Fatal("matching an allowed alias bypassed a presented revoked alias")
			}
		}
	}
}

func TestLegacyNearbyAISharedAccessPreservesFlagAndReasonPrecedence(t *testing.T) {
	for _, test := range []struct {
		name                        string
		enabled, share              bool
		allowed, revoked, presented []string
		want                        bool
		reason                      string
	}{
		{name: "disabled_before_share_and_grant", reason: "AI is disabled on this desktop."},
		{name: "disabled_with_share_and_grant", share: true, allowed: []string{"phone"}, presented: []string{"phone"}, reason: "AI is disabled on this desktop."},
		{name: "disabled_with_revoked_claim", allowed: []string{"phone"}, revoked: []string{"phone"}, presented: []string{"phone"}, reason: "AI is disabled on this desktop."},
		{name: "sharing_disabled_before_missing_grant", enabled: true, reason: "Nearby AI sharing is disabled on this desktop."},
		{name: "sharing_disabled_with_grant", enabled: true, allowed: []string{"phone"}, presented: []string{"phone"}, reason: "Nearby AI sharing is disabled on this desktop."},
		{name: "sharing_disabled_with_revocation", enabled: true, allowed: []string{"phone"}, revoked: []string{"phone"}, presented: []string{"phone"}, reason: "Nearby AI sharing is disabled on this desktop."},
		{name: "enabled_shared_missing_grant", enabled: true, share: true, presented: []string{"phone"}, reason: "Nearby AI access has not been granted by this desktop."},
		{name: "enabled_shared_address_only", enabled: true, share: true, allowed: []string{"192.0.2.3"}, presented: []string{"192.0.2.3"}, reason: "Nearby AI access has not been granted by this desktop."},
		{name: "enabled_shared_revoked_alias", enabled: true, share: true, allowed: []string{"cloud"}, revoked: []string{"lan"}, presented: []string{"lan", "cloud"}, reason: "Nearby AI access has not been granted by this desktop."},
		{name: "enabled_shared_matching_claim", enabled: true, share: true, allowed: []string{"phone"}, presented: []string{"phone"}, want: true},
		{name: "enabled_shared_matching_later_alias", enabled: true, share: true, allowed: []string{"cloud"}, presented: []string{"lan", "cloud", "192.0.2.3"}, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, reason := LegacyNearbyAISharedAccess(test.enabled, test.share, test.allowed, test.revoked, test.presented...)
			if got != test.want || reason != test.reason {
				t.Fatalf("legacy flag/claim reason changed: got=(%v,%q) want=(%v,%q)", got, reason, test.want, test.reason)
			}
		})
	}
}

func TestLegacyNearbyAIAccessDoesNotMutateOrRetainCallerLists(t *testing.T) {
	backing := []string{"allowed-claim", "second-allowed", "192.0.2.3", "manual_192.0.2.3", "revoked-claim"}
	before := append([]string(nil), backing...)
	allowed, revoked, presented := backing[:2], backing[4:], backing[:4]
	for i := 0; i < 3; i++ {
		if !LegacyNearbyPeerAllowed(allowed, revoked, presented...) {
			t.Fatal("nonmatching revocation rejected the existing allowed claim")
		}
		if ok, reason := LegacyNearbyAISharedAccess(true, true, allowed, revoked, presented...); !ok || reason != "" {
			t.Fatal("shared access did not preserve the existing allowed claim")
		}
		if !reflect.DeepEqual(backing, before) {
			t.Fatal("legacy policy sorted, appended to, normalized or rewrote caller list storage")
		}
	}
	// Each call evaluates its current values. There is no hidden grant cache or
	// retained alias relation when a caller changes the inputs between calls.
	allowed[0] = "different-claim"
	if LegacyNearbyPeerAllowed(allowed, revoked, "allowed-claim") {
		t.Fatal("policy retained an earlier caller list as an independent grant")
	}
	if got := LegacyNearbyPeerAllowed(nil, nil); got {
		t.Fatal("prior successful call authorized a subsequent empty request")
	}
	if ok, reason := LegacyNearbyAISharedAccess(true, true, nil, nil); ok || reason != "Nearby AI access has not been granted by this desktop." {
		t.Fatal("prior evaluation changed empty-request permission semantics")
	}
}
