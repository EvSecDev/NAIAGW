package wireguard

type Config struct {
	Interface  string
	PrivateKey string
	Address    string
	MTU        int
	Peer       PeerConfig
}

type PeerConfig struct {
	Endpoint   string
	PublicKey  string
	KeepAlive  int
	AllowedIPs []string
}
