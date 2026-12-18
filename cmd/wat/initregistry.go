package main

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/portableclaude"
	"github.com/sviatsviatsviat/wat/internal/adapters/portablecopilot"
	"github.com/sviatsviatsviat/wat/internal/adapters/portablecursor"
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/git"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules/agentcontext"
	"github.com/sviatsviatsviat/wat/internal/modules/changelog"
	"github.com/sviatsviatsviat/wat/internal/modules/commits"
	"github.com/sviatsviatsviat/wat/internal/modules/decisions"
	"github.com/sviatsviatsviat/wat/internal/modules/dependencies"
	"github.com/sviatsviatsviat/wat/internal/modules/docs"
	"github.com/sviatsviatsviat/wat/internal/modules/exemptions"
	"github.com/sviatsviatsviat/wat/internal/modules/files"
	"github.com/sviatsviatsviat/wat/internal/modules/versions"
)

func initRegistry(cfg *settings.Config) *composition.Registry {
	r := composition.NewRegistry(cfg)
	claude.Register(r)
	copilot.Register(r)
	cursor.Register(r)
	git.Register(r)
	portableclaude.Register(r)
	portablecopilot.Register(r)
	portablecursor.Register(r)
	// Without a config there are no modules, but wat doctor still needs the agents.
	if cfg == nil {
		return r
	}
	agentcontext.Register(r)
	docs.Register(r)
	files.Register(r)
	decisions.Register(r)
	changelog.Register(r)
	versions.Register(r)
	commits.Register(r)
	exemptions.Register(r)
	dependencies.Register(r)
	return r
}
