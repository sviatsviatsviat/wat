package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// Register adds the module's hook to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	m.AddHook(portable.NewPreToolHook(preToolRun(&s.Hooks, consent.ReadFile)))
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
