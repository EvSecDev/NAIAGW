package sharpsoul

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Prints out the current cached region information in a human-readable format.
func (provider *Config) printCachedRegions() (err error) {
	// Read in cached region file
	regionData, err := os.ReadFile(provider.ExternalConfig.RegionCacheFile)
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

	// Group locations by country and city
	grouped := make(map[string]map[string][]string)
	for _, region := range regionList.Wireguard {
		if grouped[region.Country] == nil {
			grouped[region.Country] = make(map[string][]string)
		}
		grouped[region.Country][region.City] = append(grouped[region.Country][region.City], region.Isp)
	}

	// Find the max length for Country, City, and ISP
	var maxCountryLen, maxCityLen, maxISPlen int
	for _, country := range grouped {
		for city, isps := range country {
			if len(city) > maxCityLen {
				maxCityLen = len(city)
			}
			for _, isp := range isps {
				if len(isp) > maxISPlen {
					maxISPlen = len(isp)
				}
			}
		}
	}

	// Print header
	fmt.Printf("%-*s %-*s %-*s\n", maxCountryLen, "Country", maxCityLen, "City", maxISPlen, "ISP")
	fmt.Println(strings.Repeat("-", maxCountryLen+maxCityLen+maxISPlen+6)) // Print separator line

	// Print grouped data
	for country, cities := range grouped {
		// Print the country line (no ISP column for country)
		fmt.Printf("%-*s %-*s %-*s\n", maxCountryLen, country, maxCityLen, "", maxISPlen, "")

		// Print each city and its ISPs
		for city, isps := range cities {
			// Print city and the associated ISPs
			fmt.Printf("  %-*s %-*s  ", maxCountryLen, "", maxCityLen, city)
			for i, isp := range isps {
				// Print ISP, and ensure it's in the correct column width
				if i > 0 {
					fmt.Printf("%-*s", maxISPlen, "") // Print blank space for previous ISPs
				}
				fmt.Printf("%-*s\n", maxISPlen, isp)
			}
		}
	}
	return
}
