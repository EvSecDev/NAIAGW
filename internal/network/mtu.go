package network

import (
	"net"
	"strings"
)

// Determines the MTU based on the destination address
func FindMTU(destination string) (mtu int, err error) {
	var destinationIP string
	host, _, err := net.SplitHostPort(destination)
	if err != nil {
		// If it's not in host:port format, assume it's just a host or IP
		destinationIP = destination
		err = nil
	} else {
		destinationIP = host
	}

	// Default to ethernet standard MTU if no other MTU is found
	const defaultMTU int = 1500

	// If destination is loopback, will get the MTU of a loopback interface
	var destIsLoopback bool
	if strings.HasPrefix(destinationIP, "127.") || destinationIP == "[::1]" {
		destIsLoopback = true
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return
	}

	// Retrieve interface MTUs
	var commonMTU int
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 && destIsLoopback {
			// Don't attempt to find common when requested destination is loopback
			break
		} else if iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		// Identify all identical MTUs
		if commonMTU == 0 {
			commonMTU = iface.MTU
		} else if commonMTU != iface.MTU {
			// MTUs are not the same across non-loopback interfaces
			commonMTU = 0
			break
		}
	}

	// Determine MTU by route table if we couldn't find a common one
	if commonMTU == 0 {
		var iface *net.Interface
		iface, err = getInterfaceForDestination(destinationIP)
		if err != nil {
			// No route found - fail early
			return
		}
		mtu = iface.MTU
	} else {
		// All non-loopback interfaces have the same MTU
		mtu = commonMTU
	}

	// Safety check - assign default
	if mtu <= 0 {
		mtu = defaultMTU
	}
	return
}
