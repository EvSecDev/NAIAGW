package config

// Main JSON config
type Config struct {
	Local       LocalSettings `json:"local"`
	VPN         VPNSettings   `json:"vpn"`
	SecretsPath string        `json:"secrets_Config"`
}

type LocalSettings struct {
	DefaultGW     string `json:"default_GW"`
	DefaultGWIntf string `json:"default_GW_Intf"`
	DNSServer     string `json:"DNS_Server"`
}

type VPNSettings struct {
	InternetDNSServer  string      `json:"internet_DNS_Server"`
	PubIPQueryEndpoint string      `json:"publicIP_query_server"`
	KeyPropagationTime  int         `json:"key_propagation_seconds"`
	ConnectTestTimeout int         `json:"connection_test_timeout_seconds"`
	ConfigDirectory    string      `json:"config_Dir"`
	FirstHop           HopSettings `json:"1st_Hop"`
	SecondHop          HopSettings `json:"2nd_Hop"`
}

type HopSettings struct {
	Interface       string `json:"interface"`
	MTU             int    `json:"tunnel_mtu"`
	KeepAlive       int    `json:"tunnel_keepalive_seconds"`
	RegionCacheFile string `json:"region_cache_file"`
}

// Secrets Config
type SecretConfig struct {
	FirstHop  SecretHopSettings `json:"1stHop"`
	SecondHop SecretHopSettings `json:"2ndHop"`
}

type SecretHopSettings struct {
	ServerListAPI string  `json:"server_List_API"`
	AddKeyAPI     string  `json:"add_Key_API"`
	Region        Region  `json:"region_Choices"`
	ID            Secrets `json:"identification"`
}

type Region struct {
	InCountry  string `json:"in_country"`
	InCity     string `json:"in_city"`
	OutCountry string `json:"out_country"`
	OutCity    string `json:"out_city"`
}

type Secrets struct {
	AccountID  string `json:"account_ID"`
	TunnelIP   string `json:"tunnel_IP,omitempty"`
	PrivateKey string `json:"private_Key"`
	PublicKey  string `json:"public_Key"`
}
