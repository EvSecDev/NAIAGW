package blurredmark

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

	testConnectAddress := settings.InternetDNSServer + ":" + "853"
	testTimeout := time.Duration(settings.ConnectTestTimeout) * time.Second
	testConnection, err := net.DialTimeout("tcp", testConnectAddress, testTimeout)
	if err != nil {
		err = fmt.Errorf("failed to reach internet through tunnel: %w", err)
		return
	}
	testConnection.Close()
	logger.Success(log.VerbosityStandard, "Tunnel is Active")
	return
}
