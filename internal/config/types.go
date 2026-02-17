package config

type Config struct {
	Local LocalSettings `json:"local"`
	VPN   VPNSettings   `json:"vpn"`
}

type LocalSettings struct {
	DefaultGW      string `json:"default_gw"`
	DefaultGWIntf  string `json:"default_gw_intf"`
	LocalDNSServer string `json:"dns_server"`
}

type VPNSettings struct {
	InternetDNSServer  string     `json:"internet_dns_server"`
	PubIPQueryEndpoint string     `json:"public_ip_query_server"`
	Providers          []Provider `json:"providers"`
}

type Provider struct {
	Name      string    `json:"name"`
	Config    string    `json:"config_path"`
	Transport Transport `json:"transport"`
}

type Transport struct {
	Name   string `json:"name"`
	Config string `json:"config_path"`
}
