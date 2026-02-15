package config

import "fmt"

// Ensure cfg is not missing fields
func (cfg *Config) CheckForEmpty() (err error) {
	var missingFields []string
	type rule struct {
		name string
		fail bool
	}

	rules := []rule{
		{"DefaultGW", cfg.Local.DefaultGW == ""},
		{"DefaultGWIntf", cfg.Local.DefaultGWIntf == ""},
		{"DNSServer", cfg.Local.DNSServer == ""},
		{"SecretsPath", cfg.SecretsPath == ""},
		{"FirstHopcfgPath", cfg.VPN.ConfigDirectory == ""},
		{"FirstHopInterface", cfg.VPN.FirstHop.Interface == ""},
		{"InternetDNSServer", cfg.VPN.InternetDNSServer == ""},
		{"SecondHopInterface", cfg.VPN.SecondHop.Interface == ""},
		{"FirstHopMTU", cfg.VPN.FirstHop.MTU == 0 || cfg.VPN.FirstHop.MTU > 1500},
		{"SecondHopMTU", cfg.VPN.SecondHop.MTU == 0 || cfg.VPN.SecondHop.MTU > 1500},
		{"FirstHopKeepAlive", cfg.VPN.FirstHop.KeepAlive == 0},
		{"SecondHopKeepAlive", cfg.VPN.SecondHop.KeepAlive == 0},
		{"FirstHopRegionCacheFile", cfg.VPN.FirstHop.RegionCacheFile == ""},
		{"SecondHopRegionCacheFile", cfg.VPN.SecondHop.RegionCacheFile == ""},
		{"ConnectionTestTimeout", cfg.VPN.ConnectTestTimeout == 0},
		{"KeyPropagationTime", cfg.VPN.KeyPropagationTime == 0},
		{"PublicIPQueryEndpoint", cfg.VPN.PubIPQueryEndpoint == ""},
	}

	for _, r := range rules {
		if r.fail {
			missingFields = append(missingFields, r.name)
		}
	}

	if len(missingFields) > 0 {
		err = fmt.Errorf("missing required commands: %q", missingFields)
	}
	return
}
