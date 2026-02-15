package wireguard

// Creates new wireguard VPN transport handler.
func New(intfName string,
	privateKey string,
	localTunnelIP string,
	mtu int,
	serverIP string,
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
			Endpoint:   serverIP,
			PublicKey:  serverPublicKey,
			KeepAlive:  keepAlive,
			AllowedIPs: allowedIPs,
		},
	}
	return
}
