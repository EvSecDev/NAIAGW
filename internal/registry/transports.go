package registry

import (
	"fmt"
	"naiagw/internal/global"
	"naiagw/internal/log"
)

type TransportConstructor func(baseLogger *log.Logger, configPath string) (transport global.Transport, err error)

var transportRegistry = make(map[string]TransportConstructor)

// Initialize a transport by name in registry map
func RegisterTransport(name string, constructor TransportConstructor) {
	transportRegistry[name] = constructor
}

// Retrieve a transport by name in registry
func LoadTransport(name string, logger *log.Logger, configPath string) (transport global.Transport, err error) {
	constructor, ok := transportRegistry[name]
	if !ok {
		err = fmt.Errorf("unknown transport: %s", name)
		return
	}
	transport, err = constructor(logger, configPath)
	return
}
