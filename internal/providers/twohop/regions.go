package twohop

import (
	"fmt"
	"naiagw/internal/http"
	"os"
)

// Gets raw region data from provider API
func RetrieveRegions(serverListURL, dnsServer, cacheFile string) (regionData []byte, err error) {
	// Retrieve region list from 2nd hop api - using first hop tunnel
	regionData, err = http.GET(serverListURL, dnsServer)
	if err != nil {
		err = fmt.Errorf("failed to retrieve region data from 2nd hop API: %w", err)
		return
	}

	// Write copy of server list json to cache file
	err = os.WriteFile(cacheFile, regionData, 0600)
	if err != nil {
		err = fmt.Errorf("failed to cache region data for 2nd hop: %w", err)
		return
	}
	return
}
