package wireguard

import "naiagw/internal/log"

// Creates new wireguard VPN transport handler.
func New(baseLogger *log.Logger,
	intfName string,
	privateKey string,
	localTunnelIP string,
	mtu int,
	serverIPPort string,
	serverPublicKey string,
	keepAlive int,
	allowedIPs []string,
) (cfg *Config) {
	logger := baseLogger.NewChild(log.NStransport, log.NSwireguard)
	cfg = &Config{
		Logger:     logger,
		Interface:  intfName,
		PrivateKey: privateKey,
		Address:    localTunnelIP,
		MTU:        mtu,
		Peer: PeerConfig{
			Endpoint:   serverIPPort,
			PublicKey:  serverPublicKey,
			KeepAlive:  keepAlive,
			AllowedIPs: allowedIPs,
		},
	}
	return
}
