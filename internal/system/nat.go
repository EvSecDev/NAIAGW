package system

import (
	"fmt"
	"naiagw/internal/log"
	"os/exec"
	"strings"
)

// Adds a source NAT firewall rule if it doesn't exist
func (l *Linux) AddSNAT(rule SNATRule) (err error) {
	// NFT will happily add duplicates, check first
	exists, _, err := l.SNATExists(rule)
	if err != nil {
		return
	}
	if exists {
		return
	}

	l.Logger.NewChild(log.NSfirewall).Info(log.VerbosityStandard,
		"Adding source nat rule for interface %q (Applied source address %q)",
		rule.OutInterface, rule.ToIP)

	cmd := exec.Command(
		"nft", "add", "rule", "inet", "nat", "postrouting",
		"oifname", rule.OutInterface,
		"snat", "ip", "to", rule.ToIP,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("add snat failed: %s: %w", string(out), err)
		return
	}

	return
}

// Checks existence of source NAT firewall rule and retrieves handle ID if so
func (l *Linux) SNATExists(rule SNATRule) (exists bool, handle string, err error) {
	cmd := exec.Command("nft", "-a", "list", "ruleset")
	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("check nat rules failed: %s: %w", string(out), err)
		return
	}

	rules := string(out)
	lines := strings.Split(rules, "\n")

	for _, line := range lines {
		if strings.Contains(line, rule.ToIP) &&
			strings.Contains(line, "snat") {

			parts := strings.Split(line, "#")
			if len(parts) < 2 {
				continue
			}

			comment := strings.TrimSpace(parts[1])
			fields := strings.Fields(comment)
			if len(fields) < 2 || fields[0] != "handle" {
				continue
			}

			handle = fields[1]
			if handle == "" {
				err = fmt.Errorf("found handle field, but contained no handle id")
				return
			}
			exists = true
			return
		}
	}

	return
}

// Removes a source NAT firewall rule
func (l *Linux) DeleteSNAT(rule SNATRule) (err error) {
	exists, handle, err := l.SNATExists(rule)
	if err != nil {
		return
	}
	if !exists {
		return
	}

	l.Logger.NewChild(log.NSfirewall).Info(log.VerbosityStandard,
		"Removing source nat rule for interface %q (Applied source address %q)",
		rule.OutInterface, rule.ToIP)

	cmd := exec.Command(
		"nft", "delete", "rule",
		"inet", "nat", "postrouting",
		"handle", handle,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("delete snat rule failed: %s: %w", string(out), err)
		return
	}

	return
}

// Initializes the Linux nftables NAT firewall
func (l *Linux) InitNAT() (err error) {
	l.Logger.NewChild(log.NSfirewall).Info(log.VerbosityStandard,
		"Creating postrouting nat table and chain")

	cmd := exec.Command("nft", "add", "table", "inet", "nat")
	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("add nat table failed: %s: %w", string(out), err)
		return
	}

	cmd = exec.Command("nft", "add chain inet nat postrouting { type nat hook postrouting priority srcnat; policy accept; }")
	out, err = cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("add nat postrouting chain failed: %s: %w", string(out), err)
		return
	}

	return
}
