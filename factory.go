package upload

import (
	"fmt"
	"sync"
)

// BackendFactory builds the driver for one provider from a validated Config.
type BackendFactory func(cfg Config) (Backend, error)

var (
	driversMu sync.RWMutex
	drivers   = map[string]BackendFactory{}
)

// Register makes a driver available under a provider name. Vendor modules call it
// from init, so a blank import is enough:
//
//	import _ "github.com/andywang2011/go-upload/aws"
func Register(provider string, f BackendFactory) {
	driversMu.Lock()
	defer driversMu.Unlock()
	drivers[provider] = f
}

// driverModules names the module that registers each built-in provider.
var driverModules = map[string]string{
	ProviderAliyun:  "aliyun",
	ProviderTencent: "tencent",
	ProviderWechat:  "tencent",
	ProviderAWS:     "aws",
	ProviderAzure:   "azure",
}

var buildBackend = defaultBuildBackend

func defaultBuildBackend(cfg Config) (Backend, error) {
	driversMu.RLock()
	f := drivers[cfg.Provider.Name]
	driversMu.RUnlock()
	if f != nil {
		return f(cfg)
	}
	if mod := driverModules[cfg.Provider.Name]; mod != "" {
		return nil, fmt.Errorf("%w: provider %q is not registered, add import _ \"github.com/andywang2011/go-upload/%s\"",
			ErrInvalidConfig, cfg.Provider.Name, mod)
	}
	return nil, fmt.Errorf("%w: provider %q", ErrInvalidConfig, cfg.Provider.Name)
}
