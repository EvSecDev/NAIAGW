package tunnel

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/network"
	"naiagw/internal/registry"
	"naiagw/internal/system"
	"strconv"
)

// Starts all tunnels according to configuration
func StartNested(baseLogger *log.Logger, cfg config.Config) (cleanupRequired bool, err error) {
	var parentInterface string = cfg.Local.DefaultGWIntf

	for index, providerConf := range cfg.VPN.Providers {
		logger := baseLogger.NewChild(log.NSorch, "Node"+strconv.Itoa(index+1))
		sys := system.NewLinux(logger, global.ResolvConf)

		// Load this hop's specific provider and transport
		var provider global.Provider
		provider, err = registry.LoadProvider(providerConf.Name, logger, providerConf.Config)
		if err != nil {
			err = fmt.Errorf("failed to create provider %d: %w", index, err)
			return
		}
		var transport global.Transport
		transport, err = registry.LoadTransport(providerConf.Transport.Name, logger, providerConf.Transport.Config)
		if err != nil {
			err = fmt.Errorf("failed to create transport %d: %w", index, err)
			return
		}

		// Explicitly deny partial setups
		var exists bool
		exists, err = network.CheckInterfacePresence(transport.GetInterfaceName())
		if err != nil {
			err = fmt.Errorf("failed to check existing node %d network interfaces: %w", index, err)
			return
		}
		if exists {
			err = fmt.Errorf("tunnel is already set up at config provider index %d: Please tear down the existing setup before attempting connection", index)
			return
		}

		// First hop causes first and only DNS server swap
		var dnsServer string
		if index == 0 {
			dnsServer = cfg.Local.LocalDNSServer
		} else {
			dnsServer = cfg.VPN.InternetDNSServer
		}

		// Register this client and get tunnel setup information
		var tunnel global.TunnelInfo
		tunnel, err = provider.Setup(transport.GetPublicKey(), dnsServer)
		if err != nil {
			err = fmt.Errorf("failed to setup provider %d: %w", index, err)
			cleanupRequired = true
			return
		}

		// Setup the local tunnel with provider information
		err = transport.Configure(tunnel)
		if err != nil {
			err = fmt.Errorf("failed to setup transport %d config: %w", index, err)
			cleanupRequired = true
			return
		}

		// Actual system resolver swap only needs to occur at the beginning (just before interface is brought up)
		if index == 0 {
			err = sys.SetDNS(cfg.Local.LocalDNSServer, cfg.VPN.InternetDNSServer)
			if err != nil {
				err = fmt.Errorf("failed to change system DNS server to internet one: %w", err)
				cleanupRequired = true
				return
			}
		}

		// Optional: only needed for bootstrap first tunnel
		var gateway string
		if index == 0 {
			gateway = cfg.Local.DefaultGW
		} else {
			gateway = "" // Allowed for route add
		}

		// Always ensure traffic going to this hop's entrance (public) address is routed through the underlying interface (either real or the last VPN tunnel)
		// Ensures that nested children are routed through their direct parent and not out the base system interface
		err = sys.AddRoute(system.RouteRule{
			Destination: tunnel.RemoteIP.String(),
			Gateway:     gateway,
			Interface:   parentInterface,
		})
		if err != nil {
			err = fmt.Errorf("failed to add static route to node %d public address through node %d interface %q: %w",
				index, index-1, parentInterface, err)
			cleanupRequired = true
			return
		}

		// Always ensure traffic routing through a tunnel uses that tunnels entrance address
		// This removes the requirement that the remote VPN server understand local networking topology
		err = sys.AddSNAT(system.SNATRule{
			OutInterface: transport.GetInterfaceName(),
			ToIP:         tunnel.LocalIP.String(),
		})
		if err != nil {
			err = fmt.Errorf("failed to add postrouting rule for node %d: %w", index, err)
			cleanupRequired = true
			return
		}

		// Bring up the transport tunnel and ensure data can flow
		err = transport.Up()
		if err != nil {
			err = fmt.Errorf("failed to start tunnel %d: %w", index, err)
			cleanupRequired = true
			return
		}
		err = provider.HealthCheck()
		if err != nil {
			cleanupRequired = true
			return
		}
		parentInterface = transport.GetInterfaceName() // Set for next nodes routing rule
	}
	return
}
