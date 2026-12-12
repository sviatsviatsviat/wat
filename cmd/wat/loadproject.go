package main

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

func loadProject(root string, build func(settings.Config) *modules.Registry) loaded {
	cfg, err := config.Read(root)
	if err != nil {
		return loaded{root: root, err: err}
	}
	registry := build(cfg)
	if err := cfg.Validate(); err != nil {
		return loaded{root: root, err: err}
	}
	return loaded{root: root, checks: registry.Checks(), hooks: registry.Hooks(), config: cfg}
}
