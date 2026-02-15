package tunnel

import (
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/http"
	"naiagw/internal/network"
	"os/exec"
	"strings"
)

// Prints current system network interface status and wireguard status
func PrintStatus(VPNConf config.VPNSettings) (err error) {
	interfaceNode1Exists, err := network.CheckInterfacePresence(VPNConf.FirstHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to check existing first node network interfaces: %w", err)
		return
	}
	interfaceNode2Exists, err := network.CheckInterfacePresence(VPNConf.SecondHop.Interface)
	if err != nil {
		err = fmt.Errorf("failed to check existing second node network interfaces: %w", err)
		return
	}

	if !interfaceNode1Exists && !interfaceNode2Exists {
		fmt.Printf("%sNo VPN Interfaces are currently active\n", global.ErrPrefix)
		return
	}

	// Print interface information
	if interfaceNode1Exists {
		// Network interface info
		cmd := exec.Command("ip", "a", "show", VPNConf.FirstHop.Interface)

		var interfaceInfo []byte
		interfaceInfo, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to get interface information: %w", err)
			return
		}

		// Wireguard stats
		cmd = exec.Command("wg", "show", VPNConf.FirstHop.Interface)

		var wgInfo []byte
		wgInfo, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to get wireguard information: %w", err)
			return
		}

		fmt.Printf("%s\n%s", string(interfaceInfo), string(wgInfo))
	}
	fmt.Println()
	if interfaceNode2Exists {
		// Network interface info
		cmd := exec.Command("ip", "a", "show", VPNConf.SecondHop.Interface)

		var interfaceInfo []byte
		interfaceInfo, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to get interface information: %w", err)
			return
		}

		// Wireguard stats
		cmd = exec.Command("wg", "show", VPNConf.SecondHop.Interface)

		var wgInfo []byte
		wgInfo, err = cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("failed to get wireguard information: %w", err)
			return
		}

		fmt.Printf("%s\n%s", string(interfaceInfo), string(wgInfo))
	}
	return
}

// Retrieves public IP and prints
func PrintExitIP(settings config.VPNSettings) (err error) {
	var publicIPBytes []byte
	publicIPBytes, err = http.GET(settings.PubIPQueryEndpoint, settings.InternetDNSServer)
	if err != nil {
		err = fmt.Errorf("failed to get public ip: %w", err)
		return
	}
	publicIP := string(publicIPBytes)
	if !strings.HasSuffix(publicIP, "\n") {
		publicIP = publicIP + "\n"
	}
	fmt.Printf("Public IP: %s", publicIP)
	return
}
