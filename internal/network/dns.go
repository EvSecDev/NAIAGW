package network

import (
	"context"
	"net"
	"time"
)

// Retrieves hostname addresses from given dns server address
func LookupWithDNSServer(hostname, dnsServer string) (ip4 net.IP, ip6 net.IP, err error) {
	resolver := &net.Resolver{
		PreferGo: true, // force Go's built-in resolver
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: 5 * time.Second,
			}
			return d.DialContext(ctx, "udp", dnsServer)
		},
	}

	ips, err := resolver.LookupIP(context.Background(), "ip", hostname)
	if err != nil {
		return
	}

	var ipv4List []net.IP
	var ipv6List []net.IP

	for _, ip := range ips {
		if ip.To4() != nil {
			ipv4List = append(ipv4List, ip)
		} else if ip.To16() != nil {
			ipv6List = append(ipv6List, ip)
		}
	}

	if len(ipv6List) > 0 {
		ip6 = ipv6List[0]
	}
	if len(ipv4List) > 0 {
		ip4 = ipv4List[0]
	}
	return
}
