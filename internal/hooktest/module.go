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
	// Name is the name of the module, which Register asks the Store for.
	Name string
	// Header is the summary of the module's config header. Empty sets none.
	Header string
	// Checks builds the checks of the module from its Source. Nil builds
	// none.
	Checks func(src setting.Source) []checksapi.Check
	// Hooks are the hooks of the module, in order. Nil holds none.
	Hooks []common.Hook
}

// Register adds m to r when the Source of m in the store of r enables it: its
// header, its checks and its hooks.
func (m Module) Register(r *modules.Registry) {
	r.Module(setting.Template{Name: m.Name, Header: m.Header}, func(src setting.Source) {
		if m.Checks != nil {
			for _, c := range m.Checks(src) {
				r.AddCheck(c)
			}
		}
		for _, h := range m.Hooks {
			r.AddHook(m.Name, h)
		}
	})
}
