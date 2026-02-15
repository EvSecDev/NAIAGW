package tunnel

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/system"
	"naiagw/internal/transport/wireguard"
)

// Cleanup tunnels and setup if error is encountered while setting up or tearing down
// Errors are added while cleanup progresses and printed at once - ensures as much cleanup occurs as possible
func CleanupTunnels(baseLogger *log.Logger, cfg config.Config, err error, cleanShutdownRequested bool) (cleanupErr error) {
	if err == nil && !cleanShutdownRequested {
		return
	}
	logger := baseLogger.NewChild(log.NSclean)

	// Transport Handler Temp Obj - Shutdown only needs interface name
	node1Logger := logger.NewChild("Node1")
	node1Sys := system.NewLinux(node1Logger, global.ResolvConf)
	node1Cfg := wireguard.New(node1Logger, cfg.VPN.FirstHop.Interface, "", "", 1500, "", "", 0, nil)

	node2Logger := logger.NewChild("Node2")
	node2Sys := system.NewLinux(node2Logger, global.ResolvConf)
	node2Cfg := wireguard.New(node2Logger, cfg.VPN.SecondHop.Interface, "", "", 1500, "", "", 0, nil)

	if cleanShutdownRequested {
		// Regular non-error shutdown message
		logger.Info(log.VerbosityStandard, "Disconnecting Tunnels...")
	}

	// Save reason for cleanup for log
	var originalError string
	if err != nil {
		originalError = err.Error()
	}

	// Array for all errors while cleaning up
	var cleanupErrors string

	err = node2Sys.SetDNS(cfg.VPN.InternetDNSServer, cfg.Local.DNSServer)
	if err != nil {
		err = fmt.Errorf("failed to set new system DNS resolver: %w", err)
		cleanupErrors += err.Error()
	}

	// Find 2nd node vpn interface
	secondHopTunnelIP, err := node2Cfg.GetLocalTunnelIP()
	if err != nil {
		err = fmt.Errorf("failed to get vpn interface addresses to remove nat rules: %w", err)
		cleanupErrors += err.Error()
	}

	// Remove 2nd node postrouting rule if it exists
	err = node2Sys.DeleteSNAT(system.SNATRule{
		OutInterface: cfg.VPN.SecondHop.Interface,
		ToIP:         secondHopTunnelIP,
	})
	if err != nil {
		err = fmt.Errorf("failed to delete postrouting rule for 2nd node: %w", err)
		cleanupErrors += err.Error()
	}

	// Shutdown second vpn interface if it exists
	err = node2Cfg.Down()
	if err != nil {
		err = fmt.Errorf("failed to shutdown interface: %w", err)
		cleanupErrors += err.Error()
	}

	firstHopEntranceIP, err := node1Cfg.GetServerPublicIP()
	if err != nil {
		err = fmt.Errorf("failed to determine 1st node endpoint address: %w", err)
		cleanupErrors += err.Error()
	}

	err = node1Sys.DeleteRoute(system.RouteRule{
		Destination: firstHopEntranceIP,
		Gateway:     cfg.Local.DefaultGW,
		Interface:   cfg.Local.DefaultGWIntf,
	})
	if err != nil {
		err = fmt.Errorf("failed to remove static route to 1st node: %w", err)
		cleanupErrors += err.Error()
	}

	// Shutdown first vpn interface if it exists
	err = node1Cfg.Down()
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
		logger.Info(log.VerbosityStandard, "Tunnels Disconnected")
	} else {
		logger.Error(log.VerbosityStandard, "Shutdown completed, but encountered error(s): %v", originalError)
	}

	if len(cleanupErrors) > 0 {
		cleanupErr = fmt.Errorf("%s", cleanupErrors)
	}
	return
}
