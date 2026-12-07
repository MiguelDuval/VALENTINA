package sourcepolicy

import (
	"context"
	"errors"
	"net"
	"strings"
	"unicode"
)

// DialApprovedPublicHost resolves the explicitly selected host once, rejects
// any non-public result and connects only to a validated IP. TLS hostname
// verification is performed by the caller. Restricted to inbound connector ports.
func DialApprovedPublicHost(ctx context.Context, host, port string) (net.Conn, error) {
	if host == "" || host != strings.ToLower(host) || !strings.Contains(host, ".") ||
		net.ParseIP(host) != nil || strings.ContainsAny(host, "/:@%\\") ||
		strings.IndexFunc(host, unicode.IsSpace) >= 0 || strings.IndexFunc(host, unicode.IsControl) >= 0 ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".internal") || (port != "443" && port != "993") {
		return nil, ErrHostNotAllowed
	}
	profile := &SourceProfile{AllowedHosts: []string{host}}
	resolve := func(name string) ([]net.IP, error) {
		ips, err := net.DefaultResolver.LookupIP(ctx, "ip", name)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			if ip.IsPrivate() || isBlockedIP(ip) {
				return nil, ErrPrivateIP
			}
			if ip.To4() == nil {
				ip = ip.To16()
				// Exclude non-global and transitional addresses (including NAT64 and
				// 6to4) that can tunnel into otherwise blocked IPv4 networks.
				if len(ip) != 16 || ip[0]&0xe0 != 0x20 ||
					(ip[0] == 0x20 && ip[1] == 0x02) ||
					(ip[0] == 0x20 && ip[1] == 0x01 && ip[2] < 2) {
					return nil, ErrPrivateIP
				}
			}
		}
		if len(ips) == 0 {
			return nil, errors.New("no public DNS addresses")
		}
		return ips, nil
	}
	dialer := &net.Dialer{}
	return makeValidatedDialerWith(profile, resolve, dialer.DialContext)(ctx, "tcp", net.JoinHostPort(host, port))
}
