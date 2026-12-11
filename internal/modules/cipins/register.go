package cipins

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module runs its check.
	Enabled bool `json:"enabled"`
	// Actions holds the switch of the actions check.
	Actions settings.Switch `json:"actions"`
}

// Register adds the module's check to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := moduleSettings{Enabled: true, Actions: settings.Switch{Enabled: true}}
	cfg.BindSettings(moduleName, &s)
	r.AddCheck(checksapi.New(moduleName, "actions", "Every action a GitHub Actions workflow uses is pinned to an exact @vN.N.N tag.", s.Enabled && s.Actions.Enabled, checkActions))
}

// moduleName names the module: its key in .wat.json.
const moduleName = "ci-pins"
