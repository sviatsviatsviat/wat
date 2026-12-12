// Package configtest builds, for tests, modules with the settings of a temporary
// project and the hook commands that wat install writes.
package configtest

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Load registers test modules against the .wat.json of root. An invalid
// configuration yields no registry.
func Load(root string, build func(settings.Config) *modules.Registry) (*modules.Registry, error) {
	file, err := config.Read(root)
	if err != nil {
		return nil, err
	}
	registry := build(file)
	if err := file.Validate(); err != nil {
		return nil, err
	}
	return registry, nil
}
