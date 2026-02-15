package network

import (
	"net"
	"os/exec"
	"strings"
)

// Checks if a network interface is present on the local system
func CheckInterfacePresence(interfaceName string) (interfaceExists bool, err error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return
	}

	for _, iface := range interfaces {
		if iface.Name == interfaceName {
			interfaceExists = true
			return
		}
	}

	// Not found
	return
}

// Uses nftables to check if a firewall rule is present on the local system
func CheckFirewallRulePresence(searchText string) (ruleExists bool, err error) {
	cmd := exec.Command("nft", "list", "ruleset")
	ruleset, err := cmd.CombinedOutput()
	if err != nil {
		return
	}

	// Convert command output to searchable string
	firewallRules := string(ruleset)

	// search for rule by search text
	if strings.Contains(firewallRules, searchText) {
		ruleExists = true
		return
	}

	// Not found
	return
}

// Uses the ip command to check if a route is present on the local system
func CheckRoutePresence(searchText string) (routeExists bool, err error) {
	// Get all v4 routes
	cmd := exec.Command("ip", "route")
	v4Routes, err := cmd.CombinedOutput()
	if err != nil {
		return
	}

	// Get all v6 routes
	cmd = exec.Command("ip", "-6", "route")
	v6Routes, err := cmd.CombinedOutput()
	if err != nil {
		return
	}

	// Combine outputs
	systemRoutes := string(v4Routes) + string(v6Routes)

	// search for route by search text
	if strings.Contains(systemRoutes, searchText) {
		routeExists = true
		return
	}

	// Not found
	return
}
