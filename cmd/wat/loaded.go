package main

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// loaded is a project that loader.loadProject read and validated.
type loaded struct {
	// root is the directory the project was loaded from: absolute when it was
	// discovered, init's path argument as given otherwise.
	root string
	// checks are the checks of every module, in run order, enabled or not.
	checks []checksapi.Check
	// hooks are the hooks of the enabled modules, in run order.
	hooks []common.Hook
	// config is the validated configuration, which writes the effective file.
	config *config.File
}
