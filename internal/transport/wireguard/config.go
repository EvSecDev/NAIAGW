package wireguard

import (
	"bufio"
	"bytes"
	"fmt"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/network"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Writes/Overwrites Wireguard configuration file with specified peer parameters.
func (transport *Config) Configure(tunnel global.TunnelInfo) (err error) {
	// Config name based on interface name
	confPath := filepath.Join(transport.ExternalConfig.ConfigDirectory,
		transport.ExternalConfig.InterfaceName+ConfigFileExtension)

	if transport.ExternalConfig.MTU == 0 {
		transport.ExternalConfig.MTU, err = network.FindMTU(transport.Peer.Endpoint)
		if err != nil {
			err = fmt.Errorf("MTU was zero, and attempt to find MTU failed: %w", err)
			return
		}
	}

	// Wireguard requires cidr for local address
	transport.Address = tunnel.LocalIP.String() + tunnel.LocalIPCIDR

	// Always in format of endpoint (host:port)
	transport.Peer.Endpoint = net.JoinHostPort(tunnel.RemoteIP.String(), strconv.Itoa(tunnel.RemotePort))
	transport.Peer.PublicKey = tunnel.RemotePublicKey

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

	transport.Logger.Info(log.VerbosityStandard, "Writing configuration file at %q", confPath)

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
		transport.Address,
		transport.ExternalConfig.Secrets.PrivateKey,
		transport.ExternalConfig.MTU,
		transport.Peer.Endpoint,
		transport.Peer.PublicKey,
		transport.Peer.KeepAlive,
		joinAllowed(transport.Peer.AllowedIPs),
	)

	_, err = confFile.WriteString(confFileContents)
	if err != nil {
		err = fmt.Errorf("failed to write to config: %w", err)
		return
	}

	return
}

// Helper to retrieve key from generic transport type
func (transport *Config) GetPublicKey() (key string) {
	key = transport.ExternalConfig.Secrets.PublicKey
	return
}

// Helper to retrieve interface from generic transport type
func (transport *Config) GetInterfaceName() (intf string) {
	intf = transport.ExternalConfig.InterfaceName
	return
}

// Retrieves the IP address of the local tunnel interface from the config file
func (transport *Config) GetLocalTunnelIP() (ip net.IP, err error) {
	confPath := filepath.Join(transport.ExternalConfig.ConfigDirectory,
		transport.ExternalConfig.InterfaceName+ConfigFileExtension)

	confContents, err := os.ReadFile(confPath)
	if err != nil && !os.IsNotExist(err) {
		return
	} else if err != nil && os.IsNotExist(err) {
		err = fmt.Errorf("cannot get local address in config '%s': %w", confPath, os.ErrNotExist)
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

		ip, _, err = net.ParseCIDR(value)
		return
	}

	return
}

// Retrieves the public IP address of the remote server (entrance address) from the config file
func (transport *Config) GetServerPublicIP() (ip net.IP, err error) {
	confPath := filepath.Join(transport.ExternalConfig.ConfigDirectory,
		transport.ExternalConfig.InterfaceName+ConfigFileExtension)

	confContents, err := os.ReadFile(confPath)
	if err != nil && !os.IsNotExist(err) {
		return
	} else if err != nil && os.IsNotExist(err) {
		err = fmt.Errorf("cannot get remote address in config '%s': %w", confPath, os.ErrNotExist)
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

		var address string
		address, _, err = net.SplitHostPort(value)
		if err != nil {
			err = fmt.Errorf("invalid endpoint: %q: %w", value, err)
			return
		}

		ip = net.ParseIP(address)
		if ip == nil {
			err = fmt.Errorf("invalid address found in config: %q", address)
		}
		return
	}

	return
}

func joinAllowed(ips []string) (ipList string) {
	if len(ips) == 0 {
		ipList = DefaultAllowedIPs
	} else {
		ipList = strings.Join(ips, ", ")
	}
	return
}
