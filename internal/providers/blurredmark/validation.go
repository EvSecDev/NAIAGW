package blurredmark

import "fmt"

func (extConf *Definition) validate() (err error) {
	var missingFields []string
	type rule struct {
		name string
		fail bool
	}

	// Minimum required fields
	rules := []rule{
		{"server_list_api", extConf.ServerListAPI == ""},
		{"add_key_api", extConf.AddKeyAPI == ""},
		{"region_cache_file", extConf.RegionCacheFile == ""},
		{"account_id", extConf.Secrets.AccountID == ""},
		{"health check address", extConf.Checks.Address == ""},
		{"health check tcp_port", extConf.Checks.Port == ""},
		{"health check timeout", extConf.Checks.Timeout == 0},
	}
	for _, r := range rules {
		if r.fail {
			missingFields = append(missingFields, r.name)
		}
	}
	if len(missingFields) > 0 {
		err = fmt.Errorf("missing required fields (cannot be empty): %q", missingFields)
	}

	return
}
