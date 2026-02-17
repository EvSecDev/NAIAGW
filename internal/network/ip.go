package network

import (
	"fmt"
	"net"
	"strings"
)

// Standardizes an IP address with or without a cidr into distinct values
func ParseIPorCIDR(input string) (ip net.IP, cidr string, err error) {
	if !strings.Contains(input, "/") {
		parsedIP := net.ParseIP(input)
		if parsedIP == nil {
			err = fmt.Errorf("input is not an IP address")
			return
		}

		if parsedIP.To4() != nil {
			cidr = "/32"
		} else {
			cidr = "/128"
		}
		input = input + cidr
	} else {
		fields := strings.Split(input, "/")
		if len(fields) != 2 {
			err = fmt.Errorf("too many slashes in IP address")
			return
		}
		cidr = "/" + fields[1]
	}

	ip, _, err = net.ParseCIDR(input)
	return
}
