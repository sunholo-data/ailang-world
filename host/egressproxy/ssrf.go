package egressproxy

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"syscall"
)

var (
	// ErrSSRFBlocked reports a refused dial to a non-public IP address.
	ErrSSRFBlocked = errors.New("egressproxy: refused non-public target address (SSRF guard)")

	blockedPrefixes = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),       // "This network" (RFC 1122)
		netip.MustParsePrefix("10.0.0.0/8"),      // RFC 1918
		netip.MustParsePrefix("100.64.0.0/10"),   // Shared/CGNAT (RFC 6598)
		netip.MustParsePrefix("127.0.0.0/8"),     // IPv4 loopback
		netip.MustParsePrefix("169.254.0.0/16"),  // Link-local & cloud metadata (169.254.169.254)
		netip.MustParsePrefix("172.16.0.0/12"),   // RFC 1918
		netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
		netip.MustParsePrefix("192.0.2.0/24"),    // TEST-NET-1
		netip.MustParsePrefix("192.168.0.0/16"),  // RFC 1918
		netip.MustParsePrefix("198.18.0.0/15"),   // Benchmarking
		netip.MustParsePrefix("198.51.100.0/24"), // TEST-NET-2
		netip.MustParsePrefix("203.0.113.0/24"),  // TEST-NET-3
		netip.MustParsePrefix("224.0.0.0/4"),     // Multicast
		netip.MustParsePrefix("240.0.0.0/4"),     // Reserved / broadcast
		netip.MustParsePrefix("::/128"),          // Unspecified
		netip.MustParsePrefix("::1/128"),         // IPv6 loopback
		netip.MustParsePrefix("fc00::/7"),        // IPv6 ULA
		netip.MustParsePrefix("fe80::/10"),       // IPv6 link-local
		netip.MustParsePrefix("ff00::/8"),        // IPv6 multicast
		netip.MustParsePrefix("2001:db8::/32"),   // IPv6 documentation
		netip.MustParsePrefix("100::/64"),        // IPv6 discard-only
		netip.MustParsePrefix("::ffff:0:0/96"),   // Handled via Unmap(), kept as defense in depth
	}
)

// IsPublicIP reports whether ip is a globally routable public unicast IP
// address. Loopback, link-local (including cloud metadata 169.254.169.254),
// RFC 1918 private, CGNAT, ULA, multicast, unspecified, and reserved ranges
// all return false.
func IsPublicIP(ip net.IP) bool {
	if len(ip) == 0 {
		return false
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsLoopback() || addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() || addr.IsUnspecified() || !addr.IsGlobalUnicast() {
		return false
	}
	for _, p := range blockedPrefixes {
		if p.Contains(addr) {
			return false
		}
	}
	return true
}

// ssrfSafeDialControl enforces IsPublicIP on the resolved socket address at
// connect time, defeating DNS rebinding between pre-flight lookup and dial.
func ssrfSafeDialControl(_ string, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("%w: invalid address %q", ErrSSRFBlocked, address)
	}
	ip := net.ParseIP(host)
	if !IsPublicIP(ip) {
		return fmt.Errorf("%w: %s", ErrSSRFBlocked, host)
	}
	return nil
}
