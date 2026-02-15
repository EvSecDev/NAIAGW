package twohop

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/log"
	"net"
	"time"
)

// Conducts tests to verify connection is active
func HealthCheck(logger *log.Logger, settings config.VPNSettings) (err error) {
	logger.Info(log.VerbosityStandard, "Testing tunnel connection")

	// Attempt to establish connection to vpn dns server on TCP port 853 through first hop to ensure tunnel is active
	testConnectAddress := settings.InternetDNSServer + ":" + "853"
	testTimeout := time.Duration(settings.ConnectTestTimeout) * time.Second
	testConnection, err := net.DialTimeout("tcp", testConnectAddress, testTimeout)
	if err != nil {
		err = fmt.Errorf("failed to reach internet through 1st hop tunnel: %w", err)
		return
	}
	testConnection.Close()
	logger.Success(log.VerbosityStandard, "Tunnel is Active")
	return
}
