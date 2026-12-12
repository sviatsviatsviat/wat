package main

import (
	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/agentcontext"
	"github.com/sviatsviatsviat/wat/internal/modules/changelog"
	"github.com/sviatsviatsviat/wat/internal/modules/cipins"
	"github.com/sviatsviatsviat/wat/internal/modules/decisions"
	"github.com/sviatsviatsviat/wat/internal/modules/dependencies"
	"github.com/sviatsviatsviat/wat/internal/modules/docs"
	"github.com/sviatsviatsviat/wat/internal/modules/exemptions"
	"github.com/sviatsviatsviat/wat/internal/modules/files"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

func initModules(cfg settings.Config) *modules.Registry {
	r := modules.NewRegistry(initAgents())
	registerModules(r, cfg)
	return r
}

func initAgents() *common.Registry {
	var agents common.Registry
	claudeportable.Register(&agents)
	copilotportable.Register(&agents)
	cursorportable.Register(&agents)
	return &agents
}

func registerModules(r modules.Registrar, cfg settings.Config) {
	agentcontext.Register(r, cfg)
	docs.Register(r, cfg)
	files.Register(r, cfg)
	decisions.Register(r, cfg)
	changelog.Register(r, cfg)
	cipins.Register(r, cfg)
	exemptions.Register(r, cfg)
	dependencies.Register(r, cfg)
}
