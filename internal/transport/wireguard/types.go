package wireguard

import "naiagw/internal/log"

// Internal configuration
type Config struct {
	Logger         *log.Logger
	ExternalConfig Definition
	Address        string
	Peer           PeerConfig
}

type PeerConfig struct {
	Endpoint   string
	PublicKey  string
	KeepAlive  int
	AllowedIPs []string
}

// External (supplied) configuration
type Definition struct {
	InterfaceName   string          `json:"interface"`
	ConfigDirectory string          `json:"config_dir"`
	PeerAllowedIPs  []string        `json:"allowed_ips"`
	MTU             int             `json:"mtu"`
	KeepAlive       int             `json:"keepalive"`
	Secrets         IdentitySecrets `json:"secrets"`
}

type IdentitySecrets struct {
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
}
