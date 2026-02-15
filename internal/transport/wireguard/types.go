package wireguard

import "naiagw/internal/log"

type Config struct {
	Logger     *log.Logger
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
