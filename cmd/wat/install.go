package main

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

// installDeps holds the dependencies of wat install. Tests replace
// watInstallDepsFn to supply their own modules and file system.
type installDeps struct {
	installcfg.Deps
	// Modules builds every module wat knows with the settings of the
	// setting.Store it is given; install registers the events of the hooks of
	// those the repository enables.
	Modules func(setting.Store) *modules.Registry
}

var watInstallDepsFn = func() installDeps {
	return installDeps{Deps: installcfg.DefaultDeps(), Modules: compiledModules}
}
