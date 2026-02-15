package config

import (
	"fmt"
	"naiagw/internal/parsing"
	"os"
	"path/filepath"
)

// Writes/Overwrites Wireguard configuration file with specified parameters.
func Write(confDir string, interfaceName string, tunnelClientIP string, privateKey string, MTU int, endpoint string, endpointPubKey string, keepAlive int) (err error) {
	// Config name based on interface name
	confPath := filepath.Join(confDir, interfaceName+".conf")

	if !parsing.IsBase64(privateKey) {
		err = fmt.Errorf("supplied private key is not valid")
		return
	}

	_, err = os.Stat(confPath)
	var confFile *os.File
	if os.IsNotExist(err) {
		confFile, err = os.Create(confPath)
		if err != nil {
			err = fmt.Errorf("failed to create config: %w", err)
			return
		}
	} else {
		confFile, err = os.OpenFile(confPath, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0600)
		if err != nil {
			err = fmt.Errorf("failed to open config: %w", err)
			return
		}
	}

	// Add endpoint info to config
	vpnConf := fmt.Sprintf(`[Interface]
Address = %s
PrivateKey = %s
MTU = %d
[Peer]
Endpoint = %s
PublicKey = %s
PersistentKeepalive = %d
AllowedIPs = 0.0.0.0/0 
`, tunnelClientIP, privateKey, MTU, endpoint, endpointPubKey, keepAlive)

	_, err = confFile.WriteString(vpnConf)
	if err != nil {
		err = fmt.Errorf("failed to write to config: %w", err)
		return
	}

	return
}
