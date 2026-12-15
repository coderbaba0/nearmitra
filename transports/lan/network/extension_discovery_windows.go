package network

import (
	"golang.org/x/sys/windows"
	"net"
)

func extensionSocketOptions(conn *net.UDPConn, ip net.IP, sending bool) error {
	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var optionErr error
	err = raw.Control(func(fd uintptr) {
		h := windows.Handle(fd)
		// Windows applies LOOP on the receiver. Go disables it by default;
		// enable it explicitly so two processes on this host can be tested.
		optionErr = windows.SetsockoptInt(h, windows.IPPROTO_IP, windows.IP_MULTICAST_LOOP, 1)
		if optionErr == nil && sending {
			var address [4]byte
			copy(address[:], ip.To4())
			optionErr = windows.SetsockoptInet4Addr(h, windows.IPPROTO_IP, windows.IP_MULTICAST_IF, address)
			if optionErr == nil {
				optionErr = windows.SetsockoptInt(h, windows.IPPROTO_IP, windows.IP_MULTICAST_TTL, 1)
			}
		}
	})
	if err != nil {
		return err
	}
	return optionErr
}
func listenExtensionAnnouncements(iface *net.Interface) (*net.UDPConn, error) {
	conn, err := net.ListenMulticastUDP("udp4", iface, extensionMulticastAddress())
	if err != nil {
		return nil, err
	}
	if err = extensionSocketOptions(conn, nil, false); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}
func extensionAnnouncer(ip net.IP, _ *net.Interface) (*net.UDPConn, error) {
	conn, err := net.DialUDP("udp4", &net.UDPAddr{IP: ip}, extensionMulticastAddress())
	if err != nil {
		return nil, err
	}
	if err = extensionSocketOptions(conn, ip, true); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}
