package changelog

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the checks and hooks of the module to r, with the settings
// they bind from the module's file, when the repository enables the module,
// and nothing otherwise.
func Register(r *modules.Registry) {
	r.Module(moduleName, "CHANGELOG.md follows Keep a Changelog.", func(src setting.Source) {
		r.AddCheck(checksapi.New(src, "format", "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry.", checkFormat))
	})
}

// moduleName names the module: the stem of its file in .wat/.
const moduleName = "changelog"
