package wireguard

import (
	"encoding/json"
	"fmt"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/registry"
	"os"
	"os/exec"
)

// Register this specific transport by name (referenced in main config)
func init() {
	registry.RegisterTransport(Name, func(logger *log.Logger, configPath string) (transport global.Transport, err error) {
		return New(logger, configPath)
	})
	registry.RegisterTransportDetails(Name, PrintDetails)
}

// Creates new wireguard VPN transport handler.
func New(baseLogger *log.Logger, configPath string) (transport *Config, err error) {
	logger := baseLogger.NewChild(log.NStransport, log.NSwireguard)

	// Required commands for this transport
	requiredCommands := []string{"wg", "wg-quick"}
	var missingCommands []string
	for _, requiredCommand := range requiredCommands {
		_, err := exec.LookPath(requiredCommand)
		if err != nil {
			missingCommands = append(missingCommands, requiredCommand)
		}
	}
	if len(missingCommands) > 0 {
		err = fmt.Errorf("missing required system commands: %q", missingCommands)
		return
	}

	conf, err := os.ReadFile(configPath)
	if err != nil {
		err = fmt.Errorf("failed to read transport config: %w", err)
		return
	}

	var def Definition
	err = json.Unmarshal(conf, &def)
	if err != nil {
		err = fmt.Errorf("failed to parse transport config: %w", err)
		return
	}

	err = def.validate()
	if err != nil {
		err = fmt.Errorf("invalid transport config: %w", err)
		return
	}

	transport = &Config{
		Logger:         logger,
		ExternalConfig: def,
	}
	if len(def.PeerAllowedIPs) > 0 {
		transport.Peer.AllowedIPs = append(transport.Peer.AllowedIPs, def.PeerAllowedIPs...)
	}

	return
}
