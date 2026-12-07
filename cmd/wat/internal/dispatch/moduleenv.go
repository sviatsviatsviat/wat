package dispatch

import (
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// moduleEnv is the common.Env of one enabled module.
type moduleEnv struct {
	root   string
	module string
	// settings is config.Enabled.Settings: nil when the module takes none.
	settings setting.Settings
}

// Root returns the absolute path of the directory that contains .wat/.
func (e moduleEnv) Root() string { return e.root }

// Settings returns the module's hook settings as the configuration read
// them, or nil when the module takes none.
func (e moduleEnv) Settings() any { return e.settings }
