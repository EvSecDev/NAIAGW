package tunnel

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/system"
	"naiagw/internal/transport/wireguard"
)

// Cleanup tunnels and setup if error is encountered while setting up or tearing down
// Errors are added while cleanup progresses and printed at once - ensures as much cleanup occurs as possible
func CleanupTunnels(cfg config.Config, err error, cleanShutdownRequested bool) (cleanupErr error) {
	if err == nil && !cleanShutdownRequested {
		return
	}

	// Transport Handler Temp Obj - Shutdown only needs interface name
	hop1Cfg := wireguard.New(cfg.VPN.FirstHop.Interface, "", "", 1500, "", "", 0, nil)
	hop2Cfg := wireguard.New(cfg.VPN.SecondHop.Interface, "", "", 1500, "", "", 0, nil)

	sys := system.NewLinux(global.ResolvConf) // New interaction object for Linux OS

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

	global.LogMsg("Setting DNS server back to local\n")
	err = sys.SetDNS(cfg.VPN.InternetDNSServer, cfg.Local.DNSServer)
	if err != nil {
		err = fmt.Errorf("failed to set new system DNS resolver: %w", err)
		cleanupErrors += err.Error()
	}

	// Find 2nd hop vpn interface
	secondHopTunnelIP, err := hop2Cfg.GetLocalTunnelIP()
	if err != nil {
		err = fmt.Errorf("failed to get vpn interface addresses to remove nat rules: %w", err)
		cleanupErrors += err.Error()
	}

	// Remove 2nd hop postrouting rule if it exists
	global.LogMsg("Removing second hop postrouting firewall rule\n")
	err = sys.DeleteSNAT(system.SNATRule{
		OutInterface: cfg.VPN.SecondHop.Interface,
		ToIP:         secondHopTunnelIP,
	})
	if err != nil {
		err = fmt.Errorf("failed to delete postrouting rule for 2nd hop: %w", err)
		cleanupErrors += err.Error()
	}

	// Shutdown second vpn interface if it exists
	global.LogMsg("Shutting down second hop interface\n")
	err = hop2Cfg.Down()
	if err != nil {
		err = fmt.Errorf("failed to shutdown interface: %w", err)
		cleanupErrors += err.Error()
	}

	firstHopEntranceIP, err := hop1Cfg.GetServerPublicIP()
	if err != nil {
		err = fmt.Errorf("failed to determine 1st hop endpoint address: %w", err)
		cleanupErrors += err.Error()
	}

	global.LogMsg("Removing first hop static route\n")
	err = sys.DeleteRoute(system.RouteRule{
		Destination: firstHopEntranceIP,
		Gateway:     cfg.Local.DefaultGW,
		Interface:   cfg.Local.DefaultGWIntf,
	})
	if err != nil {
		err = fmt.Errorf("failed to remove static route to 1st hop: %w", err)
		cleanupErrors += err.Error()
	}

	// Shutdown first vpn interface if it exists
	global.LogMsg("Shutting down first hop interface\n")
	err = hop1Cfg.Down()
	if err != nil {
		err = fmt.Errorf("failed to shutdown interface: %w", err)
		cleanupErrors += err.Error()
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
