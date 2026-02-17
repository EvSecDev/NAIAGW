package wireguard

import (
	"fmt"
	"naiagw/internal/log"
	"os"
	"os/exec"
	"path/filepath"
)

// Activates wireguard interface
func (transport *Config) Up() (err error) {
	transport.Logger.Info(log.VerbosityStandard, "Activating interface %q", transport.ExternalConfig.InterfaceName)

	cmd := exec.Command("wg-quick", "up", transport.ExternalConfig.InterfaceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("wg up failed: %s: %w", string(out), err)
		return
	}

	transport.Logger.Success(log.VerbosityStandard, "Activated interface %q", transport.ExternalConfig.InterfaceName)
	return
}

// Deactivates wireguard interface if present and removes configuration file if present
func (transport *Config) Down() (err error) {
	up := transport.IsUp()
	if up {
		transport.Logger.Info(log.VerbosityStandard, "Deactivating interface %q", transport.ExternalConfig.InterfaceName)

		cmd := exec.Command("wg-quick", "down", transport.ExternalConfig.InterfaceName)
		var out []byte
		out, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("wg down failed: %s: %w", string(out), err)
			return
		}

		transport.Logger.Success(log.VerbosityStandard, "Deactivated interface %q", transport.ExternalConfig.InterfaceName)
	}

	confPath := filepath.Join(transport.ExternalConfig.ConfigDirectory,
		transport.ExternalConfig.InterfaceName+ConfigFileExtension)
	_, err = os.Stat(confPath)
	if err != nil && !os.IsNotExist(err) {
		err = fmt.Errorf("failed to check existence of %q: %w", confPath, err)
		return
	}
	if err == nil {
		transport.Logger.Info(log.VerbosityStandard, "Removing config %q", confPath)
		err = os.Remove(confPath)
		if err != nil {
			err = fmt.Errorf("failed to remove %q: %w", confPath, err)
			return
		}
	}
	err = nil

	return
}

// Checks if wireguard interface is active
func (transport *Config) IsUp() (up bool) {
	cmd := exec.Command("wg", "show", transport.ExternalConfig.InterfaceName)
	err := cmd.Run()
	if err != nil {
		up = false
		return
	}
	up = true
	return
}

// Retrieves current interface status information
func (transport *Config) ShowStatus() (status string, err error) {
	cmd := exec.Command("wg", "show", transport.ExternalConfig.InterfaceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("wg show failed: %s: %w", string(out), err)
		return
	}
	status = string(out)
	return
}
