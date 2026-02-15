package parsing

import (
	"encoding/base64"
	"net"
	"net/url"
	"strconv"
)

// Matches if input is base64 format
func IsBase64(input string) (matches bool) {
	_, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		matches = false
	} else {
		matches = true
	}
	return
}

// Checks if URL is https
func IsHTTPSURL(input string) (matches bool) {
	u, err := url.Parse(input)
	if err != nil || u.Scheme != "https" {
		return
	}
	matches = true
	return
}

// Checks if input is IPv4 address
func IsIPv4(input string) (matches bool) {
	ip := net.ParseIP(input)
	if ip == nil {
		matches = false
		return
	}
	ipv4 := ip.To4()
	if ipv4 == nil {
		matches = false
		return
	}
	matches = true
	return
}

// Checks if input is IPv4 address
func IsPort(input string) (matches bool) {
	number, err := strconv.Atoi(input)
	if err != nil {
		matches = false
		return
	}

	if number > 65535 || number < 1 {
		matches = false
		return
	}

	matches = true
	return
}
