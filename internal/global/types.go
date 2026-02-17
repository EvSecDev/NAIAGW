package global

import "net"

// Describes derived information required from the provider to set up the transport
type TunnelInfo struct {
	LocalIP         net.IP
	LocalIPCIDR     string
	RemoteIP        net.IP
	RemotePort      int
	RemotePublicKey string
}

type Provider interface {
	Setup(transportPublicKey, dnsServer string) (tunnel TunnelInfo, err error)
	HealthCheck() (err error)
	CLI(args []string) (err error)
}

type Transport interface {
	PrintStatus() (err error)
	GetLocalTunnelIP() (ip net.IP, err error)
	GetServerPublicIP() (ip net.IP, err error)
	Configure(tunnel TunnelInfo) (err error)
	Up() (err error)
	Down() (err error)
	IsUp() (up bool)
	ShowStatus() (status string, err error)
	GetPublicKey() (key string)
	GetInterfaceName() (intf string)
}
