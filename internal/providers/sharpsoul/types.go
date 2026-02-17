package sharpsoul

import "naiagw/internal/log"

// Internal configuration
type Config struct {
	Logger         *log.Logger
	ExternalConfig Definition
}

// External (supplied) configuration
type Definition struct {
	ServerListAPI      string          `json:"server_list_api"`
	AddKeyAPI          string          `json:"add_key_api"`
	KeyPropagationTime int             `json:"key_propagation_seconds"`
	Checks             HealthCheck     `json:"health_check"`
	Region             Region          `json:"region_choices"`
	RegionCacheFile    string          `json:"region_cache_file"`
	Secrets            IdentitySecrets `json:"secrets"`
}

type HealthCheck struct {
	Address string `json:"address"`
	Port    string `json:"tcp_port"`
	Timeout int    `json:"timeout_seconds"`
}

type Region struct {
	InCountries  []string `json:"in_countries"`
	InCities     []string `json:"in_cities"`
	OutCountries []string `json:"out_countries"`
	OutCities    []string `json:"out_cities"`
}

type IdentitySecrets struct {
	AccountID string `json:"account_id"`
	TunnelIP  string `json:"tunnel_ip"`
}
