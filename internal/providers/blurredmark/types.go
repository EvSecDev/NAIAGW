package blurredmark

// Struct for 2nd hop region API
type RegionsAPI struct {
	Countries []struct {
		Name   string `json:"name,omitempty"`
		Code   string `json:"code,omitempty"`
		Cities []struct {
			Name      string  `json:"name,omitempty"`
			Code      string  `json:"code,omitempty"`
			Latitude  float64 `json:"latitude,omitempty"`
			Longitude float64 `json:"longitude,omitempty"`
			Relays    []struct {
				Hostname     string `json:"hostname,omitempty"`
				Ipv4AddrIn   string `json:"ipv4_addr_in,omitempty"`
				Ipv6AddrIn   string `json:"ipv6_addr_in,omitempty"`
				PublicKey    string `json:"public_key,omitempty"`
				MultihopPort int    `json:"multihop_port,omitempty"`
			} `json:"relays,omitempty"`
		} `json:"cities,omitempty"`
	} `json:"countries,omitempty"`
}
