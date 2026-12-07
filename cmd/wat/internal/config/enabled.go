package config

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Enabled is a module the repository turned on.
type Enabled struct {
	// Module is the enabled module.
	Module modules.Module
	// Checks are the module's checks that the config enables, with their
	// options, in the module's own order. It is empty when the file enables
	// none.
	Checks []checksapi.Check
	// Settings is the value Module.Settings returned with the keys of the
	// file's [hooks] table read into it, for the module's hooks to read
	// through common.Env.Settings. It is nil when the module takes none.
	Settings setting.Settings
}
