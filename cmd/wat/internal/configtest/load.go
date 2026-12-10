// Package configtest builds test modules with the settings of a temporary project.
package configtest

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Load registers test modules against watDir. An invalid configuration yields no registry.
func Load(watDir string, build func(setting.Store) *modules.Registry) (*modules.Registry, error) {
	files, err := config.Read(watDir, config.DefaultDeps())
	if err != nil {
		return nil, err
	}
	registry := build(files)
	if err := files.Validate(); err != nil {
		return nil, err
	}
	return registry, nil
}

// Root resolves the project from dir independently of the test process environment.
func Root(dir string) (string, error) {
	deps := project.DefaultDeps()
	deps.Getenv = func(string) string { return "" }
	deps.Getwd = func() (string, error) { return dir, nil }
	return project.ResolveRoot(deps)
}
