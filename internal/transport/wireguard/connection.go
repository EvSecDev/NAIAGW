package wireguard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Activates wireguard interface
func (cfg *Config) Up() (err error) {
	cmd := exec.Command("wg-quick", "up", cfg.Interface)
	output, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("wg up failed: %s: %w", string(output), err)
		return
	}
	return
}

// Deactivates wireguard interface and removes configuration file if present
func (cfg *Config) Down() (err error) {
	cmd := exec.Command("wg-quick", "down", cfg.Interface)
	output, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("wg down failed: %s: %w", string(output), err)
		return
	}

	confPath := filepath.Join(DefaultConfigDir, cfg.Interface+".conf")
	_, err = os.Stat(confPath)
	if err != nil && !os.IsNotExist(err) {
		return
	}
	if err == nil {
		err = os.Remove(confPath)
		if err != nil {
			return
		}
	}
	err = nil

	return
}

// Checks if wireguard interface is active
func (cfg *Config) IsUp() (up bool, err error) {
	cmd := exec.Command("wg", "show", cfg.Interface)
	err = cmd.Run()
	if err != nil {
		up = false
		return
	}
	up = true
	return
}

// Retrieves current interface status information
func (cfg *Config) ShowStatus() (status string, err error) {
	cmd := exec.Command("wg", "show", cfg.Interface)
	output, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("wg show failed: %s: %w", string(output), err)
		return
	}
	status = string(output)
	return
}
