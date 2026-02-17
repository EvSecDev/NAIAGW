package registry

import (
	"fmt"
)

type printDetails func() (err error)

var providerDetails = make(map[string]printDetails)

func RegisterProviderDetails(name string, function printDetails) {
	providerDetails[name] = function
}

func PrintProviders() (err error) {
	for providerName, printDetails := range providerDetails {
		err = printDetails()
		if err != nil {
			err = fmt.Errorf("failed printing details for provider %q: %w", providerName, err)
			return
		}
	}
	return
}

var transportDetails = make(map[string]printDetails)

func RegisterTransportDetails(name string, function printDetails) {
	transportDetails[name] = function
}

func PrintTransports() (err error) {
	for transportName, printDetails := range transportDetails {
		err = printDetails()
		if err != nil {
			err = fmt.Errorf("failed printing details for transport %q: %w", transportName, err)
			return
		}
	}
	return
}
