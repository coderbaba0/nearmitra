package resource

import (
	"reflect"
	"testing"
	"time"
)

// These cases record the original refreshLocked behavior before extracting the
// selection decision. A claimed stable identity remains an unverified claim.
func workspaceSelectionClaim(edit func(*WorkspacePeer)) *WorkspacePeer {
	peer := &WorkspacePeer{DiscoveryID: "phone-a", IdentityID: "claimed-a", IdentityScope: "app_identity_unverified", DiscoverySession: 10, Name: "Phone A", RouteIP: "192.0.2.4", Reachable: true}
	if edit != nil {
		edit(peer)
	}
	return peer
}

func workspaceSelectionLegacy(edit func(*WorkspacePeer)) *WorkspacePeer {
	peer := &WorkspacePeer{DiscoveryID: "manual_phone", IdentityScope: "discovery_session", DiscoverySession: 20, Name: "Manual phone", RouteIP: "192.0.2.5", Reachable: true}
	if edit != nil {
		edit(peer)
	}
	return peer
}

func workspaceSelectionClaimCandidate(edit func(*WorkspacePeer)) *WorkspacePeer {
	return workspaceSelectionClaim(edit)
}
func workspaceSelectionLegacyCandidate(edit func(*WorkspacePeer)) *WorkspacePeer {
	return workspaceSelectionLegacy(edit)
}

type workspaceSelectionCase struct {
	name              string
	selected          *WorkspacePeer
	peers             []*WorkspacePeer
	previouslyInvalid bool
	wantSelected      *WorkspacePeer
	wantInvalid       bool
	wantReset         bool
	wantClearSuccess  bool
}

func runWorkspaceSelectionCase(t *testing.T, tc workspaceSelectionCase) {
	t.Helper()
	at := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	battery := PhoneBatteryResource{OperationID: "phone.battery.snapshot", Owner: "phone", Consumer: "windows", Support: "observed_supported", Readiness: "available_at_observation", LastSuccess: &BatteryReading{Percent: 73, Charging: true, ObservedAt: at, TargetIP: "192.0.2.4"}, LatestAttempt: BatteryAttempt{Status: "success", Permission: "shared_response", Reason: "Saved owner-approved response.", StartedAt: at.Add(-time.Second), CompletedAt: &at, TargetIP: "192.0.2.4"}}
	workflow := &DeviceCheckResult{ID: 8, Status: "complete", Reason: "Saved check.", StartedAt: at.Add(-time.Second), CompletedAt: &at, Battery: battery}
	ollama := LocalOllamaObservation{OperationID: LocalOllamaInferenceID, Model: "saved-model", Status: "unavailable", Reason: "Saved metadata result.", ObservedAt: at}
	cancelCalls := 0
	w := &Workspace{selected: tc.selected, battery: battery, workflow: workflow, ollama: ollama, epoch: 41, checkID: 9, busy: true, invalidated: tc.previouslyInvalid, cancel: func() { cancelCalls++ }}
	w.refreshLocked(workspaceOwnerPeerSnapshot(tc.peers))
	if !reflect.DeepEqual(w.selected, tc.wantSelected) || w.invalidated != tc.wantInvalid {
		t.Fatalf("selection/invalidated changed: selected=%+v invalidated=%v, want selected=%+v invalidated=%v", w.selected, w.invalidated, tc.wantSelected, tc.wantInvalid)
	}
	wantEpoch, wantCancel := uint64(41), 0
	wantBattery, wantWorkflow := battery, workflow
	if tc.wantReset {
		wantEpoch, wantCancel, wantWorkflow = 42, 1, nil
		wantBattery = PhoneBatteryResource{OperationID: "phone.battery.snapshot", Owner: "phone", Consumer: "windows", Support: "unknown", Readiness: "unknown", LatestAttempt: BatteryAttempt{Status: "not_requested", Permission: "unknown", Reason: "No owner-approved snapshot has been requested."}}
	} else if tc.wantClearSuccess {
		wantBattery.LastSuccess = nil
	}
	if !reflect.DeepEqual(w.battery, wantBattery) || w.workflow != wantWorkflow || w.epoch != wantEpoch || cancelCalls != wantCancel {
		t.Fatalf("history/lifecycle changed: battery=%+v workflow=%p epoch=%d cancel=%d; want battery=%+v workflow=%p epoch=%d cancel=%d", w.battery, w.workflow, w.epoch, cancelCalls, wantBattery, wantWorkflow, wantEpoch, wantCancel)
	}
	if !tc.wantReset && !tc.wantClearSuccess && (w.battery.LastSuccess != battery.LastSuccess || w.battery.LatestAttempt.CompletedAt != battery.LatestAttempt.CompletedAt) {
		t.Fatal("retained battery history was replaced")
	}
	if !tc.wantReset && (w.workflow.Battery.LastSuccess != battery.LastSuccess || w.workflow.CompletedAt != workflow.CompletedAt) {
		t.Fatal("retained workflow was modified by discovery reconciliation")
	}
	if w.checkID != 9 || !w.busy || !reflect.DeepEqual(w.ollama, ollama) || w.cancel == nil {
		t.Fatal("selection refresh modified unrelated pending-check or saved Ollama state")
	}
}

func TestWorkspaceSelectionRefreshCurrentBehavior(t *testing.T) {
	for _, tc := range []workspaceSelectionCase{
		{name: "no selection", peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(nil)}},
		{name: "no selection preserves sticky invalidation", peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(nil)}, previouslyInvalid: true, wantInvalid: true},
		{name: "claimed unchanged", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(nil)}, wantSelected: workspaceSelectionClaim(nil)},
		{name: "claimed route changed retains history", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.RouteIP = "192.0.2.44" })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.RouteIP = "192.0.2.44" }), wantInvalid: true},
		{name: "claimed discovery session changed retains history", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.DiscoverySession = 11 })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.DiscoverySession = 11 }), wantInvalid: true},
		{name: "claimed offline retains history", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.Reachable = false })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.Reachable = false }), wantInvalid: true},
		{name: "claimed missing retains history", selected: workspaceSelectionClaim(nil), wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.Reachable = false }), wantInvalid: true},
		{name: "unrelated cache entry is missing", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.DiscoveryID, p.IdentityID = "phone-b", "claimed-b" })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.Reachable = false }), wantInvalid: true},
		{name: "legacy unchanged", selected: workspaceSelectionLegacy(nil), peers: []*WorkspacePeer{workspaceSelectionLegacyCandidate(nil)}, wantSelected: workspaceSelectionLegacy(nil)},
		{name: "legacy route changed resets", selected: workspaceSelectionLegacy(nil), peers: []*WorkspacePeer{workspaceSelectionLegacyCandidate(func(p *WorkspacePeer) { p.RouteIP = "192.0.2.55" })}, wantSelected: workspaceSelectionLegacy(func(p *WorkspacePeer) { p.RouteIP = "192.0.2.55" }), wantInvalid: true, wantReset: true},
		{name: "legacy discovery session changed resets", selected: workspaceSelectionLegacy(nil), peers: []*WorkspacePeer{workspaceSelectionLegacyCandidate(func(p *WorkspacePeer) { p.DiscoverySession = 21 })}, wantSelected: workspaceSelectionLegacy(func(p *WorkspacePeer) { p.DiscoverySession = 21 }), wantInvalid: true, wantReset: true},
		{name: "legacy offline resets", selected: workspaceSelectionLegacy(nil), peers: []*WorkspacePeer{workspaceSelectionLegacyCandidate(func(p *WorkspacePeer) { p.Reachable = false })}, wantSelected: workspaceSelectionLegacy(func(p *WorkspacePeer) { p.Reachable = false }), wantInvalid: true, wantReset: true},
		{name: "legacy missing only clears last success", selected: workspaceSelectionLegacy(nil), wantSelected: workspaceSelectionLegacy(func(p *WorkspacePeer) { p.Reachable = false }), wantInvalid: true, wantClearSuccess: true},
		{name: "claimed replacement at discovery key resets", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.IdentityID = "claimed-replacement" })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.IdentityID = "claimed-replacement" }), wantInvalid: true, wantReset: true},
		{name: "claimed identity lost resets", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.IdentityID, p.IdentityScope = "", "discovery_session" })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.IdentityID, p.IdentityScope = "", "discovery_session" }), wantInvalid: true, wantReset: true},
		{name: "legacy gains claimed identity resets", selected: workspaceSelectionLegacy(nil), peers: []*WorkspacePeer{workspaceSelectionLegacyCandidate(func(p *WorkspacePeer) { p.IdentityID, p.IdentityScope = "claimed-new", "app_identity_unverified" })}, wantSelected: workspaceSelectionLegacy(func(p *WorkspacePeer) {
			p.IdentityID, p.IdentityScope = "claimed-new", "app_identity_unverified"
		}), wantInvalid: true, wantReset: true},
		{name: "claimed name is metadata", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.Name = "Renamed phone" })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.Name = "Renamed phone" })},
		{name: "legacy name is metadata", selected: workspaceSelectionLegacy(nil), peers: []*WorkspacePeer{workspaceSelectionLegacyCandidate(func(p *WorkspacePeer) { p.Name = "Renamed manual phone" })}, wantSelected: workspaceSelectionLegacy(func(p *WorkspacePeer) { p.Name = "Renamed manual phone" })},
		{name: "scope metadata corrected without reset", selected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.IdentityScope = "older_claim_scope" }), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(nil)}, wantSelected: workspaceSelectionClaim(nil)},
		{name: "discovery key metadata changes through claimed ID", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.DiscoveryID = "phone-a-new-cache-key" })}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.DiscoveryID = "phone-a-new-cache-key" })},
		{name: "claimed invalidation remains sticky", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(nil)}, previouslyInvalid: true, wantSelected: workspaceSelectionClaim(nil), wantInvalid: true},
		{name: "legacy invalidation remains sticky", selected: workspaceSelectionLegacy(nil), peers: []*WorkspacePeer{workspaceSelectionLegacyCandidate(nil)}, previouslyInvalid: true, wantSelected: workspaceSelectionLegacy(nil), wantInvalid: true},
		{name: "reachable again does not clear invalidation", selected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.Reachable = false }), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(nil)}, previouslyInvalid: true, wantSelected: workspaceSelectionClaim(nil), wantInvalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) { runWorkspaceSelectionCase(t, tc) })
	}
}

func TestWorkspaceSelectionFirstMatchingCacheEntryWins(t *testing.T) {
	replacement := workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.IdentityID = "claimed-replacement" })
	sameClaimNewKey := workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.DiscoveryID, p.Name = "new-cache-key", "Same claimed identity" })
	for _, tc := range []workspaceSelectionCase{
		{name: "discovery key match before claimed identity match", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{replacement, sameClaimNewKey}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.IdentityID = "claimed-replacement" }), wantInvalid: true, wantReset: true},
		{name: "claimed identity match before discovery key match", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{sameClaimNewKey, replacement}, wantSelected: workspaceSelectionClaim(func(p *WorkspacePeer) { p.DiscoveryID, p.Name = "new-cache-key", "Same claimed identity" })},
		{name: "first duplicate route is retained", selected: workspaceSelectionClaim(nil), peers: []*WorkspacePeer{workspaceSelectionClaimCandidate(nil), workspaceSelectionClaimCandidate(func(p *WorkspacePeer) { p.RouteIP = "192.0.2.99" })}, wantSelected: workspaceSelectionClaim(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) { runWorkspaceSelectionCase(t, tc) })
	}
}

func TestWorkspaceSelectionMissingAndRepeatedOfflineLifecycle(t *testing.T) {
	at := time.Now()
	reading := &BatteryReading{Percent: 73, ObservedAt: at}
	workflow := &DeviceCheckResult{ID: 8, Battery: PhoneBatteryResource{LastSuccess: reading}}
	cancelCalls := 0
	w := &Workspace{selected: workspaceSelectionLegacy(nil), battery: PhoneBatteryResource{LastSuccess: reading}, workflow: workflow, epoch: 41, cancel: func() { cancelCalls++ }}
	// Missing cache data is not the same transition as a matching offline peer.
	for i := 0; i < 2; i++ {
		w.refreshLocked(nil)
		if w.battery.LastSuccess != nil || w.workflow != workflow || w.workflow.Battery.LastSuccess != reading || w.epoch != 41 || cancelCalls != 0 || !w.invalidated || w.selected.Reachable {
			t.Fatal("missing legacy peer changed more than reachability, invalidation and saved success")
		}
	}
	offline := workspaceSelectionLegacyCandidate(func(p *WorkspacePeer) { p.Reachable = false })
	for i := 1; i <= 2; i++ {
		w.refreshLocked(workspaceOwnerPeerSnapshot([]*WorkspacePeer{offline}))
		if w.workflow != nil || w.epoch != 41+uint64(i) || cancelCalls != i || !w.invalidated || w.selected.Reachable {
			t.Fatal("repeated matching legacy-offline refresh no longer preserves the original reset/cancel behavior")
		}
	}
	w.refreshLocked(workspaceOwnerPeerSnapshot([]*WorkspacePeer{workspaceSelectionLegacyCandidate(nil)}))
	if w.workflow != nil || w.epoch != 43 || cancelCalls != 2 || !w.invalidated || !w.selected.Reachable || w.battery.LastSuccess != nil {
		t.Fatal("reappearance cleared invalidation or invented restored history")
	}
}
