package main

import (
	"flag"
	"fmt"
	"io"
	"naiagw/internal/config"
	"naiagw/internal/global"
	"naiagw/internal/log"
	"naiagw/internal/providers/blurredmark"
	"naiagw/internal/providers/sharpsoul"
	"naiagw/internal/setup"
	"naiagw/internal/tunnel"
	"os"
	"runtime"
)

func main() {
	var configFilePath string
	var VPNAction string
	var showStatus bool
	var showInRegions bool
	var showOutRegions bool
	var showPublicIP bool
	var dataUsageRequest string
	var versionFlagExists bool
	var versionNumberFlagExists bool

	const usage = `Non-Attributable Internet Access Gateway (NAIAGW)
  Provides setup and management of multi-hop nested VPN tunnels

Options:
  -c, --config </path/to/json>          Path to the configuration file [default: naiagw.json]
  -a, --action <connect|disconnect>     Control VPN tunnel state
  -s, --status                          Show current status of VPN tunnels
  -w, --show-in-regions                 Show all available countries and regions for 1st hop
  -W, --show-out-regions                Show all available countries and regions for 2nd hop
  -p, --show-public-ip                  Show public IP of current exit node
  -d, --data-usage <h|b>                Show total data usage for tunnels using vnstat ('h' for human readable format, 'b' for byte format)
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
	flag.BoolVar(&showInRegions, "w", false, "")
	flag.BoolVar(&showInRegions, "show-in-regions", false, "")
	flag.BoolVar(&showOutRegions, "W", false, "")
	flag.BoolVar(&showOutRegions, "show-out-regions", false, "")
	flag.BoolVar(&showPublicIP, "p", false, "")
	flag.BoolVar(&showPublicIP, "show-public-ip", false, "")
	flag.StringVar(&dataUsageRequest, "d", "", "")
	flag.StringVar(&dataUsageRequest, "data-usage", "", "")
	flag.BoolVar(&versionFlagExists, "V", false, "")
	flag.BoolVar(&versionFlagExists, "version", false, "")
	flag.BoolVar(&versionNumberFlagExists, "versionid", false, "")
	flag.Usage = func() { fmt.Printf("Usage: %s [OPTIONS]...\n\n%s", os.Args[0], usage) }
	flag.Parse()

	if versionFlagExists {
		fmt.Printf("%s %s compiled using %s(%s) on %s architecture %s\n", global.ProgName, global.ProgVersion, runtime.Version(), runtime.Compiler, runtime.GOOS, runtime.GOARCH)
		return
	} else if versionNumberFlagExists {
		fmt.Println(global.ProgVersion)
		return
	}
	if os.Geteuid() != 0 {
		fmt.Fprintf(os.Stderr, "%sError: this program must be run with root privileges\n", global.ErrPrefix)
		os.Exit(1)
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

	if VPNAction == "connect" {
		var cleanupRequired bool
		cleanupRequired, err = tunnel.StartAll(logger, *cfg)
		if cleanupRequired {
			err = tunnel.CleanupTunnels(logger, *cfg, err, false)
		}
	} else if VPNAction == "disconnect" {
		err = tunnel.CleanupTunnels(logger, *cfg, nil, true)
	} else if showInRegions {
		err = sharpsoul.PrintCachedRegions(cfg.VPN.FirstHop.RegionCacheFile)
	} else if showOutRegions {
		err = blurredmark.PrintCachedRegions(cfg.VPN.SecondHop.RegionCacheFile)
	} else if showStatus {
		err = tunnel.PrintStatus(cfg.VPN)
	} else if showPublicIP {
		err = tunnel.PrintExitIP(cfg.VPN)
	} else if dataUsageRequest == "h" {
		err = tunnel.PrintDataUsage(cfg.VPN.FirstHop.Interface, false)
	} else if dataUsageRequest == "b" {
		err = tunnel.PrintDataUsage(cfg.VPN.FirstHop.Interface, true)
	} else {
		err = fmt.Errorf("no arguments or valid combination of arguments supplied. Use '--help' to guide your way")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sError: %v\n", global.ErrPrefix, err)
		os.Exit(1)
	}
}
