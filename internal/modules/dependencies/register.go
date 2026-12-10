package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register declares the module’s config template and adds its runtime entries
// when the repository enables the module.
func Register(r *modules.Registry) {
	file := setting.Template{Name: moduleName, Header: "An agent asks the user before it adds a dependency."}
	modules.WithHookSettings(r, file, func(_ setting.Source, s *settings) {
		r.AddHook(moduleName, pretool.Hook{Run: preToolRun(s, consent.ReadFile)})
	})
}

// moduleName names the module: the stem of its file in .wat/.
const moduleName = "dependencies"
