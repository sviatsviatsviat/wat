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

// moduleName names the module: its key in .wat.json.
const moduleName = "dependencies"

// defaultHookSettings returns the settings of a repository that configures
// nothing: the lists are empty, so the guard has no opinion until a repository
// names its commands and manifests.
func defaultHookSettings() hookSettings {
	return hookSettings{Commands: []string{}, Manifest: []manifestEntry{}}
}

// defaultSettings returns the settings of a repository that configures
// nothing: the module is enabled.
func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Hooks: defaultHookSettings()}
}
