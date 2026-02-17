package registry

import (
	"fmt"
	"naiagw/internal/global"
	"naiagw/internal/log"
)

type ProviderConstructor func(baseLogger *log.Logger, configPath string) (provider global.Provider, err error)

var providerRegistry = make(map[string]ProviderConstructor)

func RegisterProvider(name string, constructor ProviderConstructor) {
	providerRegistry[name] = constructor
}

func LoadProvider(name string, logger *log.Logger, configPath string) (provider global.Provider, err error) {
	constructor, ok := providerRegistry[name]
	if !ok {
		err = fmt.Errorf("unknown provider: %s", name)
		return
	}
	provider, err = constructor(logger, configPath)
	return
}

func CheckProvider(name string) (valid bool) {
	_, valid = providerRegistry[name]
	return
}
