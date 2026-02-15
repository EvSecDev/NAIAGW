package sharpsoul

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
	for _, wg := range regionList.Wireguard {
		// Retrieve IP for entrance host
		if wg.Country == regionChoice.InCountry && wg.City == regionChoice.InCity && len(wg.Hosts) > 0 {
			// Use a random index to pick which host in the chosen region to use
			var hostIndex int
			hostIndex, err = crypto.RandomInteger(len(wg.Hosts))
			if err != nil {
				err = fmt.Errorf("failed to generate random number to pick host: %w", err)
				return
			}

			// Save IP
			IP = wg.Hosts[hostIndex].Host
		}

		// Retrieve Port and public key for exit host
		if wg.Country == regionChoice.OutCountry && wg.City == regionChoice.OutCity && len(wg.Hosts) > 0 {
			// Use a random index to pick which host in the chosen region to use
			var hostIndex int
			hostIndex, err = crypto.RandomInteger(len(wg.Hosts))
			if err != nil {
				err = fmt.Errorf("failed to generate random number to pick host: %w", err)
				return
			}

			// Save Port
			Port = fmt.Sprintf("%d", wg.Hosts[hostIndex].MultihopPort)
			// Save the public key into return value
			entrancePublicKey = wg.Hosts[hostIndex].PublicKey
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
