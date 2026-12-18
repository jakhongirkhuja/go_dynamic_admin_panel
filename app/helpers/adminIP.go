package helpers

import (
	"net/netip"
	"strings"
)

func parseIP(s string) (netip.Addr, bool) {
	a, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil {
		return netip.Addr{}, false
	}
	return a.Unmap().WithZone(""), true
}

// SplitIPList turns "1.1.1.1, 2.2.2.2" into the list; the second value is the first entry that is not an IP address.
func SplitIPList(list string) (ips []string, bad string) {
	for _, part := range strings.Split(list, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, ok := parseIP(part); !ok {
			return nil, part
		}
		ips = append(ips, part)
	}
	return ips, ""
}

// AdminIPAllowed reports whether the client may open the admin panel. An empty list allows everybody.
// 127.0.0.1 and ::1 are the same machine, so either one matches the other.
func AdminIPAllowed(list, clientIP string) bool {
	allowed, _ := SplitIPList(list)
	if len(allowed) == 0 {
		return true
	}
	client, ok := parseIP(clientIP)
	if !ok {
		return false
	}
	for _, s := range allowed {
		a, _ := parseIP(s)
		if a == client || (a.IsLoopback() && client.IsLoopback()) {
			return true
		}
	}
	return false
}
