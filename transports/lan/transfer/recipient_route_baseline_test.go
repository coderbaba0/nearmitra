package transfer

import (
	"testing"

	"nearmitra-windows-app/protocols/models"
)

// This records a legacy limitation, not an authenticated-send guarantee. A
// future reviewed migration must intentionally replace these expectations when
// metadata-free legacy callers gain explicit recipient binding. The invalid
// route must never be dialed by these early-return paths; no peer is contacted.
func TestLegacyRecipientConfirmationMissingMetadataBypassesRouteCheck(t *testing.T) {
	for _, test := range []struct {
		name     string
		metadata []models.ChatMessage
	}{
		{name: "nil metadata"},
		{name: "empty metadata", metadata: []models.ChatMessage{}},
		{name: "empty first peer ID", metadata: []models.ChatMessage{{ID: "fixture-message"}}},
		{name: "only first entry determines legacy admission", metadata: []models.ChatMessage{{}, {PeerID: "not-selected"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := confirmMessageRecipient("invalid route: no socket expected", test.metadata); err != nil {
				t.Fatal("legacy metadata-free bypass changed; review the caller migration explicitly", err)
			}
		})
	}
}
