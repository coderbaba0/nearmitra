package network

import (
	"context"
	"encoding/json"
	"nearmitra-windows-app/protocols/models"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func announcement(id string, port int) ExtensionAnnouncement {
	return ExtensionAnnouncement{Type: ExtensionAnnouncementType, Version: 1, InstanceClaim: "simulator." + strings.Repeat(id, 64), Name: "Same simulator name", Port: port}
}
func TestExtensionCandidatesDeduplicateExpireAndKeepSameNamesSeparate(t *testing.T) {
	d := NewExtensionDiscovery()
	at := time.Now()
	d.now = func() time.Time { return at }
	_, subnet, _ := net.ParseCIDR("192.0.2.0/24")
	a := announcement("a", 43917)
	data, _ := json.Marshal(a)
	d.observe(data, net.ParseIP("192.0.2.2"), subnet)
	at = at.Add(time.Second)
	d.observe(data, net.ParseIP("192.0.2.2"), subnet)
	if len(d.Snapshot().Candidates) != 1 {
		t.Fatal("duplicate announcement created duplicate")
	}
	b, _ := json.Marshal(announcement("b", 43918))
	d.observe(b, net.ParseIP("192.0.2.2"), subnet)
	s := d.Snapshot()
	if len(s.Candidates) != 2 || s.Candidates[0].Name != s.Candidates[1].Name || s.Candidates[0].CandidateID == s.Candidates[1].CandidateID {
		t.Fatal("same names conflated", s)
	}
	// A changed locator is a separate untrusted claim, never a grant migration.
	d.observe(data, net.ParseIP("192.0.2.3"), subnet)
	if len(d.Snapshot().Candidates) != 3 {
		t.Fatal("address change silently overwrote locator")
	}
	at = at.Add(ExtensionCandidateLifetime)
	if len(d.Snapshot().Candidates) != 0 {
		t.Fatal("old candidates did not expire")
	}
}
func TestExtensionAnnouncementValidationAndPeerIsolation(t *testing.T) {
	d := NewExtensionDiscovery()
	_, subnet, _ := net.ParseCIDR("192.0.2.0/24")
	valid, _ := json.Marshal(announcement("a", 43917))
	for _, packet := range [][]byte{[]byte(`{"type":"discover","sender_id":"phone"}`), append(valid, []byte(` {}`)...), []byte(strings.Replace(string(valid), `"version":1`, `"version":2`, 1)), []byte(strings.TrimSuffix(string(valid), "}") + `,"pairing_code":"secret"}`)} {
		d.observe(packet, net.ParseIP("192.0.2.2"), subnet)
	}
	d.observe(valid, net.ParseIP("198.51.100.2"), subnet)
	if len(d.Snapshot().Candidates) != 0 {
		t.Fatal("invalid/off-interface packet accepted")
	}
	ds := presenceDiscovery(t, time.Second)
	packet := []byte(strings.TrimSuffix(string(valid), "}") + `,"sender_id":"fake-extension-peer","id":"fake-extension-peer"}`)
	ds.handleBeacon(packet, "203.0.113.8")
	if len(ds.GetPeers()) != 1 || ds.GetPeers()[0].ID != "pc" {
		t.Fatal("extension advertisement entered normal peers")
	}
	normal, _ := json.Marshal(models.WireHeader{Type: "discover", SenderID: "phone", Sender: "Phone"})
	ds.handleBeacon(normal, "203.0.113.8")
	if len(ds.GetPeers()) != 2 {
		t.Fatal("normal peer discovery changed")
	}
}
func TestExtensionCandidateBoundAndInterfaceValidation(t *testing.T) {
	d := NewExtensionDiscovery()
	_, subnet, _ := net.ParseCIDR("192.0.2.0/24")
	for port := 2000; port < 2100; port++ {
		packet, _ := json.Marshal(announcement("a", port))
		d.observe(packet, net.ParseIP("192.0.2.2"), subnet)
	}
	if len(d.Snapshot().Candidates) != maxExtensionCandidates {
		t.Fatal("unbounded catalog")
	}
	for _, ip := range []string{"", "0.0.0.0", "127.0.0.1", "8.8.8.8", "example.com"} {
		if _, _, err := extensionInterface(ip); err == nil {
			t.Fatal("invalid discovery interface", ip)
		}
	}
}

// Opt-in native socket check before building standalone artifacts. This also
// exercises coexistence with a running desktop's ordinary discovery listeners.
func TestExtensionMulticastOnSelectedWindowsInterface(t *testing.T) {
	ip := os.Getenv("NEARMITRA_TEST_EXTENSION_MULTICAST_IP")
	if ip == "" {
		t.Skip("set explicit LAN IPv4 to test local multicast")
	}
	d := NewExtensionDiscovery()
	ctx, cancel := context.WithTimeout(context.Background(), 5500*time.Millisecond)
	defer cancel()
	done := make(chan ExtensionDiscoverySnapshot, 1)
	errs := make(chan error, 3)
	go func() { s, err := d.Find(ctx, ip); errs <- err; done <- s }()
	for !d.Snapshot().Scanning {
		select {
		case <-ctx.Done():
			t.Fatal("discovery did not start")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	for _, a := range []ExtensionAnnouncement{announcement("a", 43917), announcement("b", 43918)} {
		go func(a ExtensionAnnouncement) { errs <- AnnounceExtension(ctx, ip, ip, a) }(a)
	}
	s := <-done
	if len(s.Candidates) != 2 {
		t.Fatalf("selected-interface multicast: %+v", s)
	}
	for i := 0; i < 3; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
}
