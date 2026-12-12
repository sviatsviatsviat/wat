package hooktest

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Module is a module of a test, which Register adds to a modules.Registry as
// the Register of a module package does.
type Module struct {
	// Name is the name of the module, which Register asks the Config for.
	Name string
	// Off makes the module disabled unless the configuration enables it, as a
	// module's own default can; false enables it by default.
	Off bool
	// Checks are the checks of the module, in order. Nil holds none. Each is
	// enabled unless its object in the configuration says otherwise.
	Checks []Check
	// Hooks are the hooks of the module, in order. Nil holds none.
	Hooks []common.Hook
}

// Register adds m to r as a module that is enabled by default, unless Off is
// set: its enabled checks and, when the configuration enables the module, its
// hooks.
func (m Module) Register(r modules.Registrar, cfg settings.Config) {
	s := moduleSettings{Enabled: !m.Off}
	cfg.BindSettings(m.Name, &s)
	for _, c := range m.Checks {
		on := s.Enabled
		if sw, ok := s.Checks[c.Name]; ok {
			on = on && sw.Enabled
		}
		r.AddCheck(on, checksapi.New(m.Name, c.Name, "", c.Run))
	}
	if !s.Enabled {
		return
	}
	for _, h := range m.Hooks {
		r.AddHook(m.Name, h)
	}
}
