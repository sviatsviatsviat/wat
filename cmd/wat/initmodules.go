package main

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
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

func initAgents() *common.Registry {
	var agents common.Registry
	claude.Register(&agents)
	copilot.Register(&agents)
	cursor.Register(&agents)
	return &agents
}

func initModules(cfg settings.Config) *modules.Registry {
	r := modules.NewRegistry(initAgents(), cfg)
	agentcontext.Register(r)
	docs.Register(r)
	files.Register(r)
	decisions.Register(r)
	changelog.Register(r)
	cipins.Register(r)
	exemptions.Register(r)
	dependencies.Register(r)
	return r
}
