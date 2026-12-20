package server

import (
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
)

// trustedProxyPrefixes parses DASHBOARD_TRUSTED_PROXIES as a comma-separated
// list of IP addresses or CIDR ranges. Invalid configuration disables trust.
func trustedProxyPrefixes() []netip.Prefix {
	value := strings.TrimSpace(os.Getenv("DASHBOARD_TRUSTED_PROXIES"))
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	prefixes := make([]netip.Prefix, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil
		}

		prefix, err := netip.ParsePrefix(part)
		if err != nil {
			address, addressErr := netip.ParseAddr(part)
			if addressErr != nil {
				return nil
			}
			bits := 128
			if address.Is4() {
				bits = 32
			}
			prefix = netip.PrefixFrom(address, bits)
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes
}

func clientIP(r *http.Request, trusted []netip.Prefix) string {
	remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remoteHost = strings.Trim(r.RemoteAddr, "[]")
	}
	remoteIP, err := netip.ParseAddr(remoteHost)
	if err != nil {
		return r.RemoteAddr
	}
	remoteIP = remoteIP.Unmap()

	if !isTrustedProxy(remoteIP, trusted) {
		return remoteIP.String()
	}

	forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if forwarded == "" {
		return remoteIP.String()
	}

	parts := strings.Split(forwarded, ",")
	addresses := make([]netip.Addr, len(parts))
	for i, part := range parts {
		address, parseErr := netip.ParseAddr(strings.TrimSpace(part))
		if parseErr != nil {
			return remoteIP.String()
		}
		addresses[i] = address.Unmap()
	}

	current := remoteIP
	for i := len(addresses) - 1; i >= 0; i-- {
		if !isTrustedProxy(current, trusted) {
			return current.String()
		}
		current = addresses[i]
	}
	return current.String()
}

func isTrustedProxy(address netip.Addr, trusted []netip.Prefix) bool {
	for _, prefix := range trusted {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}
