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
		{"InternetDNSServer", cfg.VPN.InternetDNSServer == ""},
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

	if len(cfg.VPN.Providers) == 0 {
		err = fmt.Errorf("no providers specified, nothing to do")
		return
	}

	for index, provider := range cfg.VPN.Providers {
		if provider.Name == "" {
			err = fmt.Errorf("provider at position %d is missing provider name", index)
			return
		}
		if provider.Transport.Name == "" {
			err = fmt.Errorf("provider %q is missing it's transport name", provider.Name)
			return
		}
		if provider.Transport.Config == "" {
			err = fmt.Errorf("provider %q must have exactly one transport", provider.Name)
			return
		}
	}
	return
}
