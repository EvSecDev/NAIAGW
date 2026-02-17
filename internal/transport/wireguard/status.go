package wireguard

import (
	"fmt"
	"os/exec"
)

// Prints human readable status for the configured transport
func (transport *Config) PrintStatus() (err error) {
	// Network interface info
	cmd := exec.Command("ip", "a", "show", transport.ExternalConfig.InterfaceName)

	var interfaceInfo []byte
	interfaceInfo, err = cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("failed to get interface information: %w", err)
		return
	}

	// Wireguard stats
	cmd = exec.Command("wg", "show", transport.ExternalConfig.InterfaceName)

	var wgInfo []byte
	wgInfo, err = cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("failed to get wireguard information: %w", err)
		return
	}

	fmt.Printf("%s\n%s", string(interfaceInfo), string(wgInfo))
	fmt.Println()
	return
}
