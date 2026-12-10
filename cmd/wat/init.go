package main

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
)

// initDeps holds the dependencies of wat init. Tests replace watInitDepsFn to
// supply their own modules and file system.
type initDeps struct {
	initproj.Deps
	// Modules builds every module wat knows with the settings of the
	// setting.Store it is given; init writes a file for each.
	Modules func(setting.Store) *modules.Registry
}

var watInitDepsFn = func() initDeps {
	return initDeps{Deps: initproj.DefaultDeps(), Modules: compiledModules}
}
