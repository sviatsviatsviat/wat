package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// Register adds the module's hook to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *modules.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	m.AddHook(pretool.Hook{Run: preToolRun(&s.Hooks, consent.ReadFile)})
}

const moduleName = "dependencies"

func defaultHookSettings() hookSettings {
	// wat ships no ecosystem patterns: until a repository names its commands and
	// manifests, the hook has no opinion.
	return hookSettings{Commands: []string{}, Manifest: []manifestEntry{}}
}

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Hooks: defaultHookSettings()}
}
