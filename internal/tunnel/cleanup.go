package tunnel

import (
	"errors"
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/registry"
	"naiagw/internal/system"
	"os"
	"strconv"
	"strings"
)

// Cleanup tunnels and setup if error is encountered while setting up or tearing down
// Errors are added while cleanup progresses and printed at once - ensures as much cleanup occurs as possible
func CleanupTunnels(baseLogger *log.Logger, cfg config.Config, cleanShutdownRequested bool) (cleanupErr error) {
	logger := baseLogger.NewChild(log.NSclean)
	logger.Info(log.VerbosityStandard, "Disconnecting Tunnels...")

	// Array for all errors while cleaning up
	var cleanupErrors []error

	// Precomputing the interface names for route cleanup (since they span transports)
	// Index is for the loop where route will be removed
	// Value is for the next loops iteration's interface name
	parentInterfaces := make([]string, len(cfg.VPN.Providers))
	for index := len(cfg.VPN.Providers) - 1; index >= 0; index-- {
		if index < 1 {
			// Base layer transport parent interface is the local system interface
			parentInterfaces[0] = cfg.Local.DefaultGWIntf
			break
		}

		// Step through backwards and load the "next" transport
		transport, err := registry.LoadTransport(cfg.VPN.Providers[index-1].Transport.Name, baseLogger, cfg.VPN.Providers[index-1].Transport.Config)
		if err != nil {
			cleanupErr = fmt.Errorf("failed to pre-load transport %q: cannot cleanup", cfg.VPN.Providers[index-1].Transport.Name)
			return
		} else {
			parentInterfaces[index] = transport.GetInterfaceName()
		}
	}

	// Work backwards down the VPN provider chain
	for index := len(cfg.VPN.Providers) - 1; index >= 0; index-- {
		providerConf := cfg.VPN.Providers[index]

		logger := logger.NewChild(log.NSorch, "Node"+strconv.Itoa(index+1))
		sys := system.NewLinux(logger, global.ResolvConf)

		transport, err := registry.LoadTransport(providerConf.Transport.Name, logger, providerConf.Transport.Config)
		if err != nil {
			err = fmt.Errorf("failed to create transport %d: %w", index, err)
			cleanupErrors = append(cleanupErrors, err)
			continue
		}

		if index == 0 {
			err = sys.SetDNS(cfg.VPN.InternetDNSServer, cfg.Local.LocalDNSServer)
			if err != nil {
				err = fmt.Errorf("failed to change system DNS server to local one: %w", err)
				cleanupErrors = append(cleanupErrors, err)
			}
		}

		// Only needed for bootstrap first tunnel
		var gateway string
		if index == 0 {
			gateway = cfg.Local.DefaultGW
		} else {
			gateway = "" // Allowed for route add
		}

		entranceIP, err := transport.GetServerPublicIP()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			cleanupErrors = append(cleanupErrors, err)
		}
		if entranceIP != nil {
			err = sys.DeleteRoute(system.RouteRule{
				Destination: entranceIP.String(),
				Gateway:     gateway,
				Interface:   parentInterfaces[index],
			})
			if err != nil {
				err = fmt.Errorf("failed to remove static route to node %d: %w", index, err)
				cleanupErrors = append(cleanupErrors, err)
			}
		}

		tunnelIP, err := transport.GetLocalTunnelIP()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			cleanupErrors = append(cleanupErrors, err)
		}
		if tunnelIP != nil {
			err = sys.DeleteSNAT(system.SNATRule{
				OutInterface: transport.GetInterfaceName(),
				ToIP:         tunnelIP.String(),
			})
			if err != nil {
				err = fmt.Errorf("failed to remove postrouting rule for node %d: %w", index, err)
				cleanupErrors = append(cleanupErrors, err)
			}
		}

		err = transport.Down()
		if err != nil {
			err = fmt.Errorf("failed to shutdown interface for node %d: %w", index, err)
			cleanupErrors = append(cleanupErrors, err)
		}
	}

	if len(cleanupErrors) == 0 {
		// Regular non-error shutdown message
		logger.Info(log.VerbosityStandard, "Tunnels Disconnected")
	} else {
		allErrs := "\n" // Starting on fresh line

		for _, err := range cleanupErrors {
			errStr := err.Error()
			errStr = strings.ReplaceAll(errStr, "\n", " ")
			allErrs += "  " + errStr + "\n"
		}
		allErrs = strings.TrimSuffix(allErrs, "\n")

		// Aggregate all errors together
		cleanupErr = fmt.Errorf("cleanup errors: %s", allErrs)
	}
	return
}
