package docs

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module to r, with the settings it binds from its file in
// store.
func Register(r *modules.Registry, store setting.Store) {
	r.Add(store, "docs", "Markdown documentation stays consistent with the repository's files.", checks, nil)
}
