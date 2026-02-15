package tunnel

import (
	"encoding/json"
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/network"
	"naiagw/internal/providers/onehop"
	"naiagw/internal/providers/twohop"
	"naiagw/internal/system"
	"naiagw/internal/transport/wireguard"
	"os"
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
		err = fmt.Errorf("vpn interfaces already exist")
		cleanupRequired = true
		return
	}

	sys := system.NewLinux(global.ResolvConf) // New interaction object for Linux OS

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
	hop1Cfg := wireguard.New(cfg.VPN.FirstHop.Interface,
		secrets.FirstHop.ID.PrivateKey,
		firstHopTunnelIP,
		cfg.VPN.FirstHop.MTU,
		firstHopEntranceAddress,
		firstHopPubKey,
		cfg.VPN.FirstHop.KeepAlive, nil)
	err = hop1Cfg.Configure()
	if err != nil {
		err = fmt.Errorf("failed to write 1st hop config: %w", err)
		cleanupRequired = true
		return
	}

	global.LogMsg("%sSetting new DNS server\n", global.InfoPrefix)
	err = sys.SetDNS(cfg.Local.DNSServer, cfg.VPN.InternetDNSServer)
	if err != nil {
		err = fmt.Errorf("failed to change system DNS server to internet one: %w", err)
		cleanupRequired = true
		return
	}

	firstHopEntranceIP, err := hop1Cfg.GetServerPublicIP()
	if err != nil {
		cleanupRequired = true
		return
	}

	global.LogMsg("%s1st Hop: Adding Static Route\n", global.InfoPrefix)
	err = sys.AddRoute(system.RouteRule{
		Destination: firstHopEntranceIP,
		Gateway:     cfg.Local.DefaultGW,
		Interface:   cfg.Local.DefaultGWIntf,
	})
	if err != nil {
		err = fmt.Errorf("failed to add static route to 1st hop: %w", err)
		cleanupRequired = true
		return
	}

	global.LogMsg("%s1st Hop: Connecting...\n", global.InfoPrefix)
	err = hop1Cfg.Up()
	if err != nil {
		err = fmt.Errorf("failed to start 1st hop tunnel: %w", err)
		cleanupRequired = true
		return
	}
	global.LogMsg("%s1st Hop: Interface is up\n", global.SucPrefix)

	global.LogMsg("%s1st Hop: Sending data to ensure VPN handshake occurs\n", global.InfoPrefix)
	err = onehop.HealthCheck(cfg.VPN)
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
	hop2Cfg := wireguard.New(cfg.VPN.SecondHop.Interface,
		secrets.SecondHop.ID.PrivateKey,
		secondHopTunnelIP,
		cfg.VPN.SecondHop.MTU,
		secondHopEntranceAddress,
		secondHopPubKey,
		cfg.VPN.SecondHop.KeepAlive, nil)
	err = hop2Cfg.Configure()
	if err != nil {
		err = fmt.Errorf("failed to write 2nd hop config: %w", err)
		cleanupRequired = true
		return
	}

	secondHopTunnelIP, err = hop2Cfg.GetLocalTunnelIP()
	if err != nil {
		cleanupRequired = true
		return
	}

	global.LogMsg("[*] Adding Firewall POSTROUTING Rule for 2nd hop interface\n")
	err = sys.AddSNAT(system.SNATRule{
		OutInterface: cfg.VPN.SecondHop.Interface,
		ToIP:         secondHopTunnelIP,
	})
	if err != nil {
		err = fmt.Errorf("failed to add postrouting rule for 2nd hop: %w", err)
		cleanupRequired = true
		return
	}

	global.LogMsg("%sWaiting %d seconds for public Key to propagate to 2nd hop servers\n", global.InfoPrefix, cfg.VPN.KeyPropagationTime)
	time.Sleep(time.Duration(cfg.VPN.KeyPropagationTime) * time.Second)

	global.LogMsg("%s2nd Hop: Connecting...\n", global.InfoPrefix)
	err = hop2Cfg.Up()
	if err != nil {
		err = fmt.Errorf("failed to start 2nd hop tunnel: %w", err)
		fmt.Println()
		cleanupRequired = true
		return
	}
	global.LogMsg("%s2nd Hop: Interface is up\n", global.SucPrefix)

	global.LogMsg("%s2nd Hop: Sending data to ensure VPN handshake occurs\n", global.InfoPrefix)
	err = twohop.HealthCheck(cfg.VPN)
	if err != nil {
		fmt.Println()
		cleanupRequired = true
		return
	}
	global.LogMsg("%s2nd Hop: Tunnel is Active\n", global.SucPrefix)

	return
}
