package sharpsoul

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

// CLI interaction with provider-specific logic
func (provider *Config) CLI(args []string) (err error) {
	var showRegions bool

	const usage = `Non-Attributable Internet Access Gateway (NAIAGW)
  Provider ` + Name + `

Options:
  -r, --show-regions       Show all available countries and regions
  -h, --help               Show this help menu
`

	if len(args) == 0 {
		fmt.Printf("Usage: %s provider %s [OPTIONS]...\n\n%s", os.Args[0], strings.ToLower(Name), usage)
		return
	}

	commandFlags := flag.NewFlagSet(args[0], flag.ExitOnError)
	commandFlags.BoolVar(&showRegions, "r", false, "")
	commandFlags.BoolVar(&showRegions, "show-regions", false, "")
	commandFlags.Usage = func() {
		fmt.Printf("Usage: %s provider %s [OPTIONS]...\n\n%s", os.Args[0], strings.ToLower(Name), usage)
	}
	commandFlags.Parse(args)

	if showRegions {
		err = provider.printCachedRegions()
	}

	if err != nil {
		return
	}
	return
}

// Displaying info and config templates via cli
func PrintDetails() (err error) {
	supportedTransports := []string{"Wireguard"} // Only supported for now
	fmt.Printf("Provider Name: %q\n", Name)
	fmt.Printf("  Supported Transports: %q\n", supportedTransports)
	fmt.Println("  Example Configuration:")
	extConf := Definition{
		ServerListAPI:      "https://api.example.com/servers.json",
		AddKeyAPI:          "https://api.example.com/session",
		KeyPropagationTime: 2,
		RegionCacheFile:    "/var/cache/.ss-cache-regions.json",
		Checks: HealthCheck{
			Address: "1.1.1.1",
			Port:    "853",
			Timeout: 60,
		},
		Region: Region{
			InCountries:  []string{"United States"},
			InCities:     []string{},
			OutCountries: []string{"United States"},
			OutCities:    []string{},
		},
		Secrets: IdentitySecrets{
			AccountID: "xxxxxxx",
			TunnelIP:  "172.29.45.4/32",
		},
	}

	exampleConf, err := json.MarshalIndent(extConf, "", "  ")
	if err != nil {
		return
	}

	fmt.Printf("%s\n", exampleConf)
	return
}
