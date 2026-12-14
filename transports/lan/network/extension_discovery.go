package network

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"nearmitra-windows-app/protocols/models"
)

const ExtensionAnnouncementType = "nearmitra.extension.announce"
const ExtensionDiscoveryWindow = 8 * time.Second
const ExtensionCandidateLifetime = 15 * time.Second
const maxExtensionCandidates = 64

// Deliberately no normal-peer ID, sender, secrets, grants, capabilities or values.
type ExtensionAnnouncement struct {
	Type          string `json:"type"`
	Version       int    `json:"version"`
	InstanceClaim string `json:"instance_id"`
	Name          string `json:"name"`
	Port          int    `json:"port"`
}
type ExtensionCandidate struct {
	CandidateID   string    `json:"candidate_id"`
	InstanceClaim string    `json:"instance_claim"`
	Name          string    `json:"name"`
	Host          string    `json:"host"`
	Port          int       `json:"port"`
	ObservedAt    time.Time `json:"observed_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	Trust         string    `json:"trust"`
}
type ExtensionInterface struct {
	IP   string `json:"ip"`
	Name string `json:"name"`
}

func ExtensionInterfaces() []ExtensionInterface {
	result := []ExtensionInterface{}
	interfaces, _ := net.Interfaces()
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			ip, _, err := net.ParseCIDR(addr.String())
			if err == nil && ip.To4() != nil && ip.IsPrivate() {
				result = append(result, ExtensionInterface{IP: ip.String(), Name: iface.Name})
			}
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].IP < result[j].IP })
	return result
}
func extensionInterface(ipText string) (*net.Interface, *net.IPNet, error) {
	ip := net.ParseIP(ipText)
	if ip == nil || ip.To4() == nil || !ip.IsPrivate() {
		return nil, nil, errors.New("Select an active private-LAN IPv4 interface; discovery does not use loopback or a wildcard")
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, nil, err
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			address, subnet, err := net.ParseCIDR(addr.String())
			if err == nil && address.Equal(ip) {
				return &iface, subnet, nil
			}
		}
	}
	return nil, nil, errors.New("Selected LAN interface is no longer available")
}
func ValidateExtensionAnnouncementInterface(ip, host string) error {
	if ip != host {
		return errors.New("--announce-interface must match the explicit LAN IPv4 in --listen")
	}
	_, _, err := extensionInterface(ip)
	return err
}
func validateExtensionAnnouncement(a ExtensionAnnouncement) bool {
	if a.Type != ExtensionAnnouncementType || a.Version != 1 || a.Port < 1024 || a.Port > 65535 || strings.TrimSpace(a.Name) == "" || len(a.Name) > 80 {
		return false
	}
	if !strings.HasPrefix(a.InstanceClaim, "simulator.") && !strings.HasPrefix(a.InstanceClaim, "adapter.") {
		return false
	}
	pin := strings.TrimPrefix(strings.TrimPrefix(a.InstanceClaim, "simulator."), "adapter.")
	b, err := hex.DecodeString(pin)
	if err != nil || len(b) != 32 || pin != strings.ToLower(pin) {
		return false
	}
	for _, r := range a.Name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

type ExtensionDiscoverySnapshot struct {
	Version        int                  `json:"version"`
	Scanning       bool                 `json:"scanning"`
	InterfaceIP    string               `json:"interface_ip,omitempty"`
	Candidates     []ExtensionCandidate `json:"candidates"`
	Reason         string               `json:"reason"`
	WindowsStarted uint64               `json:"windows_started"`
}
type ExtensionDiscovery struct {
	mu             sync.Mutex
	items          map[string]ExtensionCandidate
	scanning       bool
	selected       string
	reason         string
	windowsStarted uint64
	now            func() time.Time
}

func NewExtensionDiscovery() *ExtensionDiscovery {
	return &ExtensionDiscovery{items: map[string]ExtensionCandidate{}, now: time.Now, reason: "Not started. Find listens only after an explicit user action; manual pairing remains available."}
}
func (d *ExtensionDiscovery) pruneLocked() {
	now := d.now()
	for key, c := range d.items {
		if !now.Before(c.ExpiresAt) {
			delete(d.items, key)
		}
	}
}
func (d *ExtensionDiscovery) Snapshot() ExtensionDiscoverySnapshot {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pruneLocked()
	s := ExtensionDiscoverySnapshot{Version: 1, Scanning: d.scanning, InterfaceIP: d.selected, Candidates: []ExtensionCandidate{}, Reason: d.reason, WindowsStarted: d.windowsStarted}
	for _, c := range d.items {
		s.Candidates = append(s.Candidates, c)
	}
	sort.Slice(s.Candidates, func(i, j int) bool {
		a, b := s.Candidates[i], s.Candidates[j]
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.CandidateID < b.CandidateID
	})
	return s
}
func (d *ExtensionDiscovery) observe(data []byte, source net.IP, subnet *net.IPNet) {
	if len(data) > 1024 || source.To4() == nil || !subnet.Contains(source) {
		return
	}
	var a ExtensionAnnouncement
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&a) != nil || !validateExtensionAnnouncement(a) {
		return
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return
	}
	keyBytes := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d", a.InstanceClaim, source, a.Port)))
	key := hex.EncodeToString(keyBytes[:16])
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pruneLocked()
	if _, exists := d.items[key]; !exists && len(d.items) >= maxExtensionCandidates {
		return
	}
	at := d.now()
	d.items[key] = ExtensionCandidate{CandidateID: key, InstanceClaim: a.InstanceClaim, Name: a.Name, Host: source.String(), Port: a.Port, ObservedAt: at, ExpiresAt: at.Add(ExtensionCandidateLifetime), Trust: "unverified_announcement"}
}

// A bounded, receive-only window. It never contacts the pairing endpoint.
func (d *ExtensionDiscovery) Find(ctx context.Context, ip string) (ExtensionDiscoverySnapshot, error) {
	if ctx == nil {
		return d.Snapshot(), errors.New("Extension discovery requires a context")
	}
	if err := ctx.Err(); err != nil {
		return d.Snapshot(), err
	}
	iface, subnet, err := extensionInterface(ip)
	if err != nil {
		return d.Snapshot(), err
	}
	if err := ctx.Err(); err != nil {
		return d.Snapshot(), err
	}
	d.mu.Lock()
	if d.scanning {
		d.mu.Unlock()
		return d.Snapshot(), errors.New("An extension discovery window is already running")
	}
	d.scanning = true
	d.windowsStarted++
	if d.selected != ip {
		d.items = map[string]ExtensionCandidate{}
	}
	d.selected = ip
	d.reason = "Listening on the selected interface for 8 seconds. Announcements are not identity or permission."
	d.mu.Unlock()
	defer func() { d.mu.Lock(); d.scanning = false; d.mu.Unlock() }()
	conn, err := listenExtensionAnnouncements(iface)
	if err != nil {
		d.mu.Lock()
		d.reason = "Discovery socket unavailable; use manual host/port pairing. No firewall/settings changes were made."
		d.mu.Unlock()
		s := d.Snapshot()
		s.Scanning = false
		return s, nil
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(ctx, ExtensionDiscoveryWindow)
	defer cancel()
	stop := joinExtensionDiscoveryCancellation(ctx, func() { conn.Close() })
	defer stop()
	buf := make([]byte, 1025)
	for {
		n, source, readErr := conn.ReadFromUDP(buf)
		if readErr != nil {
			break
		}
		if ctx.Err() != nil {
			break
		}
		d.observe(buf[:n], source.IP, subnet)
	}
	d.mu.Lock()
	d.reason = "Discovery window finished. Candidates are unverified and expire 15 seconds after their last announcement; no pairing/read was performed."
	if ctx.Err() == nil {
		d.reason = "Discovery receive failed; manual host/port pairing remains available."
	}
	d.mu.Unlock()
	s := d.Snapshot()
	s.Scanning = false
	return s, nil
}

// The explicit Find request retains a cancellation-triggered native Close until
// it actually returns. AfterFunc stop(false) alone does not establish that.
// No state mutex spans Close or this join; repeated joins are harmless.
func joinExtensionDiscoveryCancellation(ctx context.Context, closeSocket func()) func() {
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { defer close(done); closeSocket() })
	return func() {
		if stop() {
			close(done)
		}
		<-done
	}
}

// Call explicitly from the standalone process only. Interface and endpoint must
// match: announcing an endpoint on a different interface is not supported.
func AnnounceExtension(ctx context.Context, interfaceIP string, listenHost string, a ExtensionAnnouncement) error {
	if interfaceIP != listenHost || !validateExtensionAnnouncement(a) {
		return errors.New("Announcement requires a valid message and the same explicit LAN IPv4 as --listen")
	}
	iface, _, err := extensionInterface(interfaceIP)
	if err != nil {
		return err
	}
	conn, err := extensionAnnouncer(net.ParseIP(interfaceIP), iface)
	if err != nil {
		return err
	}
	defer conn.Close()
	payload, _ := json.Marshal(a)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		conn.SetWriteDeadline(time.Now().Add(time.Second))
		if _, err = conn.Write(payload); err != nil {
			return errors.New("Selected-interface extension announcement failed")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
func extensionMulticastAddress() *net.UDPAddr {
	return &net.UDPAddr{IP: net.ParseIP(models.MulticastIP), Port: models.DiscoverPort}
}
