package main

import (
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
)

// initDeps holds the dependencies of wat init. Tests replace watInitDepsFn to
// supply their own modules and file system.
type initDeps struct {
	initproj.Deps
	// Modules is every module wat knows; init writes a file for each.
	Modules []modules.Module
}

var watInitDepsFn = func() initDeps {
	return initDeps{Deps: initproj.DefaultDeps(), Modules: compiledModules()}
}
