package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Register adds the module's hook to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := defaultSettings()
	cfg.BindSettings(moduleName, &s)
	if s.Enabled {
		r.AddHook(moduleName, pretool.Hook{Run: preToolRun(&s.Hooks, consent.ReadFile)})
	}
}

const moduleName = "dependencies"

func defaultHookSettings() hookSettings {
	return hookSettings{Commands: []string{}, Manifest: []manifestEntry{}}
}

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Hooks: defaultHookSettings()}
}
