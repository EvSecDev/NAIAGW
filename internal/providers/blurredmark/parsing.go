package blurredmark

import (
	"encoding/json"
	"fmt"
	"naiagw/internal/config"
	"naiagw/internal/crypto"
	"naiagw/internal/parsing"
)

func SelectRegion(regionData []byte, regionChoice config.Region) (entraceAddress string, entrancePublicKey string, err error) {
	// Unmarshal received json region list
	var regionList RegionsAPI
	err = json.Unmarshal(regionData, &regionList)
	if err != nil {
		err = fmt.Errorf("failed to unmarshal json region list: %w", err)
		return
	}

	// Retrieve host information from json based on region choices
	var IP, Port string
	for _, country := range regionList.Countries {
		// Skip country if not chosen
		if country.Name != regionChoice.InCountry && country.Name != regionChoice.OutCountry {
			continue
		}

		for _, city := range country.Cities {
			// Skip city if not chosen
			if city.Name != regionChoice.InCity && city.Name != regionChoice.OutCity {
				continue
			}

			// If city is chosen as entrance, get IP
			if city.Name == regionChoice.InCity {
				// Use a random index to pick which host in the chosen region to use
				var hostIndex int
				hostIndex, err = crypto.RandomInteger(len(city.Relays))
				if err != nil {
					err = fmt.Errorf("failed to generate random number to pick host for InCity: %w", err)
					return
				}

				// Save the entrance IP
				IP = city.Relays[hostIndex].Ipv4AddrIn
			}

			// If city is chosen as exit, get port and public key
			if city.Name == regionChoice.OutCity {
				// Use a random index to pick which host in the chosen region to use
				var hostIndex int
				hostIndex, err = crypto.RandomInteger(len(city.Relays))
				if err != nil {
					err = fmt.Errorf("failed to generate random number to pick host for OutCity: %w", err)
					return
				}

				// Save port
				Port = fmt.Sprintf("%d", city.Relays[hostIndex].MultihopPort)
				// Save the public key into return value
				entrancePublicKey = city.Relays[hostIndex].PublicKey
			}
		}
	}

	// Ensure retrieved host data is present and valid
	if IP == "" || Port == "" || entrancePublicKey == "" {
		err = fmt.Errorf("no host connection info found for requested region")
		return
	}
	if !parsing.IsIPv4(IP) {
		err = fmt.Errorf("received entrance address is invalid")
		return
	}
	if !parsing.IsPort(Port) {
		err = fmt.Errorf("received entrance port is invalid")
		return
	}
	if !parsing.IsBase64(entrancePublicKey) {
		err = fmt.Errorf("received entrance public key is invalid")
		return
	}

	entraceAddress = IP + ":" + Port
	return
}
