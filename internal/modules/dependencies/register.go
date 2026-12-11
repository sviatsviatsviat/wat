package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module's hook, which is enabled by default, to r.
func Register(r *modules.Registry) {
	modules.WithHookSettings(r, moduleName, true, defaultSettings(), guardOf(r))
}

// guardOf returns the function that adds the module's hook to r once its
// settings are read.
func guardOf(r *modules.Registry) func(setting.Source, *settings) {
	return func(src setting.Source, s *settings) {
		r.AddHook(src, pretool.Hook{Run: preToolRun(s, consent.ReadFile)})
	}
}

// moduleName names the module: its key in .wat.json.
const moduleName = "dependencies"

// defaultSettings returns the settings of a repository that configures
// nothing: the lists are empty, so the guard has no opinion until a repository
// names its commands and manifests.
func defaultSettings() settings {
	return settings{Commands: []string{}, Manifest: []manifestEntry{}}
}
