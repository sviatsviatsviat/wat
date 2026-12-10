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
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// compiledModules registers the checks and hooks of the modules compiled into
// wat, in the order wat runs them. Each agent wat supports registers its
// Manifest, and each module that store enables registers its checks and hooks
// with the settings it binds from store, its portable hooks adopted by those
// agents.
func compiledModules(store setting.Store) *modules.Registry {
	var agents common.Registry
	claudeportable.Register(&agents)
	copilotportable.Register(&agents)
	cursorportable.Register(&agents)

	r := modules.NewRegistry(&agents, store)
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
