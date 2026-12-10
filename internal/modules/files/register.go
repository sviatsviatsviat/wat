package files

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module to r, with the settings it binds from its file in
// store.
func Register(r *modules.Registry, store setting.Store) {
	r.Add(store, moduleName, "The files git tracks stay small.", checks, nil)
}

// moduleName names the module: the stem of its file in .wat/.
const moduleName = "files"
