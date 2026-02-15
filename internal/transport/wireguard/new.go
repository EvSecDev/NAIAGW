package wireguard

// Creates new wireguard VPN transport handler.
func New(intfName string,
	privateKey string,
	localTunnelIP string,
	mtu int,
	serverIPPort string,
	serverPublicKey string,
	keepAlive int,
	allowedIPs []string,
) (cfg *Config) {
	cfg = &Config{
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
