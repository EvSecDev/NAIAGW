package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Loads, parses, and validates configuration file
func Load(path string) (cfg *Config, err error) {
	cfg = &Config{}

	// Read in main JSON config file
	jsonConfig, err := os.ReadFile(path)
	if err != nil {
		err = fmt.Errorf("failed to read config file: %w", err)
		return
	}
	if len(jsonConfig) == 0 {
		err = fmt.Errorf("config file %s is empty", path)
		return
	}
	err = json.Unmarshal(jsonConfig, cfg)
	if err != nil {
		err = fmt.Errorf("failed to parse config: %w", err)
		return
	}
	err = cfg.CheckForEmpty()
	if err != nil {
		err = fmt.Errorf("config missing fields: %w", err)
		return
	}
	return
}
