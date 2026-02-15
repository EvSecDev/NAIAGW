package http

import (
	"context"
	"fmt"
	"io"
	"naiagw/internal/parsing"
	"net"
	"net/http"
	"strings"
	"time"
)

// Performs HTTP GET request against specified URL using supplied DNS server
func GET(url string, dnsServer string) (responseBody []byte, err error) {
	if !parsing.IsHTTPSURL(url) {
		err = fmt.Errorf("url is not valid: must be HTTPS")
		return
	}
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

	client := &http.Client{
		Transport: customTransport,
	}

	response, err := client.Get(url)
	if err != nil {
		return
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		err = fmt.Errorf("unexpected status: %s", response.Status)
		return
	}

	responseBody, err = io.ReadAll(response.Body)
	if err != nil {
		return
	}

	return
}
