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

// compiledModules builds the modules compiled into wat, in the order wat runs
// their checks and hooks. Each agent wat supports registers its Manifest, and
// each module registers itself with the settings it binds from store, its
// portable hooks adopted by those agents.
func compiledModules(store setting.Store) []modules.Module {
	var agents common.Registry
	claudeportable.Register(&agents)
	copilotportable.Register(&agents)
	cursorportable.Register(&agents)

	r := modules.NewRegistry(&agents)
	agentcontext.Register(r, store)
	docs.Register(r, store)
	files.Register(r, store)
	decisions.Register(r, store)
	changelog.Register(r, store)
	cipins.Register(r, store)
	exemptions.Register(r, store)
	dependencies.Register(r, store)
	return r.Modules()
}
