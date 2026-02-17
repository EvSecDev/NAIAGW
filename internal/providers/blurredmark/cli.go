package blurredmark

import (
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
