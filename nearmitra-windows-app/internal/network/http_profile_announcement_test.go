//go:build windows

package network

import (
	"encoding/json"
	"net"
	"path/filepath"
	"testing"

	"nearmitra-windows-app/internal/extensions"
)

func TestHTTPProfileUsesExistingAdapterAnnouncementWithoutIdentityAuthority(t *testing.T) {
	profile := extensions.HTTPProfile{SchemaVersion: 1, ID: "candidate", Name: "Configured candidate", Unit: "degC", Endpoint: "http://127.0.0.1:1/reading", ValuePath: []string{"reading"}, Simulated: true, Enabled: true}
	definition, err := extensions.NewHTTPProfileAdapter(profile)
	if err != nil {
		t.Fatal(err)
	}
	server, err := extensions.NewAdapterServer(filepath.Join(t.TempDir(), "identity.dpapi"), definition, nil)
	if err != nil {
		t.Fatal("temporary adapter initialization failed")
	}
	announcement := ExtensionAnnouncement{Type: ExtensionAnnouncementType, Version: 1, InstanceClaim: server.Identity(), Name: definition.Manifest.Name, Port: 43917}
	if !validateExtensionAnnouncement(announcement) {
		t.Fatal("configured factory produced an incompatible existing announcement identity")
	}
	raw, _ := json.Marshal(announcement)
	_, subnet, _ := net.ParseCIDR("192.168.1.0/24")
	discovery := NewExtensionDiscovery()
	discovery.observe(raw, net.ParseIP("192.168.1.8"), subnet)
	snapshot := discovery.Snapshot()
	if len(snapshot.Candidates) != 1 || snapshot.Candidates[0].Trust != "unverified_announcement" || snapshot.Candidates[0].InstanceClaim != server.Identity() {
		t.Fatal("announcement did not remain an unverified candidate")
	}
	if server.Counts().Reads != 0 || server.Counts().PairAttempts != 0 {
		t.Fatal("candidate discovery paired or read a provider")
	}
}
