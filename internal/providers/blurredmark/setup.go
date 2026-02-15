package blurredmark

import (
	"context"
	"fmt"
	"io"
	"naiagw/internal/parsing"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Uploads public key to provider and retrieves allocated private IP for tunnel entrance
func RetrieveClientTunnelIP(urlAddr string, accountID string, publicKey string, dnsServer string) (clientTunnelIP string, err error) {
	// Ensure user supplied API is HTTPs
	if !parsing.IsHTTPSURL(urlAddr) {
		err = fmt.Errorf("supplied url is not valid")
		return
	}

	// Ensure user supplied key is valid
	if !parsing.IsBase64(publicKey) {
		err = fmt.Errorf("supplied public key is not valid")
		return
	}

	// Create post with account and public key
	postData := url.Values{}
	postData.Set("account", accountID)
	postData.Set("pubkey", publicKey)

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
	response, err := client.PostForm(urlAddr, postData)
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

	clientTunnelIP = apiResponseIPs[0]
	return
}
