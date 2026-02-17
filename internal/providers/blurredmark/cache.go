package blurredmark

import (
	"encoding/json"
	"fmt"
	"os"
)

// Prints out the current cached region information in a human-readable format.
func (provider *Config) printCachedRegions() (err error) {
	regionData, err := os.ReadFile(provider.ExternalConfig.RegionCacheFile)
	if err != nil {
		err = fmt.Errorf("failed to load cached region data file: %w", err)
		return
	}

	var regionList RegionsAPI
	err = json.Unmarshal(regionData, &regionList)
	if err != nil {
		err = fmt.Errorf("failed to unmarshal json region list: %w", err)
		return
	}

	fmt.Printf("Country\n   City\n")
	fmt.Printf("------------------------\n")

	for _, country := range regionList.Countries {
		fmt.Printf("%s\n", country.Name)
		for _, city := range country.Cities {
			fmt.Printf("   %s\n", city.Name)
		}
	}
	return
}
