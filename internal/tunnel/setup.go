package tunnel

import (
	"encoding/json"
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/network"
	"naiagw/internal/parsing"
	"naiagw/internal/providers/onehop"
	"naiagw/internal/providers/twohop"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Starts all tunnels according to configuration
func StartAll(cfg config.Config) (cleanupRequired bool, err error) {
	// TODO: Make this less... terrible

	// Read in secrets JSON config file
	secretsConfig, err := os.ReadFile(cfg.SecretsPath)
	if err != nil {
		err = fmt.Errorf("failed to read secrets config file: %w", err)
		return
	}

	// Parse secrets config
	var secrets config.SecretConfig
	err = json.Unmarshal(secretsConfig, &secrets)
	if err != nil {
		err = fmt.Errorf("failed to parse secrets config: %w", err)
		return
	}

	// Check if VPN interfaces already exists, if so bail
	interface1hopExists, err := network.CheckInterfacePresence(cfg.VPN.FirstHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to check existing first hop network interfaces: %w", err)
		return
	}
	interface2hopExists, err := network.CheckInterfacePresence(cfg.VPN.SecondHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to check existing second hop network interfaces: %w", err)
		return
	}
	if interface1hopExists || interface2hopExists {
		err = fmt.Errorf("vpn interfaces already exist: %v", err)
		cleanupRequired = true
		return
	}

	global.LogMsg("%s1st Hop: Gathering Server List\n", global.InfoPrefix)
	regionData, err := onehop.RetrieveRegions(secrets.FirstHop.ServerListAPI, cfg.Local.DNSServer, cfg.VPN.FirstHop.RegionCacheFile)
	if err != nil {
		return
	}

	global.LogMsg("%s1st Hop: Extracting Desired Servers\n", global.InfoPrefix)
	firstHopEntranceAddress, firstHopPubKey, err := onehop.SelectRegion(regionData, secrets.FirstHop.Region)
	if err != nil {
		err = fmt.Errorf("failed to parse 1st hop region data: %w", err)
		return
	}

	// 1st hop - Add public key to api and retrieve tunnels client IP - idk how to access their API
	//firstHopTunnelIP, err := onehop.RetrieveClientTunnelIP(secrets.FirstHop.AddKeyAPI, secrets.FirstHop.ID.AccountID, secrets.FirstHop.ID.PublicKey)
	// Use hardcoded tunnel IP from manual website key upload
	firstHopTunnelIP := secrets.FirstHop.ID.TunnelIP

	global.LogMsg("%s1st Hop: Creating VPN config file\n", global.InfoPrefix)
	err = config.Write(cfg.VPN.ConfigDirectory,
		cfg.VPN.FirstHop.Interface,
		firstHopTunnelIP,
		secrets.FirstHop.ID.PrivateKey,
		cfg.VPN.FirstHop.MTU,
		firstHopEntranceAddress,
		firstHopPubKey,
		cfg.VPN.FirstHop.KeepAlive)
	if err != nil {
		err = fmt.Errorf("failed to write 1st hop config: %w", err)
		cleanupRequired = true
		return
	}

	global.LogMsg("%sSetting new DNS server\n", global.InfoPrefix)
	// Check if system resolver is local or internet server
	localDNSSet, err := parsing.CheckStringPresenceInFile(cfg.Local.DNSServer, global.ResolvConf)
	if err != nil {
		err = fmt.Errorf("failed to check system resolver file: %w", err)
		cleanupRequired = true
		return
	}

	// Only replace with vpn and write if Local DNS server is current resolver
	if localDNSSet {
		// Read in existing resolv.conf
		var resolvConfBytes []byte
		resolvConfBytes, err = os.ReadFile(global.ResolvConf)
		if err != nil {
			err = fmt.Errorf("failed to read resolv.conf file: %w", err)
			cleanupRequired = true
			return
		}

		// Replace system DNS server with local DNS nameserver
		newResolvConf := strings.Replace(string(resolvConfBytes), cfg.Local.DNSServer, cfg.VPN.InternetDNSServer, -1)

		// Open system dns server conf
		var resolvConfFile *os.File
		resolvConfFile, err = os.OpenFile(global.ResolvConf, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
		if err != nil {
			err = fmt.Errorf("failed to open resolv.conf file: %w", err)
			cleanupRequired = true
			return
		}

		// Write to system dns server conf
		_, err = resolvConfFile.WriteString(newResolvConf)
		resolvConfFile.Close()
		if err != nil {
			err = fmt.Errorf("failed to change system DNS server to internet one: %w", err)
			cleanupRequired = true
			return
		}
	}

	// Isolate endpoint address IP from port
	firstHopEntranceIPPort := strings.Split(string(firstHopEntranceAddress), ":")
	firstHopEntranceIP := firstHopEntranceIPPort[0] + "/32"

	// Check for route presence
	routeExists, err := network.CheckRoutePresence(firstHopEntranceIPPort[0])
	if err != nil {
		err = fmt.Errorf("failed to retrieve route table to check for static route: %w", err)
		cleanupRequired = true
		return
	}

	// Only add route to 1st hop entrance if not present
	if !routeExists {
		global.LogMsg("%s1st Hop: Adding Static Route\n", global.InfoPrefix)

		// Ensures 1st hop tunnel doesn't get routed through 2nd hop tunnel
		cmd := exec.Command("ip", "route", "add", firstHopEntranceIP, "via", cfg.Local.DefaultGW, "dev", cfg.Local.DefaultGWIntf)
		_, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to add static route to 1st hop: %w", err)
			cleanupRequired = true
			return
		}
	}

	global.LogMsg("%s1st Hop: Connecting...\n", global.InfoPrefix)
	cmd := exec.Command("wg-quick", "up", cfg.VPN.FirstHop.Interface)
	_, err = cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("failed to start 1st hop tunnel: %w", err)
		cleanupRequired = true
		return
	}
	global.LogMsg("%s1st Hop: Interface is up\n", global.SucPrefix)

	global.LogMsg("%s1st Hop: Sending data to ensure VPN handshake occurs\n", global.InfoPrefix)
	err = onehop.VerifyActive(cfg.VPN)
	if err != nil {
		cleanupRequired = true
	}
	global.LogMsg("%s1st Hop: Tunnel is Active\n", global.SucPrefix)

	// ###########################################################################################################
	// ===========================================================================================================
	// ###########################################################################################################

	global.LogMsg("%s2nd Hop: Gathering Server List\n", global.InfoPrefix)
	regionData, err = twohop.RetrieveRegions(secrets.SecondHop.ServerListAPI, cfg.VPN.InternetDNSServer, cfg.VPN.SecondHop.RegionCacheFile)
	if err != nil {
		cleanupRequired = true
		return
	}

	global.LogMsg("%s2nd Hop: Extracting Desired Servers\n", global.InfoPrefix)
	secondHopEntranceAddress, secondHopPubKey, err := twohop.SelectRegion(regionData, secrets.SecondHop.Region)
	if err != nil {
		err = fmt.Errorf("failed to parse 2nd hop region data: %w", err)
		cleanupRequired = true
		return
	}

	// 2nd hop - Add public key to api and retrieve tunnels client IP
	secondHopTunnelIP, err := twohop.RetrieveClientTunnelIP(secrets.SecondHop.AddKeyAPI,
		secrets.SecondHop.ID.AccountID,
		secrets.SecondHop.ID.PublicKey,
		cfg.VPN.InternetDNSServer)
	if err != nil {
		err = fmt.Errorf("failed to retrieve 2nd hop tunnel IP: %w", err)
		cleanupRequired = true
		return
	}

	global.LogMsg("%s2nd Hop: Creating VPN config file\n", global.InfoPrefix)
	err = config.Write(cfg.VPN.ConfigDirectory,
		cfg.VPN.SecondHop.Interface,
		secondHopTunnelIP,
		secrets.SecondHop.ID.PrivateKey,
		cfg.VPN.SecondHop.MTU,
		secondHopEntranceAddress,
		secondHopPubKey,
		cfg.VPN.SecondHop.KeepAlive)
	if err != nil {
		err = fmt.Errorf("failed to write 2nd hop config: %w", err)
		cleanupRequired = true
		return
	}

	// Format client tunnel ip to be used with postrouting rule
	secondHopTunnelAddr := strings.Split(secondHopTunnelIP, "/")
	secondHopTunnelIP = secondHopTunnelAddr[0]

	// Check for fw rule presence
	ruleExists, err := network.CheckFirewallRulePresence(secondHopTunnelIP)
	if err != nil {
		err = fmt.Errorf("failed to retrieve firewall rules to check for postrouting rule: %w", err)
		cleanupRequired = true
		return
	}

	// Only add postrouting if not already present
	if !ruleExists {
		global.LogMsg("[*] Adding Firewall POSTROUTING Rule for 2nd hop interface\n")

		// Add postrouting rule to snat traffic going out inner tunnel (2nd hop)
		cmd = exec.Command("nft", "add", "rule", "inet", "nat", "postrouting", "oifname", cfg.VPN.SecondHop.Interface, "snat", "ip", "to", secondHopTunnelIP)
		_, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to add postrouting rule for 2nd hop: %w", err)
			cleanupRequired = true
			return
		}
	}

	global.LogMsg("%sWaiting %d seconds for public Key to propagate to 2nd hop servers\n", global.InfoPrefix, cfg.VPN.KeyPropgationTime)
	time.Sleep(time.Duration(cfg.VPN.KeyPropgationTime) * time.Second)

	global.LogMsg("%s2nd Hop: Connecting...\n", global.InfoPrefix)
	cmd = exec.Command("wg-quick", "up", cfg.VPN.SecondHop.Interface)
	_, err = cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("failed to start 2nd hop tunnel: %w", err)
		fmt.Println()
		cleanupRequired = true
		return
	}
	global.LogMsg("%s2nd Hop: Interface is up\n", global.SucPrefix)

	global.LogMsg("%s2nd Hop: Sending data to ensure VPN handshake occurs\n", global.InfoPrefix)
	err = twohop.VerifyActive(cfg.VPN)
	if err != nil {
		fmt.Println()
		cleanupRequired = true
		return
	}
	global.LogMsg("%s2nd Hop: Tunnel is Active\n", global.SucPrefix)

	return
}
