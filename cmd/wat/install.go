package main

import (
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

// installDeps holds the dependencies of wat install. Tests replace
// watInstallDepsFn to supply their own modules and file system.
type installDeps struct {
	installcfg.Deps
	// Modules is every module wat knows; install registers the events of the
	// hooks of those the repository enables.
	Modules []modules.Module
}

var watInstallDepsFn = func() installDeps {
	return installDeps{Deps: installcfg.DefaultDeps(), Modules: compiledModules()}
}
