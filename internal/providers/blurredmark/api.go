package blurredmark

import (
	"context"
	"fmt"
	"io"
	httpInt "naiagw/internal/http"
	"naiagw/internal/network"
	"naiagw/internal/parsing"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// BLURREDMARK Regions API Response
type RegionsAPI struct {
	Countries []struct {
		Name   string `json:"name,omitempty"`
		Code   string `json:"code,omitempty"`
		Cities []struct {
			Name      string  `json:"name,omitempty"`
			Code      string  `json:"code,omitempty"`
			Latitude  float64 `json:"latitude,omitempty"`
			Longitude float64 `json:"longitude,omitempty"`
			Relays    []struct {
				Hostname     string `json:"hostname,omitempty"`
				Ipv4AddrIn   string `json:"ipv4_addr_in,omitempty"`
				Ipv6AddrIn   string `json:"ipv6_addr_in,omitempty"`
				PublicKey    string `json:"public_key,omitempty"`
				MultihopPort int    `json:"multihop_port,omitempty"`
			} `json:"relays,omitempty"`
		} `json:"cities,omitempty"`
	} `json:"countries,omitempty"`
}

// Gets raw region data from provider API
func (provider *Config) retrieveRegions(dnsServer string) (regionData []byte, err error) {
	regionData, err = httpInt.GET(provider.ExternalConfig.ServerListAPI, dnsServer)
	if err != nil {
		err = fmt.Errorf("failed to retrieve region data from API: %w", err)
		return
	}

	// Write copy of server list json to cache file
	err = os.WriteFile(provider.ExternalConfig.RegionCacheFile, regionData, 0600)
	if err != nil {
		err = fmt.Errorf("failed to cache region data: %w", err)
		return
	}
	return
}

// Uploads public key to provider and retrieves allocated private IP for tunnel entrance
func (provider *Config) retrieveClientTunnelIP(transportPublicKey, dnsServer string) (tunnelIP net.IP, tunnelIPCIDR string, err error) {
	// Ensure user supplied API is HTTPs
	if !parsing.IsHTTPSURL(provider.ExternalConfig.AddKeyAPI) {
		err = fmt.Errorf("supplied url is not valid")
		return
	}

	// Ensure user supplied key is valid
	if !parsing.IsBase64(transportPublicKey) {
		err = fmt.Errorf("supplied public key is not valid")
		return
	}

	// Create post with account and public key
	postData := url.Values{}
	postData.Set("account", provider.ExternalConfig.Secrets.AccountID)
	postData.Set("pubkey", transportPublicKey)

	// Add port to DNS ip if not present
	if !strings.Contains(dnsServer, ":53") {
		dnsServer = dnsServer + ":53"
	}

	// Create a custom DNS resolver using caller specified dns IP
	customResolver := &net.Resolver{
		PreferGo: true, // Use Go's DNS resolver
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			return net.Dial(network, dnsServer)
		},
	}

	// Create a custom HTTP transport that uses the custom resolver
	customTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Resolver: customResolver,
			Timeout:  30 * time.Second,
		}).DialContext,
	}

	// Create an HTTP client with the custom transport
	client := &http.Client{
		Transport: customTransport,
	}

	// Send the POST request with account id and pubkey
	response, err := client.PostForm(provider.ExternalConfig.AddKeyAPI, postData)
	if err != nil {
		err = fmt.Errorf("failed to send POST request: %v", err)
		return
	}
	defer response.Body.Close()

	// Read the API response body
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		err = fmt.Errorf("failed reading response: %v", err)
		return
	}

	// Retrieve IP from api response
	apiResponse := string(responseBody)
	apiResponseIPs := parsing.ExtractAllIPv4(apiResponse)

	// validate IP
	if len(apiResponseIPs) == 0 {
		err = fmt.Errorf("did not receive client tunnel IP from API")
		return
	}

	tunnelIP, tunnelIPCIDR, err = network.ParseIPorCIDR(apiResponseIPs[0])
	if err != nil {
		return
	}
	return
}
