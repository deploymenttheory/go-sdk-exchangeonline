// Package authprofiles selects test-tenant clients for live acceptance suites.
package authprofiles

import (
	"errors"
	"fmt"
	"sync"

	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline"
)

var ErrUnknownProfile = errors.New("unknown Exchange integration auth profile")

var registry = struct {
	sync.RWMutex
	builders map[string]func() (*exchangeonline.Client, error)
}{builders: make(map[string]func() (*exchangeonline.Client, error))}

// Register installs a profile factory without constructing or authenticating it.
func Register(name string, build func() (*exchangeonline.Client, error)) {
	if name == "" || build == nil {
		panic("Exchange integration auth profile needs a name and factory")
	}
	registry.Lock()
	defer registry.Unlock()
	if _, exists := registry.builders[name]; exists {
		panic("duplicate Exchange integration auth profile")
	}
	registry.builders[name] = build
}

// Client constructs the selected profile. An empty name uses the default
// environment-based constructor.
func Client(name string) (*exchangeonline.Client, error) {
	if name == "" {
		return exchangeonline.NewClientFromEnv()
	}
	registry.RLock()
	build := registry.builders[name]
	registry.RUnlock()
	if build == nil {
		return nil, fmt.Errorf("auth profile %q: %w", name, ErrUnknownProfile)
	}
	return build()
}
