package sharpsoul

// Struct for 1st hop region API
type RegionsAPI struct {
	Wireguard []struct {
		Gateway     string  `json:"gateway,omitempty"`
		CountryCode string  `json:"country_code,omitempty"`
		Country     string  `json:"country,omitempty"`
		City        string  `json:"city,omitempty"`
		Latitude    float64 `json:"latitude,omitempty"`
		Longitude   float64 `json:"longitude,omitempty"`
		Isp         string  `json:"isp,omitempty"`
		Hosts       []struct {
			Hostname  string `json:"hostname,omitempty"`
			Host      string `json:"host,omitempty"`
			PublicKey string `json:"public_key,omitempty"`
			LocalIP   string `json:"local_ip,omitempty"`
			Ipv6      struct {
				LocalIP string `json:"local_ip,omitempty"`
			} `json:"ipv6,omitempty"`
			MultihopPort int `json:"multihop_port,omitempty"`
		} `json:"hosts,omitempty"`
	} `json:"wireguard,omitempty"`
	Openvpn []struct {
		Gateway     string   `json:"gateway,omitempty"`
		CountryCode string   `json:"country_code,omitempty"`
		Country     string   `json:"country,omitempty"`
		City        string   `json:"city,omitempty"`
		Latitude    float64  `json:"latitude,omitempty"`
		Longitude   float64  `json:"longitude,omitempty"`
		Isp         string   `json:"isp,omitempty"`
		IPAddresses []string `json:"ip_addresses,omitempty"`
	} `json:"openvpn,omitempty"`
	Config struct {
		Antitracker struct {
			Default struct {
				IP         string `json:"ip,omitempty"`
				MultihopIP string `json:"multihop-ip,omitempty"`
			} `json:"default,omitempty"`
			Hardcore struct {
				IP         string `json:"ip,omitempty"`
				MultihopIP string `json:"multihop-ip,omitempty"`
			} `json:"hardcore,omitempty"`
		} `json:"antitracker,omitempty"`
		API struct {
			Ips   []string `json:"ips,omitempty"`
			Ipv6S []string `json:"ipv6s,omitempty"`
		} `json:"api,omitempty"`
	} `json:"config,omitempty"`
}
