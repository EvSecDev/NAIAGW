package blurredmark

import (
	"encoding/json"
	"fmt"
	"os"
)

func PrintCachedRegions(regionCacheFile string) (err error) {
	// Read in cached region file
	regionData, err := os.ReadFile(regionCacheFile)
	if err != nil {
		err = fmt.Errorf("failed to load cached region data file: %w", err)
		return
	}

	// Unmarshal received json region list
	var regionList RegionsAPI
	err = json.Unmarshal(regionData, &regionList)
	if err != nil {
		err = fmt.Errorf("failed to unmarshal json region list: %w", err)
		return
	}

	// Print header
	fmt.Printf("Country\n   City\n")
	fmt.Printf("------------------------\n")

	// Show all available regions
	for _, country := range regionList.Countries {
		fmt.Printf("%s\n", country.Name)
		for _, city := range country.Cities {
			fmt.Printf("   %s\n", city.Name)
		}
	}
	return
}
