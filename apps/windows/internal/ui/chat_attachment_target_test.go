package ui

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/network"
)

// Observe the first saved candidate and refuse it before transport admission.
// This generated memory store never reads/writes a user history or network.
type attachmentTargetStore struct {
	rows   []models.ChatMessage
	writes int
}

func (*attachmentTargetStore) Read() (localfile.ReadResult, error) {
	return localfile.ReadResult{Exists: true, Data: []byte("[]")}, nil
}
func (s *attachmentTargetStore) Write(data []byte) localfile.WriteResult {
	s.writes++
	if err := json.Unmarshal(data, &s.rows); err != nil {
		return localfile.WriteResult{Outcome: localfile.NotCommitted, Err: err}
	}
	return localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("generated stop before transport")}
}

func TestChatAttachmentRetainsResolvedIdentityWhenAddressClaimChanges(t *testing.T) {
	if isolateReceiveContextTest(t, "p8-attachment-target") {
		return
	}
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	discovery := network.GetDiscovery()
	for _, tc := range []struct{ name, internetID, want string }{
		{"stable identity", "stable-selected", "stable-selected"},
		{"declared ID fallback", "", "selected-target"},
		{"unknown stable ID fallback", "unknown_device_id", "selected-target"},
	} {
		for _, folder := range []bool{false, true} {
			name := tc.name + "/file"
			if folder {
				name = tc.name + "/folder"
			}
			t.Run(name, func(t *testing.T) {
				const ip = "192.0.2.173"
				discovery.RegisterPeer("selected-target", "Generated selected peer", ip, models.TransferPort, false)
				discovery.SetPeerIdentity("selected-target", tc.internetID, false)
				selected, err := nearbyRecipient(discovery.GetPeers(), "selected-target", ip)
				if err != nil {
					t.Fatal(err)
				}
				// Discovery replaces a reused address rather than exposing two
				// simultaneous occupants. Preserve the reviewed earlier snapshot.
				discovery.RegisterPeer("replacement-target", "Generated replacement peer", ip, models.TransferPort, false)
				discovery.SetPeerIdentity("replacement-target", "stable-replacement", false)
				store := &attachmentTargetStore{}
				hs := &HTTPServer{cfgMgr: &config.ConfigManager{}, discovery: discovery, chatMgr: chat.NewHistoryWithStorage("never-accessed-attachment-target.json", store)}
				path := t.TempDir()
				if !folder {
					path = filepath.Join(path, "generated.txt")
					if err := os.WriteFile(path, []byte("generated source"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				message, err := hs.sendResolvedChatAttachmentContext(context.Background(), selected, path, folder)
				if !errors.Is(err, chat.ErrHistoryStorage) || store.writes != 1 || len(store.rows) != 1 || len(hs.transfers) != 0 || len(hs.chatMgr.GetMessages()) != 0 {
					t.Fatal("failed first publication escaped into transport/progress or changed saved history", err)
				}
				if message.PeerID != tc.want || store.rows[0].PeerID != tc.want || store.rows[0].PeerIP != selected.IP || store.rows[0].Status != "Sending" {
					t.Fatal("selected file metadata adopted the later address occupant", message.PeerID, store.rows[0].PeerID, tc.want)
				}
			})
		}
	}
}
