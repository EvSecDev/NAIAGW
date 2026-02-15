package onehop

import (
	"fmt"
	"naiagw/internal/http"
	"os"
)

// Gets raw region data from provider API
func RetrieveRegions(serverListURL, dnsServer, cacheFile string) (regionData []byte, err error) {
	// Retrieve region list from 1st hop api (using direct internet connection)
	regionData, err = http.GET(serverListURL, dnsServer)
	if err != nil {
		err = fmt.Errorf("failed to retrieve region data from 1st hop API: %w", err)
		return
	}

	// Write copy of server list json to cache file
	err = os.WriteFile(cacheFile, regionData, 0600)
	if err != nil {
		err = fmt.Errorf("failed to cache region data for 1st hop: %w", err)
		return
	}
	return
}
