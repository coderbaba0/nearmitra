package resource

// WorkspaceSelectionChange describes the existing refresh effects. The current
// Workspace owner applies them under its lock; this value owns no state, grant,
// cancellation or provider. Invalidation is an instruction to set, never clear,
// the owner's existing invalidation flag.
type WorkspaceSelectionChange struct {
	Selected         *WorkspacePeer
	Invalidate       bool
	ResetCheck       bool
	ClearLastSuccess bool
}

// ReconcileWorkspaceSelection evaluates an already-matched discovery observation.
// Matching and its ordering stay with the caller. Claimed identity, route and
// reachability do not establish authentication or permission. Missing discovery
// retains the legacy behavior: it does not reset/cancel the pending check.
func ReconcileWorkspaceSelection(previous, matchedCurrent *WorkspacePeer) WorkspaceSelectionChange {
	if previous == nil {
		return WorkspaceSelectionChange{}
	}
	if matchedCurrent == nil {
		next := *previous
		next.Reachable = false
		return WorkspaceSelectionChange{Selected: &next, Invalidate: true, ClearLastSuccess: previous.IdentityScope == "discovery_session"}
	}
	next := *matchedCurrent
	changed := next.RouteIP != previous.RouteIP || next.DiscoverySession != previous.DiscoverySession || next.IdentityID != previous.IdentityID
	return WorkspaceSelectionChange{
		Selected:   &next,
		Invalidate: changed || !next.Reachable,
		ResetCheck: next.IdentityID != previous.IdentityID || previous.IdentityScope == "discovery_session" && (changed || !next.Reachable),
	}
}
