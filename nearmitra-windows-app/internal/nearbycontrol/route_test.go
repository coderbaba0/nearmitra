package nearbycontrol

import (
	"errors"
	"net"
	"net/netip"
	"testing"
)

func TestControlObservedRouteRestrictionIsNotPeerIdentity(t *testing.T) {
	address := func(text string) net.Addr { return &net.TCPAddr{IP: net.ParseIP(text), Port: 12345} }
	selected := netip.MustParseAddr("192.168.42.10")
	local := &net.IPNet{IP: net.ParseIP("192.168.42.10"), Mask: net.CIDRMask(24, 32)}
	policy, err := routeForIP(selected, []net.Addr{local})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		remote net.Addr
		allow  bool
	}{
		{"same subnet", address("192.168.42.20"), true},
		{"selected host", address("192.168.42.10"), true},
		{"cross subnet", address("192.168.43.20"), false},
		{"different private network", address("10.1.2.3"), false},
		{"observed public source", address("203.0.113.20"), false},
		{"loopback cannot enter private-bound route", address("127.0.0.1"), false},
		{"missing address", nil, false},
		{"missing IP", &net.TCPAddr{Port: 12345}, false},
		{"not an observed TCP endpoint", &net.IPAddr{IP: net.ParseIP("192.168.42.20")}, false},
		{"IPv6", address("::1"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := policy.accepts(tc.remote); got != tc.allow {
				t.Fatal("observed source route restriction differed", got)
			}
		})
	}
	loopback, err := routeForIP(netip.MustParseAddr("127.0.0.1"), nil)
	if err != nil || !loopback.accepts(address("127.0.0.1")) || !loopback.accepts(address("127.0.0.2")) || loopback.accepts(address("192.168.42.20")) || loopback.accepts(address("203.0.113.20")) || loopback.accepts(nil) {
		t.Fatal("loopback binding accepted an unknown/nonloopback source", err)
	}
	if (routePolicy{}).accepts(address("192.168.42.20")) {
		t.Fatal("unknown selected route was treated as usable")
	}
	// These are route-only facts. No key/identity/grant is created by this helper;
	// actual TLS rejection tests still require the explicitly approved peer key.
}

func TestControlPrivateBindRequiresUnambiguousLocalSubnet(t *testing.T) {
	selected := netip.MustParseAddr("192.168.42.10")
	for _, tc := range []struct {
		name      string
		addresses []net.Addr
	}{
		{"missing interface metadata", nil},
		{"not a local configured IP", []net.Addr{&net.IPNet{IP: net.ParseIP("192.168.42.11"), Mask: net.CIDRMask(24, 32)}}},
		{"unknown mask", []net.Addr{&net.IPNet{IP: net.ParseIP("192.168.42.10")}}},
		{"noncontiguous mask", []net.Addr{&net.IPNet{IP: net.ParseIP("192.168.42.10"), Mask: net.IPMask{255, 0, 255, 0}}}},
		{"unrestricted mask", []net.Addr{&net.IPNet{IP: net.ParseIP("192.168.42.10"), Mask: net.CIDRMask(0, 32)}}},
		{"ambiguous matching subnets", []net.Addr{
			&net.IPNet{IP: net.ParseIP("192.168.42.10"), Mask: net.CIDRMask(24, 32)},
			&net.IPNet{IP: net.ParseIP("192.168.42.10"), Mask: net.CIDRMask(16, 32)},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := routeForIP(selected, tc.addresses); !errors.Is(err, ErrConfiguration) {
				t.Fatal("missing/ambiguous local route was accepted", err)
			}
		})
	}
}
