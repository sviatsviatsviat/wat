package config

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// Enabled is a module the repository turned on.
type Enabled struct {
	// Module is the enabled module, built with the settings of its file.
	Module modules.Module
	// Checks are the module's checks that the config enables, in the module's
	// own order. It is empty when the file enables none.
	Checks []checksapi.Check
}
