package tunnel

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/http"
	"naiagw/internal/log"
	"naiagw/internal/network"
	"naiagw/internal/registry"
	"strings"
)

// Prints current network transport status for all configured transports
func PrintStatus(baseLogger *log.Logger, VPNConf config.VPNSettings) (err error) {
	for index, providerConf := range VPNConf.Providers {
		var transport global.Transport
		transport, err = registry.LoadTransport(providerConf.Transport.Name, baseLogger, providerConf.Transport.Config)
		if err != nil {
			err = fmt.Errorf("failed to create transport %d: %w", index, err)
			return
		}

		var exists bool
		exists, err = network.CheckInterfacePresence(transport.GetInterfaceName())
		if err != nil {
			err = fmt.Errorf("failed to check existing node %d network interfaces: %w", index, err)
			return
		}
		if !exists {
			continue
		}

		err = transport.PrintStatus()
		if err != nil {
			err = fmt.Errorf("node %d failed status check: %w", index, err)
			return
		}
	}
	return
}

// Retrieves public IP and prints
func PrintExitIP(settings config.VPNSettings) (err error) {
	var publicIPBytes []byte
	publicIPBytes, err = http.GET(settings.PubIPQueryEndpoint, settings.InternetDNSServer)
	if err != nil {
		err = fmt.Errorf("failed to get public ip: %w", err)
		return
	}
	publicIP := string(publicIPBytes)
	if !strings.HasSuffix(publicIP, "\n") {
		publicIP = publicIP + "\n"
	}
	fmt.Printf("Public IP: %s", publicIP)
	return
}
