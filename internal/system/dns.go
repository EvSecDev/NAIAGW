package system

import (
	"fmt"
	"naiagw/internal/log"
	"os"
	"strings"
)

// Swaps old for new nameserver in local system resolver file
func (l *Linux) SetDNS(old, new string) (err error) {
	data, err := os.ReadFile(l.DNSResolverFile)
	if err != nil {
		err = fmt.Errorf("read resolv.conf failed: %w", err)
		return
	}

	lines := strings.Split(string(data), "\n")

	var newLines []string
	var replaced bool

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Preserve comments and empty lines exactly
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			newLines = append(newLines, line)
			continue
		}

		fields := strings.Fields(trimmed)

		// Only operate on proper nameserver lines
		if len(fields) >= 2 && fields[0] == "nameserver" {
			ip := fields[1]

			if ip == new {
				// Already set, keep it
				replaced = true
				newLines = append(newLines, line)
				continue
			}

			if ip == old {
				l.Logger.NewChild(log.NSdns).Info(log.VerbosityStandard,
					"Changing resolver from %q to %q", old, new)

				// Replace only exact match
				newLines = append(newLines, "nameserver "+new)
				replaced = true
				continue
			}

			// Drop other nameservers
			continue
		}

		// Preserve non-nameserver lines
		newLines = append(newLines, line)
	}

	// If old was not found, append new nameserver
	if !replaced {
		newLines = append(newLines, "nameserver "+new)
	}

	output := strings.Join(newLines, "\n")

	err = os.WriteFile(l.DNSResolverFile, []byte(output), 0644)
	if err != nil {
		err = fmt.Errorf("write resolv.conf failed: %w", err)
		return
	}
	return
}
