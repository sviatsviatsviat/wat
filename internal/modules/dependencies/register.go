package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the checks and hooks of the module to r, with the settings
// they bind from the module's file, when the repository enables the module,
// and nothing otherwise.
func Register(r *modules.Registry) {
	r.Module(moduleName, "An agent asks the user before it adds a dependency.", func(src setting.Source) {
		s := &settings{}
		src.Hooks(s)
		r.AddHook(moduleName, pretool.Hook{Run: preToolRun(s, consent.ReadFile)})
	})
}

// moduleName names the module: the stem of its file in .wat/.
const moduleName = "dependencies"
