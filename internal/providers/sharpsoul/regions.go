package sharpsoul

import (
	"encoding/json"
	"fmt"
	"naiagw/internal/crypto"
	"naiagw/internal/network"
	"naiagw/internal/parsing"
	"net"
	"slices"
)

// Applies user chosen region filters to provider region list
func (provider *Config) selectRegion(regionData []byte, dnsServer string) (address net.IP, port int, publicKey string, err error) {
	// Unmarshal received json region list
	var regionList RegionsAPI
	err = json.Unmarshal(regionData, &regionList)
	if err != nil {
		err = fmt.Errorf("failed to unmarshal json region list: %w", err)
		return
	}

	regionChoice := provider.ExternalConfig.Region

	// Helper to check if a choice is restricted or "wildcard" (empty)
	isAllowed := func(allowedList []string, name string) (match bool) {
		match = len(allowedList) == 0 || slices.Contains(allowedList, name)
		return
	}

	type inCandidate struct {
		hostname string
		ipv4     string
		// Does not support ipv6
	}
	type outCandidate struct {
		port      int
		publicKey string
	}
	var inPool []inCandidate
	var outPool []outCandidate

	// Filter raw region list down to chosen country/city filters
	for _, wg := range regionList.Wireguard {
		// Match and record in region choice
		if isAllowed(regionChoice.InCountries, wg.Country) && isAllowed(regionChoice.InCities, wg.City) {
			for _, host := range wg.Hosts {
				inPool = append(inPool, inCandidate{
					hostname: host.Hostname,
					ipv4:     host.Host,
				})
			}
		}

		// Match and record out region choice
		if isAllowed(regionChoice.OutCountries, wg.Country) && isAllowed(regionChoice.OutCities, wg.City) {
			for _, host := range wg.Hosts {
				outPool = append(outPool, outCandidate{
					port:      host.MultihopPort,
					publicKey: host.PublicKey,
				})
			}
		}
	}

	if len(inPool) == 0 || len(outPool) == 0 {
		err = fmt.Errorf("no host connection info found for requested region criteria")
		return
	}

	inIdx, err := crypto.RandomInteger(len(inPool))
	if err != nil {
		return
	}
	inRelay := inPool[inIdx]

	outIdx, err := crypto.RandomInteger(len(outPool))
	if err != nil {
		return
	}
	outRelay := outPool[outIdx]

	// Ensure retrieved host data is present and valid
	if inRelay.hostname == "" && inRelay.ipv4 == "" {
		err = fmt.Errorf("inbound relay has no address")
		return
	}
	if outRelay.port == 0 {
		err = fmt.Errorf("outbound relay has no port")
		return
	}
	if outRelay.publicKey == "" {
		err = fmt.Errorf("outbound relay has no public key")
		return
	}
	ip, err := resolveRelayAddress(inRelay.hostname, inRelay.ipv4, dnsServer)
	if err != nil {
		err = fmt.Errorf("inbound relay has no valid address")
		return
	}
	if !parsing.IsBase64(outRelay.publicKey) {
		err = fmt.Errorf("outbound public key is invalid")
		return
	}

	// SharpSoul multi-hop uses the outbound server's port+pubkey to route traffic (through inbound to the outbound server) arriving at the inbound server's address
	address = ip
	port = outRelay.port
	publicKey = outRelay.publicKey
	return
}

func resolveRelayAddress(hostname, ip4, dnsServer string) (ip net.IP, err error) {
	ip = net.ParseIP(ip4)
	if ip != nil {
		return
	}

	// Both stored IPs failed - fallback to DNS
	ipv4, ipv6, err := network.LookupWithDNSServer(hostname, dnsServer)
	if err != nil {
		return nil, fmt.Errorf("failed DNS lookup for %s: %w", hostname, err)
	}
	if ipv4 != nil {
		return
	}
	if ipv6 != nil {
		return
	}

	err = fmt.Errorf("address is not a valid IP (no IPv4 or IPv6 found)")
	return
}
