package modules

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Registrar is what a module's Register function adds to. Registry is the one
// wat runs; a test's own can also see the checks that are not enabled.
type Registrar interface {
	// Config is where the settings of the modules are bound from.
	settings.Config
	// AddCheck takes every check of a module, saying whether it is enabled.
	AddCheck(enabled bool, c checksapi.Check)
	// AddHook takes a hook of the module named module, which is enabled.
	AddHook(module string, h common.Hook)
}
