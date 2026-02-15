package twohop

import (
	"fmt"
	"naiagw/internal/config"
	"net"
	"time"
)

// Conducts tests to verify connection is active
func VerifyActive(settings config.VPNSettings) (err error) {
	// Attempt to establish connection to vpn dns server on TCP port 853 through first hop to ensure tunnel is active
	testConnectAddress := settings.InternetDNSServer + ":" + "853"
	testTimeout := time.Duration(settings.ConnectTestTimeout) * time.Second
	testConnection, err := net.DialTimeout("tcp", testConnectAddress, testTimeout)
	if err != nil {
		err = fmt.Errorf("failed to reach internet through 1st hop tunnel: %w", err)
		return
	}
	testConnection.Close()
	return
}
