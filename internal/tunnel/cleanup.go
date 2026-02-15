package tunnel

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/network"
	"naiagw/internal/parsing"
	"naiagw/internal/transport/wireguard"
	"os"
	"os/exec"
	"strings"
)

// Cleanup tunnels and setup if error is encountered while setting up or tearing down
// Errors are added while cleanup progresses and printed at once - ensures as much cleanup occurs as possible
func CleanupTunnels(config config.Config, err error, cleanShutdownRequested bool) (cleanupErr error) {
	if err == nil && !cleanShutdownRequested {
		return
	}

	// Transport Handler Temp Obj - Shutdown only needs interface name
	hop1Cfg := wireguard.New(config.VPN.FirstHop.Interface, "", "", 1500, "", "", 0, nil)
	hop2Cfg := wireguard.New(config.VPN.SecondHop.Interface, "", "", 1500, "", "", 0, nil)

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
	cmd := exec.Command("nft", "-a", "list", "ruleset")
	firewallRules, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("failed to retrieve firewall rules to check for postrouting rule: %w", err)
		cleanupErrors += err.Error()
	}

	// Find 2nd hop vpn interface
	secondHopTunnelIP, err := hop2Cfg.GetLocalTunnelIP()
	if err != nil {
		err = fmt.Errorf("failed to get vpn interface addresses to remove nat rules: %w", err)
		cleanupErrors += err.Error()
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
	secondHopInterfaceExists, err := hop2Cfg.IsUp()
	if err != nil {
		err = fmt.Errorf("failed to determine second hop interface presence: %w", err)
		cleanupErrors += err.Error()
	} else if secondHopInterfaceExists {
		global.LogMsg("Shutting down second hop interface\n")

		err = hop2Cfg.Down()
		if err != nil {
			err = fmt.Errorf("failed to shutdown interface: %w", err)
			cleanupErrors += err.Error()
		}
	}

	firstHopEntranceIP, err := hop1Cfg.GetServerPublicIP()
	if err != nil {
		err = fmt.Errorf("failed to determine 1st hop endpoint address: %w", err)
		cleanupErrors += err.Error()
	}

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
	firstHopInterfaceExists, err := hop1Cfg.IsUp()
	if err != nil {
		err = fmt.Errorf("failed to determine first hop interface presence: %w", err)
		cleanupErrors += err.Error()
	} else if firstHopInterfaceExists {
		global.LogMsg("Shutting down first hop interface\n")

		err = hop1Cfg.Down()
		if err != nil {
			err = fmt.Errorf("failed to shutdown interface: %w", err)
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
