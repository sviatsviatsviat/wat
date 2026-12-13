package cipins

import (
	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

type moduleSettings struct {
	settings.Switch
	Actions settings.Switch `json:"actions"`
}

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *modules.Registry) {
	s, m := r.Module(moduleName, moduleSettings{Enabled: true, Actions: settings.Switch{Enabled: true}}, nil)
	m.AddCheck(s.Actions.Enabled, "actions", "Every action a GitHub Actions workflow uses is pinned to an exact @vN.N.N tag.", checkActions)
}

const moduleName = "ciPins"
