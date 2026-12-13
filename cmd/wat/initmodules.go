package main

import (
	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/agentcontext"
	"github.com/sviatsviatsviat/wat/internal/modules/changelog"
	"github.com/sviatsviatsviat/wat/internal/modules/cipins"
	"github.com/sviatsviatsviat/wat/internal/modules/decisions"
	"github.com/sviatsviatsviat/wat/internal/modules/dependencies"
	"github.com/sviatsviatsviat/wat/internal/modules/docs"
	"github.com/sviatsviatsviat/wat/internal/modules/exemptions"
	"github.com/sviatsviatsviat/wat/internal/modules/files"
)

func initModules(cfg *settings.Config, adapters map[string]common.Adapter) *modules.Registry {
	r := modules.NewRegistry(cfg, adapters)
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
