package parsing

import (
	"net"
	"strings"
	"unicode"
)

// Extracts all occurrences of IPv4 addresses (with/without cidrs) in input
func ExtractAllIPv4(input string) (addresses []string) {
	// Split by anything that is NOT digit, dot or slash
	tokens := strings.FieldsFunc(input, func(r rune) bool {
		return !(unicode.IsDigit(r) || r == '.' || r == '/')
	})

	for _, t := range tokens {
		if t == "" {
			continue
		}

		// CIDR case
		if strings.Contains(t, "/") {
			ip, _, err := net.ParseCIDR(t)
			if err == nil && ip.To4() != nil {
				addresses = append(addresses, t)
			}
			continue
		}

		// Plain IP case
		ip := net.ParseIP(t)
		if ip != nil && ip.To4() != nil {
			addresses = append(addresses, t)
		}
	}

	return
}
