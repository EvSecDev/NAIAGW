package providers

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/log"
	"naiagw/internal/registry"
	"strings"
)

// Loads provider specific CLI
func ProviderCLI(logger *log.Logger, cfg *config.Config, args []string) (err error) {
	if len(args) == 0 {
		err = fmt.Errorf("no provider name specified")
		return
	}

	name := strings.ToLower(args[0])

	var configPath string
	for _, providerConf := range cfg.VPN.Providers {
		if strings.ToLower(providerConf.Name) == name {
			configPath = providerConf.Config
		}
	}
	if configPath == "" {
		err = fmt.Errorf("failed to find provider %q in configuration file", name)
		return
	}

	provider, err := registry.LoadProvider(name, logger, configPath)
	if err != nil {
		err = fmt.Errorf("failed to load provider: %w", err)
		return
	}

	err = provider.CLI(args[1:])
	return
}
