package shared

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// WatFile is the name of the configuration file in the directory wat runs in.
const WatFile = ".wat.json"

// Project is a directory's .wat.json applied to the modules. A missing file
// leaves every module at its defaults.
type Project struct {
	// Root is the directory wat runs in, empty when it could not be determined.
	Root string
	// Checks are the enabled checks of every module, in run order.
	Checks []checksapi.Check
	// Hooks are the enabled hooks in invocation order.
	Hooks []common.Hook
	// Err is why the project could not be loaded; Checks and Hooks are then nil.
	Err    error
	config *config
}

// EncodeConfig returns .wat.json with every module's effective settings. It
// must not be called on a project with an Err.
func (p Project) EncodeConfig() ([]byte, error) {
	return p.config.encode()
}
