package main

import (
	"github.com/alecthomas/kong"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type loader struct {
	location project.Deps
	build    func(cfg settings.Config) *modules.Registry
}

func (l loader) forCommand(parsed *kong.Context) loaded {
	if init, ok := parsed.Selected().Target.Addr().Interface().(*initCmd); ok {
		return l.loadProject(init.Path)
	}
	return l.discover()
}

func (l loader) discover() loaded {
	root, err := project.ResolveRoot(l.location)
	if err != nil {
		return loaded{err: err}
	}
	return l.loadProject(root)
}

func (l loader) loadProject(root string) loaded {
	cfg, err := config.Read(root)
	if err != nil {
		return loaded{root: root, err: err}
	}
	registry := l.build(cfg)
	if err := cfg.Validate(); err != nil {
		return loaded{root: root, err: err}
	}
	return loaded{root: root, checks: registry.Checks(), hooks: registry.Hooks(), config: cfg}
}
