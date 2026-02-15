package tunnel

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/network"
	"naiagw/internal/parsing"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Cleanup tunnels and setup if error is encountered while setting up or tearing down
// Errors are added while cleanup progresses and printed at once - ensures as much cleanup occurs as possible
func CleanupTunnels(config config.Config, err error, cleanShutdownRequested bool) (cleanupErr error) {
	if err == nil && !cleanShutdownRequested {
		return
	}

	if cleanShutdownRequested {
		// Regular non-error shutdown message
		global.LogMsg("%sVPN: Disconnecting... \n", global.InfoPrefix)
	}

	// Save reason for cleanup for log
	var originalError string
	if err != nil {
		originalError = err.Error()
	}

	// Array for all errors while cleaning up
	var cleanupErrors string

	// Retrieve endpoint address for 1st hop
	cmd := exec.Command("wg", "show", config.VPN.FirstHop.Interface, "endpoints")
	firstHopEndpointInfo, err := cmd.CombinedOutput()
	if err != nil {
		// Only log error if the interface exists
		if strings.Contains(strings.ToLower(err.Error()), "no such device") {
			err = fmt.Errorf("failed to determine 1st hop endpoint address: %w", err)
			cleanupErrors += err.Error()
		}
	}

	// Check what dns resolver is currently set
	vpnDNSSet, err := parsing.CheckStringPresenceInFile(config.VPN.InternetDNSServer, global.ResolvConf)
	if err != nil {
		err = fmt.Errorf("failed to check current system DNS resolver: %w", err)
		cleanupErrors += err.Error()
	}

	// Only replace with local and write if VPN DNS server is current resolver
	if vpnDNSSet {
		global.LogMsg("Setting DNS server back to local\n")

		// Read in existing resolv.conf
		resolvConfBytes, err := os.ReadFile(global.ResolvConf)
		if err != nil {
			err = fmt.Errorf("failed to read resolv.conf file: %w", err)
			cleanupErrors += err.Error()
		}
		resolvConf := string(resolvConfBytes)

		// Replace system DNS server with local DNS nameserver
		newResolvConf := strings.Replace(resolvConf, config.VPN.InternetDNSServer, config.Local.DNSServer, -1)

		// Open system dns server conf
		resolvConfFile, err := os.OpenFile(global.ResolvConf, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
		if err != nil {
			err = fmt.Errorf("failed to open resolv.conf file: %w", err)
			cleanupErrors += err.Error()
		}
		defer resolvConfFile.Close()

		// Write to system dns server conf
		_, err = resolvConfFile.WriteString(newResolvConf)
		if err != nil {
			err = fmt.Errorf("failed writing to resolv.conf: %w", err)
			cleanupErrors += err.Error()
		}
	}

	// Get list of fw rules
	cmd = exec.Command("nft", "-a", "list", "ruleset")
	firewallRules, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("failed to retrieve firewall rules to check for postrouting rule: %w", err)
		cleanupErrors += err.Error()
	}

	// Get client address for 2nd hop tunnel
	interfaces, err := net.Interfaces()
	if err != nil {
		err = fmt.Errorf("failed to get network interfaces to remove nat rules: %w", err)
		cleanupErrors += err.Error()
	}

	// Find 2nd hop vpn interface
	var secondHopTunnelIP string
	for _, iface := range interfaces {
		if iface.Name == config.VPN.SecondHop.Interface {
			// Get the addresses associated with interface
			addrs, err := iface.Addrs()
			if err != nil {
				err = fmt.Errorf("failed to get vpn interface addresses to remove nat rules: %w", err)
				cleanupErrors += err.Error()
			}

			// Should only be one IP, get the first in the list
			if len(addrs) > 0 {
				// Save IP for use in removing nat rule
				secondHopTunnelIP = addrs[0].String()
			}
		}
	}

	// Remove 2nd hop postrouting rule if it exists
	fwRulesStr := string(firewallRules)
	if !strings.Contains(fwRulesStr, secondHopTunnelIP) {
		// Nothing to remove
	} else {
		// Look for the rule line containing the IP
		var handle string
		lines := strings.Split(fwRulesStr, "\n")
		for _, line := range lines {
			if strings.Contains(line, secondHopTunnelIP) && strings.Contains(line, "snat") {
				// Look for "# handle <num>" in the line
				parts := strings.Split(line, "#")
				if len(parts) >= 2 {
					comment := strings.TrimSpace(parts[1])
					if strings.HasPrefix(comment, "handle") {
						// Split on space and get the number
						handleParts := strings.Fields(comment)
						if len(handleParts) >= 2 {
							handle = handleParts[1]
							break
						}
					}
				}
			}
		}

		if handle != "" {
			global.LogMsg("Removing second hop postrouting firewall rule\n")
			cmd := exec.Command("nft", "delete", "rule", "inet", "nat", "postrouting", "handle", handle)
			_, err := cmd.CombinedOutput()
			if err != nil {
				err = fmt.Errorf("failed to delete postrouting rule for 2nd hop: %w", err)
				cleanupErrors += err.Error()
			}
		}
	}

	// Shutdown second vpn interface if it exists
	secondHopInterfaceExists, err := network.CheckInterfacePresence(config.VPN.SecondHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to determine second hop interface presence: %w", err)
		cleanupErrors += err.Error()
	} else if secondHopInterfaceExists {
		global.LogMsg("Shutting down second hop interface\n")

		cmd = exec.Command("wg-quick", "down", config.VPN.SecondHop.Interface)
		_, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to shutdown interface: %w", err)
			cleanupErrors += err.Error()
		}
	}

	// Isolate endpoint address IP from port
	endpointInfoStr := strings.TrimSpace(string(firstHopEndpointInfo))
	fields := strings.Fields(endpointInfoStr)
	if len(fields) < 2 {
		err = fmt.Errorf("unexpected wg endpoint output: %q", endpointInfoStr)
		cleanupErrors += err.Error()
		return
	}

	// Second field is "<IP>:<port>"
	ipPort := fields[1]
	ipPortParts := strings.Split(ipPort, ":")
	if len(ipPortParts) != 2 {
		err = fmt.Errorf("unexpected endpoint format: %q", ipPort)
		cleanupErrors += err.Error()
		return
	}
	firstHopEntranceIP := ipPortParts[0]

	// Check for route presence
	routeExists, err := network.CheckRoutePresence(firstHopEntranceIP)
	if err != nil {
		err = fmt.Errorf("failed to retrieve route table: %w", err)
		cleanupErrors += err.Error()
	}

	// Only remove route if present
	if routeExists && len(firstHopEntranceIP) > 4 {
		global.LogMsg("Removing first hop static route\n")

		// Remove static route to 1st hop entrance host
		cmd = exec.Command("ip", "route", "del", firstHopEntranceIP, "via", config.Local.DefaultGW, "dev", config.Local.DefaultGWIntf)
		_, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to remove static route to 1st hop: %w", err)
			cleanupErrors += err.Error()
		}
	}

	// Shutdown first vpn interface if it exists
	firstHopInterfaceExists, err := network.CheckInterfacePresence(config.VPN.FirstHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to determine first hop interface presence: %w", err)
		cleanupErrors += err.Error()
	} else if firstHopInterfaceExists {
		global.LogMsg("Shutting down first hop interface\n")

		cmd = exec.Command("wg-quick", "down", config.VPN.FirstHop.Interface)
		_, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to shutdown interface: %w", err)
			cleanupErrors += err.Error()
		}
	}

	// Remove first hop config
	FirstHopConfPath := filepath.Join(config.VPN.ConfigDirectory, config.VPN.FirstHop.Interface+".conf")
	_, err = os.Stat(FirstHopConfPath)
	if os.IsExist(err) {
		global.LogMsg("Removing first hop config file")

		err = os.Remove(FirstHopConfPath)
		if err != nil {
			err = fmt.Errorf("failed to remove 1st hop config: %w", err)
			cleanupErrors += err.Error()
		}
	}

	// Remove second hop config
	SecondHopConfPath := filepath.Join(config.VPN.ConfigDirectory, config.VPN.SecondHop.Interface+".conf")
	_, err = os.Stat(SecondHopConfPath)
	if os.IsExist(err) {
		global.LogMsg("Removing second hop config file")

		err = os.Remove(SecondHopConfPath)
		if err != nil {
			err = fmt.Errorf("failed to remove 2nd hop config: %w", err)
			cleanupErrors += err.Error()
		}
	}

	// Log and exit - only error if called with error
	if cleanShutdownRequested && cleanupErrors == "" {
		return
	}

	// If cleanup occurred without error, add message to indicate so
	if len(cleanupErrors) == 0 && err != nil {
		cleanupErrors += "vpn has been successfully shutdown"
	}

	if cleanShutdownRequested {
		// Regular non-error shutdown message
		global.LogMsg("%sVPNs shutdown\n", global.SucPrefix)
	} else {
		global.LogMsg("%sShutdown completed after encountering error: %s\n", global.SucPrefix, originalError)
	}

	if len(cleanupErrors) > 0 {
		cleanupErr = fmt.Errorf("%s", cleanupErrors)
	}
	return
}
