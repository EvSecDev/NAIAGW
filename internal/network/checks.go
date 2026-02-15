package network

import (
	"net"
)

// Checks if a network interface is present on the local system
func CheckInterfacePresence(interfaceName string) (interfaceExists bool, err error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return
	}

	for _, iface := range interfaces {
		if iface.Name == interfaceName {
			interfaceExists = true
			return
		}
	}

	// Not found
	return
}
