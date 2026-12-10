package changelog

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register declares the module’s config template and adds its runtime entries
// when the repository enables the module.
func Register(r *modules.Registry) {
	formatSummary := "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry."
	file := setting.Template{Name: moduleName, Header: "CHANGELOG.md follows Keep a Changelog."}
	file.Check("format", formatSummary, &formatSettings{})
	r.Module(file, func(src setting.Source) {
		r.AddCheck(checksapi.New(src, "format", formatSummary, checkFormat))
	})
}

// moduleName names the module: the stem of its file in .wat/.
const moduleName = "changelog"
