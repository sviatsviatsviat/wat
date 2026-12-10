package agentcontext

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module to r, with the settings it binds from its file in
// store.
func Register(r *modules.Registry, store setting.Store) {
	r.Add(store, "agent-context", "The agent instructions are wired the same way for every agent.", checks, nil)
}
