package commits

import (
	"github.com/sviatsviatsviat/wat/internal/agents/git"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type moduleSettings struct {
	settings.Switch
	Hooks hookSettings `json:"hooks"`
}

type hookSettings struct {
	Scopes []string `json:"scopes"`
}

// Register adds the module's hook to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, moduleSettings{Enabled: true, Hooks: hookSettings{Scopes: []string{}}}, nil)
	m.AddHook(hooks.NewHook(git.CommitMsg.Target(), commitMsgRun(&s.Hooks)))
}

const moduleName = "commits"
