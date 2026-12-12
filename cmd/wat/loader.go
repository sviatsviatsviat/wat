package main

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type loader struct {
	location project.Deps
	build    func(cfg settings.Config) *modules.Registry
}

func (l loader) resolve() (string, error) {
	return project.ResolveRoot(l.location)
}

func (l loader) discover() (loaded, error) {
	root, err := l.resolve()
	if err != nil {
		return loaded{}, err
	}
	return l.loadProject(root)
}

func (l loader) loadProject(root string) (loaded, error) {
	cfg, err := config.Read(root)
	if err != nil {
		return loaded{root: root}, err
	}
	registry := l.build(cfg)
	if err := cfg.Validate(); err != nil {
		return loaded{root: root}, err
	}
	return loaded{root: root, checks: registry.Checks(), hooks: registry.Hooks(), config: cfg}, nil
}
