package main

import (
	"errors"
	"os"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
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

func newCLI(location project.Deps, disk config.Deps) *cli {
	root, projectErr := project.ResolveRoot(location)
	var store setting.Store
	var files *config.Files
	var configErr error
	var watDir string
	if projectErr == nil {
		watDir = project.Dir(root)
		files, configErr = config.Read(watDir, disk)
		if configErr == nil {
			store = files
		}
	}

	var templates setting.Templates
	registry := compiledModules(store, &templates)
	if files != nil {
		configErr = files.Validate()
	}
	loadErr := errors.Join(projectErr, configErr)
	var checks []checksapi.Check
	var hooks []common.Hook
	if loadErr == nil {
		checks, hooks = registry.Checks(), registry.Hooks()
	}

	return &cli{
		Init: initCmd{deps: initproj.DefaultDeps(), files: templates},
		Install: installCmd{
			deps:       installcfg.DefaultDeps(),
			config:     installcfg.Config{Root: root, Hooks: hooks},
			projectErr: loadErr,
		},
		Hook: hookCmd{deps: hookcmd.Deps{
			Root:       root,
			Hooks:      hooks,
			ProjectErr: loadErr,
			Stdin:      os.Stdin,
			Stdout:     stdout,
			Stderr:     stderr,
		}},
		Check: checkCmd{deps: checkrun.Deps{
			Root:       root,
			Checks:     checks,
			ProjectErr: loadErr,
			Stdout:     stdout,
			Stderr:     stderr,
		}},
		Doctor: doctorCmd{
			deps:    doctor.DefaultDeps(),
			project: doctor.Context{WatDir: watDir, WatErr: projectErr, ConfigErr: configErr, Hooks: hooks},
		},
	}
}

// compiledModules registers the checks and hooks of the modules compiled into
// wat, in the order wat runs them. Each agent wat supports registers its
// Manifest, and each module that store enables registers its checks and hooks
// with the settings it binds from store, its portable hooks adopted by those
// agents.
func compiledModules(store setting.Store, templates *setting.Templates) *modules.Registry {
	var agents common.Registry
	claudeportable.Register(&agents)
	copilotportable.Register(&agents)
	cursorportable.Register(&agents)

	r := modules.NewRegistry(&agents, store)
	r.Templates = templates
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
