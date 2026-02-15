package system

type Linux struct {
	DNSResolverFile string
}

func NewLinux(dnsResolverPath string) (new *Linux) {
	new = &Linux{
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
