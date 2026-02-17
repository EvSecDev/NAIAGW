package blurredmark

import (
	"encoding/json"
	"fmt"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/registry"
	"os"
	"strings"
)

// Register this specific provider by name (referenced in main config)
func init() {
	registry.RegisterProvider(strings.ToLower(Name), func(logger *log.Logger, configPath string) (provider global.Provider, err error) {
		return New(logger, configPath)
	})
	registry.RegisterProviderDetails(Name, PrintDetails)
}

// Creates new provider from given config file
func New(baseLogger *log.Logger, configPath string) (provider *Config, err error) {
	logger := baseLogger.NewChild(log.NSprovider, log.NSpBlrMrk)

	conf, err := os.ReadFile(configPath)
	if err != nil {
		err = fmt.Errorf("failed to read providers config: %w", err)
		return
	}

	var def Definition
	err = json.Unmarshal(conf, &def)
	if err != nil {
		err = fmt.Errorf("failed to parse provider config %q: %w", configPath, err)
		return
	}

	err = def.validate()
	if err != nil {
		err = fmt.Errorf("invalid provider config: %w", err)
		return
	}

	provider = &Config{
		Logger:         logger,
		ExternalConfig: def,
	}
	return
}
