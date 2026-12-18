package versions

import (
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type moduleSettings struct {
	settings.Switch
	Actions settings.Switch `json:"actions"`
	Node    settings.Switch `json:"node"`
}

// Register adds the module's checks to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, moduleSettings{Enabled: true, Actions: settings.Switch{Enabled: true}, Node: settings.Switch{Enabled: true}}, nil)
	m.AddCheck(s.Actions.Enabled, "actions", "Every action a GitHub Actions workflow uses is pinned to an exact @vN.N.N tag.", checkActions)
	m.AddCheck(s.Node.Enabled, "node", "The dependencies, package manager and Node version of a Node project are exact, and @types/node has Node's major version.", checkNode)
}

const moduleName = "versions"
