package hooktest

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Module is a module of a test, which Register adds to a modules.Registry as
// the Register of a module package does.
type Module struct {
	// Name is the name of the module, which Register asks the Config for.
	Name string
	// Off makes the module disabled unless the configuration enables it, as a
	// module's own default can; false enables it by default.
	Off bool
	// Checks builds the checks of the module from its Source. Nil builds
	// none.
	Checks func(src setting.Source) []checksapi.Check
	// Hooks are the hooks of the module, in order. Nil holds none.
	Hooks []common.Hook
}

// Register adds m to r as a module that is enabled by default, unless Off is
// set: its checks and its hooks, which r drops when the Source of m in the Config of r does not
// enable the module.
func (m Module) Register(r *modules.Registry) {
	r.Module(m.Name, !m.Off, func(src setting.Source) {
		if m.Checks != nil {
			for _, c := range m.Checks(src) {
				r.AddCheck(c)
			}
		}
		for _, h := range m.Hooks {
			r.AddHook(src, h)
		}
	})
}
