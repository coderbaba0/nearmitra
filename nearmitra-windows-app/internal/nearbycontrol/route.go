package nearbycontrol

import (
	"net"
	"net/netip"
)

// routePolicy restricts observed socket locations only. NAT, tunnels and SNAT
// can obscure the end-to-end origin; this establishes neither physical LAN
// proximity nor identity. TLS key proof and the scoped RAM grant remain required.
type routePolicy struct {
	loopback bool
	prefix   netip.Prefix
}

func routeForBind(address string) (routePolicy, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return routePolicy{}, ErrConfiguration
	}
	bind, err := netip.ParseAddr(host)
	if err != nil {
		return routePolicy{}, ErrConfiguration
	}
	if bind.Is4() && bind.IsLoopback() {
		return routePolicy{loopback: true}, nil
	}
	// This reads local interface metadata, without scanning/probing the network.
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return routePolicy{}, ErrConfiguration
	}
	return routeForIP(bind, addresses)
}

func routeForIP(bind netip.Addr, addresses []net.Addr) (routePolicy, error) {
	if !bind.Is4() || (!bind.IsLoopback() && !bind.IsPrivate()) {
		return routePolicy{}, ErrConfiguration
	}
	if bind.IsLoopback() {
		return routePolicy{loopback: true}, nil
	}
	var selected netip.Prefix
	for _, address := range addresses {
		ipnet, ok := address.(*net.IPNet)
		if !ok || ipnet == nil || !ipnet.IP.Equal(net.IP(bind.AsSlice())) {
			continue
		}
		ones, bits := ipnet.Mask.Size()
		if bits != 32 || ones == 0 {
			return routePolicy{}, ErrConfiguration
		}
		prefix := netip.PrefixFrom(bind, ones).Masked()
		if selected.IsValid() && selected != prefix {
			return routePolicy{}, ErrConfiguration // Ambiguous matching interfaces fail closed.
		}
		selected = prefix
	}
	if !selected.IsValid() {
		return routePolicy{}, ErrConfiguration
	}
	return routePolicy{prefix: selected}, nil
}

func (policy routePolicy) accepts(remote net.Addr) bool {
	tcp, ok := remote.(*net.TCPAddr)
	if !ok || tcp == nil || tcp.Zone != "" || tcp.IP.To4() == nil {
		return false
	}
	ip, ok := netip.AddrFromSlice(tcp.IP.To4())
	if !ok {
		return false
	}
	if policy.loopback {
		return ip.IsLoopback()
	}
	return policy.prefix.IsValid() && ip.IsPrivate() && policy.prefix.Contains(ip)
}
