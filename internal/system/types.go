package system

import "naiagw/internal/log"

type Linux struct {
	Logger          *log.Logger
	DNSResolverFile string
}

func NewLinux(baseLogger *log.Logger, dnsResolverPath string) (new *Linux) {
	logger := baseLogger.NewChild(log.NSsys)
	new = &Linux{
		Logger:          logger,
		DNSResolverFile: dnsResolverPath,
	}
	return
}

type RouteRule struct {
	Destination string // Match against this IP/Network
	Gateway     string // Use this address as destination to send traffic to
	Interface   string // Use this interface to send traffic out of
}

type SNATRule struct {
	OutInterface string // Match against this interface
	ToIP         string // Change source address to this
}
