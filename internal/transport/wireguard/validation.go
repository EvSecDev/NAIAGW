package wireguard

import (
	"fmt"
	"naiagw/internal/parsing"
)

// Checks external configuration file for invalid or missing values
func (extConf *Definition) validate() (err error) {
	var missingFields []string
	type rule struct {
		name string
		fail bool
	}

	// Minimum required fields
	rules := []rule{
		{"config_dir", extConf.ConfigDirectory == ""},
		{"interface", extConf.InterfaceName == ""},
		{"private_key", extConf.Secrets.PrivateKey == ""},
		{"public_key", extConf.Secrets.PublicKey == ""},
	}
	for _, r := range rules {
		if r.fail {
			missingFields = append(missingFields, r.name)
		}
	}
	if len(missingFields) > 0 {
		err = fmt.Errorf("missing required fields (cannot be empty): %q", missingFields)
	}

	// Ensure base64
	if !parsing.IsBase64(extConf.Secrets.PrivateKey) {
		err = fmt.Errorf("supplied private key is not valid base64")
		return
	}
	if !parsing.IsBase64(extConf.Secrets.PublicKey) {
		err = fmt.Errorf("supplied public key is not valid base64")
		return
	}

	// Wireguard key length check
	if len(extConf.Secrets.PrivateKey) != KeyLength {
		err = fmt.Errorf("invalid key length %d: supplied private key must be %d characters long",
			len(extConf.Secrets.PrivateKey), KeyLength)
		return
	}
	if len(extConf.Secrets.PublicKey) != KeyLength {
		err = fmt.Errorf("invalid key length %d: supplied public key must be %d characters long",
			len(extConf.Secrets.PublicKey), KeyLength)
		return
	}

	return
}
