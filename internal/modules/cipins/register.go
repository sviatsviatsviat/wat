package cipins

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module to r, with the settings it binds from its file in
// store.
func Register(r *modules.Registry, store setting.Store) {
	r.Add(store, "ci-pins", "The actions that CI runs are pinned to exact versions.", checks, nil)
}
