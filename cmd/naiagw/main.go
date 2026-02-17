package main

import (
	"flag"
	"fmt"
	"io"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/providers"
	"naiagw/internal/registry"
	"naiagw/internal/setup"
	"naiagw/internal/tunnel"
	"os"
	"runtime"

	// Providers and transports are never imported directly, need to include (for init purposes)
	_ "naiagw/internal/providers/blurredmark"
	_ "naiagw/internal/providers/sharpsoul"
	_ "naiagw/internal/transport/wireguard"
)

func main() {
	var configFilePath string
	var VPNAction string
	var showStatus bool
	var showPublicIP bool
	var showProviders bool
	var showTransports bool
	var dataUsageRequest string
	var versionFlagExists bool
	var versionNumberFlagExists bool

	const usage = `Non-Attributable Internet Access Gateway (NAIAGW)
  Provides setup and management of multi-hop nested VPN tunnels

SubCommands:
  provider <name> <options>             Run provider-specific arguments

Options:
  -c, --config </path/to/json>          Path to the configuration file [default: naiagw.json]
  -a, --action <connect|disconnect>     Control VPN tunnel state
  -s, --status                          Show current status of VPN tunnels
  -p, --show-public-ip                  Show public IP of current exit node
  -d, --data-usage <h|b>                Show total data usage for tunnels using vnstat ('h' for human readable format, 'b' for byte format)
  -P, --show-providers                  Lists available providers and their configurations
  -T, --show-transports                 Lists available transports and their configurations
  -h, --help                            Show this help menu
  -V, --version                         Show version and packages
      --versionid                       Show only version number

Report bugs to: dev@evsec.net
NAIAGW home page: <https://github.com/EvSecDev/NAIAGW>
`
	flag.StringVar(&configFilePath, "c", global.ConfigPath, "")
	flag.StringVar(&configFilePath, "config", global.ConfigPath, "")
	flag.StringVar(&VPNAction, "a", "", "")
	flag.StringVar(&VPNAction, "action", "", "")
	flag.BoolVar(&showStatus, "s", false, "")
	flag.BoolVar(&showStatus, "status", false, "")
	flag.BoolVar(&showPublicIP, "p", false, "")
	flag.BoolVar(&showPublicIP, "show-public-ip", false, "")
	flag.StringVar(&dataUsageRequest, "d", "", "")
	flag.StringVar(&dataUsageRequest, "data-usage", "", "")
	flag.BoolVar(&showProviders, "P", false, "")
	flag.BoolVar(&showProviders, "show-providers", false, "")
	flag.BoolVar(&showTransports, "T", false, "")
	flag.BoolVar(&showTransports, "show-transports", false, "")
	flag.BoolVar(&versionFlagExists, "V", false, "")
	flag.BoolVar(&versionFlagExists, "version", false, "")
	flag.BoolVar(&versionNumberFlagExists, "versionid", false, "")
	flag.Usage = func() { fmt.Printf("Usage: %s [OPTIONS]...\n\n%s", os.Args[0], usage) }
	flag.Parse()

	if len(os.Args) < 2 {
		fmt.Println("No arguments specified. Use -h or --help to guide your way")
		return
	} else if versionFlagExists {
		fmt.Printf("%s %s compiled using %s(%s) on %s architecture %s\n", global.ProgName, global.ProgVersion, runtime.Version(), runtime.Compiler, runtime.GOOS, runtime.GOARCH)
		return
	} else if versionNumberFlagExists {
		fmt.Println(global.ProgVersion)
		return
	}

	err := setup.CheckSystem()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sError: %v\n", global.ErrPrefix, err)
		os.Exit(1)
	}
	cfg, err := config.Load(configFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sError: %v\n", global.ErrPrefix, err)
		os.Exit(1)
	}
	logger := log.New([]io.WriteCloser{os.Stdout}, nil, log.VerbosityStandard)
	defer logger.Close()

	remainingArgs := flag.Args()

	var cleanupRequired bool
	if len(remainingArgs) > 0 && remainingArgs[0] == "provider" {
		err = providers.ProviderCLI(logger, cfg, remainingArgs[1:])
	} else if VPNAction == "connect" {
		cleanupRequired, err = tunnel.StartNested(logger, *cfg)
	} else if VPNAction == "disconnect" {
		err = tunnel.CleanupTunnels(logger, *cfg, true)
	} else if showStatus {
		err = tunnel.PrintStatus(logger, cfg.VPN)
	} else if showPublicIP {
		err = tunnel.PrintExitIP(cfg.VPN)
	} else if dataUsageRequest == "h" {
		err = tunnel.PrintDataUsage(logger, cfg.VPN, false)
	} else if dataUsageRequest == "b" {
		err = tunnel.PrintDataUsage(logger, cfg.VPN, true)
	} else if showProviders {
		err = registry.PrintProviders()
	} else if showTransports {
		err = registry.PrintTransports()
	} else {
		err = fmt.Errorf("no arguments or valid combination of arguments supplied. Use -h or --help to guide your way")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sError: %v\n", global.ErrPrefix, err)
		if cleanupRequired {
			err = tunnel.CleanupTunnels(logger, *cfg, false)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%sTunnel cleanup error(s): %v\n", global.ErrPrefix, err)
			}
		}
		os.Exit(1)
	}
}
