package blurredmark

import (
	"fmt"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"net"
	"time"
)

// Retrieves a provider node information using provider configuration and registers this client
func (provider *Config) Setup(transportPublicKey, dnsServer string) (tunnel global.TunnelInfo, err error) {
	provider.Logger.Info(log.VerbosityStandard, "Gathering Server List")
	regionData, err := provider.retrieveRegions(dnsServer)
	if err != nil {
		return
	}

	provider.Logger.Info(log.VerbosityStandard, "Selecting region")
	nodeIP, nodePort, nodePublicKey, err := provider.selectRegion(regionData, dnsServer)
	if err != nil {
		return
	}

	provider.Logger.Info(log.VerbosityStandard, "Registering client with provider")
	tunnelIP, tunnelIPCIDR, err := provider.retrieveClientTunnelIP(transportPublicKey, dnsServer)
	if err != nil {
		return
	}

	tunnel = global.TunnelInfo{
		LocalIP:         tunnelIP,
		LocalIPCIDR:     tunnelIPCIDR,
		RemoteIP:        nodeIP,
		RemotePort:      nodePort,
		RemotePublicKey: nodePublicKey,
	}

	if provider.ExternalConfig.KeyPropagationTime > 0 {
		provider.Logger.Info(log.VerbosityStandard, "Waiting %d seconds for public Key to propagate to provider",
			provider.ExternalConfig.KeyPropagationTime)
		time.Sleep(time.Duration(provider.ExternalConfig.KeyPropagationTime) * time.Second)
	}
	return
}

// Conducts defined test to check health of transport connection for this provider
func (provider *Config) HealthCheck() (err error) {
	if provider.ExternalConfig.Checks.Address == "" || provider.ExternalConfig.Checks.Port == "" {
		return
	}

	provider.Logger.Info(log.VerbosityStandard, "Testing tunnel connection")

	testConnectAddress := net.JoinHostPort(provider.ExternalConfig.Checks.Address, provider.ExternalConfig.Checks.Port)
	testTimeout := time.Duration(provider.ExternalConfig.Checks.Timeout) * time.Second
	testConnection, err := net.DialTimeout("tcp", testConnectAddress, testTimeout)
	if err != nil {
		err = fmt.Errorf("failed to reach internet through tunnel: %w", err)
		return
	}
	testConnection.Close()
	provider.Logger.Success(log.VerbosityStandard, "Tunnel is Active")
	return
}
