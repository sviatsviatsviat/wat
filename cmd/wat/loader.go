package main

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// loader is the one path that every command loads a project through: it finds
// the repository root, reads .wat.json there, registers the modules against it
// and validates it. The zero loader cannot load.
type loader struct {
	// location finds the project root of the commands that discover it.
	location project.Deps
	// disk reads .wat.json.
	disk config.Deps
	// build registers the modules, in the order wat runs them, against cfg.
	build func(cfg setting.Config) *modules.Registry
}

// resolve finds the project root as project.ResolveRoot does.
func (l loader) resolve() (string, error) {
	return project.ResolveRoot(l.location)
}

// discover finds the project root and loads the project there.
func (l loader) discover() (loaded, error) {
	root, err := l.resolve()
	if err != nil {
		return loaded{}, err
	}
	return l.loadProject(root)
}

// loadProject reads root/.wat.json, which a missing file leaves as {},
// registers the modules and validates what they bound. The error is non-nil
// when the file cannot be read or decoded, or holds a problem; the loaded
// project then has only the root.
func (l loader) loadProject(root string) (loaded, error) {
	cfg, err := config.Read(root, l.disk)
	if err != nil {
		return loaded{root: root}, err
	}
	registry := l.build(cfg)
	if err := cfg.Validate(); err != nil {
		return loaded{root: root}, err
	}
	return loaded{root: root, checks: registry.Checks(), hooks: registry.Hooks(), config: cfg}, nil
}
