package resource

import (
	"reflect"
	"testing"
)

func TestReconcileWorkspaceSelectionEffectsAndDetachedValues(t *testing.T) {
	stable := WorkspacePeer{DiscoveryID: "phone-a", IdentityID: "claimed-a", IdentityScope: "app_identity_unverified", DiscoverySession: 4, Name: "Phone A", RouteIP: "192.0.2.4", Reachable: true}
	legacy := stable
	legacy.IdentityID, legacy.IdentityScope = "", "discovery_session"
	for _, test := range []struct {
		name                     string
		previous                 WorkspacePeer
		edit                     func(*WorkspacePeer)
		missing                  bool
		invalidate, reset, clear bool
	}{
		{name: "unchanged", previous: stable},
		{name: "name only", previous: stable, edit: func(p *WorkspacePeer) { p.Name = "renamed" }},
		{name: "scope only", previous: stable, edit: func(p *WorkspacePeer) { p.IdentityScope = "discovery_session" }},
		{name: "discovery ID only", previous: stable, edit: func(p *WorkspacePeer) { p.DiscoveryID = "other-discovery" }},
		{name: "stable new route", previous: stable, edit: func(p *WorkspacePeer) { p.RouteIP = "192.0.2.5" }, invalidate: true},
		{name: "stable new session", previous: stable, edit: func(p *WorkspacePeer) { p.DiscoverySession++ }, invalidate: true},
		{name: "stable offline", previous: stable, edit: func(p *WorkspacePeer) { p.Reachable = false }, invalidate: true},
		{name: "different claimed identity", previous: stable, edit: func(p *WorkspacePeer) { p.IdentityID = "claimed-b" }, invalidate: true, reset: true},
		{name: "claimed identity removed", previous: stable, edit: func(p *WorkspacePeer) { p.IdentityID = "" }, invalidate: true, reset: true},
		{name: "legacy unchanged", previous: legacy},
		{name: "legacy new route", previous: legacy, edit: func(p *WorkspacePeer) { p.RouteIP = "192.0.2.5" }, invalidate: true, reset: true},
		{name: "legacy new session", previous: legacy, edit: func(p *WorkspacePeer) { p.DiscoverySession++ }, invalidate: true, reset: true},
		{name: "legacy offline", previous: legacy, edit: func(p *WorkspacePeer) { p.Reachable = false }, invalidate: true, reset: true},
		{name: "legacy gains claimed identity", previous: legacy, edit: func(p *WorkspacePeer) { p.IdentityID = "claimed-a" }, invalidate: true, reset: true},
		{name: "missing stable", previous: stable, missing: true, invalidate: true},
		{name: "missing legacy", previous: legacy, missing: true, invalidate: true, clear: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			previous, current := test.previous, test.previous
			if test.edit != nil {
				test.edit(&current)
			}
			var matched *WorkspacePeer
			want := current
			if test.missing {
				want = previous
				want.Reachable = false
			} else {
				matched = &current
			}
			change := ReconcileWorkspaceSelection(&previous, matched)
			if change.Selected == nil || *change.Selected != want || change.Invalidate != test.invalidate || change.ResetCheck != test.reset || change.ClearLastSuccess != test.clear {
				t.Fatalf("unexpected selection effects: %+v, selected=%+v", change, change.Selected)
			}
			if previous != test.previous || !test.missing && current != want || change.Selected == &previous || change.Selected == matched {
				t.Fatal("decision changed or shared a caller-owned selection")
			}
			// Calls carry no history; the owner applies sticky invalidation/reset.
			again := ReconcileWorkspaceSelection(&previous, matched)
			if !reflect.DeepEqual(again, change) || again.Selected == change.Selected {
				t.Fatal("decision retained state or shared output between calls")
			}
			change.Selected.Name = "caller mutation"
			if previous.Name != test.previous.Name || matched != nil && matched.Name != want.Name || again.Selected.Name != want.Name {
				t.Fatal("output mutation reached input or a separate decision")
			}
		})
	}
}

func TestReconcileWorkspaceSelectionDoesNotImplicitlySelectAPeer(t *testing.T) {
	candidate := WorkspacePeer{DiscoveryID: "phone-a", Reachable: true}
	for _, current := range []*WorkspacePeer{nil, &candidate} {
		change := ReconcileWorkspaceSelection(nil, current)
		if change != (WorkspaceSelectionChange{}) {
			t.Fatal("discovery implicitly selected a resource")
		}
	}
}
