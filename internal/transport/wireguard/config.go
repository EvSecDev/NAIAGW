package wireguard

import (
	"bufio"
	"bytes"
	"fmt"
	"naiagw/internal/log"
	"naiagw/internal/network"
	"naiagw/internal/parsing"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// Writes/Overwrites Wireguard configuration file with specified parameters.
func (cfg *Config) Configure() (err error) {
	// Config name based on interface name
	confPath := filepath.Join(DefaultConfigDir, cfg.Interface+ConfigFileExtension)

	if !parsing.IsBase64(cfg.PrivateKey) {
		err = fmt.Errorf("supplied private key is not valid")
		return
	}
	if cfg.MTU == 0 {
		cfg.MTU, err = network.FindMTU(cfg.Peer.Endpoint)
		if err != nil {
			return
		}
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

	cfg.Logger.Info(log.VerbosityStandard, "Writing configuration file at %q", confPath)

	confFileContents := fmt.Sprintf(
		`[Interface]
Address = %s
PrivateKey = %s
MTU = %d
[Peer]
Endpoint = %s
PublicKey = %s
PersistentKeepalive = %d
AllowedIPs = %s
`,
		cfg.Address,
		cfg.PrivateKey,
		cfg.MTU,
		cfg.Peer.Endpoint,
		cfg.Peer.PublicKey,
		cfg.Peer.KeepAlive,
		joinAllowed(cfg.Peer.AllowedIPs),
	)

	_, err = confFile.WriteString(confFileContents)
	if err != nil {
		err = fmt.Errorf("failed to write to config: %w", err)
		return
	}

	return
}

// Retrieves the IP address of the local tunnel interface
func (cfg *Config) GetLocalTunnelIP() (address string, err error) {
	confPath := filepath.Join(DefaultConfigDir, cfg.Interface+ConfigFileExtension)

	confContents, err := os.ReadFile(confPath)
	if err != nil && !os.IsNotExist(err) {
		return
	} else if err != nil && os.IsNotExist(err) {
		err = fmt.Errorf("cannot get address because config does not exist at '%s'", confPath)
		return
	}

	reader := bytes.NewReader(confContents)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "Address") {
			continue
		}

		field := strings.Split(line, "=")
		if len(field) < 2 {
			err = fmt.Errorf("unable to find Address config option in file '%s'", confPath)
			return
		}
		value := strings.TrimSpace(field[1])

		ipCidr := strings.Split(value, "/")
		address = ipCidr[0]

		break
	}

	return
}

// Retrieves the public IP address of the remote server (entrance address)
func (cfg *Config) GetServerPublicIP() (address string, err error) {
	confPath := filepath.Join(DefaultConfigDir, cfg.Interface+ConfigFileExtension)

	confContents, err := os.ReadFile(confPath)
	if err != nil && !os.IsNotExist(err) {
		return
	} else if err != nil && os.IsNotExist(err) {
		err = fmt.Errorf("cannot get remote address because config does not exist at '%s'", confPath)
		return
	}

	reader := bytes.NewReader(confContents)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "Endpoint") {
			continue
		}

		field := strings.Split(line, "=")
		if len(field) < 2 {
			err = fmt.Errorf("unable to find peer Endpoint config option in file '%s'", confPath)
			return
		}
		value := strings.TrimSpace(field[1])

		address, _, err = net.SplitHostPort(value)
		if err != nil {
			err = fmt.Errorf("invalid endpoint: '%s': %w", value, err)
			return
		}

		break
	}

	return
}

func joinAllowed(ips []string) (ipList string) {
	if len(ips) == 0 {
		ipList = "0.0.0.0/0"
	} else {
		ipList = strings.Join(ips, ", ")
	}
	return
}
