package tunnel

import (
	"encoding/json"
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/network"
	"naiagw/internal/providers/blurredmark"
	"naiagw/internal/providers/sharpsoul"
	"naiagw/internal/system"
	"naiagw/internal/transport/wireguard"
	"os"
	"time"
)

// Starts all tunnels according to configuration
func StartAll(baseLogger *log.Logger, cfg config.Config) (cleanupRequired bool, err error) {
	orchLogger := baseLogger.NewChild(log.NSorch)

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
	interface1nodeExists, err := network.CheckInterfacePresence(cfg.VPN.FirstHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to check existing first node network interfaces: %w", err)
		return
	}
	interface2nodeExists, err := network.CheckInterfacePresence(cfg.VPN.SecondHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to check existing second node network interfaces: %w", err)
		return
	}
	if interface1nodeExists || interface2nodeExists {
		err = fmt.Errorf("vpn interfaces already exist")
		cleanupRequired = true
		return
	}

	// Logger for this node
	logger := orchLogger.NewChild("Node1")
	sys := system.NewLinux(logger, global.ResolvConf)

	logger.Info(log.VerbosityStandard, "Gathering Server List")
	regionData, err := sharpsoul.RetrieveRegions(secrets.FirstHop.ServerListAPI, cfg.Local.DNSServer, cfg.VPN.FirstHop.RegionCacheFile)
	if err != nil {
		return
	}

	logger.Info(log.VerbosityStandard, "Selecting region")
	firstHopEntranceAddress, firstHopPubKey, err := sharpsoul.SelectRegion(regionData, secrets.FirstHop.Region)
	if err != nil {
		err = fmt.Errorf("failed to parse 1st node region data: %w", err)
		return
	}

	// 1st node - Add public key to api and retrieve tunnels client IP - idk how to access their API
	//firstHopTunnelIP, err := sharpsoul.RetrieveClientTunnelIP(secrets.FirstHop.AddKeyAPI, secrets.FirstHop.ID.AccountID, secrets.FirstHop.ID.PublicKey)
	// Use hardcoded tunnel IP from manual website key upload
	firstHopTunnelIP := secrets.FirstHop.ID.TunnelIP

	node1Cfg := wireguard.New(logger, cfg.VPN.FirstHop.Interface,
		secrets.FirstHop.ID.PrivateKey,
		firstHopTunnelIP,
		cfg.VPN.FirstHop.MTU,
		firstHopEntranceAddress,
		firstHopPubKey,
		cfg.VPN.FirstHop.KeepAlive, nil)
	err = node1Cfg.Configure()
	if err != nil {
		err = fmt.Errorf("failed to write 1st node config: %w", err)
		cleanupRequired = true
		return
	}

	err = sys.SetDNS(cfg.Local.DNSServer, cfg.VPN.InternetDNSServer)
	if err != nil {
		err = fmt.Errorf("failed to change system DNS server to internet one: %w", err)
		cleanupRequired = true
		return
	}

	firstHopEntranceIP, err := node1Cfg.GetServerPublicIP()
	if err != nil {
		cleanupRequired = true
		return
	}

	err = sys.AddRoute(system.RouteRule{
		Destination: firstHopEntranceIP,
		Gateway:     cfg.Local.DefaultGW,
		Interface:   cfg.Local.DefaultGWIntf,
	})
	if err != nil {
		err = fmt.Errorf("failed to add static route to 1st node: %w", err)
		cleanupRequired = true
		return
	}

	err = node1Cfg.Up()
	if err != nil {
		err = fmt.Errorf("failed to start 1st node tunnel: %w", err)
		cleanupRequired = true
		return
	}

	err = sharpsoul.HealthCheck(logger, cfg.VPN)
	if err != nil {
		cleanupRequired = true
		return
	}

	// ###########################################################################################################
	// ===========================================================================================================
	// ###########################################################################################################

	// Logger for this node
	logger = orchLogger.NewChild("Node2")
	sys = system.NewLinux(logger, global.ResolvConf)

	logger.Info(log.VerbosityStandard, "Gathering Server List")
	regionData, err = blurredmark.RetrieveRegions(secrets.SecondHop.ServerListAPI, cfg.VPN.InternetDNSServer, cfg.VPN.SecondHop.RegionCacheFile)
	if err != nil {
		cleanupRequired = true
		return
	}

	logger.Info(log.VerbosityStandard, "Selecting region")
	secondHopEntranceAddress, secondHopPubKey, err := blurredmark.SelectRegion(regionData, secrets.SecondHop.Region)
	if err != nil {
		err = fmt.Errorf("failed to parse 2nd node region data: %w", err)
		cleanupRequired = true
		return
	}

	// 2nd node - Add public key to api and retrieve tunnels client IP
	secondHopTunnelIP, err := blurredmark.RetrieveClientTunnelIP(secrets.SecondHop.AddKeyAPI,
		secrets.SecondHop.ID.AccountID,
		secrets.SecondHop.ID.PublicKey,
		cfg.VPN.InternetDNSServer)
	if err != nil {
		err = fmt.Errorf("failed to retrieve 2nd node tunnel IP: %w", err)
		cleanupRequired = true
		return
	}

	node2Cfg := wireguard.New(logger, cfg.VPN.SecondHop.Interface,
		secrets.SecondHop.ID.PrivateKey,
		secondHopTunnelIP,
		cfg.VPN.SecondHop.MTU,
		secondHopEntranceAddress,
		secondHopPubKey,
		cfg.VPN.SecondHop.KeepAlive, nil)
	err = node2Cfg.Configure()
	if err != nil {
		err = fmt.Errorf("failed to write 2nd node config: %w", err)
		cleanupRequired = true
		return
	}

	secondHopTunnelIP, err = node2Cfg.GetLocalTunnelIP()
	if err != nil {
		cleanupRequired = true
		return
	}

	err = sys.AddSNAT(system.SNATRule{
		OutInterface: cfg.VPN.SecondHop.Interface,
		ToIP:         secondHopTunnelIP,
	})
	if err != nil {
		err = fmt.Errorf("failed to add postrouting rule for 2nd node: %w", err)
		cleanupRequired = true
		return
	}

	logger.Info(log.VerbosityStandard,
		"Waiting %d seconds for public Key to propagate to 2nd node servers",
		cfg.VPN.KeyPropagationTime)
	time.Sleep(time.Duration(cfg.VPN.KeyPropagationTime) * time.Second)

	err = node2Cfg.Up()
	if err != nil {
		err = fmt.Errorf("failed to start 2nd node tunnel: %w", err)
		cleanupRequired = true
		return
	}

	err = blurredmark.HealthCheck(logger, cfg.VPN)
	if err != nil {
		cleanupRequired = true
		return
	}
	return
}
